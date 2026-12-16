/**
 * errors.ts — the SDK's single error type and error-code taxonomy.
 *
 * Mirrors the Go SDK's `errors.go`. All failures in this SDK are thrown (or
 * a rejected Promise's reason) as an `AvatarKitError`.
 */
import { wireErrorToString, type WireError } from './wire/errors';

/** Code is either a protocol error code (returned by the server) or an SDK-local code (`sdk*` prefix). */
export enum Code {
  // ---- Protocol error codes (returned by the server) ----
  MissingParameter = 'MissingParameter',
  InvalidParameter = 'InvalidParameter',
  OperationDenied = 'OperationDenied',
  ResourceNotFound = 'ResourceNotFound',
  ResourceUnavailable = 'ResourceUnavailable',
  UnsupportedOperation = 'UnsupportedOperation',
  OperationFailed = 'OperationFailed',
  OperationTimeout = 'OperationTimeout',
  RequestLimitExceeded = 'RequestLimitExceeded',
  InternalError = 'InternalError',
  /** Type=6 ack only. */
  InitTimeout = 'InitTimeout',
  /** Type=6 ack only. */
  UpstreamUnavailable = 'UpstreamUnavailable',
  /** Currently unused by the server; kept for forward compatibility. */
  Superseded = 'Superseded',

  // ---- SDK-defined codes (local judgment, not server-reported) ----
  /** Local parameter validation failed; the request was never sent. */
  InvalidRequest = 'sdkInvalidRequest',
  NotLive = 'sdkNotLive',
  /** Another call is already starting/reconnecting this Session; not a config error. */
  Starting = 'sdkStarting',
  Backpressure = 'sdkBackpressure',
  Reconnecting = 'sdkReconnecting',
  ConnIdStale = 'sdkConnIdStale',
  PongTimeout = 'sdkPongTimeout',
  FrameTooLarge = 'sdkFrameTooLarge',
  MalformedEnvelope = 'sdkMalformedEnvelope',
  InvalidCommand = 'sdkInvalidCommand',
  Timeout = 'sdkTimeout',
  Closed = 'sdkClosed',
  /** WebSocket handshake rejected (httpStatus set), or dial/transport failure (no HTTP response). */
  Transport = 'sdkTransport',

  // ---- UserSig / secret-key related ----
  SigSecretMissing = 'sdkSigSecretMissing',
  SigGenerateFailed = 'sdkSigGenerateFailed',
  SigExpireInvalid = 'sdkSigExpireInvalid',
  AuthRejected = 'sdkAuthRejected',
}

/** Disposition is the suggested handling for an error. */
export enum Disposition {
  /** Do not retry: a parameter or permission problem. */
  Fatal = 'fatal',
  /** Retry on the same connection/session. */
  Retry = 'retry',
  /** Requires calling `createAvatarSession` again. */
  Recreate = 'recreate',
  /** Retry after a backoff. */
  Backoff = 'backoff',
}

/** dispositions pins a fixed handling policy to each Code. Codes not listed default to Fatal. */
const dispositions: Partial<Record<string, Disposition>> = {
  [Code.MissingParameter]: Disposition.Fatal,
  [Code.InvalidParameter]: Disposition.Fatal,
  [Code.OperationDenied]: Disposition.Fatal,
  [Code.ResourceNotFound]: Disposition.Recreate,
  [Code.ResourceUnavailable]: Disposition.Recreate,
  [Code.UnsupportedOperation]: Disposition.Fatal,
  [Code.OperationFailed]: Disposition.Fatal,
  [Code.OperationTimeout]: Disposition.Retry,
  [Code.RequestLimitExceeded]: Disposition.Backoff,
  [Code.InternalError]: Disposition.Backoff,
  [Code.InitTimeout]: Disposition.Retry,
  [Code.UpstreamUnavailable]: Disposition.Recreate,
  [Code.Superseded]: Disposition.Fatal,

  [Code.InvalidRequest]: Disposition.Fatal,
  [Code.NotLive]: Disposition.Fatal,
  [Code.Starting]: Disposition.Backoff,
  [Code.Backpressure]: Disposition.Backoff,
  [Code.Reconnecting]: Disposition.Backoff,
  [Code.ConnIdStale]: Disposition.Recreate,
  [Code.PongTimeout]: Disposition.Retry,
  [Code.FrameTooLarge]: Disposition.Fatal,
  [Code.MalformedEnvelope]: Disposition.Fatal,
  [Code.InvalidCommand]: Disposition.Fatal,
  [Code.Timeout]: Disposition.Retry,
  [Code.Closed]: Disposition.Fatal,
  [Code.Transport]: Disposition.Backoff,

  [Code.SigSecretMissing]: Disposition.Fatal,
  [Code.SigGenerateFailed]: Disposition.Fatal,
  [Code.SigExpireInvalid]: Disposition.Fatal,
  // Retrying with the same secret key is pointless; the Client must be rebuilt.
  [Code.AuthRejected]: Disposition.Fatal,
};

export function dispositionOf(code: Code | string): Disposition {
  return dispositions[code] ?? Disposition.Fatal;
}

export interface AvatarKitErrorInit {
  code: Code | string;
  /** `create | handshake | init | modify | delete | transport | keepalive`. */
  phase?: string;
  /** Short error summary (kept separate from the composed `.message`, mirroring the Go struct's `Message` field). */
  message?: string;
  /** Server-supplied extra context, already redacted. */
  detail?: string;
  retry?: Disposition;
  /** Set only for handshake/HTTP errors. */
  httpStatus?: number;
  /** Set only for connection-layer errors. */
  closeCode?: number;
  closeReason?: string;
  taskId?: string;
  connId?: number;
  reqId?: string;
  cause?: unknown;
}

/**
 * AvatarKitError is the SDK's single error type. `.message` is a *computed*
 * property (recomputed from the current field values on every access) so
 * that mutating `code` / `detail` / etc. after construction — a pattern
 * used throughout this SDK, mirroring the Go code's `e.Detail = ...;
 * e.ReqID = ...` — is always reflected, instead of leaving a stale message.
 */
export class AvatarKitError extends Error {
  code: Code | string;
  phase: string;
  /** Short summary; equivalent to the Go struct's `Message` field. Use `.message` for the full formatted string. */
  summary: string;
  detail: string;
  retry: Disposition;
  httpStatus?: number;
  closeCode?: number;
  closeReason?: string;
  taskId?: string;
  connId?: number;
  reqId?: string;

  constructor(init: AvatarKitErrorInit) {
    super('');
    this.name = 'AvatarKitError';
    this.code = init.code;
    this.phase = init.phase ?? '';
    this.summary = init.message ?? '';
    this.detail = init.detail ?? '';
    this.retry = init.retry ?? dispositionOf(init.code);
    this.httpStatus = init.httpStatus;
    this.closeCode = init.closeCode;
    this.closeReason = init.closeReason;
    this.taskId = init.taskId;
    this.connId = init.connId;
    this.reqId = init.reqId;
    if (init.cause !== undefined) {
      (this as { cause?: unknown }).cause = init.cause;
    }
    Object.defineProperty(this, 'message', {
      get: () => this.format(),
      enumerable: false,
      configurable: true,
    });
    Error.captureStackTrace?.(this, AvatarKitError);
  }

  private format(): string {
    let msg = 'avatarkit';
    if (this.phase) msg += ` ${this.phase}`;
    msg += `: ${this.code}`;
    if (this.summary) msg += `: ${this.summary}`;
    if (this.detail) msg += ` (detail=${this.detail})`;
    if (this.httpStatus) msg += ` http=${this.httpStatus}`;
    if (this.closeCode) {
      msg += ` close=${this.closeCode}`;
      if (this.closeReason) msg += `/${this.closeReason}`;
    }
    if (this.taskId) msg += ` task=${this.taskId}`;
    return msg;
  }

  override toString(): string {
    return this.format();
  }

  /** temporary reports whether this error is worth retrying (retry !== Fatal). */
  get temporary(): boolean {
    return this.retry !== Disposition.Fatal;
  }
}

/** newError constructs an AvatarKitError with the disposition looked up from `code`. */
export function newError(phase: string, code: Code | string, message: string, cause?: unknown): AvatarKitError {
  return new AvatarKitError({ code, phase, message, cause });
}

/** errorFromWire converts a protocol error body into an AvatarKitError. `redact` has already been applied to `detail`-like fields by the caller as needed. */
export function errorFromWire(phase: string, we: WireError, redact: (s: string) => string): AvatarKitError {
  return new AvatarKitError({
    code: we.Code,
    phase,
    message: redact(we.Message),
    cause: new Error(wireErrorToString(we)),
  });
}

export function isAvatarKitError(err: unknown): err is AvatarKitError {
  return err instanceof AvatarKitError;
}

/** asAvatarKitError returns `err` narrowed to AvatarKitError, or undefined if it is not one. */
export function asAvatarKitError(err: unknown): AvatarKitError | undefined {
  return isAvatarKitError(err) ? err : undefined;
}
