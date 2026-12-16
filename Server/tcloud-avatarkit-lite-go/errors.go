package avatarkit

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/wire"
)

// Code 是协议错误码或 SDK 自定义码（`sdk` 前缀，表示本地判定）。
type Code string

// 协议错误码（服务端返回）。
const (
	CodeMissingParameter     Code = "MissingParameter"
	CodeInvalidParameter     Code = "InvalidParameter"
	CodeOperationDenied      Code = "OperationDenied"
	CodeResourceNotFound     Code = "ResourceNotFound"
	CodeResourceUnavailable  Code = "ResourceUnavailable"
	CodeUnsupportedOperation Code = "UnsupportedOperation"
	CodeOperationFailed      Code = "OperationFailed"
	CodeOperationTimeout     Code = "OperationTimeout"
	CodeRequestLimitExceeded Code = "RequestLimitExceeded"
	CodeInternalError        Code = "InternalError"

	// Type=6 专属。
	CodeInitTimeout         Code = "InitTimeout"
	CodeUpstreamUnavailable Code = "UpstreamUnavailable"
	CodeSuperseded          Code = "Superseded" // 当前服务端不发送，保留
)

// SDK 自定义码（本地判定，不是服务端说的）。
const (
	CodeInvalidRequest    Code = "sdkInvalidRequest" // 本地参数校验失败，请求未发出
	CodeNotLive           Code = "sdkNotLive"
	CodeStarting          Code = "sdkStarting" // 另一个 goroutine 正在启动/重连本会话
	CodeBackpressure      Code = "sdkBackpressure"
	CodeReconnecting      Code = "sdkReconnecting"
	CodeConnIDStale       Code = "sdkConnIDStale"
	CodePongTimeout       Code = "sdkPongTimeout"
	CodeFrameTooLarge     Code = "sdkFrameTooLarge"
	CodeMalformedEnvelope Code = "sdkMalformedEnvelope"
	CodeInvalidCommand    Code = "sdkInvalidCommand"
	CodeTimeout           Code = "sdkTimeout"
	CodeClosed            Code = "sdkClosed"

	// 连接层：WebSocket 握手被拒（HTTPStatus 有值）或建连/传输失败（无 HTTP 响应）。
	CodeTransport Code = "sdkTransport"

	// UserSig / 密钥相关。
	CodeSigSecretMissing  Code = "sdkSigSecretMissing"
	CodeSigGenerateFailed Code = "sdkSigGenerateFailed"
	CodeSigExpireInvalid  Code = "sdkSigExpireInvalid"
	CodeAuthRejected      Code = "sdkAuthRejected"
)

// Disposition 是错误的处置建议。
type Disposition uint8

const (
	DispFatal    Disposition = iota // 不该重试：参数或权限问题
	DispRetry                       // 同连接/同会话重试
	DispRecreate                    // 需重新 CreateAvatarSession
	DispBackoff                     // 退避后重试
)

func (d Disposition) String() string {
	switch d {
	case DispFatal:
		return "fatal"
	case DispRetry:
		return "retry"
	case DispRecreate:
		return "recreate"
	case DispBackoff:
		return "backoff"
	default:
		return "unknown"
	}
}

// dispositions 为每个 Code 挂一个固定的处置策略。未列出的 Code 一律视为 DispFatal。
var dispositions = map[Code]Disposition{
	CodeMissingParameter:     DispFatal,
	CodeInvalidParameter:     DispFatal,
	CodeOperationDenied:      DispFatal,
	CodeResourceNotFound:     DispRecreate,
	CodeResourceUnavailable:  DispRecreate,
	CodeUnsupportedOperation: DispFatal,
	CodeOperationFailed:      DispFatal,
	CodeOperationTimeout:     DispRetry,
	CodeRequestLimitExceeded: DispBackoff,
	CodeInternalError:        DispBackoff,
	CodeInitTimeout:          DispRetry,
	CodeUpstreamUnavailable:  DispRecreate,
	CodeSuperseded:           DispFatal,

	CodeInvalidRequest:    DispFatal,
	CodeNotLive:           DispFatal,
	CodeStarting:          DispBackoff,
	CodeBackpressure:      DispBackoff,
	CodeReconnecting:      DispBackoff,
	CodeConnIDStale:       DispRecreate,
	CodePongTimeout:       DispRetry,
	CodeFrameTooLarge:     DispFatal,
	CodeMalformedEnvelope: DispFatal,
	CodeInvalidCommand:    DispFatal,
	CodeTimeout:           DispRetry,
	CodeClosed:            DispFatal,
	CodeTransport:         DispBackoff,

	CodeSigSecretMissing:  DispFatal,
	CodeSigGenerateFailed: DispFatal,
	CodeSigExpireInvalid:  DispFatal,
	CodeAuthRejected:      DispFatal, // 用同一密钥重试没有意义，应重建 Client
}

func dispositionOf(c Code) Disposition {
	if d, ok := dispositions[c]; ok {
		return d
	}
	return DispFatal
}

// Error 是 SDK 唯一的错误类型。
//
// Phase 取值：create | handshake | init | modify | delete | transport | keepalive。
type Error struct {
	Code        Code
	Phase       string
	Message     string
	Detail      string // 服务端补充信息（已脱敏）
	Retry       Disposition
	HTTPStatus  int // 仅 HTTP / 握手错误有值
	CloseCode   int // 仅连接错误有值
	CloseReason string
	TaskID      string
	ConnID      uint64
	ReqID       string

	cause error
}

func (e *Error) Error() string {
	var b strings.Builder
	b.WriteString("avatarkit")
	if e.Phase != "" {
		b.WriteString(" ")
		b.WriteString(e.Phase)
	}
	b.WriteString(": ")
	b.WriteString(string(e.Code))
	if e.Message != "" {
		b.WriteString(": ")
		b.WriteString(e.Message)
	}
	if e.Detail != "" {
		fmt.Fprintf(&b, " (detail=%s)", e.Detail)
	}
	if e.HTTPStatus != 0 {
		fmt.Fprintf(&b, " http=%d", e.HTTPStatus)
	}
	if e.CloseCode != 0 {
		fmt.Fprintf(&b, " close=%d", e.CloseCode)
		if e.CloseReason != "" {
			fmt.Fprintf(&b, "/%s", e.CloseReason)
		}
	}
	if e.TaskID != "" {
		fmt.Fprintf(&b, " task=%s", e.TaskID)
	}
	return b.String()
}

// Unwrap 返回底层原因（可能为 nil）。
func (e *Error) Unwrap() error { return e.cause }

// Temporary 报告该错误是否值得重试（处置建议不是 DispFatal）。
func (e *Error) Temporary() bool { return e.Retry != DispFatal }

// newError 构造一个 *Error，处置建议按 Code 查表。
func newError(phase string, code Code, msg string, cause error) *Error {
	return &Error{Code: code, Phase: phase, Message: msg, Retry: dispositionOf(code), cause: cause}
}

// errorFromWire 把协议错误体转成 *Error。detail 已由调用方脱敏。
func errorFromWire(phase string, we *wire.WireError, redact func(string) string) *Error {
	code := Code(we.Code)
	return &Error{
		Code:    code,
		Phase:   phase,
		Message: redact(we.Message),
		Retry:   dispositionOf(code),
		cause:   we,
	}
}

// asError 沿 Unwrap 链把任意 error 还原为 *Error；链上没有 *Error 时返回 nil。
func asError(err error) *Error {
	if err == nil {
		return nil
	}
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	return nil
}
