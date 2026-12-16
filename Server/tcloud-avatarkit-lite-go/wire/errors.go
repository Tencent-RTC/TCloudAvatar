package wire

import "errors"

// WireError 是协议 Payload.Error / Response.Error 的线上形态。
// Code 保持 string：带 SDK 语义的 Code 类型定义在根包，wire 不得 import 根包。
type WireError struct {
	Code    string `json:"Code"`
	Message string `json:"Message"`
}

func (e *WireError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Message == "" {
		return e.Code
	}
	return e.Code + ": " + e.Message
}

// 帧与指令构造层的哨兵错误。
var (
	// ErrFrameTooLarge 表示单条消息会超过协议 1 MiB 上限（超出会被服务端 1009 关闭连接）。
	ErrFrameTooLarge = errors.New("wire: frame exceeds 1 MiB limit")
	// ErrMalformedFrame 表示二进制帧结构不合法（魔数/版本/长度/尾标）。
	ErrMalformedFrame = errors.New("wire: malformed frame")
	// ErrInvalidCommand 表示 Modify 指令不是"恰好一个"合法指令。
	ErrInvalidCommand = errors.New("wire: invalid modify command")
	// ErrEmptyText 表示 TextControl.Text 为空。
	ErrEmptyText = errors.New("wire: text must not be empty")
	// ErrTextTooLong 表示 TextControl.Text 超过协议上限。
	ErrTextTooLong = errors.New("wire: text exceeds 2000 characters")
	// ErrInvalidOutputs 表示 TextControl.Outputs 不是单个合法输出通道。
	ErrInvalidOutputs = errors.New(`wire: outputs must be exactly one of "voice", "act"`)
)
