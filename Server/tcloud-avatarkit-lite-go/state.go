package avatarkit

// State 是 SDK 本地的连接生命周期状态，只作为 Event.State 的载荷出现。
//
// 不要与协议下发的任务状态（wire.Status：on_live / ended ...）混用。
type State uint8

const (
	StateIdle         State = iota // 任务已建（HTTP 成功），WebSocket 尚未建连
	StateStarting                  // WebSocket 建连中（含重连）
	StateInitializing              // 已发 Type=5，等 Type=6
	StateLive                      // on_live，可下发指令与音频
	StateEnding                    // Close 已受理（Type=32）
	StateEnded                     // 终态
	StateFailed                    // 终态
)

func (s State) String() string {
	switch s {
	case StateIdle:
		return "idle"
	case StateStarting:
		return "starting"
	case StateInitializing:
		return "initializing"
	case StateLive:
		return "live"
	case StateEnding:
		return "ending"
	case StateEnded:
		return "ended"
	case StateFailed:
		return "failed"
	default:
		return "unknown"
	}
}

// IsTerminal 报告是否终态。
func (s State) IsTerminal() bool { return s == StateEnded || s == StateFailed }
