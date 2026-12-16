package avatarkit

import "github.com/Tencent-RTC/tcloud-avatarkit-lite-go/wire"

// Status 是协议下发的**任务状态**（协议 §1.3），与 SDK 本地的 State（连接生命周期）是两回事：
//
//	Status：connecting / on_live / ending / ended / failed —— 服务端对任务的描述
//	State ：StateIdle / StateStarting / ... / StateFailed —— 本 SDK 连接的描述
//
// SDK 的公开方法不返回 Status；它出现在服务端下发的信令里，需要把它写进自己的日志或
// 业务状态机时，用 Error.Detail / Event.Detail 的文本即可，或直接用本类型做转换。
type Status = wire.Status

// 协议任务状态的取值。
const (
	StatusConnecting = wire.StatusConnecting // 已受理，建流中（Create 响应）
	StatusOnLive     = wire.StatusOnLive     // 已开播，可下发指令和音频
	StatusEnding     = wire.StatusEnding     // 删除已受理，后台结束中（非终态）
	StatusEnded      = wire.StatusEnded      // 正常结束（终态）
	StatusFailed     = wire.StatusFailed     // 建流失败等异常结束（终态）
)
