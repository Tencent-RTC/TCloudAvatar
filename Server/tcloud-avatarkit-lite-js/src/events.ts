/**
 * events.ts — event types delivered to `session.on(...)` handlers.
 * Port of `events.go`'s type definitions (dispatching itself lives in
 * `session.ts`, alongside the rest of the Session internals).
 */
import type { AvatarKitError } from './errors';
import type { State } from './state';
import type { InitAckPayload } from './wire/payload';

export enum EventType {
  /** State transition; `err` is set on terminal states. */
  StateChanged = 0,
  /** A reconnect attempt has started (within the reconnect window). */
  Reconnecting = 1,
  /** Reconnect succeeded, back to `State.Live`. */
  Reconnected = 2,
  /** Non-fatal warning (backpressure, keep-alive injection failure, ...). May be dropped under queue pressure. */
  Warning = 3,
}

export function eventTypeToString(t: EventType): string {
  switch (t) {
    case EventType.StateChanged:
      return 'state_changed';
    case EventType.Reconnecting:
      return 'reconnecting';
    case EventType.Reconnected:
      return 'reconnected';
    case EventType.Warning:
      return 'warning';
    default:
      return 'unknown';
  }
}

/** HostedRtcInfo is the hosted-RTC join credential (the 5 fields the APP side needs). `token` is a verifiable credential — never log it. */
export interface HostedRtcInfo {
  appId: string;
  roomId: string;
  userId: string;
  token: string;
  tokenExpireAt?: Date;
}

/** LiveInfo is the Type=6 ack's initialization result. Only ever delivered via `Event.liveInfo` — never a method return value. */
export interface LiveInfo {
  /** Task expiry; undefined means unlimited duration. */
  expireTime?: Date;
  /** Only present for hosted RTC; undefined when the caller supplied `SessionOptions.rtc` (self-hosted RTC). */
  rtc?: HostedRtcInfo;
}

/** Event is the payload delivered to every registered handler. */
export interface Event {
  type: EventType;
  /** Only meaningful when `type === EventType.StateChanged`. */
  state?: State;
  /** Terminal-state reason, or a non-fatal warning; undefined otherwise. */
  err?: AvatarKitError;
  /** Only non-undefined on the *first* transition into `State.Live`; undefined after a reconnect. */
  liveInfo?: LiveInfo;
  taskId: string;
  /** Current connection sequence number; increments on every reconnect. Do not treat as a stable identifier. */
  connId: number;
  /** Server `Detail` / termination reason, already redacted. */
  detail: string;
  at: Date;
}

/** EventHandler is a session event callback. Runs on the SDK's internal dispatch queue — never throws into caller code (panics/exceptions are caught and counted), and must not block for long. */
export type EventHandler = (e: Event) => void;

/** liveInfoFromAck converts the wire-level Type=6 ack into the public LiveInfo shape (seconds -> Date). */
export function liveInfoFromAck(p: InitAckPayload): LiveInfo {
  const li: LiveInfo = {};
  if (p.ExpireTime > 0) {
    li.expireTime = new Date(p.ExpireTime * 1000);
  }
  if (p.RTCInfo) {
    const r = p.RTCInfo;
    const rtc: HostedRtcInfo = { appId: r.AppId, roomId: r.ChannelId, userId: r.UserId, token: r.Token };
    const sec = Number(r.TokenExpireAt);
    if (Number.isFinite(sec) && sec > 0) {
      rtc.tokenExpireAt = new Date(sec * 1000);
    }
    li.rtc = rtc;
  }
  return li;
}
