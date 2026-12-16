package avatarkit

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/tencentyun/tls-sig-api-v2-golang/tencentyun"

	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/internal/wsx"
)

// genUserSig 直接调用腾讯云官方 TLSSigAPIv2 实现签发 UserSig。
func (c *Client) genUserSig(userID string) (string, error) {
	expireSec := int(c.cfg.userSigExpire / time.Second)
	if userID == "" || expireSec <= 0 {
		return "", errors.New("userID must be non-empty and UserSigExpire at least 1s")
	}
	return tencentyun.GenUserSig(int(c.cfg.sdkAppID), c.cfg.secretKey.value(), userID, expireSec)
}

// Client 是应用级门面：无状态、并发安全、可长期复用。
// 一个 Client 对应一个 TRTC 应用（一个 SDKAppID + 一把密钥），错配在结构上不可能。
type Client struct {
	cfg *clientConfig
}

// NewClient 校验并固化配置。这是唯一会因配置错误返回 error 的地方：
// SDKAppID / SecretKey 缺失、Region 为未知枚举值、UserSigExpire 越界，都在此暴露。
func NewClient(opts ClientOptions) (*Client, error) {
	cfg, err := newClientConfig(opts)
	if err != nil {
		return nil, err
	}
	if cfg.httpClient == nil {
		cfg.httpClient = newDefaultHTTPClient()
	}
	return &Client{cfg: cfg}, nil
}

func newDefaultHTTPClient() *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			DialContext:           (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
			TLSClientConfig:       wsx.HTTPTLSConfig(), // 独占一份：Transport 会改它的 NextProtos
			ForceAttemptHTTP2:     true,
			MaxIdleConns:          32,
			MaxIdleConnsPerHost:   16,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   5 * time.Second,
			ExpectContinueTimeout: time.Second,
		},
	}
}

// CreateAvatarSession 只做「HTTP 创建任务」，返回 StateIdle 的 *Session。
// 调用方必须再调用 (*Session).Start(ctx) 建立 WebSocket 连接并启动会话，
// 并从 StateLive 事件携带的 LiveInfo 中拿到进房凭证。
//
// UserSig 由 Client 按 (SDKAppID, UserID) 自动签发并注入请求体与后续的 WS 建连 query，
// 调用方无需也无法手工传入。失败时返回 *Error，Error.Phase = "create"。
//
// 注意：SDK 只负责「用密钥签名」，不解决「调用者是否有权拿到签名」。
// 你必须在调用本方法之前完成自己的用户鉴权。
func (c *Client) CreateAvatarSession(ctx context.Context, opts SessionOptions) (*Session, error) {
	if err := opts.validate(); err != nil {
		return nil, err
	}
	reqID := opts.RequestID
	if reqID == "" {
		reqID = newRequestID(c.cfg.clock, "create")
	}

	// ① 为业务后端身份签名：HTTP UserSig 与 WS usersig 共用同一个值，重连不重算。
	sig, err := c.genUserSig(opts.UserID)
	if err != nil {
		return nil, newError("create", CodeSigGenerateFailed, "generate UserSig failed", err)
	}

	// ② 自有 RTC 时，为数字人画面流身份（Rtc.UserId）另签一个 Token。
	//    identifier 不同，绝不复用 ① 的签名，否则数字人进不了房。
	var rtcToken string
	if opts.Rtc != nil {
		rtcToken, err = c.genUserSig(opts.Rtc.UserId)
		if err != nil {
			return nil, newError("create", CodeSigGenerateFailed, "generate RtcInfo.Token failed", err)
		}
	}

	// ③ HTTP 创建。
	taskID, wsSess, err := c.createTask(ctx, opts, reqID, sig, rtcToken)
	if err != nil {
		if e := asError(err); e != nil && e.ReqID == "" {
			e.ReqID = reqID
		}
		return nil, err
	}

	// rtcToken 只在 HTTP 子阶段用一次，不落 Session。
	return newSession(c.cfg, sessionIdentity{
		taskID:   taskID,
		wsSess:   wsSess,
		userSig:  sig,
		userID:   opts.UserID,
		rtcToken: rtcToken,
	}), nil
}
