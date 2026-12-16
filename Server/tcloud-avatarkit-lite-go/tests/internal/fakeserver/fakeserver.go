// Package fakeserver 是仅供测试使用的假服务器：同一个端口上同时提供
// 「CreateAvatarComponent」HTTP 接口与「/ws-conn/」WebSocket 信令服务，
// 按协议文档的行为响应，供 L2 / L3 / L4 测试复用。
package fakeserver

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/wire"
)

// wsParams 是协议 §3.1 规定的 6 个 query 参数，多一个或少一个（含空值）都会被 400 拒绝。
var wsParams = []string{"connid", "sdkappid", "userid", "taskid", "sess", "usersig"}

// CreateReq 是服务端收到的一次 HTTP 创建请求。
type CreateReq struct {
	Raw  []byte
	Body map[string]any
}

// Server 是假服务器。零配置即可用：创建成功、握手 101、Type=5/21/31 按协议应答。
type Server struct {
	t  testing.TB
	hs *httptest.Server

	mu       sync.Mutex
	creates  []CreateReq
	create   func(n int, req CreateReq) any
	gate     func(n int, q url.Values) int
	wsTries  int
	badQuery []string

	TaskID string
	WsSess string
	// HostedRTC 为 true 时 Type=6 回执携带 RTCInfo（托管 RTC）。
	HostedRTC bool
	// ExpireTime 是 Type=6 回执的 ExpireTime（UNIX 秒）。
	ExpireTime uint64
	// Hook 在默认应答之前调用；返回 true 表示已自行处理，跳过默认行为。
	Hook func(c *Conn, env wire.Envelope) bool

	accepted chan *Conn
	connsMu  sync.Mutex
	conns    []*Conn
}

// New 启动假服务器，t.Cleanup 时自动关闭。
func New(t testing.TB) *Server {
	s := &Server{
		t:          t,
		TaskID:     "task-001",
		WsSess:     "sess-secret-ticket",
		ExpireTime: 1793010800,
		accepted:   make(chan *Conn, 32),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/ws-conn/", s.serveWS)
	mux.HandleFunc("/", s.serveCreate)
	s.hs = httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return s
}

// Close 关闭服务器及全部连接。
func (s *Server) Close() {
	s.connsMu.Lock()
	for _, c := range s.conns {
		c.Drop()
	}
	s.connsMu.Unlock()
	s.hs.Close()
}

// HTTPURL 是 CreateAvatarComponent 的基址（带结尾 /）。
func (s *Server) HTTPURL() string { return s.hs.URL + "/" }

// WSURL 是 WebSocket 基址（带结尾 /ws-conn/）。
func (s *Server) WSURL() string { return "ws" + strings.TrimPrefix(s.hs.URL, "http") + "/ws-conn/" }

// OnCreate 设置 HTTP 创建的应答；n 从 1 起计。返回值会被原样 JSON 编码。
func (s *Server) OnCreate(fn func(n int, req CreateReq) any) {
	s.mu.Lock()
	s.create = fn
	s.mu.Unlock()
}

// OnWSUpgrade 设置握手闸门：返回非 0 状态码则以该状态拒绝握手；n 从 1 起计，跨连接累计。
func (s *Server) OnWSUpgrade(fn func(n int, q url.Values) int) {
	s.mu.Lock()
	s.gate = fn
	s.mu.Unlock()
}

// Creates 返回收到的全部创建请求。
func (s *Server) Creates() []CreateReq {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]CreateReq(nil), s.creates...)
}

// WSAttempts 返回 WS 握手尝试总次数（含被拒绝的）。
func (s *Server) WSAttempts() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.wsTries
}

// BadQueries 返回不满足「恰好 6 个非空参数」的握手记录。
func (s *Server) BadQueries() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.badQuery...)
}

// Accepted 按顺序推送每条成功升级的连接。
func (s *Server) Accepted() <-chan *Conn { return s.accepted }

// WaitConn 等待下一条新连接。
func (s *Server) WaitConn(timeout time.Duration) *Conn {
	s.t.Helper()
	select {
	case c := <-s.accepted:
		return c
	case <-time.After(timeout):
		s.t.Fatal("fakeserver: timed out waiting for a ws connection")
		return nil
	}
}

// SuccessResponse 构造协议 §2.4 的成功响应体。
func (s *Server) SuccessResponse(req CreateReq) map[string]any {
	reqID, _ := req.Body["RequestId"].(string)
	return map[string]any{"Response": map[string]any{
		"RequestId": reqID, "TaskId": s.TaskID, "Status": "connecting", "WsSess": s.WsSess,
	}}
}

// ErrorResponse 构造协议 §2.1 的失败响应体（HTTP 状态码仍为 200）。
func ErrorResponse(code, msg string) map[string]any {
	return map[string]any{"Response": map[string]any{"Error": map[string]any{"Code": code, "Message": msg}}}
}

func (s *Server) serveCreate(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	req := CreateReq{Raw: raw, Body: map[string]any{}}
	_ = json.Unmarshal(raw, &req.Body)

	s.mu.Lock()
	s.creates = append(s.creates, req)
	n := len(s.creates)
	fn := s.create
	s.mu.Unlock()

	var resp any
	if fn != nil {
		resp = fn(n, req)
	} else {
		resp = s.SuccessResponse(req)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK) // 协议：HTTP 状态码恒为 200
	_ = json.NewEncoder(w).Encode(resp)
}

var upgrader = websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}

func (s *Server) serveWS(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	s.mu.Lock()
	s.wsTries++
	n := s.wsTries
	gate := s.gate
	s.mu.Unlock()

	if !strictQuery(q) {
		s.mu.Lock()
		s.badQuery = append(s.badQuery, r.URL.RawQuery)
		s.mu.Unlock()
		http.Error(w, "bad query", http.StatusBadRequest)
		return
	}
	if gate != nil {
		if st := gate(n, q); st != 0 {
			http.Error(w, http.StatusText(st), st)
			return
		}
	}
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	c := newConn(ws, q)
	s.connsMu.Lock()
	s.conns = append(s.conns, c)
	s.connsMu.Unlock()
	s.accepted <- c
	go s.serve(c)
}

func strictQuery(q url.Values) bool {
	if len(q) != len(wsParams) {
		return false
	}
	for _, k := range wsParams {
		if q.Get(k) == "" {
			return false
		}
	}
	return true
}

// serve 按协议应答：Type=5 → 6（on_live），21 → 22，31 → 32 并随后以 1000 closed by business 关闭。
func (s *Server) serve(c *Conn) {
	for m := range c.In {
		if m.Binary {
			continue
		}
		var env wire.Envelope
		if json.Unmarshal(m.Data, &env) != nil {
			continue // 协议：信封不合法不会收到任何回复
		}
		if s.Hook != nil && s.Hook(c, env) {
			continue
		}
		switch env.Type {
		case wire.TypeConnInit:
			_ = c.Reply(env, wire.TypeConnInitAck, s.initAck(env))
		case wire.TypeModify:
			_ = c.Reply(env, wire.TypeModifyAck, map[string]any{"RequestId": reqIDOf(env), "Status": "on_live"})
		case wire.TypeDelete:
			_ = c.Reply(env, wire.TypeDeleteAck, map[string]any{"RequestId": reqIDOf(env), "Status": "ending"})
			c.Close(websocket.CloseNormalClosure, "closed by business")
		}
	}
}

func (s *Server) initAck(env wire.Envelope) map[string]any {
	p := map[string]any{"RequestId": reqIDOf(env), "Status": "on_live", "ExpireTime": s.ExpireTime}
	if s.HostedRTC {
		p["RTCInfo"] = map[string]any{
			"AppId": "1400000000", "ChannelId": "room-001", "UserId": "rtc-user-001",
			"Token": "rtc-token-secret", "TokenExpireAt": "1793010800",
		}
	}
	return p
}

func reqIDOf(env wire.Envelope) string {
	var p struct {
		RequestID string `json:"RequestId"`
	}
	_ = json.Unmarshal(env.Payload, &p)
	return p.RequestID
}

// ReqID 提取信封 Payload 里的 RequestId。
func ReqID(env wire.Envelope) string { return reqIDOf(env) }

// ── 服务端连接 ────────────────────────────────────────────────

// Msg 是服务端收到的一条消息。
type Msg struct {
	Binary bool
	Data   []byte
}

// Conn 是服务端视角的一条 WS 连接。
type Conn struct {
	Query url.Values
	// In 是收到的全部消息；读协程在连接断开后关闭它。
	In chan Msg

	ws  *websocket.Conn
	wmu sync.Mutex

	mu     sync.Mutex
	frames [][]byte
	texts  []wire.Envelope
}

func newConn(ws *websocket.Conn, q url.Values) *Conn {
	c := &Conn{Query: q, ws: ws, In: make(chan Msg, 256)}
	go c.readLoop()
	return c
}

func (c *Conn) readLoop() {
	defer close(c.In)
	for {
		mt, data, err := c.ws.ReadMessage()
		if err != nil {
			return
		}
		m := Msg{Binary: mt == websocket.BinaryMessage, Data: data}
		c.mu.Lock()
		if m.Binary {
			c.frames = append(c.frames, data)
		} else {
			var env wire.Envelope
			if json.Unmarshal(data, &env) == nil {
				c.texts = append(c.texts, env)
			}
		}
		c.mu.Unlock()
		c.In <- m
	}
}

// Frames 返回已收到的二进制帧（拷贝）。
func (c *Conn) Frames() [][]byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([][]byte(nil), c.frames...)
}

// Envelopes 返回已收到的文本信令（拷贝）。
func (c *Conn) Envelopes() []wire.Envelope {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]wire.Envelope(nil), c.texts...)
}

// Reply 以请求的 ConnId / SeqId / TaskId 回执一条 Type = typ 的消息。
func (c *Conn) Reply(req wire.Envelope, typ int, payload any) error {
	return c.SendEnvelope(uint64(req.ConnID), uint64(req.SeqID), typ, req.TaskID, payload)
}

// SendEnvelope 发送一条文本信令。
func (c *Conn) SendEnvelope(connID, seqID uint64, typ int, taskID string, payload any) error {
	b, err := wire.NewEnvelope(connID, seqID, typ, taskID, payload)
	if err != nil {
		return err
	}
	return c.SendRaw(b)
}

// SendRaw 原样发送一条文本消息（可用于构造非法信封）。
func (c *Conn) SendRaw(b []byte) error {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	return c.ws.WriteMessage(websocket.TextMessage, b)
}

// Close 发送 close 帧后断开。
func (c *Conn) Close(code int, reason string) {
	c.wmu.Lock()
	_ = c.ws.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(code, reason), time.Now().Add(time.Second))
	c.wmu.Unlock()
	_ = c.ws.Close()
}

// Drop 不发 close 帧直接断开 TCP，模拟网络中断。
func (c *Conn) Drop() { _ = c.ws.Close() }

// Ping 向客户端发一个 ping。
func (c *Conn) Ping() error {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	return c.ws.WriteControl(websocket.PingMessage, nil, time.Now().Add(time.Second))
}
