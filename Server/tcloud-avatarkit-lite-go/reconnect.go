package avatarkit

import (
	"context"
	"errors"

	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/internal/wsx"
)

// watchConn 在连接终止时唤醒该连接上所有等待回执的调用（防止它们一直挂到超时），
// 然后交给 onConnLost 决策。
func (s *Session) watchConn(cs *connState) {
	select {
	case <-cs.ws.Done():
	case <-s.done:
		return
	}
	s.failPendingFor(cs.id, s.transportError(cs, cs.ws.Err()))
	s.onConnLost(cs)
}

// transportError 把连接终止原因映射为 *Error（Phase = "transport"）。
func (s *Session) transportError(cs *connState, err error) *Error {
	e := s.errf("transport", CodeTransport, "connection lost")
	e.ConnID = cs.id
	e.cause = err
	switch {
	case errors.Is(err, wsx.ErrPongTimeout):
		e.Code, e.Message = CodePongTimeout, "no data within pong wait; connection presumed dead"
	case errors.Is(err, wsx.ErrLocalClose):
		e.Code, e.Message = CodeClosed, "connection closed locally"
	}
	if code, reason, ok := wsx.CloseInfo(err); ok {
		e.CloseCode, e.CloseReason = code, s.redact(reason)
		if code == 1009 {
			e.Code = CodeFrameTooLarge
		}
	}
	if errors.Is(err, wsx.ErrMessageTooLarge) {
		e.Code, e.Message = CodeFrameTooLarge, "inbound message exceeded 1 MiB; connection closed"
	}
	e.Retry = dispositionOf(e.Code)
	return e
}

// onConnLost 在连接终止后决定「重连还是终结」。决策完全由事件类型驱动（协议 §7.2）：
//
//	close 1000 closed by business  → 不重连，任务已结束
//	close 1000 superseded          → 不重连，已有新连接
//	close 1000 connid stale        → 重连（此前的 Type=44 若为 ended 已终结任务）
//	close 1009 / 1011 / 读写超时 / 网络错误 → 重连（窗口内）
//
// 只对当前连接生效；旧连接（已被新连接取代）的终止被忽略。
func (s *Session) onConnLost(cs *connState) {
	if s.conn.Load() != cs {
		return
	}
	switch st := s.currentState(); {
	case st.IsTerminal():
		return
	case st == StateEnding:
		s.terminate(StateEnded, nil) // 优雅结束：服务端关闭连接即终态
		return
	case st != StateLive:
		return // Start / 重连进行中，由其自身的 call 失败路径处理
	}
	if s.closing.Load() {
		s.terminate(StateEnded, nil)
		return
	}

	err := cs.ws.Err()
	if errors.Is(err, wsx.ErrLocalClose) {
		return
	}
	if code, reason, ok := wsx.CloseInfo(err); ok && code == 1000 {
		switch reason {
		case "closed by business":
			e := s.errf("transport", CodeResourceNotFound, "task closed by server")
			e.CloseCode, e.CloseReason = code, reason
			s.terminate(StateEnded, e)
			return
		case "superseded":
			e := s.errf("transport", CodeConnIDStale, "connection superseded by a newer one")
			e.CloseCode, e.CloseReason = code, reason
			s.terminate(StateEnded, e)
			return
		}
	}
	s.reconnect(cs, err)
}

// reconnect 在窗口内用更大的 connid 重新建连并重新初始化（Type=5），复用 connectOnce。
//
// 两条硬规则：
//  1. 不自动重放未确认的指令：断线前未收到回执的 Modify / Delete，服务端执行状态未知，
//     重放可能造成「同一句话播两遍」。它们会以错误返回给各自的调用方，由调用方决定是否重新下发。
//  2. 重连期间 SendAudio 返回 CodeReconnecting，而不是静默丢弃。
func (s *Session) reconnect(lost *connState, cause error) {
	if !s.reconnecting.CompareAndSwap(false, true) {
		return
	}
	if !s.cas(StateLive, StateStarting) {
		s.reconnecting.Store(false)
		return
	}
	pol := s.cfg.reconnect
	start := s.clk.Now()
	s.emit(Event{Type: EventReconnecting, ConnID: lost.id, Err: s.transportError(lost, cause)}, emitOpts{})
	s.emitState(StateStarting, nil, nil, false)

	ctx, cancel := s.mergeCtx(context.Background())
	defer cancel()

	var last error = s.transportError(lost, cause)
	for attempt := 0; attempt < pol.MaxAttempts; attempt++ {
		if attempt > 0 || len(pol.Backoff) > 0 {
			if !s.sleep(ctx, pol.Backoff[min(attempt, len(pol.Backoff)-1)]) {
				break
			}
		}
		if s.isTerminal() {
			return
		}
		remaining := pol.Window - s.clk.Now().Sub(start)
		if remaining <= 0 {
			break
		}

		// 单次尝试受重连窗口约束。
		actx, acancel := context.WithCancel(ctx)
		stop := make(chan struct{})
		go func() {
			select {
			case <-s.clk.After(remaining):
				acancel()
			case <-stop:
			case <-actx.Done():
			}
		}()
		cs, ack, err := s.connectOnce(actx)
		close(stop)
		acancel()

		if err == nil {
			// LiveInfo 直接丢弃：托管 RTC 房间由服务端在首次 Type=6 分配，重连不会换房间。
			_ = s.finishLive(cs, ack, true)
			return
		}
		last = err
		if s.isTerminal() {
			return
		}
		if e := asError(err); e != nil && taskGone(e) {
			// UpstreamUnavailable / ResourceUnavailable：任务已不可用，重连没有意义。
			s.terminate(StateEnded, e)
			return
		}
		if e := asError(err); e != nil && !retryableReconnect(e) {
			break
		}
	}

	e := s.errf("transport", CodeTransport, "reconnect attempts exhausted")
	e.Retry = DispRecreate
	e.cause = last
	if le := asError(last); le != nil {
		e.Detail = le.Error()
	}
	s.terminate(StateFailed, e)
}

func taskGone(e *Error) bool {
	return e.Code == CodeUpstreamUnavailable || e.Code == CodeResourceUnavailable || e.Code == CodeResourceNotFound
}

// retryableReconnect：握手 400/401 说明请求本身有问题或票据失效，重试无意义。
func retryableReconnect(e *Error) bool {
	return e.HTTPStatus != 400 && e.HTTPStatus != 401
}
