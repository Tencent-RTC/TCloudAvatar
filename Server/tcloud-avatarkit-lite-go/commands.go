package avatarkit

import (
	"context"
	"errors"
	"time"

	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/internal/wsx"
	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/wire"
)

// 会话上的操作全部显式声明期望语义：从签名与文档就能看出「这个到底完成了没有」。

// ResetPose 复位数字人姿态，等待最终执行结果（最长 10s）。
// 返回 nil 表示复位已完成，与 Interrupt / Action 的「仅受理」语义不同。
func (s *Session) ResetPose(ctx context.Context) error {
	return s.modify(ctx, wire.ResetPoseCmd(""), resetPoseTimeout+resetPoseGrace)
}

// Interrupt 打断当前输出。只保证「已受理」，不保证输出已停止。
func (s *Session) Interrupt(ctx context.Context) error {
	return s.modify(ctx, wire.InterruptCmd(""), modifyTimeout)
}

// Action 驱动数字人做一段动作。只保证「已受理」，不保证动作完成；输出通道是动作（Outputs=["act"]）。
// 注意与协议公共参数 `Action`（固定为 CreateAvatarComponent）无关。
func (s *Session) Action(ctx context.Context, text string) error {
	return s.modify(ctx, wire.TextCmd("", text, wire.OutputAct), modifyTimeout)
}

// modify 发送一条 Type=21 并解释 Type=22。仅 StateLive 允许。
func (s *Session) modify(ctx context.Context, p wire.ModifyPayload, wait time.Duration) error {
	const phase = "modify"
	if err := p.Validate(); err != nil {
		// 文案由 wire 层的哨兵错误给出，避免这里再抄一份判定逻辑。
		e := s.errf(phase, CodeInvalidCommand, err.Error())
		e.cause = err
		return e
	}
	cs, err := s.liveConn(phase)
	if err != nil {
		return err
	}
	reqID := newRequestID(s.clk, "modify")
	p.RequestID = reqID

	env, err := s.call(ctx, cs, wire.TypeModify, reqID, p, wait, phase)
	if err != nil {
		return err
	}
	var ack wire.ModifyAckPayload
	if derr := env.DecodePayload(&ack); derr != nil {
		e := s.errf(phase, CodeMalformedEnvelope, "cannot decode Type=22 payload")
		e.ReqID = reqID
		return e
	}
	if ack.Error != nil {
		e := errorFromWire(phase, ack.Error, s.redact)
		e.TaskID, e.ConnID, e.ReqID = s.taskID, cs.id, reqID
		return e
	}
	return nil
}

// liveConn 返回当前可用连接；非 StateLive 时给出 CodeNotLive / CodeReconnecting。
func (s *Session) liveConn(phase string) (*connState, error) {
	if s.currentState() != StateLive || s.closing.Load() {
		return nil, s.notLiveError(phase)
	}
	cs := s.conn.Load()
	if cs == nil {
		return nil, s.notLiveError(phase)
	}
	return cs, nil
}

// SendAudio 发送上行音频：入参是原始 PCM（24kHz / 单声道 / s16le 小端）。
//
// SDK 不做重采样、不做编码，只负责按 960 字节（20ms）切分并加帧头。
// 背压语义是阻塞而不是丢帧：写队列满时最多阻塞 3s，之后返回 CodeBackpressure，
// 表示这段音频没有送出去，由调用方决定重试还是丢弃。
//
// 非 StateLive 返回 CodeNotLive；重连期间返回 CodeReconnecting（音频是实时数据，重连后补发无意义，
// 但调用方需要知道这段时间的音频没送出去）；单次数据超过 1 MiB 返回 CodeFrameTooLarge。
func (s *Session) SendAudio(p []byte) error {
	const phase = "transport"
	if len(p) == 0 {
		return nil
	}
	if len(p) > wire.MaxMessageSize-wire.FrameOverhead {
		return s.errf(phase, CodeFrameTooLarge, "audio exceeds 1 MiB")
	}
	if _, err := s.liveConn(phase); err != nil {
		return err
	}
	return s.sendFrames(p, phase)
}

// sendFrames 把 PCM 切片、编码并入队。真实音频与保活静音共用这条路径，
// 因此共享同一个帧序号与同一套节流逻辑。
func (s *Session) sendFrames(p []byte, phase string) error {
	s.audioMu.Lock()
	defer s.audioMu.Unlock()

	// 持锁后重新取连接：避免拿到重连前的旧连接。
	cs := s.conn.Load()
	if cs == nil || s.currentState() != StateLive {
		return s.notLiveError(phase)
	}
	for off := 0; off < len(p); off += s.cfg.audioChunkSize {
		end := min(off+s.cfg.audioChunkSize, len(p))
		frame, err := s.encoder.Encode(p[off:end])
		if err != nil {
			e := s.errf(phase, CodeFrameTooLarge, err.Error())
			e.cause = err
			return e
		}
		if err := cs.ws.Send(wsx.KindBinary, frame, writeTimeout); err != nil {
			if errors.Is(err, wsx.ErrQueueFull) {
				e := s.errf(phase, CodeBackpressure, "write queue full; audio not sent")
				e.cause = err
				return e
			}
			return s.sendError(err, phase, "")
		}
	}
	s.touchUplink()
	return nil
}
