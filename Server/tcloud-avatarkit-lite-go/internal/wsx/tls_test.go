package wsx

import (
	"crypto/tls"
	"slices"
	"testing"
)

// 回归：WS 握手不能携带 ALPN "h2"。
//
// 背景：SharedTLSConfig 同时被 net/http Transport（ForceAttemptHTTP2）与
// websocket.Dialer 使用。Transport 会在共用的 *tls.Config 上写入
// NextProtos=["h2","http/1.1"]，导致 WS 协商到 HTTP/2，服务端回二进制
// SETTINGS 帧，gorilla 报 `protocol "h2" was given but is not supported`。
//
// 这里用一个独立的 base 构造，避免修改全局配置影响其他用例。
func TestDialTLSConfigDoesNotAdvertiseH2(t *testing.T) {
	base := &tls.Config{
		MinVersion: tls.VersionTLS12,
		NextProtos: []string{"h2", "http/1.1"}, // 模拟被 http.Transport 污染后的状态
	}

	dial := dialTLSConfigFrom(base)

	if slices.Contains(dial.NextProtos, "h2") {
		t.Fatalf("dial tls config must not advertise h2, got %v", dial.NextProtos)
	}
	if len(dial.NextProtos) != 1 || dial.NextProtos[0] != "http/1.1" {
		t.Fatalf("want [http/1.1], got %v", dial.NextProtos)
	}
	if dial == base {
		t.Fatal("dial config must be a clone, otherwise http.Transport mutations leak in")
	}
	if base.NextProtos[0] != "h2" {
		t.Fatal("base config must not be mutated")
	}
}

// 生产路径必须复用进程级配置（保留 session cache），只是 clone 一份再加 ALPN 限制。
func TestDialTLSConfigClonesShared(t *testing.T) {
	dial := dialTLSConfig()
	if dial == SharedTLSConfig() {
		t.Fatal("dial config must be a clone of the shared config")
	}
	if slices.Contains(dial.NextProtos, "h2") {
		t.Fatalf("unexpected NextProtos: %v", dial.NextProtos)
	}
}
