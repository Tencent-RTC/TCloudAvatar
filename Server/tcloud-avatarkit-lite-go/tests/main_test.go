// Package tests 是 tcloud-avatarkit-lite-go 的全部测试代码。
//
// 它作为**外部包**（而不是与实现同包的 *_test.go）存在，因此只能通过公开 API 驱动 SDK：
// 这正是接入方看到的边界。唯一例外是 avatarkit.TestConfig —— 用于把 SDK 指向本地假服务器
// 并注入假时钟，见 avatarkit.NewClientForTest 的注释。
//
//	go test -race ./...
package tests

import (
	"testing"

	"go.uber.org/goleak"
)

// TestMain 在所有用例前后做 goroutine 泄漏检查：SDK 的读循环、写协程、ping 协程、
// 保活协程与事件分发协程都必须在会话终结后退出。
func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}
