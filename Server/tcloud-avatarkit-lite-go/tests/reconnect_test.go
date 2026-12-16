package tests

import (
	"net/url"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	avatarkit "github.com/Tencent-RTC/tcloud-avatarkit-lite-go"
	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/tests/internal/fakeserver"
	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/wire"
)

func TestReconnectAfterNetworkDrop(t *testing.T) {
	e := newEnv(t)
	e.srv.HostedRTC = true
	s, r := e.startLive()
	first := e.srv.WaitConn(time.Second)

	first.Drop() // 网络中断：没有 close 帧

	r.waitType(t, avatarkit.EventReconnecting)
	second := e.srv.WaitConn(5 * time.Second)
	r.waitType(t, avatarkit.EventReconnected)

	// connid 严格递增；其余 5 个参数原样复用，签名不重算。
	require.Greater(t, connIDOf(t, second), connIDOf(t, first))
	for _, k := range []string{"userid", "taskid", "sess", "usersig", "sdkappid"} {
		require.Equal(t, first.Query.Get(k), second.Query.Get(k), k)
	}
	require.Len(t, e.srv.Creates(), 1, "重连不重建任务")
	require.Empty(t, e.srv.BadQueries())

	// 重连成功后的 StateLive 事件 LiveInfo 为 nil（房间未变，不要重新下发进房信息）。
	var lives []avatarkit.Event
	eventually(t, 2*time.Second, func() bool {
		lives = lives[:0]
		for _, ev := range r.all() {
			if ev.Type == avatarkit.EventStateChanged && ev.State == avatarkit.StateLive {
				lives = append(lives, ev)
			}
		}
		return len(lives) == 2
	}, "应有两次 StateLive")
	require.NotNil(t, lives[0].LiveInfo)
	require.Nil(t, lives[1].LiveInfo, "重连不换房间")

	// 事件顺序：Reconnecting 先于 Reconnected，且成对出现。
	var seq []avatarkit.EventType
	for _, ev := range r.all() {
		if ev.Type == avatarkit.EventReconnecting || ev.Type == avatarkit.EventReconnected {
			seq = append(seq, ev.Type)
		}
	}
	require.Equal(t, []avatarkit.EventType{avatarkit.EventReconnecting, avatarkit.EventReconnected}, seq)

	// 重连后会话继续可用，事件里的 ConnID 已是新连接。
	require.NoError(t, s.Action(testCtx(t), "after reconnect"))
	require.Equal(t, connIDOf(t, second), r.waitType(t, avatarkit.EventReconnected).ConnID)
}

func TestReconnectOnClose1011And1009(t *testing.T) {
	for _, code := range []int{1011, 1009} {
		t.Run(strconv.Itoa(code), func(t *testing.T) {
			e := newEnv(t)
			_, r := e.startLive()
			e.srv.WaitConn(time.Second).Close(code, "")
			r.waitType(t, avatarkit.EventReconnecting)
			e.srv.WaitConn(5 * time.Second)
			r.waitType(t, avatarkit.EventReconnected)
		})
	}
}

func TestReconnectAfterConnIDStaleOnLive(t *testing.T) {
	// Type=44(on_live) 之后服务端以 1000 connid stale 关闭：任务仍在，换更大的 connid 重连。
	e := newEnv(t)
	_, r := e.startLive()
	c := e.srv.WaitConn(time.Second)
	require.NoError(t, c.SendEnvelope(connIDOf(t, c), 0, wire.TypeSvrCloseWs, "task-001",
		map[string]any{"RequestId": "x", "Status": "on_live", "Detail": "stale_connid"}))
	c.Close(1000, "connid stale")
	r.waitType(t, avatarkit.EventReconnecting)
	e.srv.WaitConn(5 * time.Second)
	r.waitType(t, avatarkit.EventReconnected)
}

func TestSendAudioDuringReconnectReturnsReconnecting(t *testing.T) {
	e := newEnv(t)
	var hold atomic.Bool
	hold.Store(true)
	e.srv.OnWSUpgrade(func(n int, _ url.Values) int {
		if n > 1 && hold.Load() {
			return 503 // 重连的前几次尝试被拒，制造一个稳定的「重连中」窗口
		}
		return 0
	})
	s, r := e.startLive()
	e.srv.WaitConn(time.Second).Drop()
	r.waitType(t, avatarkit.EventReconnecting)

	err := s.SendAudio(make([]byte, 960))
	require.Equal(t, avatarkit.CodeReconnecting, asErr(t, err).Code, "不是静默丢弃，也不是 NotLive")
	require.Equal(t, avatarkit.CodeReconnecting, asErr(t, s.Action(testCtx(t), "x")).Code)

	hold.Store(false)
	r.waitType(t, avatarkit.EventReconnected)
	require.NoError(t, s.SendAudio(make([]byte, 960)))
}

func TestReconnectExhaustedBecomesFailed(t *testing.T) {
	e := newEnv(t, withFakeClock())
	e.srv.OnWSUpgrade(func(n int, _ url.Values) int {
		if n > 1 {
			return 503
		}
		return 0
	})
	_, r := e.startLive()
	e.srv.WaitConn(time.Second).Drop()
	stop := e.autoAdvance(time.Second, 2*time.Millisecond)
	defer stop()

	ev := r.waitState(t, avatarkit.StateFailed)
	ee := asErr(t, ev.Err)
	require.Equal(t, "transport", ee.Phase)
	require.Equal(t, avatarkit.DispRecreate, ee.Retry)
	require.Equal(t, "task-001", ee.TaskID)
	require.Equal(t, 1+3, e.srv.WSAttempts(), "首次建连 1 次 + 固定重连 3 次")
	requireState(t, r, avatarkit.StateFailed)
}

func TestReconnectWindowLimit(t *testing.T) {
	// 窗口 25s：用假时钟推进越过窗口，剩余尝试不再发起。
	e := newEnv(t, withFakeClock())
	e.srv.OnWSUpgrade(func(n int, _ url.Values) int {
		if n > 1 {
			return 503
		}
		return 0
	})
	_, r := e.startLive()
	e.srv.WaitConn(time.Second).Drop()
	r.waitType(t, avatarkit.EventReconnecting)

	eventually(t, 5*time.Second, func() bool { return e.srv.WSAttempts() >= 2 }, "应已开始重试")
	e.fake.Advance(30 * time.Second) // 越过 25s 窗口
	stop := e.autoAdvance(time.Second, 2*time.Millisecond)
	defer stop()
	r.waitState(t, avatarkit.StateFailed)
	require.Less(t, e.srv.WSAttempts(), 1+3+1, "窗口耗尽后不再继续尝试")
}

func TestReconnectNotTriggeredByType42(t *testing.T) {
	e := newEnv(t)
	_, r := e.startLive()
	c := e.srv.WaitConn(time.Second)
	require.NoError(t, c.SendEnvelope(connIDOf(t, c), 0, wire.TypeSvrHangupTask, "task-001",
		map[string]any{"Status": "ended", "Detail": "server hangup"}))
	c.Close(1000, "closed by business")
	r.waitState(t, avatarkit.StateEnded)
	time.Sleep(100 * time.Millisecond)
	require.Equal(t, 1, e.srv.WSAttempts())
	for _, ty := range r.types() {
		require.NotEqual(t, avatarkit.EventReconnecting, ty)
	}
}

func TestReconnectDoesNotReplayUnconfirmedCommands(t *testing.T) {
	e := newEnv(t)
	var swallowed atomic.Int32
	e.srv.Hook = func(_ *fakeserver.Conn, env wire.Envelope) bool {
		if env.Type == wire.TypeModify {
			swallowed.Add(1)
			return true // 不回执：命令停在「服务端执行状态未知」
		}
		return false
	}
	s, r := e.startLive()
	first := e.srv.WaitConn(time.Second)

	cmdErr := make(chan error, 1)
	go func() { cmdErr <- s.Action(testCtx(t), "只发一次就够了") }()
	eventually(t, 2*time.Second, func() bool { return swallowed.Load() == 1 }, "命令已发出")

	first.Drop()
	// 断线时等待回执的调用被唤醒（failAllPending），而不是一直挂到超时。
	select {
	case err := <-cmdErr:
		require.Error(t, err)
	case <-time.After(3 * time.Second):
		t.Fatal("pending call not woken on connection loss")
	}

	second := e.srv.WaitConn(5 * time.Second)
	r.waitType(t, avatarkit.EventReconnected)
	time.Sleep(100 * time.Millisecond)
	for _, env := range second.Envelopes() {
		require.NotEqual(t, wire.TypeModify, env.Type, "不得自动重放未确认的 Type=21")
		require.NotEqual(t, wire.TypeDelete, env.Type, "不得自动重放未确认的 Type=31")
	}
	require.Equal(t, int32(1), swallowed.Load())
}

func TestReconnectInitUpstreamUnavailableEndsSession(t *testing.T) {
	e := newEnv(t)
	var inits atomic.Int32
	e.srv.Hook = func(c *fakeserver.Conn, env wire.Envelope) bool {
		if env.Type != wire.TypeConnInit {
			return false
		}
		if inits.Add(1) == 1 {
			return false // 首次建连走默认成功应答
		}
		_ = c.Reply(env, wire.TypeConnInitAck, map[string]any{
			"RequestId": fakeserver.ReqID(env),
			"Error":     map[string]any{"Code": "UpstreamUnavailable", "Message": "task ended"},
		})
		return true
	}
	_, r := e.startLive()
	e.srv.WaitConn(time.Second).Drop()
	ev := r.waitState(t, avatarkit.StateEnded)
	require.Equal(t, avatarkit.CodeUpstreamUnavailable, asErr(t, ev.Err).Code)
	require.Equal(t, 2, e.srv.WSAttempts(), "任务已不可用：不再继续重连")
}

func TestCloseDuringReconnectIsLocal(t *testing.T) {
	e := newEnv(t)
	e.srv.OnWSUpgrade(func(n int, _ url.Values) int {
		if n > 1 {
			return 503
		}
		return 0
	})
	s, r := e.startLive()
	c := e.srv.WaitConn(time.Second)
	c.Drop()
	r.waitType(t, avatarkit.EventReconnecting)

	require.NoError(t, s.Close(testCtx(t)))
	r.waitState(t, avatarkit.StateEnded)
	for _, env := range c.Envelopes() {
		require.NotEqual(t, wire.TypeDelete, env.Type, "重连中 Close 降级为本地关闭，不发 Type=31")
	}
}

func TestCloseWhileLiveButConnectionLost(t *testing.T) {
	// Close 的 Type=31 在回执前连接就断了：按已结束处理，Close 返回 nil 且不重连。
	e := newEnv(t)
	e.srv.Hook = func(c *fakeserver.Conn, env wire.Envelope) bool {
		if env.Type == wire.TypeDelete {
			c.Drop()
			return true
		}
		return false
	}
	s, r := e.startLive()
	require.NoError(t, s.Close(testCtx(t)))
	r.waitState(t, avatarkit.StateEnded)
	require.Equal(t, 1, e.srv.WSAttempts())
}

// connid 必须严格递增：同一毫秒内取 last+1，时钟前进时取毫秒时间戳。
// 用假时钟 + 主动断线触发重连来验证这两条路径（SDK 不暴露 connid 生成器）。
func TestConnIDMonotonic(t *testing.T) {
	e := newEnv(t, withFakeClock())
	_, r := e.startLive()
	c1 := e.srv.WaitConn(time.Second)

	// 时钟未前进：重连走 last+1 路径，必须比上一次大一。
	c1.Drop()
	c2 := e.srv.WaitConn(5 * time.Second)
	r.waitType(t, avatarkit.EventReconnected)
	require.Equal(t, connIDOf(t, c1)+1, connIDOf(t, c2), "同一毫秒内取 last+1")

	// 时钟前进一小时：取毫秒时间戳，且必须大于此前所有值。
	e.fake.Advance(time.Hour)
	want := uint64(e.fake.Now().UnixMilli())
	c2.Drop()
	c3 := e.srv.WaitConn(5 * time.Second)
	require.Equal(t, want, connIDOf(t, c3), "时钟前进后取毫秒时间戳")
	require.Greater(t, connIDOf(t, c3), connIDOf(t, c2))
}
