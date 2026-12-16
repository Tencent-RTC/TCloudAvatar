package avatarkit

import "github.com/Tencent-RTC/tcloud-avatarkit-lite-go/internal/clock"

// TestConfig 覆盖 Client 的端点与时钟，**仅供本模块 tests/ 目录下的测试使用**。
//
// 它不是公开 API 的一部分：不保证兼容性、不写入文档承诺，生产代码不应调用。
// 之所以存在：测试必须把 SDK 指向本地假服务器（而不是真实域名），并且必须能注入假时钟
// 来验证 20s 保活、35s 初始化超时、25s 重连窗口这类固定时序——否则每个用例都要跑几十秒。
// 这与「ClientOptions 不暴露域名」的原则并不冲突：真实调用方拿不到任何绕过 Region 的入口，
// 唯一代价是下面这个构造函数出现在 godoc 里。
type TestConfig struct {
	// ConsoleBaseURL 覆盖 HTTP 创建任务端点；空表示按 Region 推导。
	ConsoleBaseURL string
	// WSBaseURL 覆盖 WebSocket 端点；空表示按 Region 推导。
	WSBaseURL string
	// Clock 覆盖内部时钟；nil 表示真实时钟。
	Clock clock.Clock
}

// NewClientForTest 与 NewClient 相同，但允许覆盖端点与时钟。仅供本模块的 tests/ 使用。
func NewClientForTest(opts ClientOptions, tc TestConfig) (*Client, error) {
	c, err := NewClient(opts)
	if err != nil {
		return nil, err
	}
	if tc.ConsoleBaseURL != "" {
		c.cfg.consoleBaseURL = tc.ConsoleBaseURL
	}
	if tc.WSBaseURL != "" {
		c.cfg.wsBaseURL = tc.WSBaseURL
	}
	if tc.Clock != nil {
		c.cfg.clock = tc.Clock
	}
	return c, nil
}
