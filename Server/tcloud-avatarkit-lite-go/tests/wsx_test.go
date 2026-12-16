package tests

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"

	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/internal/wsx"
)

var wsUpgrader = websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}

func wsURL(s *httptest.Server) string { return "ws" + strings.TrimPrefix(s.URL, "http") }

func fastOpts() wsx.Options {
	return wsx.Options{
		WriteTimeout: time.Second,
		PongWait:     300 * time.Millisecond,
		PingPeriod:   80 * time.Millisecond,
		QueueDepth:   4,
	}
}

func dialWS(t *testing.T, url string, opt wsx.Options) *wsx.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, err := wsx.Dial(ctx, wsx.DialConfig{URL: url, HandshakeTimeout: 2 * time.Second}, opt)
	require.NoError(t, err)
	t.Cleanup(c.Close)
	return c
}

func TestSendAndReceiveTextAndBinary(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := wsUpgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer ws.Close()
		for {
			mt, data, err := ws.ReadMessage()
			if err != nil {
				return
			}
			if ws.WriteMessage(mt, data) != nil {
				return
			}
		}
	}))
	defer srv.Close()

	opt := fastOpts()
	opt.PongWait, opt.PingPeriod = 5*time.Second, 2*time.Second
	c := dialWS(t, wsURL(srv), opt)

	type msg struct {
		k wsx.MsgKind
		b string
	}
	got := make(chan msg, 4)
	c.Start(func(k wsx.MsgKind, d []byte) { got <- msg{k, string(d)} })

	require.NoError(t, c.Send(wsx.KindText, []byte("hello"), time.Second))
	require.NoError(t, c.Send(wsx.KindBinary, []byte{1, 2, 3}, time.Second))
	require.Equal(t, msg{wsx.KindText, "hello"}, <-got)
	require.Equal(t, msg{wsx.KindBinary, "\x01\x02\x03"}, <-got)
}

func TestHandshakeStatusMapping(t *testing.T) {
	for _, st := range []int{400, 401, 502, 503} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "no", st)
		}))
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_, err := wsx.Dial(ctx, wsx.DialConfig{URL: wsURL(srv), HandshakeTimeout: time.Second}, fastOpts())
		cancel()
		srv.Close()

		var he *wsx.HandshakeError
		require.True(t, errors.As(err, &he), "status %d: %v", st, err)
		require.Equal(t, st, he.Status)
	}
}

func TestDialNoHTTPResponseHasZeroStatus(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, err := wsx.Dial(ctx, wsx.DialConfig{URL: "ws://127.0.0.1:1/", HandshakeTimeout: time.Second}, fastOpts())
	var he *wsx.HandshakeError
	require.True(t, errors.As(err, &he))
	require.Zero(t, he.Status)
}

func TestHandshakeTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond) // 迟迟不升级
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	start := time.Now()
	_, err := wsx.Dial(ctx, wsx.DialConfig{URL: wsURL(srv), HandshakeTimeout: 100 * time.Millisecond}, fastOpts())
	require.Error(t, err)
	require.Less(t, time.Since(start), 400*time.Millisecond, "应按握手超时返回，而不是等服务端")
}

func TestHalfOpenConnectionIsDetectedByPongTimeout(t *testing.T) {
	// 服务端升级后既不读也不写：不会回 pong，等同半开连接。
	hold := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := wsUpgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer ws.Close()
		<-hold
	}))
	defer srv.Close()
	defer close(hold)

	c := dialWS(t, wsURL(srv), fastOpts())
	c.Start(func(wsx.MsgKind, []byte) {})
	select {
	case <-c.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("half-open connection was not detected")
	}
	require.ErrorIs(t, c.Err(), wsx.ErrPongTimeout)
	require.ErrorIs(t, c.Send(wsx.KindText, []byte("x"), 0), wsx.ErrClosed)
}

func TestHealthyConnectionSurvivesPastPongWait(t *testing.T) {
	// 服务端正常读（gorilla 自动回 pong）：连接应当活过多个 PongWait。
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := wsUpgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer ws.Close()
		for {
			if _, _, err := ws.ReadMessage(); err != nil {
				return
			}
		}
	}))
	defer srv.Close()

	c := dialWS(t, wsURL(srv), fastOpts())
	c.Start(func(wsx.MsgKind, []byte) {})
	select {
	case <-c.Done():
		t.Fatalf("healthy connection dropped: %v", c.Err())
	case <-time.After(900 * time.Millisecond): // 3 × PongWait
	}
	require.NoError(t, c.Err())
}

func TestServerPingIsAnswered(t *testing.T) {
	pong := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := wsUpgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer ws.Close()
		ws.SetPongHandler(func(string) error { pong <- struct{}{}; return nil })
		_ = ws.WriteControl(websocket.PingMessage, nil, time.Now().Add(time.Second))
		for {
			if _, _, err := ws.ReadMessage(); err != nil {
				return
			}
		}
	}))
	defer srv.Close()
	opt := fastOpts()
	opt.PongWait, opt.PingPeriod = 5*time.Second, 2*time.Second
	c := dialWS(t, wsURL(srv), opt)
	c.Start(func(wsx.MsgKind, []byte) {})
	select {
	case <-pong:
	case <-time.After(2 * time.Second):
		t.Fatal("client did not answer the server's ping")
	}
}

func TestRemoteCloseSurfacesCloseInfo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := wsUpgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		_ = ws.WriteControl(websocket.CloseMessage,
			websocket.FormatCloseMessage(1000, "closed by business"), time.Now().Add(time.Second))
		ws.Close()
	}))
	defer srv.Close()

	opt := fastOpts()
	opt.PongWait, opt.PingPeriod = 5*time.Second, 2*time.Second
	c := dialWS(t, wsURL(srv), opt)
	c.Start(func(wsx.MsgKind, []byte) {})
	<-c.Done()
	code, reason, ok := wsx.CloseInfo(c.Err())
	require.True(t, ok)
	require.Equal(t, 1000, code)
	require.Equal(t, "closed by business", reason)

	_, _, ok = wsx.CloseInfo(errors.New("other"))
	require.False(t, ok)
}

func TestLocalCloseIsIdempotentAndReportsLocal(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := wsUpgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer ws.Close()
		for {
			if _, _, err := ws.ReadMessage(); err != nil {
				return
			}
		}
	}))
	defer srv.Close()
	opt := fastOpts()
	opt.PongWait, opt.PingPeriod = 5*time.Second, 2*time.Second
	c := dialWS(t, wsURL(srv), opt)
	c.Start(func(wsx.MsgKind, []byte) {})

	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); c.Close() }()
	}
	wg.Wait()
	<-c.Done()
	require.ErrorIs(t, c.Err(), wsx.ErrLocalClose)
}

func TestSendBackpressure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := wsUpgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer ws.Close()
		for {
			if _, _, err := ws.ReadMessage(); err != nil {
				return
			}
		}
	}))
	defer srv.Close()

	opt := fastOpts()
	opt.QueueDepth = 1
	c := dialWS(t, wsURL(srv), opt) // 未 Start：写协程不消费，队列只会满

	require.NoError(t, c.Send(wsx.KindBinary, []byte{1}, 0))
	require.ErrorIs(t, c.Send(wsx.KindBinary, []byte{2}, 0), wsx.ErrQueueFull, "wait=0 立即返回")

	start := time.Now()
	require.ErrorIs(t, c.Send(wsx.KindBinary, []byte{3}, 50*time.Millisecond), wsx.ErrQueueFull)
	require.GreaterOrEqual(t, time.Since(start), 40*time.Millisecond, "阻塞至超时")

	// 阻塞中的 Send 在连接关闭时被唤醒。
	done := make(chan error, 1)
	go func() { done <- c.Send(wsx.KindBinary, []byte{4}, 5*time.Second) }()
	time.Sleep(30 * time.Millisecond)
	c.Close()
	select {
	case err := <-done:
		require.ErrorIs(t, err, wsx.ErrClosed)
	case <-time.After(time.Second):
		t.Fatal("blocked Send was not released on close")
	}
}

func TestSharedTLSConfigIsSingleton(t *testing.T) {
	a, b := wsx.SharedTLSConfig(), wsx.SharedTLSConfig()
	require.Same(t, a, b)
	require.NotNil(t, a.ClientSessionCache, "进程级 session cache")
	require.GreaterOrEqual(t, int(a.MinVersion), 0x0303)
}

// 入站消息必须有上限：gorilla 默认不限，一条超大帧就能打爆内存。
func TestInboundMessageSizeIsLimited(t *testing.T) {
	stop := make(chan struct{})
	defer close(stop)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := wsUpgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer ws.Close()
		_ = ws.WriteMessage(websocket.BinaryMessage, make([]byte, 1<<20+1024))
		<-stop // 保持连接，直到测试结束
	}))
	defer srv.Close()

	got := make(chan error, 1)
	c := dialWS(t, wsURL(srv), fastOpts())
	c.Start(func(wsx.MsgKind, []byte) {})
	go func() {
		<-c.Done()
		got <- c.Err()
	}()
	select {
	case err := <-got:
		require.ErrorIs(t, err, wsx.ErrMessageTooLarge)
	case <-time.After(5 * time.Second):
		t.Fatal("超大入站消息未被拒绝")
	}
}
