package avatarkit

import (
	"strconv"
	"time"

	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/wire"
)

// EventType 是事件类型。
type EventType uint8

const (
	EventStateChanged EventType = iota // 状态迁移；终态时 Event.Err 为 *Error
	EventReconnecting                  // 断线重连开始（窗口内）
	EventReconnected                   // 重连成功，重新进入 StateLive
	EventWarning                       // 非致命告警（背压、保活注入失败等），队列拥塞时可能被丢弃
)

func (t EventType) String() string {
	switch t {
	case EventStateChanged:
		return "state_changed"
	case EventReconnecting:
		return "reconnecting"
	case EventReconnected:
		return "reconnected"
	case EventWarning:
		return "warning"
	default:
		return "unknown"
	}
}

// Event 是 SDK 推送给调用方的会话事件。
type Event struct {
	Type     EventType
	State    State     // EventStateChanged 时有效
	Err      error     // 终态原因或非致命告警（*Error），否则 nil
	LiveInfo *LiveInfo // 仅「首次进入 StateLive」时非 nil；重连后的 StateLive 为 nil
	TaskID   string
	ConnID   uint64 // 当前连接序号，每次重连递增；不要当稳定标识使用
	Detail   string // 服务端 Detail / 结束原因（已脱敏）
	At       time.Time
}

// EventHandler 是事件回调。它在 SDK 独立的分发协程中串行执行，不要在其中长时间阻塞。
type EventHandler func(Event)

// LiveInfo 是 Type=6 回执的初始化结果，只经 Event.LiveInfo 下发，不是任何方法的返回值。
type LiveInfo struct {
	ExpireTime time.Time      // 任务到期时间；零值表示不限时长
	RTC        *HostedRtcInfo // 托管 RTC 才有；自有 RTC 时为 nil
}

// HostedRtcInfo 是托管 RTC 的进房凭证（含 APP 端进房所需的 5 个字段）。
// Token 是可验证凭证，不得写入日志。
type HostedRtcInfo struct {
	AppId         string
	RoomId        string
	UserId        string
	Token         string
	TokenExpireAt time.Time
}

// liveInfoFromAck 把线上类型转换为公开类型（秒 → time.Time）。
func liveInfoFromAck(p *wire.InitAckPayload) *LiveInfo {
	li := &LiveInfo{}
	if p.ExpireTime > 0 {
		li.ExpireTime = time.Unix(int64(p.ExpireTime), 0)
	}
	if r := p.RTC; r != nil {
		h := &HostedRtcInfo{AppId: r.AppId, RoomId: r.RoomId, UserId: r.UserId, Token: r.Token}
		if sec, err := strconv.ParseInt(r.TokenExpireAt, 10, 64); err == nil && sec > 0 {
			h.TokenExpireAt = time.Unix(sec, 0)
		}
		li.RTC = h
	}
	return li
}

// ── 分发 ──────────────────────────────────────────────────────

const (
	eventQueueDepth = 256
	// 非终态事件在队列持续满时最多阻塞这么久，之后丢弃，避免被卡死的 handler 拖住读循环。
	eventBlockLimit = 5 * time.Second
	// 同步事件（首次 StateLive）等待 handler 处理完的上限，防止在 handler 内调用 Start 时死锁。
	eventAckLimit = 5 * time.Second
)

type queuedEvent struct {
	ev  Event
	ack chan struct{}
}

type emitOpts struct {
	droppable bool // 队列满时允许丢弃（仅 EventWarning）
	terminal  bool // 终态：永不丢弃，投递后关闭队列
	wait      bool // 等 handler 处理完再返回
}

// On 注册事件监听。同一事件可注册多个 handler，按注册顺序串行调用。
//
// 建议在 CreateAvatarSession 之后、Start 之前注册，以免漏掉首次状态迁移与进房信息。
// 这是获取 TaskID / ConnID 的唯一途径：事件里带这两个字段，不提供 Getter。
// 不提供反注册：Session 生命周期有界，handler 随 *Session 一起释放。
func (s *Session) On(event EventType, handler EventHandler) {
	if handler == nil {
		return
	}
	s.handlersMu.Lock()
	defer s.handlersMu.Unlock()
	s.handlers[event] = append(s.handlers[event], handler)
}

// emit 把事件投入有界队列，由独立 dispatcher 协程串行调用 handler：
// 用户回调永远不会阻塞读循环，也不会持有 SDK 内部任何锁。
func (s *Session) emit(ev Event, o emitOpts) {
	ev.TaskID = s.taskID
	if ev.ConnID == 0 {
		if cs := s.conn.Load(); cs != nil {
			ev.ConnID = cs.id
		}
	}
	ev.At = s.clk.Now()

	s.evMu.Lock()
	if s.evClosed {
		s.evMu.Unlock()
		return
	}
	if !s.dispatching {
		s.dispatching = true
		go s.runDispatcher()
	}
	q := queuedEvent{ev: ev}
	if o.wait {
		q.ack = make(chan struct{})
	}
	switch {
	case o.terminal:
		// 终态必达，且永不丢弃；随后关闭队列，dispatcher 排空后退出。
		//
		// 不能把终态事件直接塞进队列：队列满说明 dispatcher 正卡在某个 handler 里，
		// 阻塞会死锁（那个 handler 可能同步调用了 Close → terminate → 这里），
		// 而后台协程「等队列腾出位置再投递」在 handler 永不返回时会永久泄漏。
		// 因此终态事件单独存放，队列只管关闭；dispatcher 排空既有事件后再投递它，
		// 顺序仍是「已入队事件 → 终态事件」，且投递路径上没有任何阻塞点。
		s.evClosed = true
		s.terminal = &q
		close(s.events)
	case o.droppable:
		select {
		case s.events <- q:
		default:
			s.stats.eventDropped.Add(1)
		}
	default:
		select {
		case s.events <- q:
		case <-time.After(eventBlockLimit):
			s.stats.eventDropped.Add(1)
			s.cfg.logger.Warn("avatarkit: event dropped, dispatcher stalled", "type", ev.Type.String(), "task_id", s.taskID)
			q.ack = nil
		}
	}
	s.evMu.Unlock()

	if q.ack != nil {
		select {
		case <-q.ack:
		case <-time.After(eventAckLimit):
		}
	}
}

func (s *Session) runDispatcher() {
	for q := range s.events {
		s.dispatch(q)
	}
	// 队列关闭后投递终态事件。读 s.terminal 也走 evMu：不依赖「close 之后的接收」
	// 这条隐式同步，让「谁在什么时候写」在代码里一眼可见。
	s.evMu.Lock()
	t := s.terminal
	s.evMu.Unlock()
	if t != nil {
		s.dispatch(*t)
	}
}

func (s *Session) dispatch(q queuedEvent) {
	s.handlersMu.RLock()
	hs := append([]EventHandler(nil), s.handlers[q.ev.Type]...)
	s.handlersMu.RUnlock()
	for _, h := range hs {
		s.callHandler(h, q.ev)
	}
	if q.ack != nil {
		close(q.ack)
	}
}

// callHandler 单独 recover：一个 handler panic 不能中断 SDK，也不影响后续 handler。
func (s *Session) callHandler(h EventHandler, ev Event) {
	defer func() {
		if r := recover(); r != nil {
			s.stats.handlerPanic.Add(1)
			s.cfg.logger.Error("avatarkit: event handler panic", "type", ev.Type.String(), "task_id", s.taskID, "panic", r)
		}
	}()
	h(ev)
}

func (s *Session) emitState(st State, err error, li *LiveInfo, wait bool) {
	e := Event{Type: EventStateChanged, State: st, Err: err, LiveInfo: li}
	if ae := asError(err); ae != nil {
		e.Detail = ae.Detail
	}
	s.emit(e, emitOpts{terminal: st.IsTerminal(), wait: wait})
}

func (s *Session) warn(err error) {
	s.emit(Event{Type: EventWarning, Err: err}, emitOpts{droppable: true})
}
