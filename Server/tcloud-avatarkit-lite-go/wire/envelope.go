// Package wire 是 L1 协议层：只负责「字节 ↔ 结构体」，不持有任何状态，
// 也不依赖根包。仅供 SDK 实现与高级排障使用，不属于 avatarkit 的主 API 面。
package wire

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// maxSafeInteger 是 JS 可精确表示的最大整数 2^53-1。协议规定超过它的 ConnId/SeqId 必须用字符串。
const maxSafeInteger = 1<<53 - 1

// FlexInt 兼容 JSON number 与纯数字字符串两种形式的非负整数。
type FlexInt uint64

// UnmarshalJSON 接受 123 或 "123"；拒绝前导 +/-、空白、小数点、指数与空串。
func (f *FlexInt) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	s := string(b)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
	}
	if s == "" {
		return fmt.Errorf("wire: empty integer")
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return fmt.Errorf("wire: %q is not a non-negative integer", string(b))
		}
	}
	v, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return fmt.Errorf("wire: parse integer %q: %w", string(b), err)
	}
	*f = FlexInt(v)
	return nil
}

// MarshalJSON 默认输出 number；超过 2^53-1 时输出带引号的字符串，避免 JS 侧精度丢失。
func (f FlexInt) MarshalJSON() ([]byte, error) {
	if uint64(f) > maxSafeInteger {
		return []byte(`"` + strconv.FormatUint(uint64(f), 10) + `"`), nil
	}
	return []byte(strconv.FormatUint(uint64(f), 10)), nil
}

// Type 常量，对应协议 §4。
const (
	TypeConnInit      = 5
	TypeConnInitAck   = 6
	TypeModify        = 21
	TypeModifyAck     = 22
	TypeDelete        = 31
	TypeDeleteAck     = 32
	TypeSvrHangupTask = 42
	TypeSvrCloseWs    = 44
)

// Spec 描述一个 Type 的静态属性，用表驱动代替散落的 switch。
type Spec struct {
	Name       string
	IsRequest  bool
	AckOf      int  // 回执类型 → 对应的请求类型；非回执为 0
	Terminal   bool // 是否终态事件
	ServerPush bool // 服务端主动下发
}

var specs = map[int]Spec{
	TypeConnInit:      {Name: "ConnInit", IsRequest: true},
	TypeConnInitAck:   {Name: "ConnInitAck", AckOf: TypeConnInit},
	TypeModify:        {Name: "Modify", IsRequest: true},
	TypeModifyAck:     {Name: "ModifyAck", AckOf: TypeModify},
	TypeDelete:        {Name: "Delete", IsRequest: true},
	TypeDeleteAck:     {Name: "DeleteAck", AckOf: TypeDelete},
	TypeSvrHangupTask: {Name: "SvrHangupTask", Terminal: true, ServerPush: true},
	TypeSvrCloseWs:    {Name: "SvrCloseWs", ServerPush: true},
}

// Lookup 返回 Type 的静态属性；未知 Type（含已废弃的 34）返回 false，调用方应丢弃并计数。
func Lookup(t int) (Spec, bool) {
	s, ok := specs[t]
	return s, ok
}

// NameOf 返回 Type 的协议名称，未知时返回空串。
func NameOf(t int) string { return specs[t].Name }

// Envelope 是文本信令外层（协议 §4）。Payload 保持原始字节，按需二次解码。
type Envelope struct {
	ConnID  FlexInt         `json:"ConnId"`
	SeqID   FlexInt         `json:"SeqId"`
	Type    int             `json:"Type"`
	Name    string          `json:"Name,omitempty"`
	TaskID  string          `json:"TaskId"`
	Payload json.RawMessage `json:"Payload"`
}

// NewEnvelope 构造一条请求信封；payload 为 nil 时 Payload 序列化为 {}。
func NewEnvelope(connID, seqID uint64, typ int, taskID string, payload any) ([]byte, error) {
	raw := json.RawMessage("{}")
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("wire: marshal payload: %w", err)
		}
		raw = b
	}
	return json.Marshal(Envelope{
		ConnID:  FlexInt(connID),
		SeqID:   FlexInt(seqID),
		Type:    typ,
		Name:    NameOf(typ),
		TaskID:  taskID,
		Payload: raw,
	})
}

// DecodePayload 把 Payload 解码到 v。
func (e *Envelope) DecodePayload(v any) error {
	if len(e.Payload) == 0 {
		return fmt.Errorf("wire: empty payload")
	}
	return json.Unmarshal(e.Payload, v)
}

// PayloadError 返回 Payload.Error；不存在（或 Payload 无法解析）时返回 nil。
func (e *Envelope) PayloadError() *WireError {
	var p struct {
		Error *WireError `json:"Error"`
	}
	if err := json.Unmarshal(e.Payload, &p); err != nil {
		return nil
	}
	return p.Error
}

// PayloadIsError 快速判定 Payload 是否带 Error。
func (e *Envelope) PayloadIsError() bool { return e.PayloadError() != nil }
