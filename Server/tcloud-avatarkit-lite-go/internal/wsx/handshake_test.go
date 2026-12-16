package wsx

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// 回归：非 101 的响应必须保留状态码与响应体片段。
//
// 线上真实故障：网关把 WS 升级请求路由到了 HTTP 业务处理器，
// 返回 200 + {"Error":{"Code":"UnsupportedOperation"}}。
// 只留状态码时，日志里只有一句"handshake rejected by server"，无从判断。
func TestDialKeepsHandshakeResponseBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"Response":{"Error":{"Code":"UnsupportedOperation","Message":"http method unsupported"}}}`))
	}))
	defer srv.Close()

	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws-conn/"
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := Dial(ctx, DialConfig{URL: url, HandshakeTimeout: 3 * time.Second}, Options{})
	if err == nil {
		t.Fatal("want handshake error")
	}

	he, ok := err.(*HandshakeError)
	if !ok {
		t.Fatalf("want *HandshakeError, got %T", err)
	}
	if he.Status != http.StatusOK {
		t.Fatalf("status=%d, want 200", he.Status)
	}
	if !strings.Contains(he.Body, "UnsupportedOperation") {
		t.Fatalf("body snippet lost: %q", he.Body)
	}
}

// 响应体超长时必须截断，不能把异常响应整个读进内存。
func TestHandshakeBodyIsTruncated(t *testing.T) {
	big := strings.Repeat("x", 8192)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(big))
	}))
	defer srv.Close()

	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws-conn/"
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := Dial(ctx, DialConfig{URL: url, HandshakeTimeout: 3 * time.Second}, Options{})
	he, ok := err.(*HandshakeError)
	if !ok {
		t.Fatalf("want *HandshakeError, got %T", err)
	}
	if len(he.Body) > maxHandshakeBodySnippet {
		t.Fatalf("body len=%d, want <= %d", len(he.Body), maxHandshakeBodySnippet)
	}
	if he.Status != http.StatusBadGateway {
		t.Fatalf("status=%d", he.Status)
	}
}
