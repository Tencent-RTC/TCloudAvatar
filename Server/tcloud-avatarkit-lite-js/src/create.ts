/**
 * create.ts — the HTTP "create task" call (`CreateAvatarComponent`). Port
 * of `create.go`.
 *
 * The protocol always returns HTTP 200; success/failure is only signalled
 * by the response body's `Response.Error` field. This module unwraps that
 * for the caller — callers never need to inspect the HTTP status code.
 */
import * as http from 'http';
import * as https from 'https';
import { URL } from 'url';
import type { ClientConfig } from './options';
import { regionToString } from './region';
import type { SessionOptions } from './sessionOptions';
import { AvatarKitError, Code, asAvatarKitError, newError } from './errors';
import { redactDetail } from './redact';
import { isUserCancellation, sleep } from './util';
import { StatusConnecting, StatusFailed, StatusOnLive, type Status } from './wire/payload';
import type { WireError } from './wire/errors';

const CREATE_ACTION = 'CreateAvatarComponent'; // protocol §2.1 fixed value
/** defaultCallMode is the only currently legal CallMode (protocol §2.2); not exposed, not configurable. */
const DEFAULT_CALL_MODE = 'video';
const MAX_CREATE_RESP_BYTES = 1 << 20;

interface CreateRequestBody {
  RequestId: string;
  Action: string;
  Timestamp: number;
  SdkAppId: number;
  UserId: string;
  UserSig: string;
  Request: {
    Avatar: { Persona: string; ResourceId?: string; ImageUrl?: string };
    MediaConfig: { Resolution?: string; CallMode: string };
    Moderation?: string;
    RtcInfo?: { AppId: string; ChannelId: string; UserId: string; Token: string };
  };
}

interface CreateResponseBody {
  Response: {
    RequestId: string;
    TaskId: string;
    Status: Status;
    WsSess: string;
    Detail: string;
    Error?: WireError;
  };
}

export interface CreateTaskResult {
  taskId: string;
  wsSess: string;
}

/**
 * createTask performs the HTTP create call. This is a *billed* task
 * creation, so it does not retry by default; retries only happen when the
 * caller explicitly configured `createRetryMaxAttempts` AND the error code
 * is `RequestLimitExceeded` / `InternalError` — and reuse the same
 * `reqId` throughout (idempotency key).
 */
export async function createTask(
  cfg: ClientConfig,
  opts: SessionOptions & { userId: string },
  reqId: string,
  userSig: string,
  rtcToken: string,
  signal?: AbortSignal,
): Promise<CreateTaskResult> {
  const body: CreateRequestBody = {
    RequestId: reqId,
    Action: CREATE_ACTION,
    Timestamp: 0,
    SdkAppId: cfg.sdkAppId,
    UserId: opts.userId,
    UserSig: userSig,
    Request: {
      Avatar: {
        Persona: opts.avatar.persona,
        ResourceId: opts.avatar.resourceId,
        ImageUrl: opts.avatar.imageUrl,
      },
      MediaConfig: { Resolution: opts.resolution || undefined, CallMode: DEFAULT_CALL_MODE },
      Moderation: opts.moderation || undefined,
    },
  };
  if (opts.rtc) {
    body.Request.RtcInfo = {
      AppId: String(cfg.sdkAppId),
      ChannelId: opts.rtc.roomId,
      UserId: opts.rtc.userId,
      Token: rtcToken,
    };
  }
  const secrets = [cfg.secretKey, userSig, rtcToken];

  const maxAttempts = cfg.createRetryMaxAttempts;
  for (let attempt = 1; ; attempt++) {
    body.Timestamp = Math.floor(Date.now() / 1000);
    cfg.logger.debug('avatarkit: create task', {
      requestId: reqId,
      userId: opts.userId,
      region: regionToString(cfg.region),
      attempt,
    });
    try {
      const result = await createOnce(cfg, body, secrets, signal);
      cfg.logger.debug('avatarkit: task created', { requestId: reqId, taskId: result.taskId });
      return result;
    } catch (err) {
      const e = asAvatarKitError(err);
      if (attempt >= maxAttempts || !e || !retryableCreate(e.code)) {
        throw err;
      }
      try {
        await waitBackoff(cfg, attempt - 1, signal);
      } catch (werr) {
        // This sleep only races against the caller's own `signal` (no internal
        // deadline competes here), so an abort is always a genuine cancellation —
        // not a timeout worth retrying.
        const msg = werr instanceof Error ? werr.message : String(werr);
        const code = isUserCancellation(werr) ? Code.Closed : Code.Timeout;
        throw newError('create', code, `create retry aborted: ${msg}`, werr);
      }
    }
  }
}

function retryableCreate(code: Code | string): boolean {
  return code === Code.RequestLimitExceeded || code === Code.InternalError;
}

/** waitBackoff waits before retry attempt `idx`; the backoff list's last entry is reused once exhausted. */
async function waitBackoff(cfg: ClientConfig, idx: number, signal?: AbortSignal): Promise<void> {
  if (signal?.aborted) {
    throw signal.reason ?? new Error('aborted');
  }
  const b = cfg.createRetryBackoffMs;
  if (b.length === 0) {
    return; // no backoff configured: retry immediately
  }
  const ms = b[Math.min(idx, b.length - 1)];
  if (ms <= 0) return;
  await sleep(ms, signal);
}

async function createOnce(
  cfg: ClientConfig,
  body: CreateRequestBody,
  secrets: Array<string | undefined>,
  signal?: AbortSignal,
): Promise<CreateTaskResult> {
  const phase = 'create';
  const redact = (s: string) => redactDetail(s, ...secrets);
  const raw = JSON.stringify(body);

  let resp: { status: number; data: string };
  try {
    resp = await httpPostJson(cfg.consoleBaseUrl, raw, cfg.httpAgent, cfg.requestTimeoutMs, signal);
  } catch (err) {
    // The caller cancelling and a real transport failure are different facts: a
    // cancelled create is not worth retrying (the caller said stop), while
    // "we don't know whether the server received it" (timeout/network) is.
    let code: Code | string = Code.Transport;
    if (err instanceof HttpTimeoutError) code = Code.Timeout;
    else if (err instanceof HttpUserAbortError) code = Code.Closed;
    const e = newError(phase, code, 'http request failed', err);
    e.reqId = body.RequestId;
    throw e;
  }

  let parsed: CreateResponseBody | undefined;
  let parseErr: unknown;
  try {
    parsed = JSON.parse(resp.data) as CreateResponseBody;
  } catch (err) {
    parseErr = err;
  }

  // HTTP always returns 200; success/failure is only in the body.
  if (parsed?.Response?.Error) {
    const we = parsed.Response.Error;
    let e = new AvatarKitError({
      code: we.Code,
      phase,
      message: redact(we.Message),
      httpStatus: resp.status,
      reqId: body.RequestId,
    });
    if (isAuthRejection(resp.status, we.Code, we.Message)) {
      e = new AvatarKitError({
        code: Code.AuthRejected,
        phase,
        message: 'server rejected UserSig; check that the SDK secret key is correct',
        detail: redact(`${we.Code}: ${we.Message}`),
        retry: undefined,
        httpStatus: resp.status,
        reqId: body.RequestId,
        cause: e,
      });
    }
    throw e;
  }
  if (resp.status !== 200 || parseErr) {
    let e = new AvatarKitError({
      code: Code.InternalError,
      phase,
      message: 'unexpected http response',
      httpStatus: resp.status,
      reqId: body.RequestId,
      cause: parseErr,
    });
    if (isAuthRejection(resp.status, '', '')) {
      e = new AvatarKitError({
        code: Code.AuthRejected,
        phase,
        message: 'server rejected UserSig; check that the SDK secret key is correct',
        httpStatus: resp.status,
        reqId: body.RequestId,
        cause: e,
      });
    }
    throw e;
  }

  const r = parsed!.Response;
  if (r.Status === StatusFailed) {
    const e = newError(phase, Code.OperationFailed, 'task creation failed');
    e.detail = redact(r.Detail ?? '');
    e.reqId = body.RequestId;
    throw e;
  }
  // `createTask` only ever legally returns `connecting` (or omits Status). Anything
  // else means the task already moved past the state this call thinks it's in —
  // surface that here instead of letting it resurface as a confusing
  // UpstreamUnavailable once `start()` gets to the Type=6 ack.
  if (r.Status && r.Status !== StatusConnecting && r.Status !== StatusOnLive) {
    const e = newError(phase, Code.OperationFailed, `unexpected task status ${r.Status}`);
    e.detail = redact(r.Detail ?? '');
    e.httpStatus = resp.status;
    e.reqId = body.RequestId;
    throw e;
  }
  if (!r.TaskId || !r.WsSess) {
    const e = newError(phase, Code.InternalError, 'response missing TaskId or WsSess');
    e.httpStatus = resp.status;
    e.reqId = body.RequestId;
    throw e;
  }
  return { taskId: r.TaskId, wsSess: r.WsSess };
}

/**
 * isAuthRejection decides whether the server rejected the request because
 * of the signature/credentials. `OperationDenied` is also used for e.g.
 * "ResourceId not owned by this app", so it's only classified as an auth
 * rejection when the message text points at the signature.
 */
function isAuthRejection(httpStatus: number, code: string, message: string): boolean {
  if (httpStatus === 401 || httpStatus === 403) return true;
  if (code.startsWith('AuthFailure')) return true;
  if (code === Code.OperationDenied) {
    return mentionsSig(message) || message.toLowerCase().includes('auth');
  }
  return false;
}

/**
 * mentionsSig reports whether `s` is actually talking about a signature. Accepts
 * "usersig" (the field name) and "signature" (the full word) as substrings, and a
 * bare "sig" only when it's not part of a longer word — so "invalid usersig" and
 * "sig verify failed" match, but "signal failure" / "redesign" don't.
 */
function mentionsSig(s: string): boolean {
  const m = s.toLowerCase();
  if (m.includes('usersig') || m.includes('signature')) return true;
  const isLetter = (c: string) => /[a-z]/.test(c);
  for (let i = 0; i + 3 <= m.length; i++) {
    if (m.slice(i, i + 3) !== 'sig') continue;
    if (i > 0 && isLetter(m[i - 1])) continue;
    if (i + 3 < m.length && isLetter(m[i + 3])) continue;
    return true;
  }
  return false;
}

/** Thrown by `httpPostJson` when the SDK's own request timeout (not the caller's signal) fired. */
class HttpTimeoutError extends Error {
  constructor(cause: unknown) {
    super('avatarkit: request timeout');
    this.name = 'HttpTimeoutError';
    if (cause !== undefined) (this as { cause?: unknown }).cause = cause;
  }
}

/** Thrown by `httpPostJson` when the caller's own `signal` aborted the request. */
class HttpUserAbortError extends Error {
  constructor(cause: unknown) {
    super('avatarkit: request aborted by caller');
    this.name = 'HttpUserAbortError';
    if (cause !== undefined) (this as { cause?: unknown }).cause = cause;
  }
}

function httpPostJson(
  url: string,
  body: string,
  agent: https.Agent,
  timeoutMs: number,
  signal?: AbortSignal,
): Promise<{ status: number; data: string }> {
  return new Promise((resolve, reject) => {
    const u = new URL(url);
    const mod: typeof https | typeof http = u.protocol === 'http:' ? http : https;

    const controller = new AbortController();
    // Two independent abort sources feed the same `controller`; track which one
    // fired so the eventual `error` event can be classified correctly instead of
    // always reporting a generic transport failure (see `createOnce`'s catch).
    let timedOut = false;
    let userAborted = false;
    const timer = setTimeout(() => {
      timedOut = true;
      controller.abort(new Error('avatarkit: request timeout'));
    }, timeoutMs);
    timer.unref();
    const onParentAbort = () => {
      userAborted = true;
      controller.abort(signal?.reason);
    };
    signal?.addEventListener('abort', onParentAbort, { once: true });
    const cleanup = () => {
      clearTimeout(timer);
      signal?.removeEventListener('abort', onParentAbort);
    };
    const classify = (err: unknown): unknown => {
      if (timedOut) return new HttpTimeoutError(err);
      if (userAborted) return new HttpUserAbortError(err);
      return err;
    };

    const req = mod.request(
      u,
      {
        method: 'POST',
        agent,
        signal: controller.signal,
        headers: {
          'Content-Type': 'application/json',
          'Content-Length': Buffer.byteLength(body),
        },
      },
      (res) => {
        const chunks: Buffer[] = [];
        let total = 0;
        res.on('data', (c: Buffer) => {
          total += c.length;
          if (total <= MAX_CREATE_RESP_BYTES) chunks.push(c);
        });
        res.on('end', () => {
          cleanup();
          resolve({ status: res.statusCode ?? 0, data: Buffer.concat(chunks).toString('utf8') });
        });
        res.on('error', (err) => {
          cleanup();
          reject(classify(err));
        });
      },
    );
    req.on('error', (err) => {
      cleanup();
      reject(classify(err));
    });
    req.end(body);
  });
}
