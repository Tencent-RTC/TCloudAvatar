package avatarkit

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/internal/clock"
	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/internal/wsx"
	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/wire"
)

// 时序常量与连接行为（协议硬约束或其直接推论）。全部是 SDK 内部固定值，不接受外部配置：
// 它们描述的是「这条连接该怎么活下去」，不是业务语义；开放配置只会增加误用面。
const (
	handshakeTimeout = 5 * time.Second  // 协议硬约束，不可放宽
	initTimeout      = 35 * time.Second // 协议建议 ≥35s，服务端上限约 30s
	resetPoseTimeout = 10 * time.Second // 协议硬约束（服务端侧的最长等待）
	// resetPoseGrace 是客户端在 resetPoseTimeout 之外多等的余量：
	// 让服务端 10s 时回的 OperationTimeout 能被原样转达，而不是被本地超时抢先。
	resetPoseGrace = 2 * time.Second
	modifyTimeout  = 15 * time.Second
	deleteTimeout  = 10 * time.Second
	writeTimeout   = 3 * time.Second
	pongWait       = 20 * time.Second
	pingPeriod     = 10 * time.Second // 必须 < pongWait
	idleTimeout    = 20 * time.Second // 协议保活上限 30s，留出余量

	audioChunkSize  = 960 // 20ms @ 24kHz mono s16le
	writeQueueDepth = 64

	maxTaskIDLen = 128 // 协议未给具体值，保守限制
)

// reconnectPolicy 是重连策略。重连始终启用、不可关闭：
// 断线不代表任务结束，关掉重连等于把可恢复的瞬时故障升级为终态失败。
type reconnectPolicy struct {
	MaxAttempts int
	Window      time.Duration   // 从检测到断线开始计时，< 协议 30s
	Backoff     []time.Duration // 每次尝试前的等待
}

// sessionConfig 是纯内部结构，字段值全部固定。
type sessionConfig struct {
	idleTimeout        time.Duration
	reconnect          reconnectPolicy
	connectMaxAttempts int
	connectBackoff     []time.Duration
	audioChunkSize     int
	writeQueueDepth    int

	wsBaseURL string
	logger    *slog.Logger
}

func defaultSessionConfig(c *clientConfig) *sessionConfig {
	return &sessionConfig{
		idleTimeout:        idleTimeout,
		reconnect:          reconnectPolicy{MaxAttempts: 3, Window: 25 * time.Second, Backoff: []time.Duration{0, 500 * time.Millisecond, 2 * time.Second}},
		connectMaxAttempts: 2,
		connectBackoff:     []time.Duration{0, time.Second},
		audioChunkSize:     audioChunkSize,
		writeQueueDepth:    writeQueueDepth,
		wsBaseURL:          c.wsBaseURL,
		logger:             c.logger,
	}
}

// sessionIdentity 是 CreateAvatarSession 的 HTTP 子阶段产出，此后只读。
type sessionIdentity struct {
	taskID   string
	wsSess   string
	userSig  string
	userID   string
	rtcToken string // 仅用于脱敏，不落 Session 的可读字段
}

// connState 是一条 WS 连接及其 connid。
type connState struct {
	ws *wsx.Conn
	id uint64
}

// 内部计数器：本版本不提供指标注入点，调用方通过 Logger 与 Event 获取运行信息。
type counters struct {
	malformed, connIDMismatch, unknownType, nonText atomic.Uint64
	eventDropped, handlerPanic                      atomic.Uint64
	keepAliveInjected, keepAliveFailed              atomic.Uint64
}

// Session 代表一次数字人会话：协议里的「任务」+ 一条 WS 连接的状态机。
// 由 CreateAvatarSession 构造（StateIdle），由 Start 启动（StateLive）。
// 只能通过方法访问，不能直接构造字面量。
//
// 打印 *Session（%v / %+v）不会泄露凭证：wsSess / userSig 由 sensitiveString 承载。
type Session struct {
	// ── 任务身份（构造后只读）────────────────────────────────
	taskID    string
	wsSess    sensitiveString
	userSig   sensitiveString
	secrets   []sensitiveString // 用于 redactDetail：密钥 / userSig / wsSess / rtcToken
	sdkAppID  uint32
	userID    string
	createdAt time.Time

	cfg *sessionConfig
	clk clock.Clock

	// ── 连接运行期状态 ───────────────────────────────────────
	state        atomic.Uint32
	conn         atomic.Pointer[connState]
	reconnecting atomic.Bool
	closing      atomic.Bool
	connIDs      connIDGen

	seq       atomic.Uint64
	pendingMu sync.Mutex
	pending   map[uint64]*pendingCall

	audioMu    sync.Mutex // 串行化帧编码与入队，保证帧序
	encoder    wire.FrameEncoder
	lastUplink atomic.Int64 // UnixNano（来自 clk）

	handlersMu  sync.RWMutex
	handlers    map[EventType][]EventHandler
	evMu        sync.Mutex
	events      chan queuedEvent
	terminal    *queuedEvent // 终态事件：队列关闭后由 dispatcher 投递，永不丢弃
	evClosed    bool
	dispatching bool

	lifeCtx    context.Context // terminate 时取消：打断一切进行中的建连与等待
	lifeCancel context.CancelFunc
	done       chan struct{} // 内部：唤醒 Close 等待者与后台 goroutine（不公开）
	termOnce   sync.Once
	bgOnce     sync.Once

	stats counters
}

func newSession(cc *clientConfig, id sessionIdentity) *Session {
	s := &Session{
		taskID:    id.taskID,
		wsSess:    newSensitive(id.wsSess),
		userSig:   newSensitive(id.userSig),
		sdkAppID:  cc.sdkAppID,
		userID:    id.userID,
		createdAt: cc.clock.Now(),
		cfg:       defaultSessionConfig(cc),
		clk:       cc.clock,
		pending:   make(map[uint64]*pendingCall),
		handlers:  make(map[EventType][]EventHandler),
		events:    make(chan queuedEvent, eventQueueDepth),
		done:      make(chan struct{}),
	}
	s.secrets = []sensitiveString{
		newSensitive(cc.secretKey.value()), s.userSig, s.wsSess, newSensitive(id.rtcToken),
	}
	s.lifeCtx, s.lifeCancel = context.WithCancel(context.Background())
	s.state.Store(uint32(StateIdle))
	return s
}

// currentState 是内部单值读取（直接读 atomic），不经任何锁。
func (s *Session) currentState() State { return State(s.state.Load()) }

func (s *Session) setState(st State) { s.state.Store(uint32(st)) }

func (s *Session) isTerminal() bool { return s.currentState().IsTerminal() }

func (s *Session) cas(from, to State) bool {
	return s.state.CompareAndSwap(uint32(from), uint32(to))
}

// redact 对服务端回显的文本做脱敏：包含任一敏感串则整条替换。
func (s *Session) redact(str string) string {
	vals := make([]string, 0, len(s.secrets))
	for _, x := range s.secrets {
		vals = append(vals, x.value())
	}
	return redactDetail(str, vals...)
}

// errf 构造带任务上下文的 *Error，处置建议按 Code 查表。
func (s *Session) errf(phase string, code Code, msg string) *Error {
	e := newError(phase, code, msg, nil)
	e.TaskID = s.taskID
	if cs := s.conn.Load(); cs != nil {
		e.ConnID = cs.id
	}
	return e
}

// mergeCtx 返回一个同时受 parent 与会话生命周期（terminate）约束的 ctx。
func (s *Session) mergeCtx(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(parent)
	stop := context.AfterFunc(s.lifeCtx, cancel)
	return ctx, func() { stop(); cancel() }
}

// sleep 通过 Clock 等待 d；返回 false 表示被 ctx 打断。
func (s *Session) sleep(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	select {
	case <-s.clk.After(d):
		return true
	case <-ctx.Done():
		return false
	}
}

// ── Start ────────────────────────────────────────────────────

// Start 启动会话：建 WebSocket 连接并完成 Type=5/6 初始化。
//
// 仅允许从 StateIdle 调用。成功时进入 StateLive，并同步推送一条 EventStateChanged
// （State=StateLive，LiveInfo 非空，托管 RTC 时含进房凭证）；Start 返回时该事件已被处理。
//
// 失败返回 *Error（Phase = "handshake" / "init"），*Session 仍然有效且回到 StateIdle：
// 可以再次 Start，或调用 Close(ctx) 放弃任务。握手 502/503 与 InitTimeout 会内部固定重试 2 次。
//
// 已在 StateLive 时调用幂等返回 nil。另一个 goroutine 正在启动/重连时返回 CodeStarting
// （Retry=DispBackoff）：不是配置错误，稍后重试或等事件即可。其余状态返回 CodeNotLive。
func (s *Session) Start(ctx context.Context) error {
	if !s.cas(StateIdle, StateStarting) {
		switch s.currentState() {
		case StateLive:
			return nil
		case StateStarting, StateInitializing:
			// 别人正在跑同一条启动/重连路径：既不是幂等成功，也不是参数错误。
			return s.errf("handshake", CodeStarting, "session start already in progress")
		}
		return s.errf("handshake", CodeNotLive, "Start requires StateIdle, current state is "+s.currentState().String())
	}
	s.emitState(StateStarting, nil, nil, false)

	ctx, cancel := s.mergeCtx(ctx)
	defer cancel()

	var last error
	for attempt := 0; attempt < s.cfg.connectMaxAttempts; attempt++ {
		if attempt > 0 {
			b := s.cfg.connectBackoff
			if !s.sleep(ctx, b[min(attempt, len(b)-1)]) {
				break
			}
		}
		cs, ack, err := s.connectOnce(ctx)
		if err == nil {
			return s.finishLive(cs, ack, false)
		}
		last = err
		if s.isTerminal() || !retryableStart(err) {
			break
		}
	}
	if last == nil {
		last = s.errf("handshake", CodeTimeout, "start aborted")
	}
	// 首次启动失败回到 Idle 而不是终态：任务仍在服务端 connecting，调用方可再 Start 或 Close。
	if s.cas(StateStarting, StateIdle) || s.cas(StateInitializing, StateIdle) {
		s.emitState(StateIdle, nil, nil, false)
	}
	return last
}

// retryableStart：仅握手 502/503 与 InitTimeout 值得在 Start 内重试，
// 其余（400/401、UpstreamUnavailable、ResourceUnavailable）判定为需要重建任务。
//
// 额外把「200 且响应体是 HTTP 业务层错误」算作可重试：WebSocket 握手合法的结果只有
// 101/400/401/502/503，返回 200 说明请求被网关/负载均衡路由到了 HTTP 处理器
// （body 为 {"Error":{"Code":"UnsupportedOperation"}}）。这是服务端路由问题，
// 换个连接通常就正常，属于典型 backoff 场景。
func retryableStart(err error) bool {
	e := asError(err)
	if e == nil {
		return false
	}
	if e.HTTPStatus == 502 || e.HTTPStatus == 503 || e.Code == CodeInitTimeout {
		return true
	}
	return e.HTTPStatus == 200 && isHTTPLayerHandshake(e.Detail)
}

// isHTTPLayerHandshake 判断 200 响应体是否来自 HTTP 业务层而非 WS 处理器。
func isHTTPLayerHandshake(detail string) bool {
	d := strings.ToLower(detail)
	return strings.Contains(d, "unsupportedoperation") || strings.Contains(d, "http method unsupported")
}

// connectOnce 是内部实现：单次 dial → Type=5 → 等 Type=6。
// 由 Start（首次启动，含固定次数重试）与重连协程共用。
// 失败时连接已被丢弃，调用方只需决定是否重试。
func (s *Session) connectOnce(ctx context.Context) (*connState, *wire.InitAckPayload, error) {
	connID := s.connIDs.Next(s.clk.Now())
	rawURL, err := s.wsURL(connID)
	if err != nil {
		return nil, nil, err
	}

	ws, err := wsx.Dial(ctx, wsx.DialConfig{URL: rawURL, HandshakeTimeout: handshakeTimeout}, wsx.Options{
		WriteTimeout: writeTimeout,
		PongWait:     pongWait,
		PingPeriod:   pingPeriod,
		QueueDepth:   s.cfg.writeQueueDepth,
		Clock:        s.clk,
	})
	if err != nil {
		return nil, nil, s.dialError(ctx, err, rawURL, connID)
	}

	cs := &connState{ws: ws, id: connID}
	if !s.cas(StateStarting, StateInitializing) {
		ws.Close()
		return nil, nil, s.errf("handshake", CodeClosed, "session closed while connecting")
	}
	s.conn.Store(cs)
	ws.Start(func(k wsx.MsgKind, data []byte) { s.onMessage(cs, k, data) })
	go s.watchConn(cs)
	s.cfg.logger.Debug("avatarkit: ws connected", "task_id", s.taskID, "conn_id", connID, "url", redactURL(rawURL))
	s.emitState(StateInitializing, nil, nil, false)

	// 失败时丢弃连接并回到 Starting，让调用方（Start 重试 / 重连循环）可以继续下一次尝试。
	fail := func(e error) (*connState, *wire.InitAckPayload, error) {
		s.discardConn(cs)
		s.cas(StateInitializing, StateStarting)
		return nil, nil, e
	}

	reqID := newRequestID(s.clk, "init")
	env, err := s.call(ctx, cs, wire.TypeConnInit, reqID, wire.ConnInitPayload{RequestID: reqID}, initTimeout, "init")
	if err != nil {
		return fail(err)
	}
	var ack wire.InitAckPayload
	if derr := env.DecodePayload(&ack); derr != nil {
		e := s.errf("init", CodeMalformedEnvelope, "cannot decode Type=6 payload")
		e.ReqID = reqID
		return fail(e)
	}
	if ack.Error != nil {
		e := errorFromWire("init", ack.Error, s.redact)
		e.TaskID, e.ConnID, e.ReqID = s.taskID, connID, reqID
		return fail(e)
	}
	if ack.Status != wire.StatusOnLive {
		e := s.errf("init", CodeUpstreamUnavailable, "unexpected task status "+string(ack.Status))
		e.ReqID = reqID
		return fail(e)
	}
	return cs, &ack, nil
}

// finishLive 把会话推进到 StateLive。首次启动时同步推送携带 LiveInfo 的事件；
// 重连成功时 LiveInfo 为 nil（托管 RTC 房间由服务端在首次 Type=6 分配，重连不会换房间）。
func (s *Session) finishLive(cs *connState, ack *wire.InitAckPayload, reconnected bool) error {
	if !s.cas(StateInitializing, StateLive) {
		s.discardConn(cs)
		return s.errf("init", CodeClosed, "session closed while starting")
	}
	s.lastUplink.Store(s.clk.Now().UnixNano())

	var li *LiveInfo
	if !reconnected {
		li = liveInfoFromAck(ack)
	}
	s.reconnecting.Store(false)
	s.bgOnce.Do(func() { go s.keepAliveLoop() })

	s.emitState(StateLive, nil, li, !reconnected)
	if reconnected {
		s.emit(Event{Type: EventReconnected, ConnID: cs.id}, emitOpts{})
	}

	// 连接可能在「收到 Type=6」与「进入 Live」之间就断了，而此时 watcher 会因状态非 Live 而忽略它。
	select {
	case <-cs.ws.Done():
		go s.onConnLost(cs)
	default:
	}
	return nil
}

func (s *Session) discardConn(cs *connState) {
	s.conn.CompareAndSwap(cs, nil)
	cs.ws.Close()
}

// wsURL 组装 WS 建连 URL。协议只接受 6 个 query 参数，缺一不可、多一个即 400。
func (s *Session) wsURL(connID uint64) (string, error) {
	if connID == 0 {
		return "", s.errf("handshake", CodeInvalidRequest, "connid must be a positive integer")
	}
	vals := map[string]string{
		"connid":   strconv.FormatUint(connID, 10),
		"sdkappid": strconv.FormatUint(uint64(s.sdkAppID), 10),
		"userid":   s.userID,
		"taskid":   s.taskID,
		"sess":     s.wsSess.value(),
		"usersig":  s.userSig.value(),
	}
	q := url.Values{}
	for k, v := range vals {
		if v == "" {
			return "", s.errf("handshake", CodeInvalidRequest, "missing ws query parameter: "+k)
		}
		q.Set(k, v)
	}
	if len(s.taskID) > maxTaskIDLen {
		return "", s.errf("handshake", CodeInvalidRequest, "taskid too long")
	}
	u, err := url.Parse(s.cfg.wsBaseURL)
	if err != nil {
		return "", s.errf("handshake", CodeInvalidRequest, "invalid ws base url")
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// dialError 把建连失败映射为 *Error。错误文本里可能含完整 URL（含凭证），一律脱敏。
func (s *Session) dialError(ctx context.Context, err error, rawURL string, connID uint64) *Error {
	var he *wsx.HandshakeError
	status := 0
	if errors.As(err, &he) {
		status = he.Status
	}
	msg := scrub(err.Error(), rawURL)
	msg = s.redact(msg)
	safe := errors.New(msg) // 不保留原始 error：它的文本可能含 URL

	e := &Error{Phase: "handshake", HTTPStatus: status, TaskID: s.taskID, ConnID: connID, cause: safe}
	if he != nil && he.Body != "" {
		// 保留服务端原话（已脱敏）：非 101 的响应里通常只有它能说明原因。
		e.Detail = s.redact(fmt.Sprintf("status=%d body=%s", status, he.Body))
	}
	switch {
	case s.lifeCtx.Err() != nil:
		e.Code, e.Message, e.Retry = CodeClosed, "session closed while connecting", DispFatal
	case errors.Is(ctx.Err(), context.Canceled):
		// 调用方主动取消：不是超时，重试与否由调用方自己决定，SDK 不替它判断。
		e.Code, e.Message, e.Retry = CodeClosed, "connect aborted: context canceled", DispFatal
		e.cause = ctx.Err()
	case ctx.Err() != nil:
		e.Code, e.Message, e.Retry = CodeTimeout, "connect aborted: "+ctx.Err().Error(), DispRetry
		e.cause = ctx.Err()
	case status == 400:
		e.Code, e.Message, e.Retry = CodeTransport, "handshake rejected: bad request", DispFatal
	case status == 401:
		e.Code, e.Message, e.Retry = CodeTransport, "handshake rejected: session ticket invalid", DispRecreate
	case status == 200:
		// 200 不是合法的握手结果：请求被路由到了 HTTP 业务层（见 retryableStart 注释）。
		e.Code, e.Message, e.Retry = CodeTransport, "handshake not upgraded (HTTP 200): 请求被路由到 HTTP 处理器", DispBackoff
	case status != 0:
		e.Code, e.Message, e.Retry = CodeTransport, "handshake rejected by server", DispBackoff
	default:
		e.Code, e.Message, e.Retry = CodeTransport, "dial failed: "+msg, DispBackoff
	}
	return e
}

func scrub(msg, rawURL string) string {
	if rawURL == "" {
		return msg
	}
	return strings.ReplaceAll(msg, rawURL, redactURL(rawURL))
}

// isConnLayerFailure 判断错误是否只说明「此刻没有可用连接」，而不是服务端拒绝或超时。
// 这类错误的共同点是：换一条连接/重连完成后再试可能成功，但 Close 场景下调用方已无法补救。
func isConnLayerFailure(c Code) bool {
	switch c {
	case CodeNotLive, CodeReconnecting, CodeClosed, CodeTransport, CodePongTimeout, CodeBackpressure:
		return true
	}
	return false
}

// ── Close / terminate ────────────────────────────────────────

// Close 是唯一的关闭接口，幂等，按当前状态自动选择路径：
//
//   - StateLive：发 Type=31 等 Type=32，再等服务端关闭连接（最多 10s 或 ctx 取消）。
//     返回 nil 只代表「删除已受理」：ending 不是终态，不代表计费已停止，终态以事件为准。
//   - StateEnding / StateEnded / StateFailed：等本地终态后返回 nil。StateEnding 说明另一个
//     Close 已发出 Type=31，这里必须等它把会话推进到终态，否则「返回后必为终态」不成立。
//   - 其它状态（Idle / Starting / Initializing / 重连中）：降级为本地关闭，不发 Type=31，
//     任务由服务端按超时回收。
//
// 无论走哪条路径，**返回后会话一定处于终态**（StateEnded 或 StateFailed）：Close 是唯一的关闭接口，
// 它必须保证本地连接与 goroutine 一定被释放。因此非 nil 的返回值不表示「资源还占着」，而是表示
// 「这次没能优雅结束」——任务可能仍在服务端运行，由服务端按超时回收；原因同时出现在终态事件的 Err 里。
//
// 唯一例外是 ctx 在终结完成前取消：等待被提前打断，返回值不报告这一点，可由事件流判断。
//
// 降级是自动的：调用方不必判断「现在还能不能优雅结束」。代价是耗时不确定（0 ~ 10s），可用 ctx 收紧。
func (s *Session) Close(ctx context.Context) error {
	switch s.currentState() {
	case StateEnded, StateFailed:
		return nil
	case StateEnding:
		s.awaitTerminal(ctx)
		return nil
	case StateLive:
		return s.closeLive(ctx)
	default:
		s.terminate(StateEnded, nil)
		return nil
	}
}

// awaitTerminal 等待本地进入终态；ctx 取消时提前返回。
func (s *Session) awaitTerminal(ctx context.Context) {
	select {
	case <-s.done:
	case <-ctx.Done():
	}
}

func (s *Session) closeLive(ctx context.Context) error {
	if !s.closing.CompareAndSwap(false, true) {
		// 已有另一个 Close 在跑：终结由它负责，这里必须等它完成再返回。
		// 直接返回 nil 会让调用方以为「已终态」而提前释放上层资源。
		s.awaitTerminal(ctx)
		return nil
	}
	cs := s.conn.Load()
	if cs == nil {
		s.terminate(StateEnded, nil)
		return nil
	}

	// 重连中：当前没有可用连接，Type=31 发不出去，直接降级为本地关闭（不发请求、不报错）。
	if s.reconnecting.Load() {
		s.cfg.logger.Debug("avatarkit: close during reconnect, degrade to local close", "task_id", s.taskID)
		s.terminate(StateEnded, nil)
		return nil
	}

	reqID := newRequestID(s.clk, "delete")
	env, err := s.call(ctx, cs, wire.TypeDelete, reqID, wire.DeletePayload{RequestID: reqID}, deleteTimeout, "delete")
	if err == nil {
		var ack wire.DeleteAckPayload
		if derr := env.DecodePayload(&ack); derr != nil {
			err = s.errf("delete", CodeMalformedEnvelope, "cannot decode Type=32 payload")
		} else if ack.Error != nil {
			err = errorFromWire("delete", ack.Error, s.redact)
		}
	}
	if err != nil {
		if s.isTerminal() {
			return nil
		}
		if e := asError(err); e != nil && (e.Code == CodeResourceNotFound || e.Code == CodeResourceUnavailable) {
			// 任务已不存在：可预期，不必按失败处理。
			s.terminate(StateEnded, nil)
			return nil
		}
		// 优雅路径失败（等不到 Type=32、ctx 收紧、连接不可用、服务端拒绝）：降级为本地关闭。
		// Close 必须保证本地资源一定被释放——否则调用方在「删除未被受理」时既拿不回资源、
		// 也没有第二个关闭接口可用。
		//
		// 连接层失败（连接已断 / 正在重连 / 尚未 Live）不返回错误：这类失败调用方也无法补救，
		// 且与「重连中调 Close」表现为同一件事，两者不应给出不同的返回值。
		// 服务端明确拒绝、超时等业务层失败仍然报到返回值与终态事件里，因为它们值得排障。
		if e := asError(err); e != nil && isConnLayerFailure(e.Code) {
			s.cfg.logger.Debug("avatarkit: close degrade to local close",
				"task_id", s.taskID, "code", string(e.Code))
			s.terminate(StateEnded, nil)
			return nil
		}
		s.terminate(StateEnded, err)
		return err
	}

	if s.cas(StateLive, StateEnding) {
		s.emitState(StateEnding, nil, nil, false)
	}
	select {
	case <-s.done:
	case <-ctx.Done():
	case <-s.clk.After(deleteTimeout):
	}
	if !s.isTerminal() {
		// 服务端已受理删除、会在后台结束；本地不再等待，释放连接与 goroutine。
		s.terminate(StateEnded, nil)
	}
	return nil
}

// terminate 是唯一的终结入口，幂等。终态事件在 termOnce 内投递，永不丢弃。
func (s *Session) terminate(state State, err error) {
	s.termOnce.Do(func() {
		s.setState(state)
		s.lifeCancel()

		// 先投递终态事件：事件里的 ConnID 取自当前连接（emit 内读取），
		// 因此必须在 Swap(nil) 之前完成，否则终态事件会丢掉连接序号。
		s.emitState(state, err, nil, false)

		cs := s.conn.Swap(nil)
		if cs != nil {
			cs.ws.Close()
		}
		close(s.done)

		cause := err
		if cause == nil {
			cause = s.errf("transport", CodeClosed, "session closed")
		}
		s.failPendingAll(cause)
		s.cfg.logger.Debug("avatarkit: session terminated", "task_id", s.taskID, "state", state.String())
	})
}
