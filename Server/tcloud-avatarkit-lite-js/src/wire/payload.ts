/**
 * wire/payload.ts — request/response payload shapes for each `Type` (protocol §4/§5).
 *
 * Field names here are the exact protocol JSON field names (PascalCase) —
 * this module is the wire contract, not the ergonomic public API (which
 * uses camelCase, see `sessionOptions.ts` / `events.ts`).
 */
import { EmptyTextError, InvalidCommandError, InvalidOutputsError, TextTooLongError, type WireError } from './errors';

/** Status is the protocol-level *task* status (protocol §1.3). */
export type Status = 'connecting' | 'on_live' | 'ending' | 'ended' | 'failed';

export const StatusConnecting: Status = 'connecting';
export const StatusOnLive: Status = 'on_live';
export const StatusEnding: Status = 'ending';
export const StatusEnded: Status = 'ended';
export const StatusFailed: Status = 'failed';

/** MaxTextLen is the protocol cap on `TextControl.Text` (in code points). */
export const MaxTextLen = 2000;

export interface ConnInitPayload {
  RequestId?: string;
}

export interface DeletePayload {
  RequestId?: string;
}

export type OutputKind = 'voice' | 'act';
export const OutputVoice: OutputKind = 'voice';
export const OutputAct: OutputKind = 'act';

export interface TextControl {
  Text: string;
  Outputs: string[];
}

/**
 * ModifyPayload is the Type=21 request body. "Exactly one instruction" is
 * enforced by the closed constructor functions below plus `validateModifyPayload`.
 */
export interface ModifyPayload {
  RequestId?: string;
  ResetPose?: Record<string, never>;
  Interrupt?: Record<string, never>;
  TextControl?: TextControl;
}

export function resetPoseCmd(reqId: string): ModifyPayload {
  return { RequestId: reqId, ResetPose: {} };
}

export function interruptCmd(reqId: string): ModifyPayload {
  return { RequestId: reqId, Interrupt: {} };
}

export function textCmd(reqId: string, text: string, kind: OutputKind): ModifyPayload {
  return { RequestId: reqId, TextControl: { Text: text, Outputs: [kind] } };
}

/** validateModifyPayload is the pre-send defensive assertion: exactly one instruction, and a legal TextControl. */
export function validateModifyPayload(m: ModifyPayload): void {
  let n = 0;
  if (m.ResetPose) n++;
  if (m.Interrupt) n++;
  if (m.TextControl) n++;
  if (n !== 1) throw new InvalidCommandError();
  if (m.TextControl) {
    const tc = m.TextControl;
    // Distinct error types instead of one catch-all: the caller (session.ts's `modify()`)
    // relays `.message` straight to the user, instead of re-deriving the same judgment
    // from `p.TextControl` a second time and risking the two copies drifting apart.
    if (!tc.Text) throw new EmptyTextError();
    if (Array.from(tc.Text).length > MaxTextLen) throw new TextTooLongError();
    if (tc.Outputs.length !== 1 || (tc.Outputs[0] !== OutputVoice && tc.Outputs[0] !== OutputAct)) {
      throw new InvalidOutputsError();
    }
  }
}

/**
 * RTCInfoPayload is the on-the-wire shape of `RTCInfo` in the Type=6 ack.
 * `TokenExpireAt` is kept as the protocol's raw "unix seconds as a string";
 * it is converted to a `Date` by `events.ts` when building the public `LiveInfo`.
 * The Go field is named `RoomId`; on the wire it's still `ChannelId` (field
 * name kept here, since this module speaks the protocol, not the ergonomic API).
 */
export interface RTCInfoPayload {
  AppId: string;
  ChannelId: string;
  UserId: string;
  Token: string;
  TokenExpireAt: string;
}

export interface InitAckPayload {
  RequestId: string;
  Status: Status;
  ExpireTime: number;
  RTCInfo?: RTCInfoPayload;
  Error?: WireError;
}

export interface ModifyAckPayload {
  RequestId: string;
  Status: Status;
  Error?: WireError;
}

export interface DeleteAckPayload {
  RequestId: string;
  Status: Status;
  Error?: WireError;
}

/** SvrPushPayload is the server-initiated payload for Type=42 / Type=44. */
export interface SvrPushPayload {
  RequestId: string;
  Status: Status;
  Detail: string;
}
