package avatarkit

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/internal/clock"
	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/wire"
)

const (
	createAction = "CreateAvatarComponent" // 协议 §2.1 固定值
	// defaultCallMode 是协议 §2.2 当前唯一合法的 CallMode，不暴露、不可配置。
	defaultCallMode = "video"

	maxCreateRespBytes = 1 << 20
)

// 以下是 HTTP 请求体的序列化结构，字段名是协议字段名，SDK 无权改。

type createRequest struct {
	RequestID string      `json:"RequestId"`
	Action    string      `json:"Action"`
	Timestamp uint64      `json:"Timestamp"`
	SdkAppID  uint32      `json:"SdkAppId"`
	UserID    string      `json:"UserId"`
	UserSig   string      `json:"UserSig"`
	Request   createInner `json:"Request"`
}

type createInner struct {
	Avatar      avatarPayload   `json:"Avatar"`
	MediaConfig mediaConfig     `json:"MediaConfig"`
	Moderation  string          `json:"Moderation,omitempty"`
	RtcInfo     *rtcInfoPayload `json:"RtcInfo,omitempty"`
}

type avatarPayload struct {
	Persona    string `json:"Persona"`
	ResourceId string `json:"ResourceId,omitempty"`
	ImageUrl   string `json:"ImageUrl,omitempty"`
}

// mediaConfig 里只有 Resolution 是真正的业务选择；CallMode 恒为 video。
// Resolution 为空时该字段 omitempty 省略，服务端按 720p 处理。
type mediaConfig struct {
	Resolution string `json:"Resolution,omitempty"`
	CallMode   string `json:"CallMode"`
}

// rtcInfoPayload 是 createTask 内部组装协议字段用的序列化结构。
// 比公开的 RtcInfo 多出 SDK 补全的 AppId 与 Token。
// Go 字段名用 RoomId，序列化时仍按协议字段名 ChannelId 输出（协议契约不变）。
type rtcInfoPayload struct {
	AppId  string `json:"AppId"`
	RoomId string `json:"ChannelId"`
	UserId string `json:"UserId"`
	Token  string `json:"Token"`
}

type createResponse struct {
	Response struct {
		RequestID string          `json:"RequestId"`
		TaskID    string          `json:"TaskId"`
		Status    wire.Status     `json:"Status"`
		WsSess    string          `json:"WsSess"`
		Detail    string          `json:"Detail"`
		Error     *wire.WireError `json:"Error"`
	} `json:"Response"`
}

// createTask 发起 HTTP 创建，返回 TaskId 与 WsSess。
//
// 创建的是计费任务，所以默认不重试；仅当 ClientOptions 显式配置了重试，
// 且错误码是 RequestLimitExceeded / InternalError 时才退避重试，且复用同一个 RequestID。
func (c *Client) createTask(ctx context.Context, opts SessionOptions, reqID, userSig, rtcToken string) (taskID, wsSess string, err error) {
	body := createRequest{
		RequestID: reqID,
		Action:    createAction,
		SdkAppID:  c.cfg.sdkAppID,
		UserID:    opts.UserID,
		UserSig:   userSig,
		Request: createInner{
			Avatar: avatarPayload{
				Persona:    opts.Avatar.Persona,
				ResourceId: opts.Avatar.ResourceId,
				ImageUrl:   opts.Avatar.ImageUrl,
			},
			MediaConfig: mediaConfig{Resolution: string(opts.Resolution), CallMode: defaultCallMode},
			Moderation:  string(opts.Moderation),
		},
	}
	if opts.Rtc != nil {
		body.Request.RtcInfo = &rtcInfoPayload{
			AppId:  strconv.FormatUint(uint64(c.cfg.sdkAppID), 10),
			RoomId: opts.Rtc.RoomId,
			UserId: opts.Rtc.UserId,
			Token:  rtcToken,
		}
	}
	secrets := []string{c.cfg.secretKey.value(), userSig, rtcToken}

	maxAttempts := c.cfg.createRetryMaxAttempts
	for attempt := 1; ; attempt++ {
		body.Timestamp = uint64(c.cfg.clock.Now().Unix())
		c.cfg.logger.Debug("avatarkit: create task", "request_id", reqID, "user_id", opts.UserID,
			"region", c.cfg.region.String(), "attempt", attempt)

		taskID, wsSess, err = c.createOnce(ctx, &body, secrets)
		if err == nil {
			c.cfg.logger.Debug("avatarkit: task created", "request_id", reqID, "task_id", taskID)
			return taskID, wsSess, nil
		}
		e := asError(err)
		if attempt >= maxAttempts || e == nil || !retryableCreate(e.Code) {
			return "", "", err
		}
		if werr := c.waitBackoff(ctx, attempt-1); werr != nil {
			return "", "", newError("create", CodeTimeout, "create retry aborted: "+werr.Error(), werr)
		}
	}
}

// retryableCreate 只允许「服务端明确没有受理」的错误重试。
//
// RequestLimitExceeded / InternalError 是服务端**已读到请求并明确拒绝**：此时不存在任务，
// 用同一个 RequestID 重试是安全的。而 CodeTimeout / CodeTransport 是「不知道服务端有没有
// 建成功」——重试可能产生第二个计费任务，因此即使调用方配置了重试也不在这里做，
// 由调用方按自己的幂等能力决定。
func retryableCreate(code Code) bool {
	return code == CodeRequestLimitExceeded || code == CodeInternalError
}

// waitBackoff 等待第 idx 次重试前的退避；列表用尽后复用最后一个值。
func (c *Client) waitBackoff(ctx context.Context, idx int) error {
	b := c.cfg.createRetryBackoff
	if len(b) == 0 {
		return ctx.Err()
	}
	if idx >= len(b) {
		idx = len(b) - 1
	}
	if b[idx] <= 0 {
		return ctx.Err()
	}
	select {
	case <-c.cfg.clock.After(b[idx]):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (c *Client) createOnce(ctx context.Context, body *createRequest, secrets []string) (string, string, error) {
	const phase = "create"
	redact := func(s string) string { return redactDetail(s, secrets...) }

	raw, err := json.Marshal(body)
	if err != nil {
		return "", "", newError(phase, CodeInvalidRequest, "marshal request: "+err.Error(), err)
	}

	rctx, cancel := context.WithTimeout(ctx, c.cfg.requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(rctx, http.MethodPost, c.cfg.consoleBaseURL, bytes.NewReader(raw))
	if err != nil {
		return "", "", newError(phase, CodeInvalidRequest, "build request: "+err.Error(), err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.cfg.httpClient.Do(req)
	if err != nil {
		// 调用方取消 ≠ 超时：前者不值得重试，后者还有机会。
		code := CodeTransport
		switch {
		case errors.Is(rctx.Err(), context.Canceled):
			code = CodeClosed
		case rctx.Err() != nil:
			code = CodeTimeout
		}
		// url.Error 的文本含完整 URL，这里只给出已脱敏的摘要。
		e := newError(phase, code, "http request failed", err)
		e.ReqID = body.RequestID
		return "", "", e
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxCreateRespBytes))
	if err != nil {
		e := newError(phase, CodeTransport, "read response failed", err)
		e.HTTPStatus = resp.StatusCode
		e.ReqID = body.RequestID
		return "", "", e
	}

	var cr createResponse
	parseErr := json.Unmarshal(data, &cr)

	// HTTP 恒返回 200，成败只看响应体；非 200 只作兜底。
	if parseErr == nil && cr.Response.Error != nil {
		e := errorFromWire(phase, cr.Response.Error, redact)
		e.HTTPStatus = resp.StatusCode
		e.ReqID = body.RequestID
		if isAuthRejection(resp.StatusCode, e) {
			e = &Error{
				Code:       CodeAuthRejected,
				Phase:      phase,
				Message:    "server rejected UserSig; check that the SDK secret key is correct",
				Detail:     redact(fmt.Sprintf("%s: %s", cr.Response.Error.Code, cr.Response.Error.Message)),
				Retry:      DispFatal, // 同一密钥重试无意义，须重建 Client
				HTTPStatus: resp.StatusCode,
				ReqID:      body.RequestID,
				cause:      e,
			}
		}
		return "", "", e
	}
	if resp.StatusCode != http.StatusOK || parseErr != nil {
		e := newError(phase, CodeInternalError, "unexpected http response", parseErr)
		e.HTTPStatus = resp.StatusCode
		e.ReqID = body.RequestID
		if isAuthRejection(resp.StatusCode, e) {
			e.Code, e.Retry = CodeAuthRejected, DispFatal
			e.Message = "server rejected UserSig; check that the SDK secret key is correct"
		}
		return "", "", e
	}

	r := cr.Response
	if r.Status == wire.StatusFailed {
		e := newError(phase, CodeOperationFailed, "task creation failed", nil)
		e.Detail, e.ReqID = redact(r.Detail), body.RequestID
		return "", "", e
	}
	// Create 只可能返回 connecting（或字段缺省）。其余值说明任务在返回前就已经走过了别的状态，
	// 在这里暴露比留到 Start 的 Type=6 上变成 UpstreamUnavailable 更好排障。
	if r.Status != "" && r.Status != wire.StatusConnecting && r.Status != wire.StatusOnLive {
		e := newError(phase, CodeOperationFailed, "unexpected task status "+string(r.Status), nil)
		e.Detail, e.HTTPStatus, e.ReqID = redact(r.Detail), resp.StatusCode, body.RequestID
		return "", "", e
	}
	if r.TaskID == "" || r.WsSess == "" {
		e := newError(phase, CodeInternalError, "response missing TaskId or WsSess", nil)
		e.HTTPStatus, e.ReqID = resp.StatusCode, body.RequestID
		return "", "", e
	}
	return r.TaskID, r.WsSess, nil
}

// isAuthRejection 判定服务端是否因签名/鉴权拒绝本次请求。
// OperationDenied 同时也用于「ResourceId 归属不符」，因此仅当提示文本指向签名时才归为鉴权失败。
func isAuthRejection(httpStatus int, e *Error) bool {
	if httpStatus == http.StatusUnauthorized || httpStatus == http.StatusForbidden {
		return true
	}
	if strings.HasPrefix(string(e.Code), "AuthFailure") {
		return true
	}
	if e.Code == CodeOperationDenied {
		// 只匹配真正的签名/鉴权措辞。裸 "sig" 会把 "signal"、"design" 这类消息误判成鉴权失败，
		// 因此按「sig 作为独立词出现」来判断：前后不是字母。
		return mentionsSig(e.Message) || strings.Contains(strings.ToLower(e.Message), "auth")
	}
	return false
}

// mentionsSig 判断文本里是否在说「签名」。接受三种形态：
// "usersig"（拼接写法）、"signature"（全称）、以及独立的 "sig" 词（"sig verify failed"）。
// 拒绝 "signal"/"design" 这类只是恰好包含 sig 的普通单词——后者才是原先误判的来源。
func mentionsSig(s string) bool {
	s = strings.ToLower(s)
	if strings.Contains(s, "usersig") || strings.Contains(s, "signature") {
		return true
	}
	for i := 0; i+3 <= len(s); i++ {
		if s[i:i+3] != "sig" {
			continue
		}
		if i > 0 && isLetter(s[i-1]) {
			continue
		}
		if i+3 < len(s) && isLetter(s[i+3]) {
			continue
		}
		return true
	}
	return false
}

func isLetter(b byte) bool { return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' }

// newRequestID 生成 RequestId。时钟走注入的 Clock，保证测试可重复。
func newRequestID(clk clock.Clock, prefix string) string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%s-%d", prefix, clk.Now().UnixNano())
	}
	return prefix + "-" + hex.EncodeToString(b[:])
}
