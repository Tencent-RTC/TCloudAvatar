// Package wsx 是 L2 传输层：对 gorilla/websocket 的轻量包装。
//
// 它只管连接本身：建连、单写协程、读循环、ping/pong、deadline、关闭，
// 不认识任务、状态或信令语义。
package wsx

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/internal/clock"
)

var (
	// ErrClosed 表示连接已终止，写入被拒绝。
	ErrClosed = errors.New("wsx: connection closed")
	// ErrQueueFull 表示写队列已满且等待超时（背压）。
	ErrQueueFull = errors.New("wsx: write queue full")
	// ErrLocalClose 表示连接由本端主动关闭。
	ErrLocalClose = errors.New("wsx: closed locally")
	// ErrPongTimeout 表示读超时：在 PongWait 内未收到任何入站数据（含 pong）。
	ErrPongTimeout = errors.New("wsx: pong timeout")
	// ErrMessageTooLarge 表示入站消息超过最大尺寸限制，连接已被强制关闭。
	ErrMessageTooLarge = errors.New("wsx: inbound message exceeds size limit")
)

// maxInboundMessageSize 是单条入站消息的上限（协议规定 1 MiB）。
// wsx 不认识协议常量，这里保留一份同值常量以避免对 wire 的上向依赖。
const maxInboundMessageSize = 1 << 20

// MsgKind 是消息类型。
type MsgKind uint8

const (
	KindText MsgKind = iota
	KindBinary
)

var (
	tlsOnce   sync.Once
	sharedTLS *tls.Config
)

// SharedTLSConfig 返回进程级共享的 TLS 配置（带 session cache），HTTP 与 WS 共用以复用会话。
// 调用方不得修改返回值。
func SharedTLSConfig() *tls.Config {
	tlsOnce.Do(func() {
		sharedTLS = &tls.Config{
			MinVersion:         tls.VersionTLS12,
			ClientSessionCache: tls.NewLRUClientSessionCache(64),
		}
	})
	return sharedTLS
}

// HTTPTLSConfig 返回 net/http Transport 专用的 TLS 配置。
//
// Transport 会在首次 RoundTrip 时把自己的 ALPN 写进 TLSClientConfig
// （configureHTTP2 → NextProtos=["h2","http/1.1"]）。若与 WS 共用同一个指针，
// 除了会让 WS 误协商 h2，还会被 race detector 判为数据竞争。
// 因此 HTTP 侧拿一份 clone：两者互不影响，ClientSessionCache 仍然是同一个，会话复用不受损。
func HTTPTLSConfig() *tls.Config { return SharedTLSConfig().Clone() }

// dialTLSConfig 返回 WS 握手专用的 TLS 配置。
//
// 不能直接用 SharedTLSConfig()：net/http 的 Transport（ForceAttemptHTTP2）会在
// 共用的指针上写入 NextProtos=["h2","http/1.1"]，而 WebSocket 握手是 HTTP/1.1。
// 带着 h2 做 ALPN 会让服务端切到 HTTP/2 并回二进制 SETTINGS 帧，
// gorilla 于是报 `protocol "h2" was given but is not supported` /
// `malformed HTTP response`。这里 clone 一份并锁死 http/1.1，与 http.Transport
// 对共享配置的改动彻底解耦（也保证 mutate 先后顺序无关）。
func dialTLSConfig() *tls.Config { return dialTLSConfigFrom(SharedTLSConfig()) }

// dialTLSConfigFrom 把「基于某个配置生成 WS 专用配置」这件事独立出来，
// 便于在没有全局副作用的前提下测试。
func dialTLSConfigFrom(base *tls.Config) *tls.Config {
	c := base.Clone()
	c.NextProtos = []string{"http/1.1"}
	return c
}

// DialConfig 是建连参数。
type DialConfig struct {
	URL              string        // 含 query 的完整 URL（含敏感信息，不得写入日志）
	HandshakeTimeout time.Duration // 协议硬约束 5s
}

// Options 是连接运行期参数。
type Options struct {
	WriteTimeout time.Duration
	PongWait     time.Duration
	PingPeriod   time.Duration // 必须 < PongWait
	QueueDepth   int
	Clock        clock.Clock
}

// HandshakeError 表示建连失败。Status 为 HTTP 状态码；没有 HTTP 响应（DNS、TCP、TLS、超时）时为 0。
//
// Body 保留响应体前若干字节：非 101 的响应往往只有服务端自己知道原因
// （例如被路由到 HTTP 处理器时返回 200 + {"Error":{"Code":"UnsupportedOperation"}}），
// 不留这一段就只能靠猜。内容由调用方负责脱敏后再对外暴露。
type HandshakeError struct {
	Status int
	Body   string
	Err    error
}

func (e *HandshakeError) Error() string {
	if e.Err == nil {
		return "wsx: handshake failed"
	}
	return "wsx: handshake failed: " + e.Err.Error()
}
func (e *HandshakeError) Unwrap() error { return e.Err }

// maxHandshakeBodySnippet 是诊断用响应体上限，避免异常响应撑爆内存。
const maxHandshakeBodySnippet = 256

func readBodySnippet(resp *http.Response) string {
	if resp == nil || resp.Body == nil {
		return ""
	}
	defer resp.Body.Close()
	buf := make([]byte, maxHandshakeBodySnippet)
	n, _ := io.ReadFull(resp.Body, buf)
	return string(buf[:n])
}

// Conn 是一条已建立的 WebSocket 连接。创建后须调用 Start 才会开始读写。
type Conn struct {
	ws  *websocket.Conn
	opt Options

	writes chan writeReq
	done   chan struct{}
	once   sync.Once
	err    error // 在 close(done) 之前写入，Done 之后只读
}

type writeReq struct {
	kind MsgKind
	data []byte
}

// Dial 建立连接（不启动读写协程）。
func Dial(ctx context.Context, cfg DialConfig, opt Options) (*Conn, error) {
	if opt.Clock == nil {
		opt.Clock = clock.Real
	}
	if opt.QueueDepth <= 0 {
		opt.QueueDepth = 64
	}
	// 必须显式设 NetDialer 的 keepalive：gorilla 默认路径走 OS 的 TCP keepalive（约 2 小时），
	// 等同于没有，半开连接无法被及时发现。
	nd := &net.Dialer{
		Timeout:   cfg.HandshakeTimeout,
		KeepAlive: 30 * time.Second,
		KeepAliveConfig: net.KeepAliveConfig{
			Enable:   true,
			Idle:     15 * time.Second,
			Interval: 5 * time.Second,
			Count:    3,
		},
	}
	d := &websocket.Dialer{
		Proxy:            http.ProxyFromEnvironment,
		HandshakeTimeout: cfg.HandshakeTimeout,
		TLSClientConfig:  dialTLSConfig(),
		NetDialContext:   nd.DialContext,
	}
	ws, resp, err := d.DialContext(ctx, cfg.URL, nil)
	if err != nil {
		he := &HandshakeError{Err: err}
		if resp != nil {
			he.Status = resp.StatusCode
			he.Body = readBodySnippet(resp)
		}
		return nil, he
	}
	// 读方向也必须设上限：gorilla 默认无限制，一条异常巨大的入站帧就能打爆内存。
	// 协议上限 1 MiB，超出由 gorilla 直接关闭连接（1009）。
	ws.SetReadLimit(maxInboundMessageSize)
	return &Conn{
		ws:     ws,
		opt:    opt,
		writes: make(chan writeReq, opt.QueueDepth),
		done:   make(chan struct{}),
	}, nil
}

// Start 启动读循环、单写协程与 ping 协程。onMessage 在读协程内同步调用，不得阻塞。
func (c *Conn) Start(onMessage func(kind MsgKind, data []byte)) {
	go c.readLoop(onMessage)
	go c.writeLoop()
	go c.pingLoop()
}

// Done 在连接终止后关闭。
func (c *Conn) Done() <-chan struct{} { return c.done }

// Err 返回连接终止原因；Done 关闭之前返回 nil。
// 远端关闭时是 *websocket.CloseError；本端关闭是 ErrLocalClose；读超时是 ErrPongTimeout。
func (c *Conn) Err() error {
	select {
	case <-c.done:
		return c.err
	default:
		return nil
	}
}

// Send 把一条消息放入写队列。队列满时最多阻塞 wait，超时返回 ErrQueueFull。
// 所有数据帧都经由唯一的写协程发出（gorilla 同一时刻只允许一个 writer）。
func (c *Conn) Send(kind MsgKind, data []byte, wait time.Duration) error {
	select {
	case <-c.done:
		return ErrClosed
	default:
	}
	req := writeReq{kind: kind, data: data}
	select {
	case c.writes <- req:
		return nil
	default:
	}
	if wait <= 0 {
		return ErrQueueFull
	}
	select {
	case c.writes <- req:
		return nil
	case <-c.done:
		return ErrClosed
	case <-c.opt.Clock.After(wait):
		return ErrQueueFull
	}
}

// Close 主动关闭连接：尽力发送 close 帧后立即断开。幂等，不等待读写协程退出，
// 也不等服务端回 close 帧——对端可能已经不会再读了。需要「确认对端收到」的语义
// 由上层用应用层协议保证（例如先发删除请求、等回执，再关本地连接）。
func (c *Conn) Close() { c.terminate(ErrLocalClose) }

func (c *Conn) terminate(err error) {
	c.once.Do(func() {
		c.err = err
		if errors.Is(err, ErrLocalClose) {
			// WriteControl 可与数据写并发。
			_ = c.ws.WriteControl(websocket.CloseMessage,
				websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""),
				time.Now().Add(time.Second))
		}
		_ = c.ws.Close()
		close(c.done)
	})
}

func (c *Conn) readLoop(onMessage func(MsgKind, []byte)) {
	extend := func() error { return c.ws.SetReadDeadline(time.Now().Add(c.opt.PongWait)) }
	_ = extend()
	// 任何入站数据（含 pong 与服务端 ping）都算活跃。
	c.ws.SetPongHandler(func(string) error { return extend() })
	c.ws.SetPingHandler(func(appData string) error {
		_ = extend()
		err := c.ws.WriteControl(websocket.PongMessage, []byte(appData), time.Now().Add(c.opt.WriteTimeout))
		if errors.Is(err, websocket.ErrCloseSent) {
			return nil
		}
		var ne net.Error
		if errors.As(err, &ne) && ne.Timeout() {
			return nil
		}
		return err
	})
	for {
		mt, data, err := c.ws.ReadMessage()
		if err != nil {
			c.terminate(translateReadErr(err))
			return
		}
		_ = extend()
		switch mt {
		case websocket.TextMessage:
			onMessage(KindText, data)
		case websocket.BinaryMessage:
			onMessage(KindBinary, data)
		}
	}
}

func translateReadErr(err error) error {
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return ErrPongTimeout
	}
	// gorilla 在超过 SetReadLimit 时直接返回 ErrReadLimit（不是 close 帧）。
	if errors.Is(err, websocket.ErrReadLimit) {
		return ErrMessageTooLarge
	}
	var ce *websocket.CloseError
	if errors.As(err, &ce) && ce.Code == websocket.CloseMessageTooBig {
		return ErrMessageTooLarge
	}
	return err
}

func (c *Conn) writeLoop() {
	for {
		select {
		case <-c.done:
			return
		case req := <-c.writes:
			_ = c.ws.SetWriteDeadline(time.Now().Add(c.opt.WriteTimeout))
			mt := websocket.TextMessage
			if req.kind == KindBinary {
				mt = websocket.BinaryMessage
			}
			if err := c.ws.WriteMessage(mt, req.data); err != nil {
				c.terminate(err)
				return
			}
		}
	}
}

func (c *Conn) pingLoop() {
	t := c.opt.Clock.NewTicker(c.opt.PingPeriod)
	defer t.Stop()
	for {
		select {
		case <-t.C():
			// 用 WriteControl 而非 WriteMessage：后者会与写协程冲突。
			if err := c.ws.WriteControl(websocket.PingMessage, nil, time.Now().Add(c.opt.WriteTimeout)); err != nil {
				c.terminate(err)
				return
			}
		case <-c.done:
			return
		}
	}
}

// CloseInfo 从 err 中提取远端 close 帧的 code 与 reason；err 不是远端关闭时 ok 为 false。
func CloseInfo(err error) (code int, reason string, ok bool) {
	var ce *websocket.CloseError
	if errors.As(err, &ce) {
		return ce.Code, ce.Text, true
	}
	return 0, "", false
}
