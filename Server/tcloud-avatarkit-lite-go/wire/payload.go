package wire

import "unicode/utf8"

// Status 是协议下发的任务状态（协议 §1.3），不要与根包的连接生命周期 State 混用。
type Status string

const (
	StatusConnecting Status = "connecting"
	StatusOnLive     Status = "on_live"
	StatusEnding     Status = "ending"
	StatusEnded      Status = "ended"
	StatusFailed     Status = "failed"
)

// MaxTextLen 是 TextControl.Text 的协议上限（按字符计）。
const MaxTextLen = 2000

// ConnInitPayload 是 Type=5 的请求负载。
type ConnInitPayload struct {
	RequestID string `json:"RequestId,omitempty"`
}

// DeletePayload 是 Type=31 的请求负载。
type DeletePayload struct {
	RequestID string `json:"RequestId,omitempty"`
}

// OutputKind 是 TextControl.Outputs 的唯一合法取值。
type OutputKind string

const (
	OutputVoice OutputKind = "voice" // 播报
	OutputAct   OutputKind = "act"   // 执行动作
)

// TextControl 是 Modify 的文本指令。
type TextControl struct {
	Text    string   `json:"Text"`
	Outputs []string `json:"Outputs"`
}

// ModifyPayload 是 Type=21 的请求负载。"恰好一个指令"的约束靠下面三个封闭构造函数保证。
type ModifyPayload struct {
	RequestID string       `json:"RequestId,omitempty"`
	ResetPose *struct{}    `json:"ResetPose,omitempty"`
	Interrupt *struct{}    `json:"Interrupt,omitempty"`
	TextCtrl  *TextControl `json:"TextControl,omitempty"`
}

// ResetPoseCmd 构造复位指令。
func ResetPoseCmd(reqID string) ModifyPayload {
	return ModifyPayload{RequestID: reqID, ResetPose: &struct{}{}}
}

// InterruptCmd 构造打断指令。
func InterruptCmd(reqID string) ModifyPayload {
	return ModifyPayload{RequestID: reqID, Interrupt: &struct{}{}}
}

// TextCmd 构造文本指令（播报或动作）。
func TextCmd(reqID, text string, kind OutputKind) ModifyPayload {
	return ModifyPayload{
		RequestID: reqID,
		TextCtrl:  &TextControl{Text: text, Outputs: []string{string(kind)}},
	}
}

// Validate 是发送前的防御式断言：恰好一个指令，且 TextControl 合法。
func (m ModifyPayload) Validate() error {
	n := 0
	if m.ResetPose != nil {
		n++
	}
	if m.Interrupt != nil {
		n++
	}
	if m.TextCtrl != nil {
		n++
	}
	if n != 1 {
		return ErrInvalidCommand
	}
	if tc := m.TextCtrl; tc != nil {
		if tc.Text == "" {
			return ErrEmptyText
		}
		if utf8.RuneCountInString(tc.Text) > MaxTextLen {
			return ErrTextTooLong
		}
		if len(tc.Outputs) != 1 || (tc.Outputs[0] != string(OutputVoice) && tc.Outputs[0] != string(OutputAct)) {
			return ErrInvalidOutputs
		}
	}
	return nil
}

// RTCInfoPayload 是 Type=6 回执里 RTCInfo 的线上形态。
// TokenExpireAt 在协议里是「UNIX 秒的字符串」，这里保持原样，由根包转换为 time.Time。
// Go 字段名用 RoomId，JSON tag 仍是协议字段名 ChannelId（协议契约不变）。
type RTCInfoPayload struct {
	AppId         string `json:"AppId"`
	RoomId        string `json:"ChannelId"`
	UserId        string `json:"UserId"`
	Token         string `json:"Token"`
	TokenExpireAt string `json:"TokenExpireAt"`
}

// InitAckPayload 是 Type=6 的回执负载。
type InitAckPayload struct {
	RequestID  string          `json:"RequestId"`
	Status     Status          `json:"Status"`
	ExpireTime uint64          `json:"ExpireTime"`
	RTC        *RTCInfoPayload `json:"RTCInfo"`
	Error      *WireError      `json:"Error"`
}

// ModifyAckPayload 是 Type=22 的回执负载。
type ModifyAckPayload struct {
	RequestID string     `json:"RequestId"`
	Status    Status     `json:"Status"`
	Error     *WireError `json:"Error"`
}

// DeleteAckPayload 是 Type=32 的回执负载。
type DeleteAckPayload struct {
	RequestID string     `json:"RequestId"`
	Status    Status     `json:"Status"`
	Error     *WireError `json:"Error"`
}

// SvrPushPayload 是 Type=42 / Type=44 服务端主动下发的负载。
type SvrPushPayload struct {
	RequestID string `json:"RequestId"`
	Status    Status `json:"Status"`
	Detail    string `json:"Detail"`
}
