/**
 * wire/envelope.ts — the text-signalling envelope (protocol §4).
 *
 * `ConnId` / `SeqId` may legally be either a JSON number or a numeric
 * string on the wire (the protocol requires the string form once the value
 * exceeds 2^53-1, to avoid precision loss for JS/number-based consumers —
 * which conveniently is exactly the representation this SDK uses natively).
 */
import type { WireError } from './errors';

/** 2^53 - 1: the largest integer JS can represent exactly. */
const MAX_SAFE_PROTOCOL_INT = Number.MAX_SAFE_INTEGER;

export const TypeConnInit = 5;
export const TypeConnInitAck = 6;
export const TypeModify = 21;
export const TypeModifyAck = 22;
export const TypeDelete = 31;
export const TypeDeleteAck = 32;
export const TypeSvrHangupTask = 42;
export const TypeSvrCloseWs = 44;

export interface TypeSpec {
  name: string;
  isRequest: boolean;
  /** For an ack type: the request type it acknowledges. 0 if not an ack. */
  ackOf: number;
  terminal: boolean;
  serverPush: boolean;
}

const specs: Record<number, TypeSpec> = {
  [TypeConnInit]: { name: 'ConnInit', isRequest: true, ackOf: 0, terminal: false, serverPush: false },
  [TypeConnInitAck]: { name: 'ConnInitAck', isRequest: false, ackOf: TypeConnInit, terminal: false, serverPush: false },
  [TypeModify]: { name: 'Modify', isRequest: true, ackOf: 0, terminal: false, serverPush: false },
  [TypeModifyAck]: { name: 'ModifyAck', isRequest: false, ackOf: TypeModify, terminal: false, serverPush: false },
  [TypeDelete]: { name: 'Delete', isRequest: true, ackOf: 0, terminal: false, serverPush: false },
  [TypeDeleteAck]: { name: 'DeleteAck', isRequest: false, ackOf: TypeDelete, terminal: false, serverPush: false },
  [TypeSvrHangupTask]: { name: 'SvrHangupTask', isRequest: false, ackOf: 0, terminal: true, serverPush: true },
  [TypeSvrCloseWs]: { name: 'SvrCloseWs', isRequest: false, ackOf: 0, terminal: false, serverPush: true },
};

/** lookupType returns a Type's static properties; unknown Types (incl. retired ones) return undefined — caller should drop + count. */
export function lookupType(t: number): TypeSpec | undefined {
  return specs[t];
}

export function nameOfType(t: number): string {
  return specs[t]?.name ?? '';
}

function flexIntLiteral(v: number): string {
  if (!Number.isFinite(v) || v < 0) {
    throw new Error(`wire: invalid integer ${v}`);
  }
  const n = Math.trunc(v);
  if (n > MAX_SAFE_PROTOCOL_INT) {
    return `"${n}"`;
  }
  return String(n);
}

/**
 * encodeEnvelope builds a request envelope. `payload` is JSON.stringify'd
 * as-is; `undefined`/`null` serializes to `{}` to match the Go SDK's
 * "empty payload is an empty object, never a JSON null" behavior.
 */
export function encodeEnvelope(connId: number, seqId: number, type: number, taskId: string, payload: unknown): string {
  const payloadJson = payload === undefined || payload === null ? '{}' : JSON.stringify(payload);
  const name = nameOfType(type);
  return (
    `{"ConnId":${flexIntLiteral(connId)},"SeqId":${flexIntLiteral(seqId)},` +
    `"Type":${type},"Name":${JSON.stringify(name)},"TaskId":${JSON.stringify(taskId)},"Payload":${payloadJson}}`
  );
}

function parseFlexInt(raw: unknown, field: string): number {
  if (typeof raw === 'number') {
    if (!Number.isFinite(raw) || raw < 0 || !Number.isInteger(raw)) {
      throw new Error(`wire: ${field} is not a non-negative integer`);
    }
    return raw;
  }
  if (typeof raw === 'string') {
    if (!/^[0-9]+$/.test(raw)) {
      throw new Error(`wire: ${field} ${JSON.stringify(raw)} is not a non-negative integer`);
    }
    return Number(raw);
  }
  throw new Error(`wire: ${field} has an unsupported integer representation`);
}

export interface DecodedEnvelope {
  connId: number;
  seqId: number;
  type: number;
  name: string;
  taskId: string;
  /** decodePayload casts/returns the already-parsed `Payload` value; throws if it is missing (mirrors the Go SDK's "empty payload" error). */
  decodePayload<T>(): T;
  /** payloadError returns `Payload.Error` if present, else undefined. Never throws. */
  payloadError(): WireError | undefined;
}

/** decodeEnvelope parses one inbound text frame into a DecodedEnvelope. Throws on malformed JSON (caller should drop + count, matching protocol "silent discard" semantics). */
export function decodeEnvelope(data: string): DecodedEnvelope {
  const obj = JSON.parse(data) as Record<string, unknown>;
  const connId = parseFlexInt(obj.ConnId, 'ConnId');
  const seqId = parseFlexInt(obj.SeqId, 'SeqId');
  const type = Number(obj.Type);
  const taskId = typeof obj.TaskId === 'string' ? obj.TaskId : '';
  const name = typeof obj.Name === 'string' ? obj.Name : '';
  const payloadRaw = obj.Payload;

  return {
    connId,
    seqId,
    type,
    name,
    taskId,
    decodePayload<T>(): T {
      if (payloadRaw === undefined || payloadRaw === null) {
        throw new Error('wire: empty payload');
      }
      return payloadRaw as T;
    },
    payloadError(): WireError | undefined {
      if (payloadRaw && typeof payloadRaw === 'object' && 'Error' in (payloadRaw as Record<string, unknown>)) {
        const e = (payloadRaw as { Error?: WireError }).Error;
        if (e) return e;
      }
      return undefined;
    },
  };
}
