package avatarkit

import "fmt"

// Region 是服务部署区域。
//
// 零值即 RegionCN：把默认值放在 iota 的 0 位，ClientOptions{} 不设 Region 就是国内。
// 将来新增区域只能追加在 RegionOverseas 之后，不得改动已有枚举值的顺序，否则会改变零值语义。
type Region uint8

const (
	RegionCN       Region = iota // 国内（零值，默认）
	RegionOverseas               // 海外
)

func (r Region) String() string {
	switch r {
	case RegionCN:
		return "cn"
	case RegionOverseas:
		return "overseas"
	default:
		return "unknown"
	}
}

// regionHost 集中保存各区域域名（协议 §0）。域名以发布配置为准，变更只改这一处。
var regionHost = map[Region]string{
	RegionCN:       "aieffect-cn-api.musiclibservice.com",
	RegionOverseas: "aieffect-trtc-api.musiclibservice.com",
}

// resolveEndpoints 由 region 推导 HTTP 与 WebSocket 基址。
// 未知枚举值直接报错，不会静默落到默认分支。
func (c *clientConfig) resolveEndpoints() error {
	host, ok := regionHost[c.region]
	if !ok {
		return fmt.Errorf("avatarkit: invalid region %d; use RegionCN or RegionOverseas", uint8(c.region))
	}
	c.consoleBaseURL = "https://" + host + "/"
	c.wsBaseURL = "wss://" + host + "/ws-conn/"
	return nil
}
