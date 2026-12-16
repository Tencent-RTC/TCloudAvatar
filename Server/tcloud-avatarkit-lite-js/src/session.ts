/**
 * session.ts — the Session state machine: connect, keep-alive, reconnect,
 * request/ack pairing, commands, and event dispatch.
 *
 * Port of the Go SDK's `session.go` + `commands.go` + `call.go` +
 * `keepalive.go` + `reconnect.go` + `events.go` dispatcher, consolidated
 * into one file since TypeScript has no "partial class" mechanism to split
 * a single class's private state across files the way Go's one-package,
 * many-files layout does.
 */
import { AvatarKitError, Code, Disposition, asAvatarKitError, dispositionOf, errorFromWire, newError } from './errors';
import type { ClientConfig } from './options';
import { redactDetail, redactUrl } from './redact';
import { isTerminalState, State, stateToString } from './state';
import { AsyncMutex, abortToPromise, combineSignals, isUserCancellation, newRequestId, reasonText, sleep } from './util';
import {
  EventType,
  eventTypeToString,
  liveInfoFromAck,
  type Event,
  type EventHandler,
  type LiveInfo,
} from './events';
import {
  Conn,
  HandshakeError,
  closeInfo as wsCloseInfo,
  dial as wsxDial,
  ErrClosed,
  ErrLocalClose,
  ErrMessageTooLarge,
  ErrPongTimeout,
  ErrQueueFull,
  type MsgKind,
} from './transport/wsx';
import {
  decodeEnvelope,
  encodeEnvelope,
  lookupType,
  nameOfType,
  TypeConnInit,
  TypeDelete,
  TypeDeleteAck,
  TypeModify,
  TypeSvrCloseWs,
  TypeSvrHangupTask,
  type DecodedEnvelope,
} from './wire/envelope';
import { FrameEncoder, FrameOverhead, MaxMessageSize } from './wire/frame';
import {
  interruptCmd,
  OutputAct,
  resetPoseCmd,
  StatusEnded,
  StatusFailed,
  StatusOnLive,
  textCmd,
  validateModifyPayload,
  type ConnInitPayload,
  type DeleteAckPayload,
  type DeletePayload,
  type InitAckPayload,
  type ModifyAckPayload,
  type ModifyPayload,
  type SvrPushPayload,
} from './wire/payload';

// ── Timing constants (protocol hard constraints, or direct consequences
//    thereof). All fixed internally — not configurable, same rationale as
//    the Go SDK: these describe "how this connection stays alive", not
//    business logic, and opening them up for configuration only grows the
//    space for misuse. ───────────────────────────────────────────────────
const HANDSHAKE_TIMEOUT_MS = 5_000;
const INIT_TIMEOUT_MS = 35_000;
const RESET_POSE_TIMEOUT_MS = 10_000;
/** Extra client-side grace beyond `RESET_POSE_TIMEOUT_MS` so the server's own 10s timeout error can be relayed verbatim instead of being preempted locally. */
const RESET_POSE_GRACE_MS = 2_000;
const MODIFY_TIMEOUT_MS = 15_000;
const DELETE_TIMEOUT_MS = 10_000;
const WRITE_TIMEOUT_MS = 3_000;
const PONG_WAIT_MS = 20_000;
const PING_PERIOD_MS = 10_000; // must be < PONG_WAIT_MS
const IDLE_TIMEOUT_MS = 20_000; // protocol keep-alive ceiling is ~30s; this leaves margin
const AUDIO_CHUNK_SIZE = 960; // 20ms @ 24kHz mono s16le
const WRITE_QUEUE_DEPTH = 64;
const MAX_TASK_ID_LEN = 128;

const CONNECT_MAX_ATTEMPTS = 2;
const CONNECT_BACKOFF_MS = [0, 1000];

const RECONNECT_MAX_ATTEMPTS = 3;
const RECONNECT_WINDOW_MS = 25_000;
const RECONNECT_BACKOFF_MS = [0, 500, 2000];

const EVENT_QUEUE_DEPTH = 256;
/** Worst-case wait for the caller of `start()` to get its first `Live` event handled before `start()` resolves anyway. */
const EVENT_ACK_LIMIT_MS = 5_000;

export interface SessionIdentity {
  taskId: string;
  wsSess: string;
  userSig: string;
  userId: string;
  /** Only used for redaction; never exposed as a readable Session field. */
  rtcToken: string;
}

interface ConnState {
  ws: Conn;
  id: number;
}

interface PendingCall {
  connId: number;
  ack: number;
  resolve: (env: DecodedEnvelope) => void;
  reject: (err: unknown) => void;
}

interface QueuedEvent {
  ev: Event;
  ack?: () => void;
}

interface EmitOpts {
  /** Allowed to be dropped under queue pressure (only `EventType.Warning`). */
  droppable?: boolean;
  /** Terminal: never dropped, closes the queue after delivery. */
  terminal?: boolean;
}

function retryableStart(e: AvatarKitError): boolean {
  if (e.httpStatus === 502 || e.httpStatus === 503 || e.code === Code.InitTimeout) return true;
  return e.httpStatus === 200 && isHttpLayerHandshake(e.detail);
}

/** isHttpLayerHandshake detects a 200 response body that actually came from the HTTP business layer rather than the WS upgrade handler (see `dialError`). */
function isHttpLayerHandshake(detail: string): boolean {
  const d = detail.toLowerCase();
  return d.includes('unsupportedoperation') || d.includes('http method unsupported');
}

function taskGone(e: AvatarKitError): boolean {
  return e.code === Code.UpstreamUnavailable || e.code === Code.ResourceUnavailable || e.code === Code.ResourceNotFound;
}

/** retryableReconnect: handshake 400/401 means the request itself is wrong or the ticket is invalid — retrying is pointless. */
function retryableReconnect(e: AvatarKitError): boolean {
  return e.httpStatus !== 400 && e.httpStatus !== 401;
}

function scrub(msg: string, rawUrl: string): string {
  if (!rawUrl) return msg;
  return msg.split(rawUrl).join(redactUrl(rawUrl));
}

/**
 * isConnLayerFailure reports whether a code only means "no usable connection right
 * now" rather than a server rejection or timeout. Used by `closeLive` to decide
 * whether a failed delete attempt is worth surfacing to the caller — this class of
 * failure can't be acted on differently no matter where in the close path it
 * happened, so it degrades silently instead of rejecting.
 */
function isConnLayerFailure(code: Code | string): boolean {
  switch (code) {
    case Code.NotLive:
    case Code.Reconnecting:
    case Code.Closed:
    case Code.Transport:
    case Code.PongTimeout:
    case Code.Backpressure:
      return true;
    default:
      return false;
  }
}

/**
 * Session represents one avatar session: the protocol "task" plus one
 * WebSocket connection's state machine. Constructed by
 * `Client.createAvatarSession` (`State.Idle`), started by `start()`
 * (`State.Live`). There is no way to construct one directly — only via
 * `Client`.
 */
export class Session {
  // ── Task identity (write-once at construction, read-only afterwards) ──
  private readonly taskId: string;
  private readonly wsSessValue: string;
  private readonly userSigValue: string;
  private readonly secrets: string[];
  private readonly sdkAppId: number;
  private readonly userId: string;

  private readonly cfg: ClientConfig;

  // ── Connection runtime state ────────────────────────────────────────
  private state: State = State.Idle;
  private conn: ConnState | null = null;
  private reconnecting = false;
  private closing = false;
  private connIdLast = 0;

  private seq = 0;
  private readonly pending = new Map<number, PendingCall>();

  private readonly audioLock = new AsyncMutex();
  private readonly encoder = new FrameEncoder();
  private lastUplinkAt = 0;

  private readonly handlers = new Map<EventType, EventHandler[]>();
  private readonly eventQueue: QueuedEvent[] = [];
  private dispatcherRunning = false;
  private eventsClosed = false;

  private readonly lifeController = new AbortController();
  private terminated = false;
  private resolveDone!: () => void;
  private readonly donePromise: Promise<void>;
  private bgStarted = false;

  private readonly stats = {
    malformed: 0,
    connIdMismatch: 0,
    unknownType: 0,
    nonText: 0,
    eventDropped: 0,
    handlerPanic: 0,
    keepAliveInjected: 0,
    keepAliveFailed: 0,
  };

  /** @internal constructed only by Client.createAvatarSession */
  constructor(cfg: ClientConfig, id: SessionIdentity) {
    this.cfg = cfg;
    this.taskId = id.taskId;
    this.wsSessValue = id.wsSess;
    this.userSigValue = id.userSig;
    this.sdkAppId = cfg.sdkAppId;
    this.userId = id.userId;
    this.secrets = [cfg.secretKey, id.userSig, id.wsSess, id.rtcToken].filter((s): s is string => !!s);
    this.donePromise = new Promise((resolve) => {
      this.resolveDone = resolve;
    });
  }

  // ───────────────────────────── state helpers ─────────────────────────

  private currentState(): State {
    return this.state;
  }
  private setState(s: State): void {
    this.state = s;
  }
  private isTerminal(): boolean {
    return isTerminalState(this.state);
  }
  /** cas: compare-and-swap. JS has no preemption between the check and the write, so a plain comparison is sufficient (no real atomics needed). */
  private cas(from: State, to: State): boolean {
    if (this.state === from) {
      this.state = to;
      return true;
    }
    return false;
  }

  private redact(s: string): string {
    return redactDetail(s, ...this.secrets);
  }

  /** errf builds an AvatarKitError carrying task/connection context. */
  private errf(phase: string, code: Code | string, message: string): AvatarKitError {
    const e = newError(phase, code, message);
    e.taskId = this.taskId;
    if (this.conn) e.connId = this.conn.id;
    return e;
  }

  private nextConnId(): number {
    this.connIdLast = Math.max(this.connIdLast + 1, Date.now());
    return this.connIdLast;
  }

  private async sleepOk(ms: number, signal: AbortSignal): Promise<boolean> {
    try {
      await sleep(ms, signal);
      return true;
    } catch {
      return false;
    }
  }

  // ───────────────────────────────── start ─────────────────────────────

  /**
   * start establishes the WebSocket connection and completes the Type=5/6
   * handshake.
   *
   * Only callable from `State.Idle`. On success the state becomes
   * `State.Live`, and the resulting promise does not resolve until the
   * first `StateChanged(Live)` event's handlers have run (bounded by
   * `EVENT_ACK_LIMIT_MS`) — mirroring the Go SDK's synchronous event
   * delivery guarantee, so callers can rely on `liveInfo` having already
   * been handed to their handler by the time `start()` returns.
   *
   * On failure, throws an `AvatarKitError` (`phase` = `"handshake"` /
   * `"init"`); the Session remains valid and returns to `State.Idle` — call
   * `start()` again, or `close()` to abandon the task. Handshake 502/503
   * and `InitTimeout` are retried internally (fixed: 2 attempts).
   *
   * Idempotent: if already `State.Live`, resolves immediately without
   * re-emitting the event. If another call is already starting/reconnecting this
   * Session, throws `Code.Starting` (`Disposition.Backoff`) — that is neither success
   * nor a parameter error, so it must not be reported the same way as `Code.NotLive`.
   */
  async start(signal?: AbortSignal): Promise<void> {
    if (!this.cas(State.Idle, State.Starting)) {
      const st = this.currentState();
      if (st === State.Live) return;
      if (st === State.Starting || st === State.Initializing) {
        throw this.errf('handshake', Code.Starting, 'session start already in progress');
      }
      throw this.errf(
        'handshake',
        Code.NotLive,
        `start() requires State.Idle, current state is ${stateToString(st)}`,
      );
    }
    this.emitState(State.Starting, undefined, undefined);

    const { signal: ctxSignal, dispose } = combineSignals(signal, this.lifeController.signal);
    try {
      let last: AvatarKitError | undefined;
      for (let attempt = 0; attempt < CONNECT_MAX_ATTEMPTS; attempt++) {
        if (attempt > 0) {
          const ok = await this.sleepOk(CONNECT_BACKOFF_MS[Math.min(attempt, CONNECT_BACKOFF_MS.length - 1)], ctxSignal);
          if (!ok) break;
        }
        try {
          const { cs, ack } = await this.connectOnce(ctxSignal);
          await this.finishLive(cs, ack, false);
          return;
        } catch (err) {
          last = asAvatarKitError(err) ?? this.errf('handshake', Code.Transport, String(err));
          if (this.isTerminal() || !retryableStart(last)) break;
        }
      }
      if (!last) last = this.errf('handshake', Code.Timeout, 'start aborted');
      // First-start failure returns to Idle, not a terminal state: the task
      // is still `connecting` server-side, so the caller can retry start()
      // or abandon via close().
      if (this.cas(State.Starting, State.Idle) || this.cas(State.Initializing, State.Idle)) {
        this.emitState(State.Idle, undefined, undefined);
      }
      throw last;
    } finally {
      dispose();
    }
  }

  /** connectOnce: single dial -> Type=5 -> wait for Type=6. Shared by `start()` (first connect, with fixed retries) and the reconnect loop. */
  private async connectOnce(signal: AbortSignal): Promise<{ cs: ConnState; ack: InitAckPayload }> {
    const connId = this.nextConnId();
    const rawUrl = this.wsUrl(connId);

    let ws: Conn;
    try {
      ws = await wsxDial(
        // No agent on purpose: wsx.dial opens a fresh TCP/TLS connection per dial (agent: false),
        // mirroring the Go SDK's gorilla Dialer. A pooled keep-alive socket must never carry the
        // upgrade: if the gateway answered a previous request on it with the HTTP handler, the
        // upgrade is routed there too (HTTP 200 "http method unsupported") and retries repeat it.
        { url: rawUrl, handshakeTimeoutMs: HANDSHAKE_TIMEOUT_MS },
        { writeTimeoutMs: WRITE_TIMEOUT_MS, pongWaitMs: PONG_WAIT_MS, pingPeriodMs: PING_PERIOD_MS, queueDepth: WRITE_QUEUE_DEPTH },
        signal,
      );
    } catch (err) {
      throw this.dialError(signal, err, rawUrl, connId);
    }

    const cs: ConnState = { ws, id: connId };
    if (!this.cas(State.Starting, State.Initializing)) {
      ws.close();
      throw this.errf('handshake', Code.Closed, 'session closed while connecting');
    }
    this.conn = cs;
    ws.start((kind, data) => this.onMessage(cs, kind, data));
    void this.watchConn(cs);
    this.cfg.logger.debug('avatarkit: ws connected', { taskId: this.taskId, connId, url: redactUrl(rawUrl) });
    this.emitState(State.Initializing, undefined, undefined);

    const fail = (e: unknown): never => {
      this.discardConn(cs);
      this.cas(State.Initializing, State.Starting);
      throw e;
    };

    const reqId = newRequestId('init');
    let env: DecodedEnvelope;
    try {
      const payload: ConnInitPayload = { RequestId: reqId };
      env = await this.call(cs, TypeConnInit, reqId, payload, INIT_TIMEOUT_MS, 'init', signal);
    } catch (err) {
      return fail(err);
    }

    let ack: InitAckPayload;
    try {
      ack = env.decodePayload<InitAckPayload>();
    } catch {
      const e = this.errf('init', Code.MalformedEnvelope, 'cannot decode Type=6 payload');
      e.reqId = reqId;
      return fail(e);
    }
    if (ack.Error) {
      const e = errorFromWire('init', ack.Error, (s) => this.redact(s));
      e.taskId = this.taskId;
      e.connId = connId;
      e.reqId = reqId;
      return fail(e);
    }
    if (ack.Status !== StatusOnLive) {
      const e = this.errf('init', Code.UpstreamUnavailable, `unexpected task status ${ack.Status}`);
      e.reqId = reqId;
      return fail(e);
    }
    return { cs, ack };
  }

  /**
   * finishLive moves the session into `State.Live`. On the first start the
   * `Live` event synchronously carries `liveInfo`; on a successful
   * reconnect `liveInfo` is undefined (the hosted-RTC room is assigned
   * once, on the first Type=6 — a reconnect never changes rooms).
   */
  private async finishLive(cs: ConnState, ack: InitAckPayload, reconnected: boolean): Promise<void> {
    if (!this.cas(State.Initializing, State.Live)) {
      this.discardConn(cs);
      throw this.errf('init', Code.Closed, 'session closed while starting');
    }
    this.lastUplinkAt = Date.now();

    let li: LiveInfo | undefined;
    if (!reconnected) {
      li = liveInfoFromAck(ack);
    }
    this.reconnecting = false;
    if (!this.bgStarted) {
      this.bgStarted = true;
      this.keepAliveLoop();
    }

    await this.emitState(State.Live, undefined, li, !reconnected);
    if (reconnected) {
      await this.emit({ type: EventType.Reconnected, connId: cs.id } as Event, {});
    }

    // The connection may have died between "received Type=6" and "entered
    // Live"; re-check so we don't miss the loss just because the watcher
    // saw a non-Live state at the time.
    if (cs.ws.isClosed) {
      queueMicrotask(() => this.onConnLost(cs));
    }
  }

  private discardConn(cs: ConnState): void {
    if (this.conn === cs) this.conn = null;
    cs.ws.close();
  }

  /** wsUrl builds the WS connect URL. The protocol accepts exactly 6 query params — missing or extra is a 400. */
  private wsUrl(connId: number): string {
    if (connId <= 0) throw this.errf('handshake', Code.InvalidRequest, 'connid must be a positive integer');
    const vals: Record<string, string> = {
      connid: String(connId),
      sdkappid: String(this.sdkAppId),
      userid: this.userId,
      taskid: this.taskId,
      sess: this.wsSessValue,
      usersig: this.userSigValue,
    };
    const keys = Object.keys(vals).sort();
    for (const k of keys) {
      if (!vals[k]) throw this.errf('handshake', Code.InvalidRequest, `missing ws query parameter: ${k}`);
    }
    if (this.taskId.length > MAX_TASK_ID_LEN) throw this.errf('handshake', Code.InvalidRequest, 'taskid too long');

    const u = new URL(this.cfg.wsBaseUrl);
    const params = new URLSearchParams();
    for (const k of keys) params.set(k, vals[k]);
    u.search = params.toString();
    return u.toString();
  }

  /** dialError maps a failed dial into an AvatarKitError. Error text may contain the full URL (incl. credentials) — always redacted. */
  private dialError(signal: AbortSignal, err: unknown, rawUrl: string, connId: number): AvatarKitError {
    let status = 0;
    let bodySnippet = '';
    if (err instanceof HandshakeError) {
      status = err.status;
      bodySnippet = err.body;
    }
    const rawMsg = err instanceof Error ? err.message : String(err);
    const msg = this.redact(scrub(rawMsg, rawUrl));

    let code: Code | string = Code.Transport;
    let summary: string;
    let retry: Disposition;
    if (this.lifeController.signal.aborted) {
      code = Code.Closed;
      summary = 'session closed while connecting';
      retry = Disposition.Fatal;
    } else if (signal.aborted && isUserCancellation(signal.reason)) {
      // The caller cancelled — not a timeout; retrying is the caller's call, not ours.
      code = Code.Closed;
      summary = 'connect aborted: context canceled';
      retry = Disposition.Fatal;
    } else if (signal.aborted) {
      // Same `signal.aborted` flag also carries internal deadlines (e.g. the
      // reconnect window), which *are* worth retrying — see `isUserCancellation`.
      code = Code.Timeout;
      summary = `connect aborted: ${reasonText(signal.reason)}`;
      retry = Disposition.Retry;
    } else if (status === 400) {
      summary = 'handshake rejected: bad request';
      retry = Disposition.Fatal;
    } else if (status === 401) {
      summary = 'handshake rejected: session ticket invalid';
      retry = Disposition.Recreate;
    } else if (status === 200) {
      summary = 'handshake not upgraded (HTTP 200): request was routed to the HTTP handler';
      retry = Disposition.Backoff;
    } else if (status !== 0) {
      summary = 'handshake rejected by server';
      retry = Disposition.Backoff;
    } else {
      summary = `dial failed: ${msg}`;
      retry = Disposition.Backoff;
    }

    const e = new AvatarKitError({
      code,
      phase: 'handshake',
      message: summary,
      retry,
      httpStatus: status,
      taskId: this.taskId,
      connId,
      cause: new Error(msg),
    });
    if (bodySnippet) e.detail = this.redact(`status=${status} body=${bodySnippet}`);
    return e;
  }

  // ──────────────────────────── close / terminate ───────────────────────

  /**
   * close is the only close entry point, idempotent. Picks a path based on
   * the current state:
   *
   *  - `State.Live`: sends the delete request and waits for its ack, then
   *    waits for the server to close the connection (bounded by
   *    `DELETE_TIMEOUT_MS` or `signal`). A resolved promise here only means
   *    "delete accepted" — not terminal; watch for `StateChanged` with
   *    `State.Ended` / `State.Failed` to know the task has actually stopped.
   *  - `State.Ending` / `State.Ended` / `State.Failed`: `Ended`/`Failed` resolve
   *    immediately (idempotent). `Ending` means another `close()` already sent the
   *    delete request — this call waits for *that* one to reach a terminal state
   *    rather than returning early, otherwise the caller would see "resolved" while
   *    the session is still live.
   *  - any other state (Idle / Starting / Initializing / reconnecting):
   *    degrades to a local close (no delete request sent) — the task is
   *    left for the server to reclaim on its own timeout (~30s).
   *
   * Regardless of path, **the session is guaranteed to be terminal by the
   * time this resolves** (`State.Ended` or `State.Failed`): close() must
   * always release local resources. A rejection therefore does not mean
   * resources are still held — it only means the graceful path didn't
   * complete; the reason is also delivered via the terminal event.
   *
   * The one exception: if `signal` aborts before the session actually reaches a
   * terminal state, this resolves without waiting further — the session's own
   * termination is reported via the event stream at that point, not the return value.
   */
  async close(signal?: AbortSignal): Promise<void> {
    switch (this.currentState()) {
      case State.Ended:
      case State.Failed:
        return;
      case State.Ending:
        await this.awaitTerminal(signal);
        return;
      case State.Live:
        return this.closeLive(signal);
      default:
        this.terminate(State.Ended, undefined);
        return;
    }
  }

  /** awaitTerminal resolves once the session reaches a terminal state, or `signal` aborts — whichever comes first. */
  private awaitTerminal(signal?: AbortSignal): Promise<void> {
    const waiters: Promise<unknown>[] = [this.donePromise];
    if (signal) waiters.push(abortToPromise(signal));
    return Promise.race(waiters).then(() => undefined);
  }

  private async closeLive(signal?: AbortSignal): Promise<void> {
    if (this.closing) {
      // Another close() is already running the graceful path; its outcome —
      // not an early "nil" — is what callers need before they release their
      // own resources, otherwise the second caller could tear things down
      // while the first one is still mid-flight.
      await this.awaitTerminal(signal);
      return;
    }
    this.closing = true;
    const cs = this.conn;
    if (!cs) {
      this.terminate(State.Ended, undefined);
      return;
    }

    const reqId = newRequestId('delete');
    let err: AvatarKitError | undefined;
    try {
      const payload: DeletePayload = { RequestId: reqId };
      const env = await this.call(cs, TypeDelete, reqId, payload, DELETE_TIMEOUT_MS, 'delete', signal);
      const ack = env.decodePayload<DeleteAckPayload>();
      if (ack.Error) err = errorFromWire('delete', ack.Error, (s) => this.redact(s));
    } catch (e) {
      err = asAvatarKitError(e) ?? this.errf('delete', Code.Transport, String(e));
    }

    if (err) {
      if (this.isTerminal()) return;
      if (err.code === Code.ResourceNotFound || err.code === Code.ResourceUnavailable) {
        // Task already gone: expected, not a failure.
        this.terminate(State.Ended, undefined);
        return;
      }
      // Graceful path failed (no Type=32, signal aborted, connection
      // unusable, server rejected): degrade to local close. close() must
      // guarantee local resources are released either way.
      //
      // Connection-layer failures (no usable connection / reconnecting / already
      // closed / transport) are reported the same way whether they happened here
      // or via a concurrent reconnect — the caller cannot act on them differently,
      // so they do not reject. Server-rejected / timed-out deletes still do, since
      // those are worth surfacing.
      if (isConnLayerFailure(err.code)) {
        this.cfg.logger.debug('avatarkit: close degrade to local close', { taskId: this.taskId, code: err.code });
        this.terminate(State.Ended, undefined);
        return;
      }
      this.terminate(State.Ended, err);
      throw err;
    }

    if (this.cas(State.Live, State.Ending)) {
      this.emitState(State.Ending, undefined, undefined);
    }
    const waiters: Promise<unknown>[] = [this.donePromise, sleep(DELETE_TIMEOUT_MS)];
    if (signal) waiters.push(abortToPromise(signal));
    await Promise.race(waiters);
    if (!this.isTerminal()) {
      // Server already accepted the delete and will finish in the
      // background; stop waiting locally and release the connection.
      this.terminate(State.Ended, undefined);
    }
  }

  /** terminate is the single, idempotent termination entry point. The terminal event is delivered (never dropped) before connections/pending calls are torn down. */
  private terminate(state: State, err: AvatarKitError | undefined): void {
    if (this.terminated) return;
    this.terminated = true;
    this.setState(state);
    this.lifeController.abort();

    // Emit before tearing the connection down: the event's connId is read
    // from the current connection at emit time.
    this.emitState(state, err, undefined);

    const cs = this.conn;
    this.conn = null;
    if (cs) cs.ws.close();

    this.resolveDone();

    const cause = err ?? this.errf('transport', Code.Closed, 'session closed');
    this.failPendingAll(cause);
    this.cfg.logger.debug('avatarkit: session terminated', { taskId: this.taskId, state: stateToString(state) });
  }

  // ───────────────────────────────── call() ─────────────────────────────

  /**
   * call sends one request envelope and waits for the Type = request Type + 1
   * ack. The protocol gives no reply at all for malformed envelopes or
   * unimplemented Types, so every call is bounded by `waitMs`.
   */
  private call(
    cs: ConnState,
    type: number,
    reqId: string,
    payload: unknown,
    waitMs: number,
    phase: string,
    signal?: AbortSignal,
  ): Promise<DecodedEnvelope> {
    if (this.terminated) {
      const e = this.errf(phase, Code.Closed, 'session already closed');
      e.reqId = reqId;
      return Promise.reject(e);
    }

    const seq = ++this.seq;
    let raw: string;
    try {
      raw = encodeEnvelope(cs.id, seq, type, this.taskId, payload);
    } catch (err) {
      const e = this.errf(phase, Code.InvalidCommand, `marshal request: ${err instanceof Error ? err.message : String(err)}`);
      e.reqId = reqId;
      return Promise.reject(e);
    }

    return new Promise<DecodedEnvelope>((resolve, reject) => {
      let settled = false;
      let timer: ReturnType<typeof setTimeout> | undefined;
      let onAbort: (() => void) | undefined;

      const finish = (fn: () => void) => {
        if (settled) return;
        settled = true;
        this.pending.delete(seq);
        if (timer) clearTimeout(timer);
        if (onAbort && signal) signal.removeEventListener('abort', onAbort);
        fn();
      };

      const pc: PendingCall = {
        connId: cs.id,
        ack: type + 1,
        resolve: (env) => finish(() => resolve(env)),
        reject: (e) => finish(() => reject(e)),
      };
      this.pending.set(seq, pc);

      timer = setTimeout(() => {
        const e = this.errf(phase, Code.Timeout, `timed out waiting for ${nameOfType(type + 1)}`);
        e.reqId = reqId;
        finish(() => reject(e));
      }, waitMs);
      timer.unref();

      this.donePromise.then(() => {
        const e = this.errf(phase, Code.Closed, 'session closed while waiting for reply');
        e.reqId = reqId;
        finish(() => reject(e));
      });

      if (signal) {
        onAbort = () => {
          // Mirrors dialError's distinction: the caller cancelling is not the same
          // fact as a deadline firing, and callers shouldn't be told to retry a
          // cancellation they issued themselves.
          const cancelled = isUserCancellation(signal.reason);
          const code = cancelled ? Code.Closed : Code.Timeout;
          const summary = cancelled ? 'aborted: context canceled' : `context done: ${reasonText(signal.reason)}`;
          const e = newError(phase, code, summary, signal.reason);
          e.taskId = this.taskId;
          e.reqId = reqId;
          if (this.conn) e.connId = this.conn.id;
          finish(() => reject(e));
        };
        if (signal.aborted) {
          onAbort();
          return;
        }
        signal.addEventListener('abort', onAbort, { once: true });
      }

      cs.ws
        .send('text', raw, WRITE_TIMEOUT_MS)
        .then(() => this.touchUplink())
        .catch((sendErr) => finish(() => reject(this.sendError(sendErr, phase, reqId))));
    });
  }

  private sendError(err: unknown, phase: string, reqId: string): AvatarKitError {
    let e: AvatarKitError;
    if (err === ErrQueueFull) {
      e = this.errf(phase, Code.Backpressure, 'write queue full');
    } else if (err === ErrClosed) {
      // Same fact as the call()-side "wait for reply" path reporting Code.Closed —
      // don't let "connection closed" surface as two different codes depending on
      // which branch happened to observe it first.
      e = this.errf(phase, Code.Closed, 'connection closed');
    } else {
      e = this.notLiveError(phase);
    }
    (e as { cause?: unknown }).cause = err;
    e.reqId = reqId;
    return e;
  }

  /** notLiveError gives the most precise error for "no usable connection": reconnecting gets its own code, everything else is `NotLive`. */
  private notLiveError(phase: string): AvatarKitError {
    if (this.reconnecting && !this.isTerminal()) {
      return this.errf(phase, Code.Reconnecting, 'session is reconnecting');
    }
    return this.errf(phase, Code.NotLive, `session is not live (state=${stateToString(this.currentState())})`);
  }

  private resolvePending(env: DecodedEnvelope): void {
    const pc = this.pending.get(env.seqId);
    if (pc && pc.ack === env.type) {
      pc.resolve(env);
    }
  }

  private failPendingFor(connId: number, err: unknown): void {
    for (const pc of Array.from(this.pending.values())) {
      if (pc.connId === connId) pc.reject(err);
    }
  }

  private failPendingAll(err: unknown): void {
    for (const pc of Array.from(this.pending.values())) {
      pc.reject(err);
    }
  }

  private touchUplink(): void {
    this.lastUplinkAt = Date.now();
  }

  // ───────────────────────────── inbound messages ───────────────────────

  /** onMessage runs synchronously per inbound frame. The protocol has three "silent discard" cases — malformed envelope, ConnId mismatch, unknown Type — the SDK does the same, just counting them. */
  private onMessage(cs: ConnState, kind: MsgKind, data: Buffer): void {
    if (kind !== 'text') {
      this.stats.nonText++;
      return;
    }
    let env: DecodedEnvelope;
    try {
      env = decodeEnvelope(data.toString('utf8'));
    } catch {
      this.stats.malformed++;
      return;
    }
    if (env.connId !== cs.id) {
      this.stats.connIdMismatch++;
      return;
    }
    const spec = lookupType(env.type);
    if (!spec) {
      this.stats.unknownType++;
      return;
    }

    if (env.type === TypeSvrHangupTask) {
      this.onSvrHangup(cs, env);
    } else if (env.type === TypeSvrCloseWs) {
      this.onSvrCloseWs(cs, env);
    } else if (spec.ackOf !== 0) {
      // Live -> Ending completes the instant the read loop sees Type=32,
      // not when the Close() coroutine wakes up: the server often closes
      // the connection right after the ack, and waiting for Close() to be
      // scheduled risks losing the Ending transition to the terminal path.
      if (env.type === TypeDeleteAck && this.closing && !env.payloadError()) {
        if (this.cas(State.Live, State.Ending)) {
          this.emitState(State.Ending, undefined, undefined);
        }
      }
      this.resolvePending(env);
    } else {
      this.stats.unknownType++; // the server never sends request-type Types
    }
  }

  private onSvrHangup(cs: ConnState, env: DecodedEnvelope): void {
    if (this.conn !== cs) return;
    let p: SvrPushPayload;
    try {
      p = env.decodePayload<SvrPushPayload>();
    } catch {
      p = { RequestId: '', Status: StatusEnded, Detail: '' };
    }
    const detail = this.redact(p.Detail ?? '');
    if (p.Status === StatusFailed) {
      const e = this.errf('transport', Code.UpstreamUnavailable, 'task failed on server');
      e.detail = detail;
      this.terminate(State.Failed, e);
      return;
    }
    const e = this.errf('transport', Code.ResourceNotFound, 'task ended by server');
    e.detail = detail;
    this.terminate(State.Ended, e);
  }

  /**
   * onSvrCloseWs handles Type=44. It is both "this connection was
   * rejected" and the authoritative source of task status:
   *  - on an already-superseded connection: ignored;
   *  - `Status=ended`: treated as task termination;
   *  - `Status=on_live`: task still alive, server will close the
   *    connection shortly — the actual reconnect is triggered by the
   *    connection-close path (`onConnLost`).
   */
  private onSvrCloseWs(cs: ConnState, env: DecodedEnvelope): void {
    if (this.conn !== cs) return;
    let p: SvrPushPayload;
    try {
      p = env.decodePayload<SvrPushPayload>();
    } catch {
      return;
    }
    if (p.Status === StatusEnded) {
      const e = this.errf('transport', Code.ResourceNotFound, 'task ended (connection rejected)');
      e.detail = this.redact(p.Detail ?? '');
      this.terminate(State.Ended, e);
    }
  }

  // ───────────────────────── connection loss / reconnect ────────────────

  private async watchConn(cs: ConnState): Promise<void> {
    const result = await Promise.race([
      cs.ws.waitClosed().then(() => 'conn' as const),
      this.donePromise.then(() => 'session' as const),
    ]);
    if (result === 'session') return;
    const err = this.transportError(cs, cs.ws.error);
    this.failPendingFor(cs.id, err);
    this.onConnLost(cs);
  }

  private transportError(cs: ConnState, err: unknown): AvatarKitError {
    let code: Code | string = Code.Transport;
    let summary = 'connection lost';
    if (err === ErrPongTimeout) {
      code = Code.PongTimeout;
      summary = 'no data within pong wait; connection presumed dead';
    } else if (err === ErrLocalClose) {
      code = Code.Closed;
      summary = 'connection closed locally';
    } else if (err === ErrMessageTooLarge) {
      code = Code.FrameTooLarge;
      summary = 'inbound message exceeded 1 MiB; connection closed';
    }
    const e = new AvatarKitError({ code, phase: 'transport', message: summary, taskId: this.taskId, connId: cs.id, cause: err });
    const ci = wsCloseInfo(err);
    if (ci) {
      e.closeCode = ci.code;
      e.closeReason = this.redact(ci.reason);
      if (ci.code === 1009) e.code = Code.FrameTooLarge;
    }
    e.retry = dispositionOf(e.code);
    return e;
  }

  /**
   * onConnLost decides reconnect vs terminate once a connection has ended
   * (protocol §7.2):
   *
   *   close 1000 "closed by business" -> no reconnect, task ended
   *   close 1000 "superseded"         -> no reconnect, a newer connection exists
   *   close 1009 / 1011 / r/w timeout / network error -> reconnect (within window)
   *
   * Only acts on the *current* connection; a superseded connection's
   * termination is ignored.
   */
  private onConnLost(cs: ConnState): void {
    if (this.conn !== cs) return;
    const st = this.currentState();
    if (isTerminalState(st)) return;
    if (st === State.Ending) {
      this.terminate(State.Ended, undefined); // graceful close: server closing the connection *is* the terminal signal
      return;
    }
    if (st !== State.Live) return; // start()/reconnect already in flight handles its own call-failure path
    if (this.closing) {
      this.terminate(State.Ended, undefined);
      return;
    }

    const err = cs.ws.error;
    if (err === ErrLocalClose) return;
    const ci = wsCloseInfo(err);
    if (ci && ci.code === 1000) {
      if (ci.reason === 'closed by business') {
        const e = this.errf('transport', Code.ResourceNotFound, 'task closed by server');
        e.closeCode = ci.code;
        e.closeReason = ci.reason;
        this.terminate(State.Ended, e);
        return;
      }
      if (ci.reason === 'superseded') {
        const e = this.errf('transport', Code.ConnIdStale, 'connection superseded by a newer one');
        e.closeCode = ci.code;
        e.closeReason = ci.reason;
        this.terminate(State.Ended, e);
        return;
      }
    }
    void this.reconnect(cs, err);
  }

  /**
   * reconnect re-dials within the window using a larger connid and
   * reinitializes (Type=5), reusing `connectOnce`.
   *
   * Two hard rules:
   *  1. Unconfirmed commands are never replayed: a Modify/Delete sent
   *     before the disconnect whose ack was never seen has an unknown
   *     server-side execution state. Replaying it risks e.g. "the same
   *     line spoken twice". It is surfaced as a rejection to its original
   *     caller instead; re-issuing it is left to the caller.
   *  2. `sendAudio` rejects with `Code.Reconnecting` while reconnecting,
   *     rather than silently dropping the audio.
   */
  private async reconnect(lost: ConnState, cause: unknown): Promise<void> {
    if (this.reconnecting) return;
    this.reconnecting = true;
    if (!this.cas(State.Live, State.Starting)) {
      this.reconnecting = false;
      return;
    }
    const start = Date.now();
    await this.emit({ type: EventType.Reconnecting, connId: lost.id, err: this.transportError(lost, cause) } as Event, {});
    this.emitState(State.Starting, undefined, undefined);

    const { signal, dispose } = combineSignals(this.lifeController.signal);
    try {
      let last: AvatarKitError = this.transportError(lost, cause);
      for (let attempt = 0; attempt < RECONNECT_MAX_ATTEMPTS; attempt++) {
        if (attempt > 0 || RECONNECT_BACKOFF_MS.length > 0) {
          const ok = await this.sleepOk(RECONNECT_BACKOFF_MS[Math.min(attempt, RECONNECT_BACKOFF_MS.length - 1)], signal);
          if (!ok) break;
        }
        if (this.isTerminal()) return;
        const remaining = RECONNECT_WINDOW_MS - (Date.now() - start);
        if (remaining <= 0) break;

        // Bound this single attempt by both the outer signal and the
        // remaining reconnect window.
        const attemptController = new AbortController();
        const forwardAbort = () => attemptController.abort(signal.reason);
        signal.addEventListener('abort', forwardAbort, { once: true });
        const windowTimer = setTimeout(() => attemptController.abort(new Error('reconnect window exceeded')), remaining);
        windowTimer.unref();

        try {
          const { cs, ack } = await this.connectOnce(attemptController.signal);
          await this.finishLive(cs, ack, true);
          return;
        } catch (err) {
          last = asAvatarKitError(err) ?? this.errf('transport', Code.Transport, String(err));
          if (this.isTerminal()) return;
          if (taskGone(last)) {
            this.terminate(State.Ended, last);
            return;
          }
          if (!retryableReconnect(last)) break;
        } finally {
          clearTimeout(windowTimer);
          signal.removeEventListener('abort', forwardAbort);
        }
      }

      const e = this.errf('transport', Code.Transport, 'reconnect attempts exhausted');
      e.retry = Disposition.Recreate;
      (e as { cause?: unknown }).cause = last;
      e.detail = last.message;
      this.terminate(State.Failed, e);
    } finally {
      dispose();
    }
  }

  // ─────────────────────────────── keep-alive ───────────────────────────

  /**
   * keepAliveLoop injects a silent PCM frame whenever idle for
   * `IDLE_TIMEOUT_MS`: the protocol requires a valid business frame at
   * least every ~30s after going live, and of the few options that could
   * serve as that frame (ResetPose / Interrupt / TextControl all have
   * visible side effects), only a silent audio frame has none. Bandwidth
   * cost is ~48 B/s — negligible. Only active in `State.Live`; the
   * grace period during connect/reconnect is covered by the protocol's own
   * ~60s allowance.
   */
  private keepAliveLoop(): void {
    const silence = Buffer.alloc(AUDIO_CHUNK_SIZE);
    const tick = async () => {
      if (this.terminated) return;
      if (this.currentState() !== State.Live || this.closing) return;
      const idle = Date.now() - this.lastUplinkAt;
      if (idle < IDLE_TIMEOUT_MS) return;
      try {
        await this.sendFrames(silence, 'keepalive');
        this.stats.keepAliveInjected++;
      } catch (err) {
        this.stats.keepAliveFailed++;
        this.warn(err);
      }
    };
    const interval = setInterval(() => {
      void tick();
    }, IDLE_TIMEOUT_MS / 2);
    interval.unref();
    this.donePromise.then(() => clearInterval(interval));
  }

  // ───────────────────────────────── commands ───────────────────────────

  /** resetPose resets the avatar's pose, waiting for the final execution result (up to ~10s). Resolving means the reset has actually completed — unlike `interrupt()`/`action()`, which only mean "accepted". */
  async resetPose(signal?: AbortSignal): Promise<void> {
    return this.modify(resetPoseCmd(''), RESET_POSE_TIMEOUT_MS + RESET_POSE_GRACE_MS, signal);
  }

  /** interrupt stops the current output. Only guarantees "accepted" — not that output has actually stopped. */
  async interrupt(signal?: AbortSignal): Promise<void> {
    return this.modify(interruptCmd(''), MODIFY_TIMEOUT_MS, signal);
  }

  /**
   * action drives the avatar through a described action. Only guarantees
   * "accepted" — not that the action has completed; the output channel is
   * `act`, not speech. (Unrelated to the protocol's `Action` field, which
   * is always `CreateAvatarComponent`.)
   */
  async action(text: string, signal?: AbortSignal): Promise<void> {
    return this.modify(textCmd('', text, OutputAct), MODIFY_TIMEOUT_MS, signal);
  }

  private async modify(p: ModifyPayload, waitMs: number, signal?: AbortSignal): Promise<void> {
    const phase = 'modify';
    try {
      validateModifyPayload(p);
    } catch (err) {
      // Relay the wire-layer error's own message instead of re-deriving the same
      // judgment from `p.TextControl` here — two copies of "what's wrong" drift
      // apart over time (e.g. the text-length cap already did, once).
      const msg = err instanceof Error ? err.message : 'invalid command';
      const e = this.errf(phase, Code.InvalidCommand, msg);
      (e as { cause?: unknown }).cause = err;
      throw e;
    }
    const cs = this.liveConn(phase);
    const reqId = newRequestId('modify');
    p.RequestId = reqId;

    const env = await this.call(cs, TypeModify, reqId, p, waitMs, phase, signal);
    const ack = env.decodePayload<ModifyAckPayload>();
    if (ack.Error) {
      const e = errorFromWire(phase, ack.Error, (s) => this.redact(s));
      e.taskId = this.taskId;
      e.connId = cs.id;
      e.reqId = reqId;
      throw e;
    }
  }

  private liveConn(phase: string): ConnState {
    if (this.currentState() !== State.Live || this.closing) throw this.notLiveError(phase);
    if (!this.conn) throw this.notLiveError(phase);
    return this.conn;
  }

  /**
   * sendAudio sends raw PCM upstream (24kHz / mono / s16le, little-endian).
   * The SDK does not resample or encode — it only slices into 960-byte
   * (20ms) frames and adds the frame header.
   *
   * Backpressure is blocking, not frame-dropping: when the write queue is
   * full this waits up to the write timeout (~3s) before rejecting with
   * `Code.Backpressure`, meaning this chunk was **not** sent — the caller
   * decides whether to retry or drop it.
   *
   * Note: unlike the Go SDK's synchronous `SendAudio`, this returns a
   * Promise — a deliberate adaptation to Node's non-blocking I/O model,
   * while preserving identical error codes/semantics. `await` it if you
   * need to observe backpressure; fire-and-forget (`void session.sendAudio(...)`)
   * if you don't.
   */
  async sendAudio(p: Uint8Array): Promise<void> {
    const phase = 'transport';
    if (p.length === 0) return;
    if (p.length > MaxMessageSize - FrameOverhead) {
      throw this.errf(phase, Code.FrameTooLarge, 'audio exceeds 1 MiB');
    }
    this.liveConn(phase); // throws if not live
    return this.sendFrames(p, phase);
  }

  /** sendFrames chunks + encodes + enqueues. Real audio and keep-alive silence share this path (and therefore the same uplink throttling), serialized by `audioLock` to preserve frame order. */
  private sendFrames(p: Uint8Array, phase: string): Promise<void> {
    return this.audioLock.runExclusive(async () => {
      const cs = this.conn; // re-read under the lock: avoid using a pre-reconnect connection
      if (!cs || this.currentState() !== State.Live) throw this.notLiveError(phase);
      for (let off = 0; off < p.length; off += AUDIO_CHUNK_SIZE) {
        const end = Math.min(off + AUDIO_CHUNK_SIZE, p.length);
        let frame: Buffer;
        try {
          frame = this.encoder.encode(p.subarray(off, end));
        } catch (err) {
          const e = this.errf(phase, Code.FrameTooLarge, err instanceof Error ? err.message : String(err));
          (e as { cause?: unknown }).cause = err;
          throw e;
        }
        try {
          await cs.ws.send('binary', frame, WRITE_TIMEOUT_MS);
        } catch (sendErr) {
          if (sendErr === ErrQueueFull) {
            const e = this.errf(phase, Code.Backpressure, 'write queue full; audio not sent');
            (e as { cause?: unknown }).cause = sendErr;
            throw e;
          }
          throw this.sendError(sendErr, phase, '');
        }
      }
      this.touchUplink();
    });
  }

  // ───────────────────────────────── events ─────────────────────────────

  /**
   * on registers an event handler. The same event may have multiple
   * handlers, invoked in registration order. Register before `start()` to
   * avoid missing the first state transitions and the live-room
   * information. There is no way to unregister — a Session's lifetime is
   * bounded and handlers are released along with it.
   */
  on(event: EventType, handler: EventHandler): void {
    if (!handler) return;
    const arr = this.handlers.get(event) ?? [];
    arr.push(handler);
    this.handlers.set(event, arr);
  }

  /** emit enqueues an event for the serial dispatcher. Resolves once delivered (bounded by `EVENT_ACK_LIMIT_MS`) only when the caller awaits it — callers that don't care can ignore the returned promise. */
  private emit(ev: Event, opts: EmitOpts): Promise<void> {
    ev.taskId = this.taskId;
    if (!ev.connId && this.conn) ev.connId = this.conn.id;
    ev.at = new Date();

    if (this.eventsClosed) return Promise.resolve();

    let ackResolve: (() => void) | undefined;
    const ackPromise = new Promise<void>((resolve) => {
      ackResolve = resolve;
    });

    if (opts.terminal) {
      this.eventsClosed = true;
      this.eventQueue.push({ ev, ack: ackResolve });
      this.kickDispatcher();
    } else if (opts.droppable) {
      if (this.eventQueue.length >= EVENT_QUEUE_DEPTH) {
        this.stats.eventDropped++;
        ackResolve?.();
      } else {
        this.eventQueue.push({ ev, ack: ackResolve });
        this.kickDispatcher();
      }
    } else {
      if (this.eventQueue.length >= EVENT_QUEUE_DEPTH) {
        this.stats.eventDropped++;
        this.cfg.logger.warn('avatarkit: event dropped, dispatcher stalled', {
          type: eventTypeToString(ev.type),
          taskId: this.taskId,
        });
        ackResolve?.();
      } else {
        this.eventQueue.push({ ev, ack: ackResolve });
        this.kickDispatcher();
      }
    }

    return Promise.race([ackPromise, sleep(EVENT_ACK_LIMIT_MS).catch(() => undefined)]);
  }

  private kickDispatcher(): void {
    if (this.dispatcherRunning) return;
    this.dispatcherRunning = true;
    void this.runDispatcher();
  }

  private async runDispatcher(): Promise<void> {
    while (this.eventQueue.length > 0) {
      const q = this.eventQueue.shift()!;
      const hs = (this.handlers.get(q.ev.type) ?? []).slice();
      for (const h of hs) {
        this.callHandler(h, q.ev);
      }
      q.ack?.();
    }
    this.dispatcherRunning = false;
  }

  /** callHandler isolates one handler's failure: a thrown error cannot interrupt the SDK or affect other handlers. */
  private callHandler(h: EventHandler, ev: Event): void {
    try {
      h(ev);
    } catch (err) {
      this.stats.handlerPanic++;
      this.cfg.logger.error('avatarkit: event handler threw', { type: eventTypeToString(ev.type), taskId: this.taskId, err });
    }
  }

  private emitState(st: State, err: AvatarKitError | undefined, li: LiveInfo | undefined, wait = false): Promise<void> {
    const ev: Event = {
      type: EventType.StateChanged,
      state: st,
      err,
      liveInfo: li,
      taskId: this.taskId,
      connId: 0,
      detail: err?.detail ?? '',
      at: new Date(),
    };
    const p = this.emit(ev, { terminal: isTerminalState(st) });
    return wait ? p : Promise.resolve();
  }

  private warn(err: unknown): void {
    const e = asAvatarKitError(err) ?? newError('', Code.InternalError, String(err));
    void this.emit(
      { type: EventType.Warning, err: e, taskId: this.taskId, connId: 0, detail: '', at: new Date() } as Event,
      { droppable: true },
    );
  }
}
