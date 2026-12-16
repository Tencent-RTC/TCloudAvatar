/**
 * client.ts — the application-level facade. Port of `client.go`.
 */
import { createTask } from './create';
import { Code, asAvatarKitError, newError } from './errors';
import { type ClientConfig, type ClientOptions, newClientConfig } from './options';
import { Session } from './session';
import { validateSessionOptions, type SessionOptions } from './sessionOptions';
import { generateUserSig } from './tlsig';
import { newRequestId } from './util';

/**
 * Client is the application-level facade: stateless, safe to share across
 * concurrent calls, and intended to be constructed once and reused. One
 * `Client` corresponds to one TRTC application (one `sdkAppId` + its secret
 * key) — mixing credentials across applications is impossible by
 * construction.
 */
export class Client {
  private constructor(private readonly cfg: ClientConfig) {}

  /**
   * create validates and normalizes `opts`. This is the only place a
   * configuration error surfaces — missing `sdkAppId`/`secretKey`, an
   * unknown `region`, or an out-of-range `userSigExpireMs` all throw here,
   * at startup time, instead of surfacing later on first use.
   */
  static create(opts: ClientOptions): Client {
    return new Client(newClientConfig(opts));
  }

  /**
   * createAvatarSession creates an avatar task (HTTP phase) and returns a
   * `Session` in `State.Idle`. Call `session.start()` to establish the
   * WebSocket connection and actually begin the session.
   *
   * UserSig is generated automatically from `(sdkAppId, userId)` and
   * injected into both the HTTP request and the later WS connect query —
   * callers never handle it directly.
   *
   * Note: the SDK only handles "signing with the key" — it does not
   * decide "is this caller allowed to obtain a signature for this user".
   * You must perform your own caller authentication before calling this.
   *
   * Throws `AvatarKitError` with `phase: "create"` on failure.
   */
  async createAvatarSession(opts: SessionOptions, signal?: AbortSignal): Promise<Session> {
    validateSessionOptions(opts);
    const reqId = opts.requestId || newRequestId('create');

    // ① Sign for the business-backend identity: shared by the HTTP UserSig and the WS usersig.
    let sig: string;
    try {
      sig = generateUserSig(this.cfg.sdkAppId, this.cfg.secretKey, opts.userId, this.cfg.userSigExpireMs);
    } catch (err) {
      throw newError('create', Code.SigGenerateFailed, 'generate UserSig failed', err);
    }

    // ② Self-hosted RTC: sign a second, distinct token for the avatar
    //    video-stream identity (`rtc.userId`) — never reuse ①'s signature,
    //    or the avatar cannot join the room.
    let rtcToken = '';
    if (opts.rtc) {
      try {
        rtcToken = generateUserSig(this.cfg.sdkAppId, this.cfg.secretKey, opts.rtc.userId, this.cfg.userSigExpireMs);
      } catch (err) {
        throw newError('create', Code.SigGenerateFailed, 'generate RtcInfo.Token failed', err);
      }
    }

    // ③ HTTP create.
    let taskId: string;
    let wsSess: string;
    try {
      ({ taskId, wsSess } = await createTask(this.cfg, opts, reqId, sig, rtcToken, signal));
    } catch (err) {
      const e = asAvatarKitError(err);
      if (e && !e.reqId) e.reqId = reqId;
      throw err;
    }

    // rtcToken is only used once, during the HTTP phase; it is not kept as a readable Session field.
    return new Session(this.cfg, { taskId, wsSess, userSig: sig, userId: opts.userId, rtcToken });
  }
}

/** createClient constructs a Client. Throws on invalid configuration — see `Client.create`. */
export function createClient(opts: ClientOptions): Client {
  return Client.create(opts);
}
