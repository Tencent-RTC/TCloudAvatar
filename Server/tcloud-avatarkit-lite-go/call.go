package avatarkit

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/internal/wsx"
	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/wire"
)

// pendingCall 是一个等待回执的请求。ch 容量为 1，发送方永不阻塞。
type pendingCall struct {
	connID uint64
	ack    int // 期望的回执 Type
	ch     chan callResult
}

type callResult struct {
	env *wire.Envelope
	err error
}

// call 发送一条请求信令，并等待 Type = 请求 Type + 1 的回执。
//
// 协议对「信封不合法、Type 未实现」的请求不会有任何回复，所以每个请求都强制超时。
// 回执里的 Payload.Error 不在这里解释，由调用方按语义处理（Type=22 的语义因指令而异）。
func (s *Session) call(ctx context.Context, cs *connState, typ int, reqID string, payload any, wait time.Duration, phase string) (*wire.Envelope, error) {
	seq := s.seq.Add(1)
	raw, err := wire.NewEnvelope(cs.id, seq, typ, s.taskID, payload)
	if err != nil {
		e := s.errf(phase, CodeInvalidCommand, "marshal request: "+err.Error())
		e.ReqID = reqID
		return nil, e
	}

	pc := &pendingCall{connID: cs.id, ack: typ + 1, ch: make(chan callResult, 1)}
	s.pendingMu.Lock()
	s.pending[seq] = pc
	s.pendingMu.Unlock()
	defer s.dropPending(seq)

	if err := cs.ws.Send(wsx.KindText, raw, writeTimeout); err != nil {
		return nil, s.sendError(err, phase, reqID)
	}
	s.touchUplink() // 文本信令同样是有效业务帧

	select {
	case r := <-pc.ch:
		return r.env, r.err
	case <-ctx.Done():
		return nil, s.ctxError(ctx, phase, reqID)
	case <-s.done:
		e := s.errf(phase, CodeClosed, "session closed while waiting for reply")
		e.ReqID = reqID
		return nil, e
	case <-s.clk.After(wait):
		e := s.errf(phase, CodeTimeout, "timed out waiting for "+wire.NameOf(typ+1))
		e.ReqID = reqID
		return nil, e
	}
}

func (s *Session) ctxError(ctx context.Context, phase, reqID string) *Error {
	// 调用方主动取消与「等超时」是两件事：前者重试与否由调用方决定，SDK 不代劳。
	code, msg := CodeTimeout, "context done: "+ctx.Err().Error()
	if errors.Is(ctx.Err(), context.Canceled) {
		code, msg = CodeClosed, "aborted: context canceled"
	}
	e := newError(phase, code, msg, ctx.Err())
	e.TaskID, e.ReqID = s.taskID, reqID
	if cs := s.conn.Load(); cs != nil {
		e.ConnID = cs.id
	}
	return e
}

// sendError 把写队列错误映射为 *Error。
func (s *Session) sendError(err error, phase, reqID string) *Error {
	var e *Error
	switch {
	case errors.Is(err, wsx.ErrQueueFull):
		e = s.errf(phase, CodeBackpressure, "write queue full")
	case errors.Is(err, wsx.ErrClosed):
		// 连接已关闭：与 call() 的等待路径给同一个码，避免同一事实两种语义。
		e = s.errf(phase, CodeClosed, "connection closed")
	default:
		e = s.notLiveError(phase)
	}
	e.cause = err
	e.ReqID = reqID
	return e
}

// notLiveError 在连接不可用时给出最贴切的错误：重连中返回 CodeReconnecting，其余为 CodeNotLive。
func (s *Session) notLiveError(phase string) *Error {
	if s.reconnecting.Load() && !s.isTerminal() {
		return s.errf(phase, CodeReconnecting, "session is reconnecting")
	}
	return s.errf(phase, CodeNotLive, "session is not live (state="+s.currentState().String()+")")
}

func (s *Session) dropPending(seq uint64) {
	s.pendingMu.Lock()
	delete(s.pending, seq)
	s.pendingMu.Unlock()
}

// resolvePending 把回执交给等待者。找不到（已超时或已被 fail）则丢弃。
func (s *Session) resolvePending(env *wire.Envelope) {
	seq := uint64(env.SeqID)
	s.pendingMu.Lock()
	pc, ok := s.pending[seq]
	if ok && pc.ack == env.Type {
		delete(s.pending, seq)
	} else {
		ok = false
	}
	s.pendingMu.Unlock()
	if ok {
		pc.ch <- callResult{env: env}
	}
}

// failPendingFor 唤醒指定连接上所有等待回执的调用，防止它们一直挂到超时。
func (s *Session) failPendingFor(connID uint64, err error) {
	s.pendingMu.Lock()
	var hit []*pendingCall
	for seq, pc := range s.pending {
		if pc.connID == connID {
			hit = append(hit, pc)
			delete(s.pending, seq)
		}
	}
	s.pendingMu.Unlock()
	for _, pc := range hit {
		pc.ch <- callResult{err: err}
	}
}

// failPendingAll 在终态时唤醒全部等待者（failAllPending）。
func (s *Session) failPendingAll(err error) {
	s.pendingMu.Lock()
	hit := make([]*pendingCall, 0, len(s.pending))
	for seq, pc := range s.pending {
		hit = append(hit, pc)
		delete(s.pending, seq)
	}
	s.pendingMu.Unlock()
	for _, pc := range hit {
		pc.ch <- callResult{err: err}
	}
}

func (s *Session) touchUplink() { s.lastUplink.Store(s.clk.Now().UnixNano()) }

// ── 入站消息 ──────────────────────────────────────────────────

// onMessage 在读协程内同步调用，不得阻塞。
// 协议有三类「静默丢弃」：坏信封、ConnId 不匹配、未知 Type。SDK 同样不中断，只计数。
func (s *Session) onMessage(cs *connState, kind wsx.MsgKind, data []byte) {
	if kind != wsx.KindText {
		s.stats.nonText.Add(1)
		return
	}
	var env wire.Envelope
	if err := json.Unmarshal(data, &env); err != nil {
		s.stats.malformed.Add(1)
		return
	}
	if uint64(env.ConnID) != cs.id {
		s.stats.connIDMismatch.Add(1)
		return
	}
	spec, ok := wire.Lookup(env.Type)
	if !ok {
		s.stats.unknownType.Add(1)
		return
	}
	switch {
	case env.Type == wire.TypeSvrHangupTask:
		s.onSvrHangup(cs, &env)
	case env.Type == wire.TypeSvrCloseWs:
		s.onSvrCloseWs(cs, &env)
	case spec.AckOf != 0:
		// Live → Ending 在读协程收到 Type=32 的那一刻完成，而不是等 Close 协程被唤醒：
		// 服务端常在回执后立即关闭连接，若交给 Close 协程，终态路径可能抢先而丢掉 Ending 迁移。
		// 这里直接解 DeleteAckPayload 判断 Error，避免 PayloadIsError + DecodePayload 的重复解析。
		if env.Type == wire.TypeDeleteAck && s.closing.Load() {
			var ack wire.DeleteAckPayload
			if derr := env.DecodePayload(&ack); derr == nil && ack.Error == nil {
				if s.cas(StateLive, StateEnding) {
					s.emitState(StateEnding, nil, nil, false)
				}
			}
		}
		s.resolvePending(&env)
	default:
		s.stats.unknownType.Add(1) // 服务端不会下发请求类 Type
	}
}

// onSvrHangup 处理 Type=42：任务因非客户端原因结束，不重连，置终态。
func (s *Session) onSvrHangup(cs *connState, env *wire.Envelope) {
	if s.conn.Load() != cs {
		return
	}
	var p wire.SvrPushPayload
	_ = env.DecodePayload(&p)
	detail := s.redact(p.Detail)
	if p.Status == wire.StatusFailed {
		e := s.errf("transport", CodeUpstreamUnavailable, "task failed on server")
		e.Detail = detail
		s.terminate(StateFailed, e)
		return
	}
	e := s.errf("transport", CodeResourceNotFound, "task ended by server")
	e.Detail = detail
	s.terminate(StateEnded, e)
}

// onSvrCloseWs 处理 Type=44。它既是「连接被拒」的通知，也是任务状态的权威来源：
//   - 旧连接（已被新连接取代）上的 Type=44 直接忽略；
//   - Status=ended：任务关闭中，按任务结束处理；
//   - Status=on_live：任务仍在，服务端随后会关闭连接，由连接关闭路径触发重连。
func (s *Session) onSvrCloseWs(cs *connState, env *wire.Envelope) {
	if s.conn.Load() != cs {
		return
	}
	var p wire.SvrPushPayload
	_ = env.DecodePayload(&p)
	if p.Status == wire.StatusEnded {
		e := s.errf("transport", CodeResourceNotFound, "task ended (connection rejected)")
		e.Detail = s.redact(p.Detail)
		s.terminate(StateEnded, e)
	}
}
