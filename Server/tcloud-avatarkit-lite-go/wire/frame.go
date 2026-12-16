package wire

import "encoding/binary"

// 二进制音频帧（协议 §6）：
//
//	偏移  0      1        2     3..4    5..8       9..12   13..16   17..17+blen-1   last
//	     0x28 | version | type | flags | stream_id | seq  | blen  |   PCM body    | 0x37
//	          └──────────────── 16B Head（大端）────────────────┘
//
// 注意 Head 内 version、type 各占 1 字节（协议 §6 表格）。
const (
	frameMagic   byte = 0x28
	frameTrailer byte = 0x37

	frameVersion   byte = 1
	frameTypeAudio byte = 2

	// FrameHeadLen 是 Head 长度。
	FrameHeadLen = 16
	// FrameOverhead 是魔数 + Head + 尾标的固定开销。
	FrameOverhead = 1 + FrameHeadLen + 1
	// MaxMessageSize 是协议规定的单条 WebSocket 消息上限（1 MiB），超出会被 1009 关闭。
	MaxMessageSize = 1 << 20
)

// FrameEncoder 生成上行音频帧。seq 自增仅为便于服务端排障，协议不解释它。
// FrameEncoder 不是并发安全的，由调用方串行使用。
type FrameEncoder struct{ seq uint32 }

// Encode 生成一帧完整消息，返回的切片由调用方持有。
func (e *FrameEncoder) Encode(pcm []byte) ([]byte, error) {
	if len(pcm) > MaxMessageSize-FrameOverhead {
		return nil, ErrFrameTooLarge
	}
	buf := make([]byte, FrameOverhead+len(pcm))
	buf[0] = frameMagic
	buf[1] = frameVersion
	buf[2] = frameTypeAudio
	// buf[3:5] flags = 0；buf[5:9] stream_id = 0（当前均不解释）
	binary.BigEndian.PutUint32(buf[9:13], e.seq)
	binary.BigEndian.PutUint32(buf[13:17], uint32(len(pcm)))
	copy(buf[17:], pcm)
	buf[len(buf)-1] = frameTrailer
	e.seq++
	return buf, nil
}

// DecodeFrame 解出 PCM。仅用于测试与回放（协议没有下行音频帧）。
// 校验：长度 ≥ 18、魔数、版本、尾标，以及 blen 与实际长度一致。
func DecodeFrame(b []byte) ([]byte, error) {
	if len(b) < FrameOverhead {
		return nil, ErrMalformedFrame
	}
	if b[0] != frameMagic || b[len(b)-1] != frameTrailer || b[1] != frameVersion {
		return nil, ErrMalformedFrame
	}
	if int(binary.BigEndian.Uint32(b[13:17])) != len(b)-FrameOverhead {
		return nil, ErrMalformedFrame
	}
	return b[17 : len(b)-1], nil
}
