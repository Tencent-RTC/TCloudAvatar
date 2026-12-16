package tests

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	avatarkit "github.com/Tencent-RTC/tcloud-avatarkit-lite-go"
	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/tests/internal/fakeserver"
)

func TestNewClientValidation(t *testing.T) {
	cases := []struct {
		name string
		opts avatarkit.ClientOptions
		code avatarkit.Code // 期望的 *Error.Code；空表示普通 error
		ok   bool
	}{
		{"ok minimal", avatarkit.ClientOptions{SDKAppID: 1, SecretKey: "k"}, "", true},
		{"ok overseas", avatarkit.ClientOptions{SDKAppID: 1, SecretKey: "k", Region: avatarkit.RegionOverseas}, "", true},
		{"zero app id", avatarkit.ClientOptions{SecretKey: "k"}, "", false},
		{"empty secret", avatarkit.ClientOptions{SDKAppID: 1}, avatarkit.CodeSigSecretMissing, false},
		{"both missing", avatarkit.ClientOptions{}, "", false},
		{"unknown region", avatarkit.ClientOptions{SDKAppID: 1, SecretKey: "k", Region: avatarkit.Region(9)}, "", false},
		{"negative expire", avatarkit.ClientOptions{SDKAppID: 1, SecretKey: "k", UserSigExpire: -time.Second}, avatarkit.CodeSigExpireInvalid, false},
		{"expire over 30d", avatarkit.ClientOptions{SDKAppID: 1, SecretKey: "k", UserSigExpire: 30*24*time.Hour + time.Second}, avatarkit.CodeSigExpireInvalid, false},
		{"expire exactly 30d", avatarkit.ClientOptions{SDKAppID: 1, SecretKey: "k", UserSigExpire: 30 * 24 * time.Hour}, "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cl, err := avatarkit.NewClient(c.opts)
			if c.ok {
				require.NoError(t, err)
				require.NotNil(t, cl)
				return
			}
			require.Error(t, err)
			require.Nil(t, cl)
			if c.code != "" {
				var e *avatarkit.Error
				require.True(t, errors.As(err, &e))
				require.Equal(t, c.code, e.Code)
			}
		})
	}
}

func TestNewClientErrorMentionsAppIDButNotSecret(t *testing.T) {
	_, err := avatarkit.NewClient(avatarkit.ClientOptions{SDKAppID: 1400000123})
	require.ErrorContains(t, err, "1400000123")
}

// 默认 UserSigExpire 是 24h：从请求体里的 TLS.expire 反解验证（无需访问内部配置）。
func TestNewClientDefaultUserSigExpire(t *testing.T) {
	e := newEnv(t)
	e.create()
	p := decodeUserSig(t, e.userSigOfCreate(t, 0))
	require.EqualValues(t, 86400, p["TLS.expire"])
}

func TestNewClientExplicitUserSigExpire(t *testing.T) {
	e := newEnv(t, withClientOptions(func(o *avatarkit.ClientOptions) { o.UserSigExpire = 2 * time.Hour }))
	e.create()
	p := decodeUserSig(t, e.userSigOfCreate(t, 0))
	require.EqualValues(t, 7200, p["TLS.expire"])
}

func TestNewClientNegativeRequestTimeoutWarns(t *testing.T) {
	e := newEnv(t, withClientOptions(func(o *avatarkit.ClientOptions) { o.RequestTimeout = -time.Second }))
	e.create()
	require.Contains(t, e.logs.String(), "negative RequestTimeout")
}

// 重试退避切片必须被拷贝：调用方事后改自己手里的 slice 不应影响已构造的 Client。
func TestNewClientDoesNotAliasOptions(t *testing.T) {
	backoff := []time.Duration{0}
	e := newEnv(t, withClientOptions(func(o *avatarkit.ClientOptions) {
		o.CreateRetryMaxAttempts = 2
		o.CreateRetryBackoff = backoff
	}))
	backoff[0] = time.Hour // 若未拷贝，重试会睡一小时
	e.srv.OnCreate(func(n int, req fakeserver.CreateReq) any {
		if n == 1 {
			return fakeserver.ErrorResponse("InternalError", "oops")
		}
		return e.srv.SuccessResponse(req)
	})
	start := time.Now()
	e.create()
	require.Less(t, time.Since(start), 5*time.Second, "退避切片必须被拷贝")
}

// spyTransport 记录 SDK 实际请求的 URL，然后失败——用来观察 Region 推导出的端点。
type spyTransport struct {
	mu   sync.Mutex
	urls []string
}

func (s *spyTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	s.mu.Lock()
	s.urls = append(s.urls, r.URL.String())
	s.mu.Unlock()
	return nil, errors.New("spy: no real network in tests")
}

func (s *spyTransport) first() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.urls) == 0 {
		return ""
	}
	return s.urls[0]
}

func TestRegionEndpoints(t *testing.T) {
	cases := []struct {
		name   string
		region avatarkit.Region
		http   string
		str    string
	}{
		{"zero value is CN", avatarkit.Region(0), "https://aieffect-cn-api.musiclibservice.com/", "cn"},
		{"explicit CN", avatarkit.RegionCN, "https://aieffect-cn-api.musiclibservice.com/", "cn"},
		{"overseas", avatarkit.RegionOverseas, "https://aieffect-trtc-api.musiclibservice.com/", "overseas"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			spy := &spyTransport{}
			cl, err := avatarkit.NewClient(avatarkit.ClientOptions{
				Region:     c.region,
				SDKAppID:   1,
				SecretKey:  "k",
				HTTPClient: &http.Client{Transport: spy},
			})
			require.NoError(t, err)
			_, err = cl.CreateAvatarSession(testCtx(t), defaultOpts())
			require.Error(t, err, "spy transport 必然失败")
			require.Equal(t, c.http, spy.first(), "HTTP 端点由 Region 推导")
			require.Equal(t, c.str, c.region.String())
		})
	}
	// 零值就是 RegionCN：不设置 Region 等价于显式设置。
	require.Equal(t, avatarkit.RegionCN, avatarkit.ClientOptions{}.Region)
	require.Equal(t, "unknown", avatarkit.Region(9).String())
}

// SDK 的公开类型在 %v / %+v / %s / %#v 下都不得泄露密钥或任务凭证。
func TestSecretsNeverPrinted(t *testing.T) {
	const secret = "super-secret"
	verbs := []string{"%v", "%+v", "%s", "%#v"}

	t.Run("ClientOptions", func(t *testing.T) {
		o := avatarkit.ClientOptions{SDKAppID: 1, SecretKey: secret}
		for _, v := range verbs {
			require.NotContains(t, fmt.Sprintf(v, o), secret, v)
			require.NotContains(t, fmt.Sprintf(v, &o), secret, v)
		}
		require.Equal(t, "ClientOptions{[redacted]}", o.String())
	})

	t.Run("Client", func(t *testing.T) {
		c, err := avatarkit.NewClient(avatarkit.ClientOptions{SDKAppID: 1, SecretKey: secret})
		require.NoError(t, err)
		for _, v := range verbs {
			require.NotContains(t, fmt.Sprintf(v, c), secret, v)
		}
	})

	t.Run("Session", func(t *testing.T) {
		e := newEnv(t)
		s := e.create()
		userSig := e.userSigOfCreate(t, 0)
		for _, v := range verbs {
			out := fmt.Sprintf(v, s)
			require.NotContains(t, out, secret, v)
			require.NotContains(t, out, e.srv.WsSess, v)
			require.NotContains(t, out, userSig, v)
		}
	})
}

func TestCreateSessionLocalValidation(t *testing.T) {
	e := newEnv(t)
	mut := func(fn func(o *avatarkit.SessionOptions)) avatarkit.SessionOptions {
		o := defaultOpts()
		fn(&o)
		return o
	}
	cases := []struct {
		name string
		opts avatarkit.SessionOptions
		code avatarkit.Code
	}{
		{"empty persona", mut(func(o *avatarkit.SessionOptions) { o.Avatar.Persona = "" }), avatarkit.CodeMissingParameter},
		{"neither resource nor image", mut(func(o *avatarkit.SessionOptions) { o.Avatar.ResourceId = "" }), avatarkit.CodeInvalidRequest},
		{"both resource and image", mut(func(o *avatarkit.SessionOptions) { o.Avatar.ImageUrl = "https://x/y.png" }), avatarkit.CodeInvalidRequest},
		{"resolution 1080P upper-case", mut(func(o *avatarkit.SessionOptions) { o.Resolution = "1080P" }), avatarkit.CodeInvalidRequest},
		{"resolution 4k", mut(func(o *avatarkit.SessionOptions) { o.Resolution = "4k" }), avatarkit.CodeInvalidRequest},
		{"moderation invalid", mut(func(o *avatarkit.SessionOptions) { o.Moderation = "loose" }), avatarkit.CodeInvalidRequest},
		{"rtc empty room", mut(func(o *avatarkit.SessionOptions) { o.Rtc = &avatarkit.RtcInfo{UserId: "u"} }), avatarkit.CodeInvalidRequest},
		{"rtc empty user", mut(func(o *avatarkit.SessionOptions) { o.Rtc = &avatarkit.RtcInfo{RoomId: "c"} }), avatarkit.CodeInvalidRequest},
		{"user id too long", mut(func(o *avatarkit.SessionOptions) { o.UserID = strings.Repeat("u", 33) }), avatarkit.CodeInvalidRequest},
		{"rtc user id too long", mut(func(o *avatarkit.SessionOptions) {
			o.Rtc = &avatarkit.RtcInfo{RoomId: "c", UserId: strings.Repeat("u", 33)}
		}), avatarkit.CodeInvalidRequest},
		{"persona too long", mut(func(o *avatarkit.SessionOptions) {
			o.Avatar.Persona = strings.Repeat("好", 5001)
		}), avatarkit.CodeInvalidRequest},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, err := e.client.CreateAvatarSession(testCtx(t), c.opts)
			require.Nil(t, s)
			ee := asErr(t, err)
			require.Equal(t, c.code, ee.Code)
			require.Equal(t, "create", ee.Phase)
			require.Equal(t, avatarkit.DispFatal, ee.Retry)
			require.False(t, ee.Temporary())
		})
	}
	require.Empty(t, e.srv.Creates(), "本地校验失败不得发出请求")
}

func TestCreateRequestBodyHostedRTC(t *testing.T) {
	e := newEnv(t)
	s := e.create()
	require.NotNil(t, s) // StateIdle：任务已建、WS 未连

	reqs := e.srv.Creates()
	require.Len(t, reqs, 1)
	b := reqs[0].Body
	require.Equal(t, "CreateAvatarComponent", b["Action"])
	require.EqualValues(t, testAppID, b["SdkAppId"])
	require.Equal(t, "user_001", b["UserId"])
	require.NotEmpty(t, b["UserSig"])
	require.NotEmpty(t, b["RequestId"])
	require.InDelta(t, time.Now().Unix(), b["Timestamp"], 5)

	req := b["Request"].(map[string]any)
	require.Equal(t, map[string]any{"Persona": "你是数字人助手", "ResourceId": "res_001"}, req["Avatar"])
	// Resolution 为空时该字段省略；CallMode 恒为 video。
	require.Equal(t, map[string]any{"CallMode": "video"}, req["MediaConfig"])
	require.NotContains(t, req, "RtcInfo", "托管 RTC 不带 RtcInfo")
	require.NotContains(t, req, "Moderation")

	// UserSig 可反解出 UserID / SDKAppID。
	p := decodeUserSig(t, b["UserSig"].(string))
	require.Equal(t, "user_001", p["TLS.identifier"])
	require.EqualValues(t, testAppID, p["TLS.sdkappid"])
}

func TestCreateSessionDefaultUserID(t *testing.T) {
	e := newEnv(t)
	o := defaultOpts()
	o.UserID = ""
	s := e.create(o)
	require.NotNil(t, s)

	reqs := e.srv.Creates()
	require.Len(t, reqs, 1)
	b := reqs[0].Body
	require.Equal(t, "__avatar_sign_user__", b["UserId"])

	p := decodeUserSig(t, b["UserSig"].(string))
	require.Equal(t, "__avatar_sign_user__", p["TLS.identifier"])
}

func TestCreateRequestBodyOwnRTC(t *testing.T) {
	e := newEnv(t)
	o := defaultOpts()
	o.Resolution = avatarkit.Resolution1080P
	o.Moderation = avatarkit.ModerationStrict
	o.Rtc = &avatarkit.RtcInfo{RoomId: "room_123", UserId: "effect_user_001"}
	o.RequestID = "req-create-001"
	e.create(o)

	b := e.srv.Creates()[0].Body
	require.Equal(t, "req-create-001", b["RequestId"])
	req := b["Request"].(map[string]any)
	require.Equal(t, map[string]any{"Resolution": "1080p", "CallMode": "video"}, req["MediaConfig"])
	require.Equal(t, "strict", req["Moderation"])

	rtc := req["RtcInfo"].(map[string]any)
	require.Len(t, rtc, 4, "RtcInfo 四个字段全部必填")
	require.Equal(t, strconv.Itoa(testAppID), rtc["AppId"], "AppId 恒等于 ClientOptions.SDKAppID")
	require.Equal(t, "room_123", rtc["ChannelId"])
	require.Equal(t, "effect_user_001", rtc["UserId"])

	// Token 是以 Rtc.UserId 签发的，而不是 SessionOptions.UserID；二者不得相同。
	token := rtc["Token"].(string)
	userSig := b["UserSig"].(string)
	require.NotEqual(t, userSig, token)
	require.Equal(t, "effect_user_001", decodeUserSig(t, token)["TLS.identifier"])
	require.Equal(t, "user_001", decodeUserSig(t, userSig)["TLS.identifier"])
}

func TestCreateServerErrors(t *testing.T) {
	cases := []struct {
		code  string
		retry avatarkit.Disposition
	}{
		{"MissingParameter", avatarkit.DispFatal},
		{"InvalidParameter", avatarkit.DispFatal},
		{"OperationDenied", avatarkit.DispFatal},
		{"ResourceNotFound", avatarkit.DispRecreate},
		{"RequestLimitExceeded", avatarkit.DispBackoff},
		{"InternalError", avatarkit.DispBackoff},
	}
	for _, c := range cases {
		t.Run(c.code, func(t *testing.T) {
			e := newEnv(t)
			e.srv.OnCreate(func(int, fakeserver.CreateReq) any {
				return fakeserver.ErrorResponse(c.code, "boom")
			})
			s, err := e.client.CreateAvatarSession(testCtx(t), defaultOpts())
			require.Nil(t, s)
			ee := asErr(t, err)
			require.Equal(t, avatarkit.Code(c.code), ee.Code)
			require.Equal(t, "create", ee.Phase)
			require.Equal(t, c.retry, ee.Retry)
			require.Equal(t, "boom", ee.Message)
			require.NotEmpty(t, ee.ReqID)
			require.Len(t, e.srv.Creates(), 1, "默认不重试：计费任务不能盲重试")
		})
	}
}

func TestCreateAuthRejected(t *testing.T) {
	for _, payload := range []map[string]any{
		fakeserver.ErrorResponse("OperationDenied", "invalid usersig"),
		fakeserver.ErrorResponse("OperationDenied", "sig verify failed"),
	} {
		e := newEnv(t)
		e.srv.OnCreate(func(int, fakeserver.CreateReq) any { return payload })
		_, err := e.client.CreateAvatarSession(testCtx(t), defaultOpts())
		ee := asErr(t, err)
		require.Equal(t, avatarkit.CodeAuthRejected, ee.Code)
		require.Equal(t, avatarkit.DispFatal, ee.Retry)
		require.False(t, ee.Temporary())
		require.Len(t, e.srv.Creates(), 1)
	}
}

// OperationDenied 也用于「资源归属不符」，不能一律当成鉴权失败。
func TestCreateOperationDeniedForResourceIsNotAuthRejected(t *testing.T) {
	e := newEnv(t)
	e.srv.OnCreate(func(int, fakeserver.CreateReq) any {
		return fakeserver.ErrorResponse("OperationDenied", "resource does not belong to this user")
	})
	_, err := e.client.CreateAvatarSession(testCtx(t), defaultOpts())
	require.Equal(t, avatarkit.CodeOperationDenied, asErr(t, err).Code)
}

func TestCreateRetryOnlyWhenConfigured(t *testing.T) {
	retryOpts := withClientOptions(func(o *avatarkit.ClientOptions) {
		o.CreateRetryMaxAttempts = 3
		o.CreateRetryBackoff = []time.Duration{0, time.Millisecond}
	})

	t.Run("retries backoff codes and reuses RequestId", func(t *testing.T) {
		e := newEnv(t, retryOpts)
		e.srv.OnCreate(func(n int, req fakeserver.CreateReq) any {
			if n < 3 {
				return fakeserver.ErrorResponse("RequestLimitExceeded", "slow down")
			}
			return e.srv.SuccessResponse(req)
		})
		e.create()
		reqs := e.srv.Creates()
		require.Len(t, reqs, 3)
		require.Equal(t, reqs[0].Body["RequestId"], reqs[1].Body["RequestId"])
		require.Equal(t, reqs[0].Body["RequestId"], reqs[2].Body["RequestId"])
	})

	t.Run("does not retry fatal codes", func(t *testing.T) {
		e := newEnv(t, retryOpts)
		e.srv.OnCreate(func(int, fakeserver.CreateReq) any {
			return fakeserver.ErrorResponse("InvalidParameter", "bad")
		})
		_, err := e.client.CreateAvatarSession(testCtx(t), defaultOpts())
		require.Error(t, err)
		require.Len(t, e.srv.Creates(), 1)
	})

	t.Run("gives up after max attempts", func(t *testing.T) {
		e := newEnv(t, retryOpts)
		e.srv.OnCreate(func(int, fakeserver.CreateReq) any {
			return fakeserver.ErrorResponse("InternalError", "oops")
		})
		_, err := e.client.CreateAvatarSession(testCtx(t), defaultOpts())
		require.Equal(t, avatarkit.CodeInternalError, asErr(t, err).Code)
		require.Len(t, e.srv.Creates(), 3)
	})

	t.Run("default does not retry", func(t *testing.T) {
		e := newEnv(t)
		e.srv.OnCreate(func(int, fakeserver.CreateReq) any {
			return fakeserver.ErrorResponse("InternalError", "oops")
		})
		_, err := e.client.CreateAvatarSession(testCtx(t), defaultOpts())
		require.Error(t, err)
		require.Len(t, e.srv.Creates(), 1)
	})
}

func TestCreateMalformedAndIncompleteResponses(t *testing.T) {
	t.Run("missing TaskId", func(t *testing.T) {
		e := newEnv(t)
		e.srv.OnCreate(func(int, fakeserver.CreateReq) any {
			return map[string]any{"Response": map[string]any{"Status": "connecting"}}
		})
		_, err := e.client.CreateAvatarSession(testCtx(t), defaultOpts())
		require.Equal(t, avatarkit.CodeInternalError, asErr(t, err).Code)
	})
	t.Run("not an object", func(t *testing.T) {
		e := newEnv(t)
		e.srv.OnCreate(func(int, fakeserver.CreateReq) any { return "just a string" })
		_, err := e.client.CreateAvatarSession(testCtx(t), defaultOpts())
		require.Error(t, err)
	})
}

func TestCreateContextCancelled(t *testing.T) {
	e := newEnv(t)
	ctx, cancel := testCtxCancelled(t)
	defer cancel()
	_, err := e.client.CreateAvatarSession(ctx, defaultOpts())
	ee := asErr(t, err)
	require.Equal(t, "create", ee.Phase)
	require.Equal(t, avatarkit.CodeClosed, ee.Code, "主动取消不得报成 sdkTimeout")
	require.Equal(t, avatarkit.DispFatal, ee.Retry)
}

func TestNoSecretsInLogs(t *testing.T) {
	e := newEnv(t)
	o := defaultOpts()
	o.Rtc = &avatarkit.RtcInfo{RoomId: "room", UserId: "avatar"}
	s, r := e.startLive(o)
	require.NoError(t, s.Action(testCtx(t), "wave"))
	require.NoError(t, s.Close(testCtx(t)))
	r.waitState(t, avatarkit.StateEnded)

	body := e.srv.Creates()[0].Body
	rtcToken := body["Request"].(map[string]any)["RtcInfo"].(map[string]any)["Token"].(string)
	logs := e.logs.String()
	require.NotEmpty(t, logs, "debug 日志应当存在，否则本断言没有意义")
	for _, secret := range []string{
		testSecret, body["UserSig"].(string), e.srv.WsSess, rtcToken, "TLS.sig",
	} {
		require.NotContains(t, logs, secret)
	}
}

func TestErrorFormatting(t *testing.T) {
	e := &avatarkit.Error{
		Code: avatarkit.CodeTimeout, Phase: "init", Message: "m", Detail: "d",
		Retry: avatarkit.DispRetry, HTTPStatus: 503, CloseCode: 1011, CloseReason: "r", TaskID: "t",
	}
	s := e.Error()
	for _, want := range []string{"init", "sdkTimeout", "m", "detail=d", "http=503", "close=1011/r", "task=t"} {
		require.Contains(t, s, want)
	}
	require.True(t, e.Temporary())
	require.False(t, (&avatarkit.Error{Retry: avatarkit.DispFatal}).Temporary())
	require.NoError(t, e.Unwrap(), "公开构造的 Error 没有底层原因")
}

// SDK 自定义码统一带 sdk 前缀，排查时一眼能看出责任方。
func TestSDKCodesAreSDKPrefixed(t *testing.T) {
	for _, c := range []avatarkit.Code{
		avatarkit.CodeInvalidRequest, avatarkit.CodeNotLive, avatarkit.CodeBackpressure,
		avatarkit.CodeReconnecting, avatarkit.CodeConnIDStale, avatarkit.CodePongTimeout,
		avatarkit.CodeFrameTooLarge, avatarkit.CodeMalformedEnvelope, avatarkit.CodeInvalidCommand,
		avatarkit.CodeTimeout, avatarkit.CodeClosed, avatarkit.CodeSigSecretMissing,
		avatarkit.CodeSigGenerateFailed, avatarkit.CodeSigExpireInvalid, avatarkit.CodeAuthRejected,
	} {
		require.True(t, strings.HasPrefix(string(c), "sdk"), string(c))
	}
	for _, c := range []avatarkit.Code{
		avatarkit.CodeMissingParameter, avatarkit.CodeInvalidParameter,
		avatarkit.CodeInitTimeout, avatarkit.CodeUpstreamUnavailable,
	} {
		require.False(t, strings.HasPrefix(string(c), "sdk"), string(c))
	}
	raw, _ := json.Marshal(avatarkit.CodeNotLive)
	require.Equal(t, `"sdkNotLive"`, string(raw))
}

// Session 不提供 State() 查询方法：状态只能从事件里读，终态原因也只能从事件里拿。
func TestNoStateAccessorOnSession(t *testing.T) {
	e := newEnv(t)
	s, r := e.startLive()
	require.Equal(t, avatarkit.StateLive, r.lastState())

	require.NoError(t, s.Close(testCtx(t)))
	ended := r.waitState(t, avatarkit.StateEnded)
	require.NoError(t, ended.Err)
	require.Equal(t, "task-001", ended.TaskID)
	require.NotZero(t, ended.ConnID)
	require.False(t, ended.At.IsZero())
}
