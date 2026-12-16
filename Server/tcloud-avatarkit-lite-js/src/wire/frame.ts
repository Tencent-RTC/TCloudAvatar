/**
 * wire/frame.ts — binary audio frame encode/decode (protocol §6).
 *
 * Layout (big-endian 16-byte head, sandwiched between a magic byte and a
 * trailer byte):
 *
 *   offset  0      1        2     3..4    5..8       9..12   13..16   17..17+blen-1   last
 *          0x28 | version | type | flags | stream_id | seq  | blen  |   PCM body    | 0x37
 *               └──────────────────────── 16B Head (big-endian) ────────────────────┘
 */
import { FrameTooLargeError, MalformedFrameError } from './errors';

const FRAME_MAGIC = 0x28;
const FRAME_TRAILER = 0x37;
const FRAME_VERSION = 1;
const FRAME_TYPE_AUDIO = 2;

/** Length of the 16-byte head. */
export const FrameHeadLen = 16;
/** Fixed overhead: magic + head + trailer. */
export const FrameOverhead = 1 + FrameHeadLen + 1; // 18
/** Protocol's hard cap on a single WebSocket message (1 MiB); exceeding it gets a 1009 close. */
export const MaxMessageSize = 1 << 20;

/**
 * FrameEncoder produces outbound audio frames. `seq` auto-increments purely
 * to aid server-side debugging — the protocol does not interpret it.
 * Not safe for concurrent use; callers must serialize calls (the Session
 * does this with an internal async lock to preserve frame ordering).
 */
export class FrameEncoder {
  private seq = 0;

  encode(pcm: Uint8Array): Buffer {
    if (pcm.length > MaxMessageSize - FrameOverhead) {
      throw new FrameTooLargeError();
    }
    const buf = Buffer.alloc(FrameOverhead + pcm.length);
    buf[0] = FRAME_MAGIC;
    buf[1] = FRAME_VERSION;
    buf[2] = FRAME_TYPE_AUDIO;
    // buf[3..5) flags = 0; buf[5..9) stream_id = 0 (both currently unused).
    buf.writeUInt32BE(this.seq >>> 0, 9);
    buf.writeUInt32BE(pcm.length >>> 0, 13);
    Buffer.from(pcm.buffer, pcm.byteOffset, pcm.byteLength).copy(buf, 17);
    buf[buf.length - 1] = FRAME_TRAILER;
    this.seq = (this.seq + 1) >>> 0;
    return buf;
  }
}

/**
 * decodeFrame extracts the PCM payload. Only used for tests/replay — the
 * protocol has no downstream audio frame.
 */
export function decodeFrame(b: Buffer): Buffer {
  if (b.length < FrameOverhead) throw new MalformedFrameError();
  if (b[0] !== FRAME_MAGIC || b[b.length - 1] !== FRAME_TRAILER || b[1] !== FRAME_VERSION) {
    throw new MalformedFrameError();
  }
  const blen = b.readUInt32BE(13);
  if (blen !== b.length - FrameOverhead) throw new MalformedFrameError();
  return b.subarray(17, b.length - 1);
}
