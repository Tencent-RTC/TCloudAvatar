/**
 * transport/wsx.ts — a lightweight wrapper around the `ws` package.
 *
 * Port of `internal/wsx/wsx.go`. It only knows about the connection itself:
 * dialing, a bounded write queue (backpressure), read events, ping/pong
 * liveness, deadlines, and closing. It has no notion of tasks, session
 * state, or signalling semantics — that all lives in `session.ts`.
 */
import * as http from 'http';
import * as https from 'https';
import WebSocket from 'ws';

/** Write queue is full and the caller's wait budget was exhausted. */
export const ErrQueueFull = new Error('wsx: write queue full');
/** The connection was closed locally (via `Conn.close()`). */
export const ErrLocalClose = new Error('wsx: closed locally');
/** No inbound data (incl. pong) was seen within `pongWaitMs`; connection presumed dead. */
export const ErrPongTimeout = new Error('wsx: pong timeout');
/** Send was attempted after the connection had already terminated. */
export const ErrClosed = new Error('wsx: connection closed');
/** An inbound message exceeded the protocol's 1 MiB limit; the connection was force-closed. */
export const ErrMessageTooLarge = new Error('wsx: inbound message exceeds size limit');

/**
 * maxInboundMessageSize is the hard cap on one inbound message (protocol: 1 MiB).
 * The `ws` package defaults `maxPayload` to 100 MiB — without setting this explicitly,
 * a single oversized/malicious frame can blow up memory before the SDK ever gets to
 * look at it.
 */
const MAX_INBOUND_MESSAGE_SIZE = 1 << 20;

/** HandshakeError represents a failed dial. `status` is the HTTP status code, or 0 if there was no HTTP response at all (DNS/TCP/TLS/timeout). */
export class HandshakeError extends Error {
  readonly status: number;
  readonly body: string;

  constructor(status: number, body: string, cause?: unknown) {
    super(cause instanceof Error ? `wsx: handshake failed: ${cause.message}` : 'wsx: handshake failed');
    this.name = 'HandshakeError';
    this.status = status;
    this.body = body;
    if (cause !== undefined) (this as { cause?: unknown }).cause = cause;
  }
}

/** WsCloseError carries the remote close frame's code/reason. */
export class WsCloseError extends Error {
  readonly code: number;
  readonly reason: string;

  constructor(code: number, reason: string) {
    super(`wsx: closed code=${code}${reason ? ` reason=${reason}` : ''}`);
    this.name = 'WsCloseError';
    this.code = code;
    this.reason = reason;
  }
}

/** closeInfo extracts the remote close frame's code/reason from an error, if present. */
export function closeInfo(err: unknown): { code: number; reason: string } | undefined {
  if (err instanceof WsCloseError) return { code: err.code, reason: err.reason };
  return undefined;
}

export type MsgKind = 'text' | 'binary';

export interface DialConfig {
  /** Full URL including query string (contains credentials — must never be logged as-is). */
  url: string;
  /** Protocol hard constraint: 5s. */
  handshakeTimeoutMs: number;
  agent?: https.Agent;
}

export interface WsxOptions {
  writeTimeoutMs: number;
  pongWaitMs: number;
  /** Must be < pongWaitMs. */
  pingPeriodMs: number;
  queueDepth: number;
}

interface NormalizedOptions extends WsxOptions {
  queueDepth: number;
}

function normalizeOptions(o: WsxOptions): NormalizedOptions {
  return { ...o, queueDepth: o.queueDepth > 0 ? o.queueDepth : 64 };
}

const MAX_HANDSHAKE_BODY_SNIPPET = 256;

/** A non-pooling agent matching the URL scheme (`wss:` -> https, `ws:` -> http, used by local fakes). */
function freshAgent(url: string): http.Agent {
  return url.startsWith('ws://') ? new http.Agent({ keepAlive: false }) : new https.Agent({ keepAlive: false });
}

/**
 * dial establishes a connection (does not start the read/write/ping loops —
 * call `conn.start()` for that). Rejects with `HandshakeError` on anything
 * other than a successful 101 upgrade, and with the `signal`'s abort reason
 * if the dial is cancelled mid-flight.
 */
export function dial(cfg: DialConfig, opt: WsxOptions, signal?: AbortSignal): Promise<Conn> {
  return new Promise((resolve, reject) => {
    if (signal?.aborted) {
      reject(signal.reason ?? new Error('aborted'));
      return;
    }

    // `ws` forwards unknown options to tls.connect, but @types/ws does not declare ALPNProtocols.
    const options: WebSocket.ClientOptions & { ALPNProtocols: string[] } = {
      handshakeTimeout: cfg.handshakeTimeoutMs,
      // A brand-new connection for every dial. Leaving the agent undefined would make `ws` fall
      // back to https.globalAgent, which is keep-alive on Node >= 19: after a non-101 response the
      // socket goes back to the pool and every retry reuses it.
      agent: cfg.agent ?? freshAgent(cfg.url),
      // Same as the Go SDK (wsx.dialTLSConfig locks NextProtos to http/1.1): the upgrade is
      // HTTP/1.1, so say so in ALPN instead of sending no ALPN extension at all.
      ALPNProtocols: ['http/1.1'],
      perMessageDeflate: false,
      maxPayload: MAX_INBOUND_MESSAGE_SIZE,
    };
    const ws = new WebSocket(cfg.url, options);

    let settled = false;
    const cleanup = () => {
      signal?.removeEventListener('abort', onAbort);
    };
    const onAbort = () => {
      if (settled) return;
      settled = true;
      cleanup();
      try {
        ws.terminate();
      } catch {
        /* ignore */
      }
      reject(signal?.reason ?? new Error('dial aborted'));
    };
    signal?.addEventListener('abort', onAbort, { once: true });

    ws.once('open', () => {
      if (settled) return;
      settled = true;
      cleanup();
      resolve(new Conn(ws, normalizeOptions(opt)));
    });

    ws.once('unexpected-response', (_req, res) => {
      const chunks: Buffer[] = [];
      let total = 0;
      res.on('data', (c: Buffer) => {
        if (total < MAX_HANDSHAKE_BODY_SNIPPET) {
          chunks.push(c);
          total += c.length;
        }
      });
      res.on('end', () => {
        if (settled) return;
        settled = true;
        cleanup();
        const body = Buffer.concat(chunks).toString('utf8').slice(0, MAX_HANDSHAKE_BODY_SNIPPET);
        reject(new HandshakeError(res.statusCode ?? 0, body));
      });
      res.on('error', () => {
        if (settled) return;
        settled = true;
        cleanup();
        reject(new HandshakeError(res.statusCode ?? 0, ''));
      });
    });

    ws.once('error', (err: Error) => {
      if (settled) return;
      settled = true;
      cleanup();
      reject(new HandshakeError(0, '', err));
    });
  });
}

interface WriteReq {
  kind: MsgKind;
  data: Buffer | string;
}

/** Conn is one established WebSocket connection. Call `start()` to begin reading/writing. */
export class Conn {
  private readonly writes: WriteReq[] = [];
  private draining = false;
  private readonly waitResolvers: Array<() => void> = [];
  private closedFlag = false;
  private closeErr: unknown;
  private pongTimer?: NodeJS.Timeout;
  private pingTimer?: NodeJS.Timeout;
  private onMessageCb?: (kind: MsgKind, data: Buffer) => void;
  private readonly closeWaiters: Array<() => void> = [];

  constructor(
    private readonly ws: WebSocket,
    private readonly opt: NormalizedOptions,
  ) {}

  get isClosed(): boolean {
    return this.closedFlag;
  }

  /** error returns the reason the connection terminated; undefined while still open. */
  get error(): unknown {
    return this.closeErr;
  }

  /** waitClosed resolves once the connection has terminated (already-resolved if it already has). */
  waitClosed(): Promise<void> {
    if (this.closedFlag) return Promise.resolve();
    return new Promise((resolve) => this.closeWaiters.push(resolve));
  }

  /** start begins the read loop, ping loop and write-queue draining. `onMessage` is invoked synchronously per inbound frame — it must not block. */
  start(onMessage: (kind: MsgKind, data: Buffer) => void): void {
    this.onMessageCb = onMessage;
    this.resetPongTimer();

    this.ws.on('message', (data: Buffer, isBinary: boolean) => {
      this.resetPongTimer();
      this.onMessageCb?.(isBinary ? 'binary' : 'text', data);
    });
    // Any inbound frame counts as liveness, matching the Go SDK's
    // "extend on every successful read regardless of frame type".
    this.ws.on('ping', () => this.resetPongTimer());
    this.ws.on('pong', () => this.resetPongTimer());

    this.ws.on('close', (code: number, reason: Buffer) => {
      if (this.closedFlag) return;
      this.terminate(new WsCloseError(code, reason.toString('utf8')));
    });
    this.ws.on('error', (err: Error) => {
      if (this.closedFlag) return;
      // `ws` reports exceeding `maxPayload` as a plain RangeError on the socket,
      // not a close frame — translate it to a named sentinel so callers can
      // recognize it the same way they recognize ErrPongTimeout/ErrLocalClose,
      // instead of matching on `err.message` themselves.
      this.terminate(/max payload size exceeded/i.test(err.message) ? ErrMessageTooLarge : err);
    });

    this.pingTimer = setInterval(() => {
      try {
        this.ws.ping();
      } catch (err) {
        this.terminate(err as Error);
      }
    }, this.opt.pingPeriodMs);
    // The open socket itself already keeps the process alive while
    // connected; this bookkeeping timer shouldn't additionally block exit.
    this.pingTimer.unref();
  }

  private resetPongTimer(): void {
    if (this.pongTimer) clearTimeout(this.pongTimer);
    this.pongTimer = setTimeout(() => this.terminate(ErrPongTimeout), this.opt.pongWaitMs);
    this.pongTimer.unref();
  }

  /**
   * send enqueues one message. If the queue is full, waits up to `waitMs`
   * for space to free up; rejects with `ErrQueueFull` if it never does.
   * All data frames funnel through the single internal drain loop so sends
   * are never interleaved out of order.
   */
  send(kind: MsgKind, data: Buffer | string, waitMs: number): Promise<void> {
    if (this.closedFlag) return Promise.reject(ErrClosed);
    if (this.writes.length < this.opt.queueDepth) {
      this.writes.push({ kind, data });
      this.pump();
      return Promise.resolve();
    }
    if (waitMs <= 0) return Promise.reject(ErrQueueFull);
    return this.waitForSpace(waitMs).then((ok) => {
      if (this.closedFlag) throw ErrClosed;
      if (!ok) throw ErrQueueFull;
      this.writes.push({ kind, data });
      this.pump();
    });
  }

  private waitForSpace(waitMs: number): Promise<boolean> {
    return new Promise((resolve) => {
      const timer = setTimeout(() => {
        const idx = this.waitResolvers.indexOf(resolver);
        if (idx >= 0) this.waitResolvers.splice(idx, 1);
        resolve(false);
      }, waitMs);
      timer.unref();
      const resolver = () => {
        clearTimeout(timer);
        resolve(true);
      };
      this.waitResolvers.push(resolver);
    });
  }

  private notifyOneWaiter(): void {
    const r = this.waitResolvers.shift();
    if (r) r();
  }

  private pump(): void {
    if (this.draining) return;
    this.draining = true;
    void this.drainLoop();
  }

  private async drainLoop(): Promise<void> {
    while (this.writes.length > 0) {
      const req = this.writes.shift()!;
      this.notifyOneWaiter();
      try {
        await this.writeOnce(req);
      } catch (err) {
        this.terminate(err);
        break;
      }
    }
    this.draining = false;
  }

  private writeOnce(req: WriteReq): Promise<void> {
    return new Promise((resolve, reject) => {
      let done = false;
      const timer = setTimeout(() => {
        if (done) return;
        done = true;
        reject(new Error('wsx: write timeout'));
      }, this.opt.writeTimeoutMs);
      timer.unref();
      this.ws.send(req.data, { binary: req.kind === 'binary' }, (err?: Error) => {
        if (done) return;
        done = true;
        clearTimeout(timer);
        if (err) reject(err);
        else resolve();
      });
    });
  }

  /** close terminates the connection locally: best-effort close frame, then disconnect. Idempotent. */
  close(): void {
    this.terminate(ErrLocalClose);
  }

  private terminate(err: unknown): void {
    if (this.closedFlag) return;
    this.closedFlag = true;
    this.closeErr = err;
    if (err === ErrLocalClose) {
      try {
        this.ws.close(1000);
      } catch {
        /* ignore */
      }
    } else {
      try {
        this.ws.terminate();
      } catch {
        /* ignore */
      }
    }
    if (this.pongTimer) clearTimeout(this.pongTimer);
    if (this.pingTimer) clearInterval(this.pingTimer);
    for (const w of this.waitResolvers.splice(0)) w();
    for (const w of this.closeWaiters.splice(0)) w();
  }
}

/**
 * sharedHttpAgent returns a process-level keep-alive agent for the HTTP
 * create-task calls, so TCP/TLS connections are reused across calls.
 *
 * Must NOT be passed to `dial`: a WebSocket upgrade sent on a socket that
 * previously carried an HTTP request gets routed to the HTTP handler by the
 * gateway (HTTP 200 instead of 101).
 */
let sharedAgent: https.Agent | undefined;
export function sharedHttpAgent(): https.Agent {
  if (!sharedAgent) {
    sharedAgent = new https.Agent({
      keepAlive: true,
      keepAliveMsecs: 30_000,
      maxSockets: 32,
    });
  }
  return sharedAgent;
}
