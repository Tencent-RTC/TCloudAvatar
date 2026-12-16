/**
 * sessionOptions.ts — the business-level parameters for creating one
 * avatar session. Port of `session_options.go`.
 *
 * Note on naming: this module (and the rest of the public API) uses
 * idiomatic TypeScript camelCase, unlike the wire-level payload types in
 * `wire/*.ts` which keep the protocol's exact PascalCase field names.
 */
import { Code, newError } from './errors';

/** AvatarSpec describes the avatar's persona and appearance. */
export interface AvatarSpec {
  /** Required: persona prompt, non-empty, recommended cap ~5000 characters. */
  persona: string;
  /** Public avatar resource id. Exactly one of `resourceId` / `imageUrl` must be set. */
  resourceId?: string;
  /** Custom avatar image URL. Exactly one of `resourceId` / `imageUrl` must be set. */
  imageUrl?: string;
}

/** Resolution is the protocol's `MediaConfig.Resolution` (always lowercase). */
export enum Resolution {
  /** Omit the field; the server defaults to 720p. */
  Default = '',
  P720 = '720p',
  P1080 = '1080p',
  K2 = '2k',
}

/** Moderation is the content moderation mode. */
export enum Moderation {
  /** Server-side default policy. */
  Default = '',
  Strict = 'strict',
  Disabled = 'disabled',
}

/**
 * RtcInfo is the inbound "which room, which user" parameter for the
 * self-hosted RTC scenario. It is the mirror image of `HostedRtcInfo`
 * (events.ts): `RtcInfo` says "let me into this room" (caller -> SDK),
 * `HostedRtcInfo` says "here is your room" (SDK -> caller). `AppId` and
 * `Token` are filled in by the SDK — they cannot be mis-paired by construction.
 */
export interface RtcInfo {
  /** Room id; the server and the APP-side client join the same room. */
  roomId: string;
  /** The user id the avatar's video stream joins the room as; the APP side subscribes to it. */
  userId: string;
}

export interface SessionOptions {
  /**
   * Optional: your business-side user identifier. Do not conflate with
   * `rtc.userId`. If omitted, the SDK fills in `DEFAULT_USER_ID`.
   */
  userId?: string;
  avatar: AvatarSpec;
  /** Default: server decides (currently 720p). */
  resolution?: Resolution;
  /** Default: server's default policy. */
  moderation?: Moderation;
  /** undefined = hosted RTC (the server manages the room for you). */
  rtc?: RtcInfo;
  /** Idempotency key. Auto-generated if omitted; reuse the same value across retries. */
  requestId?: string;
}

const VALID_RESOLUTIONS: ReadonlySet<string> = new Set([
  Resolution.Default,
  Resolution.P720,
  Resolution.P1080,
  Resolution.K2,
]);
const VALID_MODERATIONS: ReadonlySet<string> = new Set([Moderation.Default, Moderation.Strict, Moderation.Disabled]);

// Local length caps: not a hard protocol limit, but "past this point the server almost
// certainly rejects or misbehaves" — catching it here points straight at the field
// instead of surfacing as an opaque server error during connect/live.
const MAX_USER_ID_BYTES = 32; // TRTC UserID cap
const MAX_PERSONA_CODEPOINTS = 5000; // matches the "recommended cap" documented on AvatarSpec.persona

/**
 * DEFAULT_USER_ID is the fallback used when `SessionOptions.userId` is
 * omitted. Callers who don't care about business-side user distinction
 * (e.g. single-user/testing scenarios) can leave it unset; note that
 * multiple sessions will then share the same UserSig identity and have
 * no business-side distinguishability.
 */
export const DEFAULT_USER_ID = '__avatar_sign_user__';

function utf8ByteLength(s: string): number {
  return Buffer.byteLength(s, 'utf8');
}

/**
 * validateSessionOptions performs call-time validation; whatever can be
 * caught locally never results in a network request. It also fills in
 * `o.userId` with `DEFAULT_USER_ID` when omitted, mutating `o` in place.
 * The assertion signature lets callers treat `o.userId` as a definite
 * `string` after this call returns normally.
 */
export function validateSessionOptions(o: SessionOptions): asserts o is SessionOptions & { userId: string } {
  const phase = 'create';
  if (!o.userId) {
    o.userId = DEFAULT_USER_ID;
  }
  if (utf8ByteLength(o.userId) > MAX_USER_ID_BYTES) {
    throw newError(phase, Code.InvalidRequest, 'userId exceeds 32 bytes');
  }
  if (!o.avatar?.persona) {
    throw newError(phase, Code.MissingParameter, 'avatar.persona is required');
  }
  if (Array.from(o.avatar.persona).length > MAX_PERSONA_CODEPOINTS) {
    throw newError(phase, Code.InvalidRequest, 'avatar.persona exceeds 5000 characters');
  }
  const hasResource = !!o.avatar.resourceId;
  const hasImage = !!o.avatar.imageUrl;
  if (hasResource === hasImage) {
    throw newError(phase, Code.InvalidRequest, 'exactly one of avatar.resourceId and avatar.imageUrl must be set');
  }
  const resolution = o.resolution ?? Resolution.Default;
  if (!VALID_RESOLUTIONS.has(resolution)) {
    throw newError(phase, Code.InvalidRequest, 'resolution must be one of "", "720p", "1080p", "2k"');
  }
  const moderation = o.moderation ?? Moderation.Default;
  if (!VALID_MODERATIONS.has(moderation)) {
    throw newError(phase, Code.InvalidRequest, 'moderation must be one of "", "strict", "disabled"');
  }
  if (o.rtc) {
    if (!o.rtc.roomId || !o.rtc.userId) {
      throw newError(phase, Code.InvalidRequest, 'rtc.roomId and rtc.userId are required when rtc is set');
    }
    if (utf8ByteLength(o.rtc.userId) > MAX_USER_ID_BYTES) {
      throw newError(phase, Code.InvalidRequest, 'rtc.userId exceeds 32 bytes');
    }
  }
}
