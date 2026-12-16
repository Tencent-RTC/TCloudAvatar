/**
 * AvatarKit Node.js/TypeScript SDK — public entry point.
 *
 * Port of the "数字人组件" (Avatar Component) protocol's Go SDK
 * (`tcloud-avatarkit-lite-go`). The protocol is two-phase, and so is this SDK:
 *
 *   ① client.createAvatarSession(...) -> HTTP create task,      returns a Session in State.Idle
 *   ② session.start()                 -> WS connect + Type=5/6, returns on State.Live
 *
 * Minimal usage:
 *
 * ```ts
 * import { createClient, Region, EventType, State } from '@tencent-rtc/avatarkit';
 *
 * const client = createClient({
 *   region: Region.CN,
 *   sdkAppId: 1400000000,
 *   secretKey: process.env.TRTC_SDK_SECRET_KEY!,
 * });
 *
 * const session = await client.createAvatarSession({
 *   userId: 'user_001',
 *   avatar: { persona: 'You are a helpful digital human', resourceId: 'res_001' },
 * });
 *
 * session.on(EventType.StateChanged, (e) => {
 *   if (e.state === State.Live && e.liveInfo?.rtc) {
 *     deliverToApp(e.liveInfo.rtc); // hosted RTC: hand this to the APP side to join the room
 *   }
 * });
 *
 * await session.start();
 * await session.sendAudio(pcmChunk); // raw PCM: 24kHz / mono / s16le
 * await session.close();
 * ```
 *
 * Security boundaries (read before shipping):
 *
 *  - The SDK only "signs with the key" — it does not solve "is the caller
 *    allowed to get a signature". You must authenticate your own caller
 *    before calling `createAvatarSession`.
 *  - The SDK secret key, UserSig, WsSess and join tokens must never be
 *    logged, put in error messages, metrics labels, or traces. The SDK
 *    redacts these internally, but your own code must still avoid passing
 *    them around unnecessarily.
 *  - Only one topology is supported: the business backend holds the
 *    WebSocket. The APP side never connects to the signalling service
 *    directly.
 */
export { Client, createClient } from './client';
export { describeClientOptions, type ClientOptions, type Logger } from './options';
export { Region, regionToString } from './region';
export { Session } from './session';
export {
  Moderation,
  Resolution,
  type AvatarSpec,
  type RtcInfo,
  type SessionOptions,
} from './sessionOptions';
export { State, isTerminalState, stateToString } from './state';
export {
  EventType,
  eventTypeToString,
  type Event,
  type EventHandler,
  type HostedRtcInfo,
  type LiveInfo,
} from './events';
export { AvatarKitError, Code, Disposition, asAvatarKitError, dispositionOf, isAvatarKitError } from './errors';
export { StatusConnecting, StatusEnded, StatusEnding, StatusFailed, StatusOnLive } from './wire/payload';
export type { Status } from './wire/payload';
