package tests

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	avatarkit "github.com/Tencent-RTC/tcloud-avatarkit-lite-go"
	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/internal/clock"
	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/tests/internal/fakeserver"
)

const (
	testAppID  = 1400000000
	testSecret = "test-secret-value"
)

// syncBuffer 是并发安全的日志缓冲，用于日志扫描断言。
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// testEnv 是一套「Client + 假服务器 + 日志捕获 (+ 可选假时钟)」。
type testEnv struct {
	t      *testing.T
	srv    *fakeserver.Server
	client *avatarkit.Client
	logs   *syncBuffer
	fake   *clock.Fake

	wsOverride string
}

type envOpt func(*testEnv, *avatarkit.ClientOptions)

// withFakeClock 为 Client 与会话注入假时钟（保活、超时、重连窗口都要靠它推进）。
func withFakeClock() envOpt {
	return func(e *testEnv, _ *avatarkit.ClientOptions) { e.fake = clock.NewFake(time.Now()) }
}

func withClientOptions(fn func(*avatarkit.ClientOptions)) envOpt {
	return func(_ *testEnv, o *avatarkit.ClientOptions) { fn(o) }
}

// withWSBaseURL 把 SDK 指向一个自定义 WS 端点（例如必然拒绝连接的端口），用来构造传输层失败。
func withWSBaseURL(u string) envOpt {
	return func(e *testEnv, _ *avatarkit.ClientOptions) { e.wsOverride = u }
}

func newEnv(t *testing.T, opts ...envOpt) *testEnv {
	t.Helper()
	e := &testEnv{t: t, srv: fakeserver.New(t), logs: &syncBuffer{}}
	co := avatarkit.ClientOptions{
		SDKAppID:  testAppID,
		SecretKey: testSecret,
		Logger:    slog.New(slog.NewTextHandler(e.logs, &slog.HandlerOptions{Level: slog.LevelDebug})),
	}
	for _, o := range opts {
		o(e, &co)
	}
	tc := avatarkit.TestConfig{ConsoleBaseURL: e.srv.HTTPURL(), WSBaseURL: e.srv.WSURL()}
	if e.wsOverride != "" {
		tc.WSBaseURL = e.wsOverride
	}
	if e.fake != nil {
		tc.Clock = e.fake
	}
	c, err := avatarkit.NewClientForTest(co, tc)
	require.NoError(t, err)
	e.client = c
	return e
}

func defaultOpts() avatarkit.SessionOptions {
	return avatarkit.SessionOptions{
		UserID: "user_001",
		Avatar: avatarkit.AvatarSpec{Persona: "你是数字人助手", ResourceId: "res_001"},
	}
}

func testCtx(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func testCtxCancelled(t *testing.T) (context.Context, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

// create 创建会话，并保证测试结束时释放它的全部 goroutine。
func (e *testEnv) create(opts ...avatarkit.SessionOptions) *avatarkit.Session {
	e.t.Helper()
	o := defaultOpts()
	if len(opts) > 0 {
		o = opts[0]
	}
	s, err := e.client.CreateAvatarSession(testCtx(e.t), o)
	require.NoError(e.t, err)
	e.t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = s.Close(ctx) // 任意状态都能降级为本地关闭，不会残留 goroutine
	})
	return s
}

// startLive 创建并启动会话，返回事件记录器。
func (e *testEnv) startLive(opts ...avatarkit.SessionOptions) (*avatarkit.Session, *recorder) {
	e.t.Helper()
	s := e.create(opts...)
	r := record(s)
	require.NoError(e.t, s.Start(testCtx(e.t)))
	return s, r
}

// autoAdvance 在后台持续推进假时钟，用于跨越退避等待与超时；返回的函数用于停止。
func (e *testEnv) autoAdvance(step, every time.Duration) (stop func()) {
	require.NotNil(e.t, e.fake)
	quit := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		tk := time.NewTicker(every)
		defer tk.Stop()
		for {
			select {
			case <-tk.C:
				e.fake.Advance(step)
			case <-quit:
				return
			}
		}
	}()
	var once sync.Once
	stop = func() { once.Do(func() { close(quit); wg.Wait() }) }
	e.t.Cleanup(stop)
	return stop
}

// ticket 推进假时钟，并给消费 ticker 的协程一点真实时间去反应
// （假 ticker 通道容量为 1，与真实 ticker 一样会在消费者慢时丢 tick）。
func (e *testEnv) tick(d time.Duration) {
	e.fake.Advance(d)
	time.Sleep(30 * time.Millisecond)
}

// recorder 记录会话的全部事件。
type recorder struct {
	mu  sync.Mutex
	evs []avatarkit.Event
	ch  chan avatarkit.Event
}

func record(s *avatarkit.Session) *recorder {
	r := &recorder{ch: make(chan avatarkit.Event, 512)}
	h := func(ev avatarkit.Event) {
		r.mu.Lock()
		r.evs = append(r.evs, ev)
		r.mu.Unlock()
		r.ch <- ev
	}
	for _, et := range []avatarkit.EventType{
		avatarkit.EventStateChanged, avatarkit.EventReconnecting,
		avatarkit.EventReconnected, avatarkit.EventWarning,
	} {
		s.On(et, h)
	}
	return r
}

func (r *recorder) all() []avatarkit.Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]avatarkit.Event(nil), r.evs...)
}

func (r *recorder) states() []avatarkit.State {
	var out []avatarkit.State
	for _, ev := range r.all() {
		if ev.Type == avatarkit.EventStateChanged {
			out = append(out, ev.State)
		}
	}
	return out
}

func (r *recorder) types() []avatarkit.EventType {
	var out []avatarkit.EventType
	for _, ev := range r.all() {
		out = append(out, ev.Type)
	}
	return out
}

// lastState 是当前可观察状态：SDK 不提供 State() 查询方法，状态只能从事件里读。
func (r *recorder) lastState() avatarkit.State {
	var st avatarkit.State
	for _, ev := range r.all() {
		if ev.Type == avatarkit.EventStateChanged {
			st = ev.State
		}
	}
	return st
}

// wait 等待满足条件的事件（先查已记录的，再等后续事件）。
func (r *recorder) wait(t *testing.T, timeout time.Duration, match func(avatarkit.Event) bool) avatarkit.Event {
	t.Helper()
	for _, ev := range r.all() {
		if match(ev) {
			return ev
		}
	}
	deadline := time.After(timeout)
	for {
		select {
		case ev := <-r.ch:
			if match(ev) {
				return ev
			}
		case <-deadline:
			t.Fatalf("timed out waiting for event; got states=%v types=%v", r.states(), r.types())
			return avatarkit.Event{}
		}
	}
}

func (r *recorder) waitState(t *testing.T, st avatarkit.State) avatarkit.Event {
	t.Helper()
	return r.wait(t, 10*time.Second, func(e avatarkit.Event) bool {
		return e.Type == avatarkit.EventStateChanged && e.State == st
	})
}

func (r *recorder) waitType(t *testing.T, et avatarkit.EventType) avatarkit.Event {
	t.Helper()
	return r.wait(t, 10*time.Second, func(e avatarkit.Event) bool { return e.Type == et })
}

// requireState 断言会话当前可观察状态，并为异步迁移留出余量。
func requireState(t *testing.T, r *recorder, want avatarkit.State) {
	t.Helper()
	require.Eventually(t, func() bool { return r.lastState() == want }, 10*time.Second, 5*time.Millisecond,
		"want state "+want.String()+", got "+r.lastState().String()+", states="+fmt.Sprint(r.states()))
}

// decodeUserSig 反解 UserSig：URL 安全 Base64 → zlib → JSON。
func decodeUserSig(t *testing.T, sig string) map[string]any {
	t.Helper()
	std := strings.NewReplacer("*", "+", "-", "/", "_", "=").Replace(sig)
	zraw, err := base64.StdEncoding.DecodeString(std)
	require.NoError(t, err)
	zr, err := zlib.NewReader(bytes.NewReader(zraw))
	require.NoError(t, err)
	raw, err := io.ReadAll(zr)
	require.NoError(t, err)
	var p map[string]any
	require.NoError(t, json.Unmarshal(raw, &p))
	return p
}

func asErr(t *testing.T, err error) *avatarkit.Error {
	t.Helper()
	var e *avatarkit.Error
	require.True(t, errors.As(err, &e), "want *avatarkit.Error, got %T: %v", err, err)
	return e
}

func eventually(t *testing.T, timeout time.Duration, cond func() bool, msg string) {
	t.Helper()
	require.Eventually(t, cond, timeout, 5*time.Millisecond, msg)
}

// userSigOfCreate 返回第 n 次 HTTP 创建请求里的 UserSig（用于脱敏断言，避免依赖内部字段）。
func (e *testEnv) userSigOfCreate(t *testing.T, n int) string {
	t.Helper()
	reqs := e.srv.Creates()
	require.Greater(t, len(reqs), n)
	sig, _ := reqs[n].Body["UserSig"].(string)
	return sig
}
