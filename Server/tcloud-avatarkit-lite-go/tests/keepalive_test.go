package tests

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	avatarkit "github.com/Tencent-RTC/tcloud-avatarkit-lite-go"
	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/tests/internal/fakeserver"
	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/wire"
)

// 业务帧保活：20s 无上行即注入一帧全 0 静音 PCM（唯一无副作用的业务帧）。

func waitKeepaliveTicker(t *testing.T, e *testEnv) {
	t.Helper()
	// keepalive ticker + wsx ping ticker
	require.True(t, e.fake.BlockUntil(2, 2*time.Second), "keepalive 与 ping ticker 都应已创建")
}

func TestKeepAliveInjectsSilenceAfterIdle(t *testing.T) {
	e := newEnv(t, withFakeClock())
	_, r := e.startLive()
	c := e.srv.WaitConn(time.Second)
	waitKeepaliveTicker(t, e)

	e.tick(10 * time.Second) // t=10s：距上次上行 10s < 20s，不注入
	require.Empty(t, c.Frames())

	e.tick(10 * time.Second) // t=20s：满 20s，注入一帧静音
	eventually(t, 2*time.Second, func() bool { return len(c.Frames()) == 1 }, "20s 无上行 → 注入一帧")

	body, err := wire.DecodeFrame(c.Frames()[0])
	require.NoError(t, err)
	require.Len(t, body, 960)
	require.True(t, bytes.Equal(body, make([]byte, 960)), "必须是全 0 静音")

	// 注入本身也算上行：此后 10s 内不会重复注入，再过 20s 才注入第二帧。
	e.tick(10 * time.Second)
	require.Len(t, c.Frames(), 1)
	e.tick(10 * time.Second)
	eventually(t, 2*time.Second, func() bool { return len(c.Frames()) == 2 }, "再过 20s 再注入")
	requireState(t, r, avatarkit.StateLive)
}

func TestKeepAliveSkippedWhenRealUplinkRecent(t *testing.T) {
	e := newEnv(t, withFakeClock())
	s, _ := e.startLive()
	c := e.srv.WaitConn(time.Second)
	waitKeepaliveTicker(t, e)

	e.tick(10 * time.Second)
	e.fake.Advance(9 * time.Second) // t=19s，不触发 tick
	pcm := bytes.Repeat([]byte{7}, 960)
	require.NoError(t, s.SendAudio(pcm)) // 真实上行刷新 lastUplink
	e.tick(time.Second)                  // t=20s：tick 触发，但距上行仅 1s

	eventually(t, 2*time.Second, func() bool { return len(c.Frames()) == 1 }, "只有那一帧真实音频")
	time.Sleep(50 * time.Millisecond)
	require.Len(t, c.Frames(), 1, "19s 有真实上行 → 不注入")
	body, _ := wire.DecodeFrame(c.Frames()[0])
	require.Equal(t, pcm, body)
}

func TestKeepAliveTextSignalingCountsAsActivity(t *testing.T) {
	e := newEnv(t, withFakeClock())
	s, _ := e.startLive()
	c := e.srv.WaitConn(time.Second)
	waitKeepaliveTicker(t, e)

	e.tick(10 * time.Second)
	e.fake.Advance(9 * time.Second)
	require.NoError(t, s.Interrupt(testCtx(t))) // 文本信令同样是有效业务帧
	e.tick(time.Second)
	time.Sleep(50 * time.Millisecond)
	require.Empty(t, c.Frames())
}

func TestKeepAliveNotStartedWhileInitializing(t *testing.T) {
	e := newEnv(t, withFakeClock())
	gotInit := make(chan wire.Envelope, 1)
	e.srv.Hook = func(_ *fakeserver.Conn, env wire.Envelope) bool {
		if env.Type == wire.TypeConnInit {
			gotInit <- env
			return true // 暂不回 Type=6
		}
		return false
	}
	s := e.create()
	r := record(s)
	errCh := make(chan error, 1)
	go func() { errCh <- s.Start(testCtx(t)) }()

	env := <-gotInit
	c := e.srv.WaitConn(time.Second)
	// 建流期协议宽限约 60s，且 Initializing 期间 keepalive 协程根本没启动。
	for i := 0; i < 3; i++ {
		e.tick(10 * time.Second) // 共 30s，仍 < 35s 的 init 超时
	}
	require.Empty(t, c.Frames(), "Initializing 期间不得注入静音")

	require.NoError(t, c.Reply(env, wire.TypeConnInitAck,
		map[string]any{"RequestId": fakeserver.ReqID(env), "Status": "on_live"}))
	require.NoError(t, <-errCh)
	requireState(t, r, avatarkit.StateLive)
}

func TestKeepAliveStopsAfterTerminate(t *testing.T) {
	e := newEnv(t, withFakeClock())
	s, r := e.startLive()
	waitKeepaliveTicker(t, e)
	require.NoError(t, s.Close(testCtx(t)))
	r.waitState(t, avatarkit.StateEnded)
	eventually(t, 2*time.Second, func() bool { return e.fake.Tickers() == 0 },
		"终态后所有 ticker 都应已停止（无 goroutine 泄漏）")
}
