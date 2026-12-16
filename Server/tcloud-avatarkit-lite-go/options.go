package avatarkit

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/Tencent-RTC/tcloud-avatarkit-lite-go/internal/clock"
)

const (
	defaultRequestTimeout = 15 * time.Second
	defaultUserSigExpire  = 24 * time.Hour
	maxUserSigExpire      = 30 * 24 * time.Hour
)

// ClientOptions 是 NewClient 的参数，按值传入。
// SDKAppID / SecretKey 必填；其余字段的零值表示「使用默认值」。
type ClientOptions struct {
	// ── 端点 ──────────────────────────────────────────────
	Region         Region        // 零值 = RegionCN（国内）
	HTTPClient     *http.Client  // 零值 = 内部构造
	RequestTimeout time.Duration // 零值 = 15s

	// ── 应用身份与签名 ─────────────────────────────────────
	SDKAppID      uint32        // 必填：TRTC 应用 ID，取值 [1, 4294967295]
	SecretKey     string        // 必填：该应用的 SDK 密钥，须与 SDKAppID 同属一个应用
	UserSigExpire time.Duration // 零值 = 24h，上限 30d

	// ── HTTP 创建阶段重试 ──────────────────────────────────
	CreateRetryMaxAttempts int             // 零值或 1 = 不重试
	CreateRetryBackoff     []time.Duration // 每次重试前的等待，用尽后复用最后一个值

	// ── 观测 ──────────────────────────────────────────────
	Logger *slog.Logger // 零值 = slog.Default()
}

// ClientOptions 自身必须脱敏：SecretKey 在这里是明文 string，
// 一旦被 %v / %+v / %s / %#v 或 slog 打印就会泄露。
func (ClientOptions) String() string   { return "ClientOptions{[redacted]}" }
func (ClientOptions) GoString() string { return "ClientOptions{[redacted]}" }

// clientConfig 是 NewClient 归一化后的内部配置。Client 只读它，不再持有调用方的 ClientOptions，
// 因此调用方事后修改自己手里的结构体不会影响已构造的 Client。
type clientConfig struct {
	region         Region
	httpClient     *http.Client
	requestTimeout time.Duration

	sdkAppID      uint32
	secretKey     *secretKey
	userSigExpire time.Duration

	createRetryMaxAttempts int
	createRetryBackoff     []time.Duration

	logger *slog.Logger
	clock  clock.Clock

	// 由 region 推导的运行期字段。
	consoleBaseURL string
	wsBaseURL      string
}

// newClientConfig 把 ClientOptions 归一化：零值 → 默认值，并做全部校验。
func newClientConfig(o ClientOptions) (*clientConfig, error) {
	if o.SDKAppID == 0 {
		return nil, fmt.Errorf("avatarkit: ClientOptions.SDKAppID is required (TRTC app id)")
	}
	if o.SecretKey == "" {
		return nil, newError("", CodeSigSecretMissing, fmt.Sprintf(
			"ClientOptions.SecretKey is required; set it to the TRTC console SDK secret key of app %d", o.SDKAppID), nil)
	}
	if o.UserSigExpire < 0 || o.UserSigExpire > maxUserSigExpire {
		return nil, newError("", CodeSigExpireInvalid, fmt.Sprintf(
			"UserSigExpire %v out of range (0, %v]", o.UserSigExpire, maxUserSigExpire), nil)
	}

	c := &clientConfig{
		region:                 o.Region,
		httpClient:             o.HTTPClient,
		requestTimeout:         o.RequestTimeout,
		sdkAppID:               o.SDKAppID,
		secretKey:              newSecretKey(o.SecretKey),
		userSigExpire:          o.UserSigExpire,
		createRetryMaxAttempts: o.CreateRetryMaxAttempts,
		createRetryBackoff:     append([]time.Duration(nil), o.CreateRetryBackoff...),
		logger:                 o.Logger,
		clock:                  clock.Real,
	}
	if c.logger == nil {
		c.logger = slog.Default()
	}
	if c.requestTimeout < 0 {
		c.logger.Warn("avatarkit: negative RequestTimeout, using default", "default", defaultRequestTimeout)
	}
	if c.requestTimeout <= 0 {
		c.requestTimeout = defaultRequestTimeout
	}
	if c.userSigExpire == 0 {
		c.userSigExpire = defaultUserSigExpire
	}
	if c.createRetryMaxAttempts < 1 {
		c.createRetryMaxAttempts = 1
	}
	if err := c.resolveEndpoints(); err != nil {
		return nil, err
	}
	return c, nil
}
