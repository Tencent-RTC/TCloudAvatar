package tests

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	avatarkit "github.com/Tencent-RTC/tcloud-avatarkit-lite-go"
	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/tests/internal/fakeserver"
	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/wire"
)

func connIDOf(t *testing.T, c *fakeserver.Conn) uint64 {
	t.Helper()
	id, err := strconv.ParseUint(c.Query.Get("connid"), 10, 64)
	require.NoError(t, err)
	return id
}

func TestStartHostedRTC(t *testing.T) {
	e := newEnv(t)
	e.srv.HostedRTC = true
	s := e.create()
	r := record(s)

	require.NoError(t, s.Start(testCtx(t)))

	// Start 返回时首次 StateLive 事件已被 handler 处理（同步投递）。
	require.Equal(t, []avatarkit.State{
		avatarkit.StateStarting, avatarkit.StateInitializing, avatarkit.StateLive,
	}, r.states())
	live := r.waitState(t, avatarkit.StateLive)
	require.NotNil(t, live.LiveInfo)
	require.NotNil(t, live.LiveInfo.RTC)
	require.Equal(t, avatarkit.HostedRtcInfo{
		AppId: "1400000000", RoomId: "room-001", UserId: "rtc-user-001", Token: "rtc-token-secret",
		TokenExpireAt: time.Unix(1793010800, 0),
	}, *live.LiveInfo.RTC)
	require.Equal(t, time.Unix(1793010800, 0), live.LiveInfo.ExpireTime)
	require.Equal(t, "task-001", live.TaskID)
	require.NotZero(t, live.ConnID)
	require.False(t, live.At.IsZero())

	// HTTP 创建只发生一次；WS query 恰好 6 个参数，且 usersig 与 HTTP 的 UserSig 完全相同。
	require.Len(t, e.srv.Creates(), 1)
	require.Empty(t, e.srv.BadQueries())
	c := e.srv.WaitConn(time.Second)
	require.Equal(t, e.userSigOfCreate(t, 0), c.Query.Get("usersig"))
	require.Equal(t, "user_001", c.Query.Get("userid"))
	require.Equal(t, "task-001", c.Query.Get("taskid"))
	require.Equal(t, e.srv.WsSess, c.Query.Get("sess"))
	require.Equal(t, strconv.Itoa(testAppID), c.Query.Get("sdkappid"))
	require.Equal(t, strconv.FormatUint(live.ConnID, 10), c.Query.Get("connid"))
}

func TestStartOwnRTCHasNoHostedInfo(t *testing.T) {
	e := newEnv(t)
	o := defaultOpts()
	o.Rtc = &avatarkit.RtcInfo{RoomId: "room", UserId: "avatar"}
	_, r := e.startLive(o)
	live := r.waitState(t, avatarkit.StateLive)
	require.NotNil(t, live.LiveInfo)
	require.Nil(t, live.LiveInfo.RTC, "自有 RTC 时进房信息由调用方自己提供")
}

func TestStartZeroExpireTimeMeansUnlimited(t *testing.T) {
	e := newEnv(t)
	e.srv.ExpireTime = 0
	_, r := e.startLive()
	require.True(t, r.waitState(t, avatarkit.StateLive).LiveInfo.ExpireTime.IsZero())
}

func TestStartGuards(t *testing.T) {
	e := newEnv(t)
	s, r := e.startLive()

	// Live 时再次 Start 幂等，不重复推送事件，也不重复建连。
	before := len(r.states())
	require.NoError(t, s.Start(testCtx(t)))
	time.Sleep(20 * time.Millisecond)
	require.Len(t, r.states(), before)
	require.Equal(t, 1, e.srv.WSAttempts())

	// 终态后 Start 返回 CodeNotLive。
	require.NoError(t, s.Close(testCtx(t)))
	r.waitState(t, avatarkit.StateEnded)
	require.Equal(t, avatarkit.CodeNotLive, asErr(t, s.Start(testCtx(t))).Code)
}

func TestStartConcurrentCallsOnlyOneConnects(t *testing.T) {
	e := newEnv(t)
	s := e.create()
	var wg sync.WaitGroup
	var ok, inProgress atomic.Int32
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := s.Start(testCtx(t))
			switch {
			case err == nil:
				ok.Add(1) // 赢家，或在其完成后调用（Live 幂等）
			case asErr(t, err).Code == avatarkit.CodeStarting:
				// 别人正在启动：既不是成功也不是参数错误，可退避后重试。
				inProgress.Add(1)
				require.Equal(t, avatarkit.DispBackoff, asErr(t, err).Retry)
			default:
				t.Errorf("unexpected: %v", err)
			}
		}()
	}
	wg.Wait()
	require.GreaterOrEqual(t, ok.Load(), int32(1))
	require.Equal(t, 1, e.srv.WSAttempts(), "并发 Start 不得重复建连")
}

func TestStartRetriesOn503ThenSucceeds(t *testing.T) {
	e := newEnv(t, withFakeClock())
	e.srv.OnWSUpgrade(func(n int, _ url.Values) int {
		if n == 1 {
			return 503
		}
		return 0
	})
	stop := e.autoAdvance(time.Second, 2*time.Millisecond)
	_, r := e.startLive()
	stop()

	require.Equal(t, 2, e.srv.WSAttempts())
	require.Len(t, e.srv.Creates(), 1, "Start 失败重试不得再建一个计费任务")
	requireState(t, r, avatarkit.StateLive)
	require.NotNil(t, r.waitState(t, avatarkit.StateLive).LiveInfo)
}

func TestStartDoesNotRetryOn401(t *testing.T) {
	e := newEnv(t)
	e.srv.OnWSUpgrade(func(_ int, _ url.Values) int { return 401 })
	s := e.create()
	r := record(s)

	ee := asErr(t, s.Start(testCtx(t)))
	require.Equal(t, "handshake", ee.Phase)
	require.Equal(t, 401, ee.HTTPStatus)
	require.Equal(t, avatarkit.DispRecreate, ee.Retry)
	require.Equal(t, "task-001", ee.TaskID)
	require.Equal(t, 1, e.srv.WSAttempts())

	// 首次 Start 失败回到 Idle 而不是终态，且 Event.Err 为 nil。
	idle := r.wait(t, 5*time.Second, func(ev avatarkit.Event) bool {
		return ev.State == avatarkit.StateIdle && ev.Type == avatarkit.EventStateChanged
	})
	require.NoError(t, idle.Err)
	requireState(t, r, avatarkit.StateIdle)
}

func TestStartDoesNotRetryOn400(t *testing.T) {
	e := newEnv(t)
	e.srv.OnWSUpgrade(func(_ int, _ url.Values) int { return 400 })
	s := e.create()
	ee := asErr(t, s.Start(testCtx(t)))
	require.Equal(t, 400, ee.HTTPStatus)
	require.Equal(t, avatarkit.DispFatal, ee.Retry)
	require.Equal(t, 1, e.srv.WSAttempts())
}

func TestStartExhaustedThenRestartable(t *testing.T) {
	e := newEnv(t, withFakeClock())
	var reject atomic.Bool
	reject.Store(true)
	e.srv.OnWSUpgrade(func(_ int, _ url.Values) int {
		if reject.Load() {
			return 503
		}
		return 0
	})
	stop := e.autoAdvance(time.Second, 2*time.Millisecond)
	defer stop()

	s := e.create()
	r := record(s)
	ee := asErr(t, s.Start(testCtx(t)))
	require.Equal(t, 2, e.srv.WSAttempts(), "固定重试：共 2 次")
	require.Equal(t, 503, ee.HTTPStatus)
	require.Equal(t, "task-001", ee.TaskID, "耗尽后 Error.TaskID 非空，便于排障")
	requireState(t, r, avatarkit.StateIdle)
	require.Len(t, e.srv.Creates(), 1)

	// 任务仍有效：同一个 *Session 可以就地再 Start。
	reject.Store(false)
	require.NoError(t, s.Start(testCtx(t)))
	requireState(t, r, avatarkit.StateLive)
	require.Len(t, e.srv.Creates(), 1)
}

func TestStartRetriesOnInitTimeout(t *testing.T) {
	e := newEnv(t, withFakeClock())
	var inits atomic.Int32
	e.srv.Hook = func(c *fakeserver.Conn, env wire.Envelope) bool {
		if env.Type != wire.TypeConnInit {
			return false
		}
		if inits.Add(1) == 1 {
			_ = c.Reply(env, wire.TypeConnInitAck, map[string]any{
				"RequestId": fakeserver.ReqID(env),
				"Error":     map[string]any{"Code": "InitTimeout", "Message": "component initialization unavailable"},
			})
			return true
		}
		return false
	}
	stop := e.autoAdvance(time.Second, 2*time.Millisecond)
	_, r := e.startLive()
	stop()
	require.Equal(t, int32(2), inits.Load())
	requireState(t, r, avatarkit.StateLive)
	require.Len(t, e.srv.Creates(), 1)

	// 第二次建连必须使用更大的 connid。
	c1, c2 := e.srv.WaitConn(time.Second), e.srv.WaitConn(time.Second)
	require.Greater(t, connIDOf(t, c2), connIDOf(t, c1))
}

func TestStartDoesNotRetryOnUpstreamUnavailable(t *testing.T) {
	for _, code := range []string{"UpstreamUnavailable", "ResourceUnavailable"} {
		t.Run(code, func(t *testing.T) {
			e := newEnv(t)
			e.srv.Hook = func(c *fakeserver.Conn, env wire.Envelope) bool {
				if env.Type != wire.TypeConnInit {
					return false
				}
				_ = c.Reply(env, wire.TypeConnInitAck, map[string]any{
					"RequestId": fakeserver.ReqID(env),
					"Error":     map[string]any{"Code": code, "Message": "gone"},
				})
				return true
			}
			s := e.create()
			r := record(s)
			ee := asErr(t, s.Start(testCtx(t)))
			require.Equal(t, "init", ee.Phase)
			require.Equal(t, avatarkit.Code(code), ee.Code)
			require.Equal(t, avatarkit.DispRecreate, ee.Retry)
			require.Equal(t, 1, e.srv.WSAttempts())
			requireState(t, r, avatarkit.StateIdle)
		})
	}
}

func TestStartInitTimeoutViaFakeClock(t *testing.T) {
	e := newEnv(t, withFakeClock())
	got := make(chan struct{}, 4)
	e.srv.Hook = func(_ *fakeserver.Conn, env wire.Envelope) bool {
		if env.Type == wire.TypeConnInit {
			got <- struct{}{}
			return true // 吞掉：协议对未回复的请求不会有任何回执
		}
		return false
	}
	s := e.create()
	errCh := make(chan error, 1)
	go func() { errCh <- s.Start(testCtx(t)) }()

	<-got
	require.True(t, e.fake.BlockUntil(1, time.Second))
	e.fake.Advance(34 * time.Second)
	select {
	case err := <-errCh:
		t.Fatalf("Start returned before the 35s init timeout: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	e.fake.Advance(2 * time.Second)
	select {
	case err := <-errCh:
		require.Equal(t, avatarkit.CodeTimeout, asErr(t, err).Code)
	case <-time.After(5 * time.Second):
		t.Fatal("Start did not time out")
	}
}

func TestStartContextCancel(t *testing.T) {
	e := newEnv(t)
	e.srv.Hook = func(_ *fakeserver.Conn, env wire.Envelope) bool { return env.Type == wire.TypeConnInit }
	s := e.create()
	r := record(s)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	require.Equal(t, avatarkit.CodeTimeout, asErr(t, s.Start(ctx)).Code)
	requireState(t, r, avatarkit.StateIdle)
}

func TestCommandsRequireLive(t *testing.T) {
	e := newEnv(t)
	s := e.create()
	ctx := testCtx(t)
	for name, fn := range map[string]func() error{
		"Action":    func() error { return s.Action(ctx, "wave") },
		"Interrupt": func() error { return s.Interrupt(ctx) },
		"ResetPose": func() error { return s.ResetPose(ctx) },
		"SendAudio": func() error { return s.SendAudio(make([]byte, 960)) },
	} {
		require.Equal(t, avatarkit.CodeNotLive, asErr(t, fn()).Code, name)
	}
}

func TestCommandPayloads(t *testing.T) {
	e := newEnv(t)
	s, _ := e.startLive()
	c := e.srv.WaitConn(time.Second)
	ctx := testCtx(t)

	require.NoError(t, s.Action(ctx, "挥手"))
	require.NoError(t, s.Interrupt(ctx))
	require.NoError(t, s.ResetPose(ctx))

	var modifies []wire.Envelope
	for _, env := range c.Envelopes() {
		if env.Type == wire.TypeModify {
			modifies = append(modifies, env)
		}
	}
	require.Len(t, modifies, 3)

	payload := func(i int) map[string]any {
		var m map[string]any
		require.NoError(t, json.Unmarshal(modifies[i].Payload, &m))
		require.NotEmpty(t, m["RequestId"])
		delete(m, "RequestId")
		return m
	}
	require.Equal(t, map[string]any{"TextControl": map[string]any{"Text": "挥手", "Outputs": []any{"act"}}}, payload(0))
	require.Equal(t, map[string]any{"Interrupt": map[string]any{}}, payload(1))
	require.Equal(t, map[string]any{"ResetPose": map[string]any{}}, payload(2))

	// 信封：ConnId 等于建连的 connid，TaskId 一致，SeqId 递增。
	connID := connIDOf(t, c)
	for i, env := range modifies {
		require.EqualValues(t, connID, env.ConnID)
		require.Equal(t, "task-001", env.TaskID)
		require.Equal(t, "Modify", env.Name)
		if i > 0 {
			require.Greater(t, env.SeqID, modifies[i-1].SeqID)
		}
	}
}

func TestCommandInvalidInput(t *testing.T) {
	e := newEnv(t)
	s, _ := e.startLive()
	ctx := testCtx(t)
	require.Equal(t, avatarkit.CodeInvalidCommand, asErr(t, s.Action(ctx, "")).Code)
	long := make([]rune, wire.MaxTextLen+1)
	for i := range long {
		long[i] = '好'
	}
	require.Equal(t, avatarkit.CodeInvalidCommand, asErr(t, s.Action(ctx, string(long))).Code)
	require.NoError(t, s.Action(ctx, string(long[:wire.MaxTextLen])))
}

func TestModifyAckErrors(t *testing.T) {
	e := newEnv(t)
	e.srv.Hook = func(c *fakeserver.Conn, env wire.Envelope) bool {
		if env.Type != wire.TypeModify {
			return false
		}
		var p map[string]json.RawMessage
		_ = json.Unmarshal(env.Payload, &p)
		code := "OperationFailed"
		if _, ok := p["ResetPose"]; !ok {
			code = "UnsupportedOperation"
		}
		_ = c.Reply(env, wire.TypeModifyAck, map[string]any{
			"RequestId": fakeserver.ReqID(env), "Error": map[string]any{"Code": code, "Message": "nope"},
		})
		return true
	}
	s, _ := e.startLive()
	ctx := testCtx(t)

	ee := asErr(t, s.ResetPose(ctx))
	require.Equal(t, avatarkit.CodeOperationFailed, ee.Code)
	require.Equal(t, "modify", ee.Phase)
	require.Equal(t, "task-001", ee.TaskID)
	require.NotEmpty(t, ee.ReqID)
	require.False(t, ee.Temporary(), "OperationFailed 是 DispFatal")

	require.Equal(t, avatarkit.CodeUnsupportedOperation, asErr(t, s.Action(ctx, "hi")).Code)
}

func TestResetPoseWaitsForFinalResult(t *testing.T) {
	e := newEnv(t)
	release := make(chan struct{})
	e.srv.Hook = func(c *fakeserver.Conn, env wire.Envelope) bool {
		if env.Type != wire.TypeModify {
			return false
		}
		go func() {
			<-release
			_ = c.Reply(env, wire.TypeModifyAck, map[string]any{"RequestId": fakeserver.ReqID(env), "Status": "on_live"})
		}()
		return true
	}
	s, _ := e.startLive()
	done := make(chan error, 1)
	go func() { done <- s.ResetPose(testCtx(t)) }()
	select {
	case <-done:
		t.Fatal("ResetPose must wait for the final result")
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	require.NoError(t, <-done)
}

func TestResetPoseServerTimeoutIsRelayed(t *testing.T) {
	// 服务端在 10s 时回 OperationTimeout；客户端多等 2s 余量，原样转达而不是被本地超时抢先。
	e := newEnv(t, withFakeClock())
	e.srv.Hook = func(c *fakeserver.Conn, env wire.Envelope) bool {
		if env.Type != wire.TypeModify {
			return false
		}
		go func() {
			time.Sleep(50 * time.Millisecond)
			_ = c.Reply(env, wire.TypeModifyAck, map[string]any{
				"RequestId": fakeserver.ReqID(env),
				"Error":     map[string]any{"Code": "OperationTimeout", "Message": "command timeout"},
			})
		}()
		return true
	}
	s, _ := e.startLive()
	ee := asErr(t, s.ResetPose(testCtx(t)))
	require.Equal(t, avatarkit.CodeOperationTimeout, ee.Code)
	require.True(t, ee.Temporary(), "OperationTimeout 可重试")
}

func TestModifyTimesOutWhenServerSilent(t *testing.T) {
	e := newEnv(t, withFakeClock())
	got := make(chan struct{}, 1)
	e.srv.Hook = func(_ *fakeserver.Conn, env wire.Envelope) bool {
		if env.Type == wire.TypeModify {
			got <- struct{}{}
			return true
		}
		return false
	}
	s, _ := e.startLive()
	errCh := make(chan error, 1)
	go func() { errCh <- s.Action(testCtx(t), "hi") }()
	<-got
	require.True(t, e.fake.BlockUntil(1, time.Second))
	e.fake.Advance(16 * time.Second) // > 15s
	select {
	case err := <-errCh:
		ee := asErr(t, err)
		require.Equal(t, avatarkit.CodeTimeout, ee.Code)
		require.Equal(t, "modify", ee.Phase)
	case <-time.After(5 * time.Second):
		t.Fatal("Action did not time out")
	}
}

// 信令配对必须严格：SeqId 不符、ConnId 不符、坏信封、未知 Type 都不能满足等待中的请求。
func TestSignalPairingIsStrict(t *testing.T) {
	e := newEnv(t)
	release := make(chan struct{})
	e.srv.Hook = func(c *fakeserver.Conn, env wire.Envelope) bool {
		if env.Type != wire.TypeModify {
			return false
		}
		// 先发四类「不该被采纳」的消息。
		_ = c.SendEnvelope(uint64(env.ConnID), uint64(env.SeqID)+100, wire.TypeModifyAck, env.TaskID,
			map[string]any{"RequestId": "wrong-seq", "Error": map[string]any{"Code": "InternalError"}})
		_ = c.SendEnvelope(uint64(env.ConnID)+1, uint64(env.SeqID), wire.TypeModifyAck, env.TaskID,
			map[string]any{"RequestId": "wrong-conn", "Error": map[string]any{"Code": "InternalError"}})
		_ = c.SendRaw([]byte(`{not json`))
		_ = c.SendEnvelope(uint64(env.ConnID), 0, 34, env.TaskID, map[string]any{}) // 已废弃的 Type=34
		go func() {
			<-release // 真实的回执最后才发
			_ = c.Reply(env, wire.TypeModifyAck, map[string]any{"RequestId": fakeserver.ReqID(env), "Status": "on_live"})
		}()
		return true
	}
	s, _ := e.startLive()
	done := make(chan error, 1)
	go func() { done <- s.Action(testCtx(t), "hi") }()
	select {
	case err := <-done:
		t.Fatalf("wrong replies must not satisfy the request: %v", err)
	case <-time.After(200 * time.Millisecond):
	}
	close(release)
	require.NoError(t, <-done)
}

func TestCloseLive(t *testing.T) {
	e := newEnv(t)
	s, r := e.startLive()
	c := e.srv.WaitConn(time.Second)

	require.NoError(t, s.Close(testCtx(t)))
	ended := r.waitState(t, avatarkit.StateEnded)
	require.NoError(t, ended.Err, "主动 Close 的终态没有错误原因")
	require.NotZero(t, ended.ConnID, "终态事件也应携带当前连接序号")
	require.Contains(t, r.states(), avatarkit.StateEnding)

	var deletes int
	for _, env := range c.Envelopes() {
		if env.Type == wire.TypeDelete {
			deletes++
		}
	}
	require.Equal(t, 1, deletes)

	// 幂等。
	require.NoError(t, s.Close(testCtx(t)))
	require.NoError(t, s.Close(testCtx(t)))

	// 终态后命令返回 NotLive。
	require.Equal(t, avatarkit.CodeNotLive, asErr(t, s.Action(testCtx(t), "x")).Code)
}

func TestCloseIdleIsLocalAndSendsNothing(t *testing.T) {
	e := newEnv(t)
	s := e.create()
	r := record(s)
	require.NoError(t, s.Close(testCtx(t)))
	r.waitState(t, avatarkit.StateEnded)
	require.Equal(t, 0, e.srv.WSAttempts(), "Idle 时 Close 降级为本地关闭，不建连、不发 Type=31")
	require.Equal(t, avatarkit.CodeNotLive, asErr(t, s.Start(testCtx(t))).Code)
}

func TestCloseDeleteResourceNotFoundIsEnded(t *testing.T) {
	e := newEnv(t)
	e.srv.Hook = func(c *fakeserver.Conn, env wire.Envelope) bool {
		if env.Type != wire.TypeDelete {
			return false
		}
		_ = c.Reply(env, wire.TypeDeleteAck, map[string]any{
			"RequestId": fakeserver.ReqID(env), "Error": map[string]any{"Code": "ResourceNotFound", "Message": "gone"},
		})
		return true
	}
	s, r := e.startLive()
	require.NoError(t, s.Close(testCtx(t)), "ResourceNotFound 是可预期的，不应作为错误返回")
	r.waitState(t, avatarkit.StateEnded)
}

func TestCloseWhenServerSilentDegradesToLocalClose(t *testing.T) {
	e := newEnv(t, withFakeClock())
	got := make(chan struct{}, 1)
	e.srv.Hook = func(_ *fakeserver.Conn, env wire.Envelope) bool {
		if env.Type == wire.TypeDelete {
			got <- struct{}{}
			return true
		}
		return false
	}
	s, r := e.startLive()
	errCh := make(chan error, 1)
	go func() { errCh <- s.Close(testCtx(t)) }()
	<-got
	require.True(t, e.fake.BlockUntil(1, time.Second))
	e.fake.Advance(11 * time.Second)
	select {
	case err := <-errCh:
		require.Equal(t, avatarkit.CodeTimeout, asErr(t, err).Code)
	case <-time.After(5 * time.Second):
		t.Fatal("Close hung")
	}
	// 优雅路径失败仍必须释放本地资源：返回后会话一定是终态。
	requireState(t, r, avatarkit.StateEnded)
}

func TestCloseEndingWaitsForServerToCloseConnection(t *testing.T) {
	e := newEnv(t)
	e.srv.Hook = func(c *fakeserver.Conn, env wire.Envelope) bool {
		if env.Type != wire.TypeDelete {
			return false
		}
		_ = c.Reply(env, wire.TypeDeleteAck, map[string]any{"RequestId": fakeserver.ReqID(env), "Status": "ending"})
		go func() {
			time.Sleep(100 * time.Millisecond)
			c.Close(1000, "closed by business")
		}()
		return true
	}
	s, r := e.startLive()
	start := time.Now()
	require.NoError(t, s.Close(testCtx(t)))
	require.GreaterOrEqual(t, time.Since(start), 90*time.Millisecond, "Close 要等服务端关闭连接，而不是自己立刻关")
	require.Contains(t, r.states(), avatarkit.StateEnding)
	requireState(t, r, avatarkit.StateEnded)
}

func TestSvrHangupTerminates(t *testing.T) {
	cases := []struct {
		status string
		want   avatarkit.State
	}{
		{"ended", avatarkit.StateEnded},
		{"failed", avatarkit.StateFailed},
	}
	for _, c := range cases {
		t.Run(c.status, func(t *testing.T) {
			e := newEnv(t)
			var swallowed atomic.Int32
			e.srv.Hook = func(_ *fakeserver.Conn, env wire.Envelope) bool {
				if env.Type == wire.TypeModify {
					swallowed.Add(1) // 不回执：模拟断线前未确认的指令
					return true
				}
				return false
			}
			s, r := e.startLive()
			conn := e.srv.WaitConn(time.Second)

			pending := make(chan error, 1)
			go func() { pending <- s.Action(testCtx(t), "hi") }()
			eventually(t, 2*time.Second, func() bool { return swallowed.Load() == 1 }, "命令应已发出并等待回执")

			require.NoError(t, conn.SendEnvelope(connIDOf(t, conn), 0, wire.TypeSvrHangupTask, "task-001",
				map[string]any{"RequestId": "svr-hangup-1", "Status": c.status, "Detail": "reach duration limit"}))

			ev := r.waitState(t, c.want)
			require.Error(t, ev.Err, "非主动结束必须带终结原因")
			ee := asErr(t, ev.Err)
			require.Equal(t, "reach duration limit", ee.Detail)
			require.Equal(t, "task-001", ev.TaskID)

			// 等待中的调用必须被唤醒，而不是一直挂到超时。
			select {
			case err := <-pending:
				require.Error(t, err)
			case <-time.After(2 * time.Second):
				t.Fatal("pending call was not woken on terminate")
			}
			require.Equal(t, 1, e.srv.WSAttempts(), "Type=42 不重连")
		})
	}
}

func TestSvrCloseWsEndedTerminates(t *testing.T) {
	e := newEnv(t)
	_, r := e.startLive()
	conn := e.srv.WaitConn(time.Second)
	require.NoError(t, conn.SendEnvelope(connIDOf(t, conn), 0, wire.TypeSvrCloseWs, "task-001",
		map[string]any{"RequestId": "x", "Status": "ended", "Detail": "heartbeat timeout"}))
	ev := r.waitState(t, avatarkit.StateEnded)
	require.Equal(t, "heartbeat timeout", asErr(t, ev.Err).Detail)
	require.Equal(t, 1, e.srv.WSAttempts())
}

func TestServerClosedByBusinessDoesNotReconnect(t *testing.T) {
	e := newEnv(t)
	_, r := e.startLive()
	e.srv.WaitConn(time.Second).Close(1000, "closed by business")
	ev := r.waitState(t, avatarkit.StateEnded)
	require.Equal(t, 1000, asErr(t, ev.Err).CloseCode)
	require.Equal(t, 1, e.srv.WSAttempts())
}

func TestSupersededDoesNotReconnect(t *testing.T) {
	e := newEnv(t)
	_, r := e.startLive()
	e.srv.WaitConn(time.Second).Close(1000, "superseded")
	ev := r.waitState(t, avatarkit.StateEnded)
	require.Equal(t, avatarkit.CodeConnIDStale, asErr(t, ev.Err).Code)
	require.Equal(t, 1, e.srv.WSAttempts())
}

func TestSendAudioChunking(t *testing.T) {
	e := newEnv(t)
	s, _ := e.startLive()
	c := e.srv.WaitConn(time.Second)

	pcm := make([]byte, 2500) // 960 + 960 + 580
	for i := range pcm {
		pcm[i] = byte(i)
	}
	require.NoError(t, s.SendAudio(pcm))
	eventually(t, 2*time.Second, func() bool { return len(c.Frames()) == 3 }, "应切成 3 帧")

	var got []byte
	for i, f := range c.Frames() {
		body, err := wire.DecodeFrame(f)
		require.NoError(t, err)
		if i < 2 {
			require.Len(t, body, 960)
		} else {
			require.Len(t, body, 580)
		}
		got = append(got, body...)
	}
	require.Equal(t, pcm, got)

	require.NoError(t, s.SendAudio(nil), "空数据直接忽略")
	require.Equal(t, avatarkit.CodeFrameTooLarge,
		asErr(t, s.SendAudio(make([]byte, wire.MaxMessageSize))).Code)
}

func TestSendAudioConcurrentKeepsFramesWellFormed(t *testing.T) {
	e := newEnv(t)
	s, _ := e.startLive()
	c := e.srv.WaitConn(time.Second)

	const goroutines, per = 100, 3
	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < per; i++ {
				if err := s.SendAudio(make([]byte, 960)); err != nil {
					t.Errorf("SendAudio: %v", err)
				}
			}
		}()
	}
	wg.Wait()
	eventually(t, 5*time.Second, func() bool { return len(c.Frames()) == goroutines*per }, "帧数应完整")
	for _, f := range c.Frames() {
		_, err := wire.DecodeFrame(f)
		require.NoError(t, err)
	}
}

func TestEventHandlerPanicIsIsolated(t *testing.T) {
	e := newEnv(t)
	s := e.create()
	var order []string
	var mu sync.Mutex
	add := func(x string) { mu.Lock(); order = append(order, x); mu.Unlock() }
	s.On(avatarkit.EventStateChanged, func(avatarkit.Event) { add("a") })
	s.On(avatarkit.EventStateChanged, func(ev avatarkit.Event) {
		if ev.State == avatarkit.StateLive {
			panic("handler bug")
		}
		add("b")
	})
	s.On(avatarkit.EventStateChanged, func(avatarkit.Event) { add("c") })
	s.On(avatarkit.EventStateChanged, nil) // 忽略 nil

	require.NoError(t, s.Start(testCtx(t)))
	require.NoError(t, s.Action(testCtx(t), "still works"), "handler panic 不影响 SDK")

	mu.Lock()
	defer mu.Unlock()
	// 注册顺序稳定；panic 的 handler 之后的 handler 仍被调用。
	require.Equal(t, []string{"a", "b", "c", "a", "b", "c", "a", "c"}, order)
}

func TestTerminalEventDeliveredEvenIfHandlerIsSlow(t *testing.T) {
	e := newEnv(t)
	s := e.create()
	gate := make(chan struct{})
	var got atomic.Int32
	s.On(avatarkit.EventStateChanged, func(ev avatarkit.Event) {
		if ev.State == avatarkit.StateStarting {
			<-gate // 卡住 dispatcher
		}
		if ev.State == avatarkit.StateEnded {
			got.Add(1)
		}
	})
	startErr := make(chan error, 1)
	go func() { startErr <- s.Start(testCtx(t)) }()
	time.Sleep(50 * time.Millisecond)

	closed := make(chan struct{})
	go func() { _ = s.Close(testCtx(t)); close(closed) }()
	time.Sleep(50 * time.Millisecond)
	close(gate)
	<-closed
	<-startErr
	eventually(t, 2*time.Second, func() bool { return got.Load() == 1 }, "终态事件必达")
}

func TestOnConcurrentWithDispatch(t *testing.T) {
	e := newEnv(t)
	s := e.create()
	var wg sync.WaitGroup
	stop := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
				s.On(avatarkit.EventWarning, func(avatarkit.Event) {})
			}
		}
	}()
	require.NoError(t, s.Start(testCtx(t)))
	require.NoError(t, s.Close(testCtx(t)))
	close(stop)
	wg.Wait()
}

// handler 在 dispatcher 协程里同步调用 Close：Close 不能在等待「自己派发的事件」上自锁，
// terminate 的终态投递也不能把调用方堵死。
func TestCloseFromInsideHandlerDoesNotDeadlock(t *testing.T) {
	e := newEnv(t)
	s := e.create()
	r := record(s)
	done := make(chan struct{})
	var once sync.Once
	s.On(avatarkit.EventStateChanged, func(ev avatarkit.Event) {
		if ev.State != avatarkit.StateLive {
			return
		}
		once.Do(func() {
			if err := s.Close(testCtx(t)); err != nil {
				t.Errorf("Close from handler: %v", err)
			}
			close(done)
		})
	})
	require.NoError(t, s.Start(testCtx(t))) // 首次 StateLive 是同步投递的：Close 就发生在 handler 里
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Close from inside a handler deadlocked")
	}
	r.waitState(t, avatarkit.StateEnded)
	requireState(t, r, avatarkit.StateEnded)
}

// 服务端把凭证回显到 Detail 时整条替换，而不是尝试部分打码。
func TestServerDetailIsRedacted(t *testing.T) {
	e := newEnv(t)
	_, r := e.startLive()
	c := e.srv.WaitConn(time.Second)
	detail := "ended because sess=" + e.srv.WsSess + " was revoked"
	require.NoError(t, c.SendEnvelope(connIDOf(t, c), 0, wire.TypeSvrHangupTask, "task-001",
		map[string]any{"Status": "ended", "Detail": detail}))

	ev := r.waitState(t, avatarkit.StateEnded)
	require.Equal(t, "[redacted]", ev.Detail)
	require.NotContains(t, ev.Err.Error(), e.srv.WsSess)
	require.NotContains(t, e.logs.String(), e.srv.WsSess)

}

// Type=6 回执的边界形态：TokenExpireAt 非数字、ExpireTime=0、无 RTCInfo。
func TestInitAckEdgeCases(t *testing.T) {
	e := newEnv(t)
	e.srv.Hook = func(c *fakeserver.Conn, env wire.Envelope) bool {
		if env.Type != wire.TypeConnInit {
			return false
		}
		_ = c.Reply(env, wire.TypeConnInitAck, map[string]any{
			"RequestId": fakeserver.ReqID(env), "Status": "on_live", "ExpireTime": 0,
			"RTCInfo": map[string]any{
				"AppId": "1", "ChannelId": "c", "UserId": "u", "Token": "t",
				"TokenExpireAt": "not-a-number",
			},
		})
		return true
	}
	_, r := e.startLive()
	li := r.waitState(t, avatarkit.StateLive).LiveInfo
	require.NotNil(t, li)
	require.True(t, li.ExpireTime.IsZero(), "ExpireTime=0 表示不限时长")
	require.NotNil(t, li.RTC)
	require.True(t, li.RTC.TokenExpireAt.IsZero(), "无法解析的 TokenExpireAt 退化为零值")

	// 无 RTCInfo（自有 RTC 视角）
	e2 := newEnv(t)
	e2.srv.Hook = func(c *fakeserver.Conn, env wire.Envelope) bool {
		if env.Type != wire.TypeConnInit {
			return false
		}
		_ = c.Reply(env, wire.TypeConnInitAck, map[string]any{
			"RequestId": fakeserver.ReqID(env), "Status": "on_live", "ExpireTime": 1793010800,
		})
		return true
	}
	_, r2 := e2.startLive()
	li2 := r2.waitState(t, avatarkit.StateLive).LiveInfo
	require.NotNil(t, li2)
	require.Nil(t, li2.RTC)
	require.Equal(t, time.Unix(1793010800, 0), li2.ExpireTime)
}

func TestStateStrings(t *testing.T) {
	for st := avatarkit.StateIdle; st <= avatarkit.StateFailed; st++ {
		require.NotEqual(t, "unknown", st.String())
	}
	require.True(t, avatarkit.StateEnded.IsTerminal() && avatarkit.StateFailed.IsTerminal())
	require.False(t, avatarkit.StateLive.IsTerminal() || avatarkit.StateEnding.IsTerminal() || avatarkit.StateIdle.IsTerminal())
	for et := avatarkit.EventStateChanged; et <= avatarkit.EventWarning; et++ {
		require.NotEqual(t, "unknown", et.String())
	}
}

// 握手失败的 URL 里含 sess / usersig：错误文本、Unwrap 链与日志都不得泄露。
func TestHandshakeErrorDoesNotLeakURL(t *testing.T) {
	e := newEnv(t, withWSBaseURL("ws://127.0.0.1:1/ws-conn/")) // 必然拒绝连接
	s := e.create()
	r := record(s)
	ee := asErr(t, s.Start(testCtx(t)))
	require.Equal(t, avatarkit.CodeTransport, ee.Code)
	require.Equal(t, avatarkit.DispBackoff, ee.Retry)

	for _, secret := range []string{e.srv.WsSess, e.userSigOfCreate(t, 0), testSecret} {
		require.NotContains(t, ee.Error(), secret)
		if u := ee.Unwrap(); u != nil {
			require.NotContains(t, u.Error(), secret)
		}
		require.NotContains(t, e.logs.String(), secret)
	}
	requireState(t, r, avatarkit.StateIdle)
}

// 并发的第二个 Close 不能提前返回：调用方会把「返回 nil」当成「资源已释放」。
// 这里让服务端延迟回执 Type=32，两个 Close 都必须在会话进入终态之后才返回。
func TestCloseConcurrentWaitsForTerminal(t *testing.T) {
	e := newEnv(t)
	e.srv.Hook = func(_ *fakeserver.Conn, env wire.Envelope) bool { return env.Type == wire.TypeDelete }
	s, r := e.startLive()
	c := e.srv.WaitConn(time.Second)

	// 手工受理删除：稍后回执，再按正常路径关闭连接。
	delay := 200 * time.Millisecond
	go func() {
		time.Sleep(delay)
		var req wire.Envelope
		for _, env := range c.Envelopes() {
			if env.Type == wire.TypeDelete {
				req = env
			}
		}
		_ = c.Reply(req, wire.TypeDeleteAck, map[string]any{"RequestId": fakeserver.ReqID(req), "Status": "ending"})
		c.Close(1000, "closed by business")
	}()

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs[i] = s.Close(testCtx(t))
		}(i)
	}
	wg.Wait()

	for _, err := range errs {
		require.NoError(t, err)
	}
	requireState(t, r, avatarkit.StateEnded)
}

// Close 在 StateEnding（另一个 Close 已发出 Type=31）时也不能立即返回。
func TestCloseFromEndingWaitsForTerminal(t *testing.T) {
	e := newEnv(t)
	e.srv.Hook = func(_ *fakeserver.Conn, env wire.Envelope) bool { return env.Type == wire.TypeDelete }
	s, r := e.startLive()
	c := e.srv.WaitConn(time.Second)

	closed := make(chan error, 1)
	go func() { closed <- s.Close(testCtx(t)) }()

	// 等服务端收到 Type=31，确认此刻处于 Ending。
	eventually(t, 5*time.Second, func() bool {
		for _, env := range c.Envelopes() {
			if env.Type == wire.TypeDelete {
				return true
			}
		}
		return false
	}, "服务端未收到 Type=31")

	// 此刻服务端还没回执：第二个 Close 必须阻塞等待终态，而不是立刻返回 nil。
	done := make(chan error, 1)
	go func() { done <- s.Close(testCtx(t)) }()
	select {
	case err := <-done:
		t.Fatalf("第二个 Close 在会话未终结时提前返回: %v", err)
	case <-time.After(100 * time.Millisecond):
	}

	var req wire.Envelope
	for _, env := range c.Envelopes() {
		if env.Type == wire.TypeDelete {
			req = env
		}
	}
	_ = c.Reply(req, wire.TypeDeleteAck, map[string]any{"RequestId": fakeserver.ReqID(req), "Status": "ending"})
	c.Close(1000, "closed by business")

	require.NoError(t, <-done)
	// s.done 关闭早于终态事件被 handler 处理，这里等事件而不是直接读 lastState。
	r.waitState(t, avatarkit.StateEnded)
	require.NoError(t, <-closed)
}

// Create 返回非 connecting 的 Status 时必须在 Create 阶段暴露，而不是留到 Start 的 Type=6。
func TestCreateRejectsUnexpectedStatus(t *testing.T) {
	e := newEnv(t)
	e.srv.OnCreate(func(_ int, req fakeserver.CreateReq) any {
		return map[string]any{"Response": map[string]any{
			"RequestId": "r", "TaskId": "task-x", "WsSess": "sess-x", "Status": "ended", "Detail": "already ended",
		}}
	})
	_, err := e.client.CreateAvatarSession(testCtx(t), defaultOpts())
	ee := asErr(t, err)
	require.Equal(t, "create", ee.Phase)
	require.Equal(t, avatarkit.CodeOperationFailed, ee.Code)
	require.Contains(t, ee.Message, "ended")
}

// 调用方主动取消与「等超时」不是一回事：前者 DispFatal，后者 DispRetry。
func TestStartContextCanceledIsNotTimeout(t *testing.T) {
	e := newEnv(t)
	e.srv.Hook = func(_ *fakeserver.Conn, env wire.Envelope) bool { return env.Type == wire.TypeConnInit }
	s := e.create()
	r := record(s)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()
	ee := asErr(t, s.Start(ctx))
	require.Equal(t, avatarkit.CodeClosed, ee.Code, "主动取消不得报成 sdkTimeout")
	require.Equal(t, avatarkit.DispFatal, ee.Retry)
	requireState(t, r, avatarkit.StateIdle)
}
