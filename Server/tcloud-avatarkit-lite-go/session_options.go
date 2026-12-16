package avatarkit

import "unicode/utf8"

// SessionOptions 是创建一次数字人会话所需的业务参数。
type SessionOptions struct {
	UserID     string     // 可选：业务侧用户标识。不要与 Rtc.UserId 混用；留空则由 SDK 填充 defaultUserID
	Avatar     AvatarSpec // Persona 必填；ResourceId / ImageUrl 二选一
	Resolution Resolution // "" = 服务端默认（720p）
	Moderation Moderation // "" | "strict" | "disabled"
	Rtc        *RtcInfo   // nil = 托管 RTC；AppId / Token 由 SDK 填充
	RequestID  string     // 为空则自动生成；重试时复用同一个
}

// AvatarSpec 是数字人的形象与设定。
type AvatarSpec struct {
	Persona    string // 人设提示词，非空，建议上限 5000 字符
	ResourceId string // 公共形象资源 ID，与 ImageUrl 二选一
	ImageUrl   string // 自定义形象图片地址，与 ResourceId 二选一
}

// Resolution 是协议 MediaConfig.Resolution，均为小写。
type Resolution string

const (
	ResolutionDefault Resolution = ""     // 省略该字段，服务端按 720p 处理
	Resolution720P    Resolution = "720p" //
	Resolution1080P   Resolution = "1080p"
	Resolution2K      Resolution = "2k"
)

// Moderation 是内容审核模式。
type Moderation string

const (
	ModerationDefault  Moderation = ""         // 服务端默认策略
	ModerationStrict   Moderation = "strict"   // 严格审核
	ModerationDisabled Moderation = "disabled" // 关闭审核（需后台开通后才生效）
)

// RtcInfo 是自有 RTC 场景下的上行入参：只需说明「进哪个房间、用哪个用户 ID」。
//
// 与 HostedRtcInfo（托管 RTC 时服务端下发、含 Token）方向相反、语义不同：
// RtcInfo 是「我要进这个房间」，HostedRtcInfo 是「这是给你的房间」。
// AppId 与 Token 由 SDK 填充，错配在结构上不可能。
type RtcInfo struct {
	RoomId string // 房间号，服务端与 APP 端进入同一房间
	UserId string // 数字人画面流在房间内的用户 ID，APP 端订阅它观看
}

// 本地长度上限：都不来自协议文档的硬约束，而是「超过一定长度服务端大概率拒绝或行为不可预期」的经验值。
// 在本地拦住的意义是：错误信息直指字段，而不是等到建连或建流阶段变成一个看不懂的服务端错误。
const (
	maxUserIDLen   = 32   // TRTC UserID 上限（字节）
	maxPersonaRune = 5000 // 人设提示词建议上限（字符）

	// defaultUserID 是 SessionOptions.UserID 留空时的兜底值。
	// 调用方若不关心业务侧用户标识（例如单用户/测试场景），可不填；
	// 但多个会话会共享同一个 UserSig 身份，不具备业务侧区分度。
	defaultUserID = "__avatar_sign_user__"
)

// validate 做调用期校验。能在本地拦住的错误不发请求。
func (o *SessionOptions) validate() error {
	const phase = "create"
	if o.UserID == "" {
		o.UserID = defaultUserID
	}
	if len(o.UserID) > maxUserIDLen {
		return newError(phase, CodeInvalidRequest, "SessionOptions.UserID exceeds 32 bytes", nil)
	}
	if o.Avatar.Persona == "" {
		return newError(phase, CodeMissingParameter, "Avatar.Persona is required", nil)
	}
	if utf8.RuneCountInString(o.Avatar.Persona) > maxPersonaRune {
		return newError(phase, CodeInvalidRequest, "Avatar.Persona exceeds 5000 characters", nil)
	}
	if (o.Avatar.ResourceId == "") == (o.Avatar.ImageUrl == "") {
		return newError(phase, CodeInvalidRequest, "exactly one of Avatar.ResourceId and Avatar.ImageUrl must be set", nil)
	}
	switch o.Resolution {
	case ResolutionDefault, Resolution720P, Resolution1080P, Resolution2K:
	default:
		return newError(phase, CodeInvalidRequest, `Resolution must be one of "", "720p", "1080p", "2k"`, nil)
	}
	switch o.Moderation {
	case ModerationDefault, ModerationStrict, ModerationDisabled:
	default:
		return newError(phase, CodeInvalidRequest, `Moderation must be one of "", "strict", "disabled"`, nil)
	}
	if o.Rtc != nil {
		if o.Rtc.RoomId == "" || o.Rtc.UserId == "" {
			return newError(phase, CodeInvalidRequest, "Rtc.RoomId and Rtc.UserId are required when Rtc is set", nil)
		}
		if len(o.Rtc.UserId) > maxUserIDLen {
			return newError(phase, CodeInvalidRequest, "Rtc.UserId exceeds 32 bytes", nil)
		}
	}
	return nil
}
