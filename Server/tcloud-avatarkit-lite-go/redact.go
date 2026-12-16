package avatarkit

import (
	"net/url"
	"sort"
	"strings"
)

const redacted = "[redacted]"

// secretKey 承载 SDK 密钥。不可导出，无法被 fmt 打印出明文。
//
// 内部用 *string 而不是 string：fmt 不会对「未导出的结构体字段」调用 String()，
// 并且对 %s 等不匹配的 verb 会走 badVerb 路径把指针指向的结构体整个展开——
// 若这里直接存 string，持有方被 %s 打印时就会原样泄露。存指针则只会打印地址。
type secretKey struct{ p *string }

func newSecretKey(s string) *secretKey { return &secretKey{p: &s} }

func (secretKey) String() string   { return redacted }
func (secretKey) GoString() string { return redacted }

// value 仅供内部读取。
func (k *secretKey) value() string {
	if k == nil || k.p == nil {
		return ""
	}
	return *k.p
}

// sensitiveString 承载任务级凭证（wsSess / userSig / RtcInfo.Token）。
//
// 内部用 *string 而不是 string：Session 等结构体把它作为未导出字段持有时，
// fmt 的 %+v 不会调用未导出字段的 String()，若直接存 string 会原样泄露；
// 存指针则只会打印地址。脱敏因此由**类型**决定，而不依赖任何方法约定。
type sensitiveString struct{ p *string }

func newSensitive(s string) sensitiveString { return sensitiveString{p: &s} }

func (sensitiveString) String() string   { return redacted }
func (sensitiveString) GoString() string { return redacted }

// value 仅供内部读取。
func (s sensitiveString) value() string {
	if s.p == nil {
		return ""
	}
	return *s.p
}

// redactURL 只保留路径与参数名，值一律替换：wss://host/ws-conn/?connid=***&sess=***。
func redactURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "[invalid-url]"
	}
	q := u.Query()
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteByte('&')
		}
		b.WriteString(url.QueryEscape(k))
		b.WriteString("=***")
	}
	u.RawQuery = b.String()
	u.Fragment = ""
	u.User = nil
	return u.String()
}

// redactDetail 在 detail 包含任一敏感串时**整条替换**，而不是部分打码：
// 部分脱敏容易漏掉同一字段的其他编码形式（Base64、URL 编码），一旦漏就等于没脱敏。
//
// 代价是「子串命中即整条丢弃」，因此 secrets 只允许放高熵、长度足够的凭证
// （密钥、UserSig、WsSess、进房 Token）。不要往这里塞 UserID、房间号这类短标识：
// 它们一旦命中，会把正常错误信息也整条抹掉。
func redactDetail(detail string, secrets ...string) string {
	for _, s := range secrets {
		if s != "" && strings.Contains(detail, s) {
			return redacted
		}
	}
	return detail
}
