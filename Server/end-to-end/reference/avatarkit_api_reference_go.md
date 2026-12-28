# AvatarKit Go SDK API 参考

> 本文档面向**后端开发者**，完整列出 `avatarkit` 包的导出类型、函数与方法。

## 目录

- [概览](#概览)
- [快速开始](#快速开始)
- [Client](#client)
- [创建会话](#创建会话)
- [Session 方法](#session-方法)
- [事件](#事件)
- [状态机](#状态机)
- [结果类型](#结果类型)
- [会话管理（SessionManager）](#会话管理sessionmanager)
- [资源管理（ResManager）](#资源管理resmanager)
- [错误处理](#错误处理)
- [配置参考](#配置参考)
- [约束与限制](#约束与限制)

---

## 概览

AvatarKit 是面向后端开发者的 Go SDK，封装「实时虚拟人特效」协议。

整体涉及四个角色：

| 角色                       | 说明                                                        |
| ------------------------ | --------------------------------------------------------- |
| **APP 客户端**              | 终端用户侧应用。通过 RTC **订阅并播放**实时虚拟人的音视频流                        |
| **业务后端 + AvatarKit SDK** | 你的服务端，集成本 SDK。负责创建任务、监听状态、下发控制/更新指令、关闭任务，并把进房信息交给 APP 客户端 |
| **实时虚拟人特效后端服务**          | 渲染服务。接收 SDK 的 HTTP 请求，驱动实时虚拟人生成音视频，并**推流到 RTC 房间**        |
| **RTC**                  | 实时音视频通道。承载实时虚拟人画面与声音的下行传输，**本协议恒为托管 RTC**                 |

#### 核心流程

- **控制面**（业务后端 ⇄ 实时虚拟人特效后端服务）：纯 HTTP 请求，由 AvatarKit SDK 封装；SDK 内部维护一个 supervisor 协程，负责建流轮询与保活心跳。
- **媒体面**（实时虚拟人特效后端服务 → RTC → APP 客户端）：实时虚拟人音视频不经过业务后端，由服务直接推到 RTC，APP 客户端通过 RTC SDK 订阅。
- **进房信息**：首次进入 `StateLive` 时，由 `Event.LiveInfo.RTC` 下发；业务后端将其中的客户端进房凭证交给 APP。
- **管理面**（业务后端 ⇄ 腾讯云 API 3.0）：`Client.GetSessionManager()` 返回 `SessionManager`，提供任务信息只读查询；`Client.GetResManager()` 返回 `ResManager`，提供资源库资源的创建/查询/删除。
- **资源引用**：`ResourceName` / `AvatarResourceName` / `VoiceResourceName` 在会话方法中仍是不透明字符串；可用 `ResManager` 的 `CreateAvatarResource` / `CreateVoiceResource` / `CreateFileResource` 创建、查询到 `Ready` 后传入。

#### 时序图

```mermaid
sequenceDiagram
    autonumber
    participant APP as APP 客户端
    participant BE as 业务后端 (AvatarKit SDK)
    participant AV as 实时虚拟人后端服务
    participant RTC as RTC

    BE->>AV: Client.CreateAvatarSession(Avatar / TTSConfig / MediaConfig / Recording?)
    AV-->>BE: *Session（StateConnecting，TaskId 已返回）
    Note over BE,AV: 建流由服务端后台异步进行<br/>SDK 内部自动轮询状态

    BE->>BE: Session.On(EventStateChanged, handler)
    Note over BE: 可调用 State() / LiveInfo() 对齐当前状态<br/>避免事件注册晚于首次状态迁移
    AV-->>BE: EventStateChanged(StateLive, LiveInfo)
    Note over BE: LiveInfo.RTC 恒为托管 RTC 进房凭证

    BE->>APP: 下发 APP 进房凭证（AppId / RoomId / UserId / Token）
    APP->>RTC: 使用托管凭证进房并订阅实时虚拟人流
    AV->>RTC: 实时虚拟人音视频流推送到房间
    RTC-->>APP: 播放实时虚拟人画面与声音

    loop 会话期间（StateLive）
        BE->>AV: Session.Speak / Action / Ask（文本指令，按需）
        BE->>AV: Session.Update / Transition / Interrupt / ResetPose（按需）
        AV-->>BE: 受理即返回 nil，不同步等待执行结果
        AV->>RTC: 持续推送驱动后的音视频
        RTC-->>APP: 下行播放
    end

    Note over BE,AV: SDK 内部自动定时保活，无需业务后端调用<br/>保活瞬时失败通过 EventWarning 通知

    BE->>AV: Session.Close(ctx)
    AV-->>BE: EventStateChanged(StateEnded)
    Note over BE,AV: Close 返回 nil 表示已结束或任务已不存在；失败时按错误重试 Close
```

#### 托管 RTC

本协议**不支持自有 RTC**：`CreateAvatarEffect` 没有 RTC 入参，`DescribeAvatarEffect` 返回的 `RTCInfo` 恒为服务端分配的托管 RTC。因此：

- `LiveInfo.RTC` 永远非 `nil`；
- `SessionOptions` 不提供 `Rtc` 字段；
- `Recording`（录制开关）在托管 RTC 场景下始终有效，无需额外判断。

### 包导入

```go
import "github.com/Tencent-RTC/tcloud-avatarkit-go"
```

包名 `avatarkit`，模块路径 `github.com/Tencent-RTC/tcloud-avatarkit-go`。

#### 方式一：本地引用（[下载 zip 包](https://mediacloud-76607.gzc.vod.tencent-cloud.com/cloudeffect/download/TCloudAvatar/latest/tcloud-avatarkit-go-latest.zip) ）

**1. 下载并解压**

将 SDK 解压到任意本地目录（下文以 `/path/to/tcloud-avatarkit-go` 为例，该目录下应能看到 `go.mod`）：

```bash
unzip tcloud-avatarkit-go.zip -d /path/to/
```

**2. 在你的项目中引用**

在你自己的项目根目录（`go.mod` 所在目录）执行，用 `replace` 把 SDK 模块指向本地目录：

```bash
go mod edit -require=github.com/Tencent-RTC/tcloud-avatarkit-go@v0.0.0
go mod edit -replace=github.com/Tencent-RTC/tcloud-avatarkit-go=/path/to/tcloud-avatarkit-go
go mod tidy
```

也可以直接编辑你项目的 `go.mod`，效果相同：

```go
require github.com/Tencent-RTC/tcloud-avatarkit-go v0.0.0

replace github.com/Tencent-RTC/tcloud-avatarkit-go => /path/to/tcloud-avatarkit-go
```

> `replace` 右侧可以是绝对路径，也可以是相对于你项目 `go.mod` 的相对路径（如 `../tcloud-avatarkit-go`）。路径必须是 `go.mod` 所在目录，且以 `./`、`../` 或 `/` 开头。

#### 方式二(暂不支持)：远程引用（`go get`）

```bash
go get github.com/Tencent-RTC/tcloud-avatarkit-go@latest
```

**在代码中导入**：

```go
import avatarkit "github.com/Tencent-RTC/tcloud-avatarkit-go"
```

**注意事项**

- 第一次执行 `go mod tidy` 需联网拉取 SDK 的第三方依赖 `github.com/tencentyun/tls-sig-api-v2-golang`。完全离线时，请先配置内部代理 `GOPROXY`，或使用 `go mod vendor`。
- 不要导入 SDK 的 `internal/` 目录，Go 不允许；只能使用根包 `avatarkit`。
- 改用远程引用时，删除 `replace` 这一行，并把 `require` 中的版本号改为实际发布的版本，再执行 `go mod tidy`。

### 依赖与运行环境

| 项       | 说明                                                                                                               |
| ------- | ---------------------------------------------------------------------------------------------------------------- |
| Go 版本   | 以模块 `go.mod` 声明为准                                                                                                |
| 第三方运行依赖 | `github.com/tencentyun/tls-sig-api-v2-golang`、Go 标准库（`SessionManager` / `ResManager` 的 TC3 签名只用标准库，不引入腾讯云官方 SDK） |
| cgo     | 不需要                                                                                                              |
| 媒体面     | 不涉及。SDK 只做控制面 HTTP 封装，不处理音频/视频                                                                                   |

---

## 快速开始

运行示例前，请设置 `TRTC_SDK_SECRET_KEY`。示例中的 `TENCENTCLOUD_SECRET_ID` / `TENCENTCLOUD_SECRET_KEY` 仅在额外使用 `SessionManager` / `ResManager` 时需要，未设置不影响本示例。

```go
package main

import (
	"context"
	"log"
	"os"
	"time"

	avatarkit "github.com/Tencent-RTC/tcloud-avatarkit-go"
)

func main() {
	ctx := context.Background()

	
	client, err := avatarkit.NewClient(avatarkit.ClientOptions{
		Region:                avatarkit.RegionCN,
		// 开通 TRTC 创建应用后，获取 SDKAppID 和 SecretKey
		SDKAppID:              1400000000,
		SecretKey:             os.Getenv("TRTC_SDK_SECRET_KEY"),

		// 以下两个字段从腾讯云控制台获取，仅供 SessionManager / ResManager 使用（腾讯云 API 3.0）。
		// 不调用 GetSessionManager / GetResManager 时全部可不填
		TencentCloudSecretID:  os.Getenv("TENCENTCLOUD_SECRET_ID"),
		TencentCloudSecretKey: os.Getenv("TENCENTCLOUD_SECRET_KEY"),
	})
	if err != nil {
		log.Print("初始化客户端失败")
		return
	}

	session, err := client.CreateAvatarSession(ctx, avatarkit.SessionOptions{
		Avatar: avatarkit.AvatarSpec{
			Persona:            "你是腾讯云 TRTC 的产品助手小T",
			AvatarResourceName: "<avatar-resource-name>",
		},
		TTSConfig: avatarkit.TTSConfig{
			Model:             avatarkit.TTSModelDoubao,
			VoiceResourceName: "<voice-resource-name>",
		},
		//是否开启录制
		Recording: true,
	})
	if err != nil {
		log.Printf("创建会话失败: %v", err)
		return
	}
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		if err := session.Close(closeCtx); err != nil {
			log.Print("关闭会话失败")
		}
	}()

	// 方式一：事件监听：状态变化时回调，进入 StateLive 后可获取托管 RTC 进房凭证。
	// 方式二见下方 WaitLive（阻塞等待）。两种方式相互独立，按业务需要任选其一即可。
	session.On(avatarkit.EventStateChanged, func(e avatarkit.Event) {
		if e.State == avatarkit.StateLive && e.LiveInfo != nil && e.LiveInfo.RTC != nil {
			// 实际接入时，仅向获授权的 APP 下发 e.LiveInfo.RTC。
			log.Print("托管 RTC 进房凭证已就绪")
		}
	})

	// 方式二：阻塞等待开播（同步）。无注册竞态；超时由 ctx 控制（SDK 另有 90s 建流上限），
	// 建流失败/被关闭时返回终态 *Error。
	waitCtx, waitCancel := context.WithTimeout(ctx, 90*time.Second)
	defer waitCancel()
	info, err := session.WaitLive(waitCtx)
	if err != nil {
		log.Printf("等待会话开播失败: %v", err)
		return
	}
	if info.RTC != nil {
		// 实际接入时，仅向获授权的 APP 下发 info.RTC。
		log.Print("托管 RTC 进房凭证已就绪")
	}

	// 控制指令在 StateLive 后可用。
	// TTSModelDoubao 支持 Speak；Ask 需要 TTSModelQwenOmni。
	if err := session.Speak(ctx, "欢迎体验实时虚拟人演示"); err != nil {
		log.Printf("播报失败: %v", err)
	}
	//动作控制
	if err := session.Action(ctx, "挥手"); err != nil {
		log.Printf("动作失败: %v", err)
	}
	//转场切换
	if err := session.Transition(ctx, avatarkit.TransitionOptions{
		AvatarResourceName: "<another-avatar-resource-name>",
		VideoResourceNames: []string{"<transition-video-resource-name>"},
	}); err != nil {
		log.Printf("切换形象失败: %v", err)
	}
}
```

---

## Client

`Client` 是应用级门面，**无状态、并发安全、可长期复用**。一个 `Client` 对应一个 TRTC 应用（一个 `SDKAppID` + 一把 `SecretKey`）；若使用 `SessionManager` / `ResManager`，再配一组腾讯云 API 密钥。

### NewClient

创建 SDK 客户端。**这是唯一会因配置错误返回 error 的地方**，配置缺失在启动期即暴露。

```go
func NewClient(opts ClientOptions) (*Client, error)
```

#### 参数

| 字段     | 类型              | 是否必填 | 说明                                                                         |
| ------ | --------------- | ---- | -------------------------------------------------------------------------- |
| `opts` | `ClientOptions` | 是    | 客户端配置，按值传入，见 [ClientOptions](#clientoptions)。其中 `SDKAppID`、`SecretKey` 为必填 |

#### 返回值

| 类型        | 说明             |
| --------- | -------------- |
| `*Client` | 可复用的客户端实例      |
| `error`   | 配置非法时非 nil，见下表 |

#### 失败条件

| 条件                                                | 结果               |
| ------------------------------------------------- | ---------------- |
| `Region` 为未知枚举值（不是 `RegionCN` / `RegionOverseas`） | 返回 error         |
| `SDKAppID` 为 `0`                                  | 返回 error         |
| `SecretKey` 为空字符串                                 | 返回 error         |
| `UserSigExpire` 小于 `0` 或大于 `30d`                  | 返回 error         |
| `RequestTimeout` 小于 `0`                           | 使用默认值并记录 warn 日志 |

```go
// Region 可省略，默认 RegionCN（国内）
client, err := avatarkit.NewClient(avatarkit.ClientOptions{
	SDKAppID:  envUint32("TRTC_SDK_APP_ID"),
	SecretKey: os.Getenv("TRTC_SDK_SECRET_KEY"),
})
if err != nil {
	return err
}
```


### ClientOptions

`NewClient` 的参数，按值传入。**除 `SDKAppID`、`SecretKey` 外，其余字段的零值表示「使用默认值」**；`TencentCloudSecretID` / `TencentCloudSecretKey` 的零值表示「不启用腾讯云 API 3.0 管理面」。

```go
type ClientOptions struct {
	Region         Region
	HTTPClient     *http.Client
	RequestTimeout time.Duration

	SDKAppID       uint32
	SecretKey      string
	UserSigExpire  time.Duration

	// 以下两个字段仅供 SessionManager / ResManager 使用（腾讯云 API 3.0）。
	// 不调用 GetSessionManager / GetResManager 时可不填
	TencentCloudSecretID  string
	TencentCloudSecretKey string

	CreateRetryMaxAttempts int
	CreateRetryBackoff     []time.Duration

	Logger *slog.Logger
}
```

| 字段                       | 类型                | 是否必填 | 说明                                                                                               |
| ------------------------ | ----------------- | ---- | ------------------------------------------------------------------------------------------------ |
| `Region`                 | `Region`          | 否    | 服务部署区域，见 [Region](#region)。默认 `RegionCN`（国内）；海外须设为 `RegionOverseas`。未知枚举值会令 `NewClient` 返回 error |
| `HTTPClient`             | `*http.Client`    | 否    | 覆盖内部构造的 HTTP 客户端。默认由 SDK 内部构造并复用连接                                                               |
| `RequestTimeout`         | `time.Duration`   | 否    | 单次 HTTP 请求超时。默认 `10s`                                                                            |
| `SDKAppID`               | `uint32`          | 是    | TRTC 应用 ID，取值 `1`–`4294967295`。为 `0` 时 `NewClient` 返回 error                                      |
| `SecretKey`              | `string`          | 是    | 该应用的 SDK 密钥。为空时 `NewClient` 返回 error                                                             |
| `UserSigExpire`          | `time.Duration`   | 否    | 签名有效期。默认 `24h`，上限 `30d`；越界返回 error                                                               |
| `TencentCloudSecretID`   | `string`          | 条件必填 | 腾讯云 API 密钥 `SecretId`，用于 `TC3-HMAC-SHA256` 签名的 `Credential`。**使用管理面门面时必填**；`NewClient` 不校验       |
| `TencentCloudSecretKey`  | `string`          | 条件必填 | 腾讯云 API 密钥 `SecretKey`，TC3 签名密钥。**与 `SecretKey` 不是同一凭证，不能互相替代**；使用管理面门面时必填；`NewClient` 不校验       |
| `CreateRetryMaxAttempts` | `int`             | 否    | `CreateAvatarSession` HTTP 创建阶段的总尝试次数。零值或 `1` 表示不重试                                              |
| `CreateRetryBackoff`     | `[]time.Duration` | 否    | 每次重试前的等待时长列表；用尽后复用最后一个值                                                                          |
| `Logger`                 | `*slog.Logger`    | 否    | 结构化日志器。默认 `slog.Default()`                                                                       |

**`ClientOptions` 自身是脱敏的**：它实现了 `String()` 与 `GoString()`，`%v` / `%+v` / `%s` / `%#v` 以及 `slog` 打印时只输出 `ClientOptions{[redacted]}`，不会泄露 `SecretKey` 与 `TencentCloudSecretKey`。但这只是兜底，请不要主动把密钥传给日志。

#### Region

**可选，默认 `RegionCN`（国内）**。`Region` 决定 HTTP 请求的域名。

```go
// 国内：可省略 Region
avatarkit.ClientOptions{ /* ... */ }

// 海外：必须显式设置
avatarkit.ClientOptions{Region: avatarkit.RegionOverseas, /* ... */}
```

> **使用海外服务的后端开发者务必显式设置 `RegionOverseas`**。忘记设置时 SDK 会静默使用国内域名，表现为「能创建但连不上」或鉴权失败，而不会在 `NewClient` 报错。

#### SDKAppID

`SDKAppID` 标识应用，同时决定计费归属与密钥归属，因此必须与 `SecretKey` 成对配置。

#### SecretKey

取自 TRTC 控制台「应用管理 → 应用信息 → 应用概览 → SDK 密钥」。

> 密钥用于签发 `UserSig`（会话控制面 5 个 Action 的请求体都携带 `UserSig` 鉴权）。SDK 内部以不可导出类型承载，`%v` / `%+v` / `%s` / `%#v` 打印时恒为 `[redacted]`，也不会写入日志、指标与错误消息。
>
> 若还使用 `SessionManager` / `ResManager`，需**另行**配置腾讯云 API 密钥 `TencentCloudSecretID` / `TencentCloudSecretKey`，见下。两套凭证互不替代。

#### UserSigExpire

```go
avatarkit.ClientOptions{UserSigExpire: 2 * time.Hour, /* ... */}
```

> 本协议下 **每次 HTTP 请求的请求体都要带 `UserSig`**。SDK 只在 `CreateAvatarSession` 时签发一次，之后 `DescribeAvatarEffect` / `ModifyAvatarEffect` / `KeepAliveAvatarEffect` / `DeleteAvatarEffect` **全部复用同一个签名值**，不重新签发。签名过期不会自动续签，后续请求会因 `UnauthorizedOperation` 失败；在 `StateLive` 阶段，保活连续 3 次非 `ResourceNotFound` 失败后会话会被本地判定为 `StateFailed`。因此请保证 `UserSigExpire` 不短于预期的会话时长（默认 `24h` 已远大于单次会话时长）。

#### TencentCloudSecretID / TencentCloudSecretKey

**仅在使用 `SessionManager` / `ResManager` 时需要**。这两组接口按腾讯云 API 3.0 调用，`TencentCloudSecretID` / `TencentCloudSecretKey` 是云 API 密钥，用于 `TC3-HMAC-SHA256` 签名。**请求体不需要调用方账号 ID `AppId`**；账号归属由签名凭证与服务端校验，`SdkAppId` 由 `SDKAppID` 自动填充。

```go
client, err := avatarkit.NewClient(avatarkit.ClientOptions{
	SDKAppID:              1400000000,
	SecretKey:             os.Getenv("TRTC_SDK_SECRET_KEY"),
	TencentCloudSecretID:  os.Getenv("TENCENTCLOUD_SECRET_ID"),
	TencentCloudSecretKey: os.Getenv("TENCENTCLOUD_SECRET_KEY"),
})
```

| 项                                        | 说明                                                                                                                                     |
| ---------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| `NewClient` 校验                           | **不校验**这两个字段，零值合法（只使用 `CreateAvatarSession` 时无需配置）                                                                                     |
| `GetSessionManager` / `GetResManager` 校验 | 两者必须齐全（`TencentCloudSecretID != ""`、`TencentCloudSecretKey != ""`），任一缺失返回 `*Error{Code: CodeInvalidRequest}`，不发请求                      |
| 与 `Region` 的关系                           | 域名固定 `https://trtc.tencentcloudapi.com/`；`X-TC-Region` 随 `Region` 变化：`RegionCN`（默认）使用 `ap-shanghai`，`RegionOverseas` 使用 `ap-singapore` |
| 脱敏                                       | `TencentCloudSecretKey` 与 `SecretKey` 同样脱敏；`TencentCloudSecretID` 不属密钥，但日志中也不主动打印                                                      |

> **服务器时钟**：`X-TC-Timestamp` 与服务端时间偏差超过 5 分钟会返回 `AuthFailure.SignatureExpire`。

#### HTTPClient

可用于注入自定义 Transport、代理或测试环境域名重写。**会话控制面与云 API 3.0 管理面共用该 HTTP 客户端与 `RequestTimeout`**，但请求域名不同。

#### CreateRetryMaxAttempts / CreateRetryBackoff

配置 `CreateAvatarSession` 的 HTTP 创建阶段重试。**默认不重试**（创建的是计费任务，盲重试会重复建任务）。重试时复用同一个 `RequestID`。

```go
client, err := avatarkit.NewClient(avatarkit.ClientOptions{
	Region:                 avatarkit.RegionCN,
	SDKAppID:               envUint32("TRTC_SDK_APP_ID"),
	SecretKey:              os.Getenv("TRTC_SDK_SECRET_KEY"),
	CreateRetryMaxAttempts: 3,
	CreateRetryBackoff:     []time.Duration{0, 500 * time.Millisecond, time.Second},
})
```

**仅在以下错误码上重试**：`RequestLimitExceeded`、`InternalError`。其余错误码（`MissingParameter`、`InvalidParameter`、`OperationDenied`、`ResourceNotFound` 等）一律不重试。

#### Logger

传 `nil`（零值）时回退 `slog.Default()`。SDK 保证日志中不出现密钥、`UserSig`、`Authorization` 等敏感串；`TaskId` 不敏感，可以出现在日志里。

### GetSessionManager

获取**任务信息查询**门面。与 `CreateAvatarSession` 同级，无状态、可长期复用、并发安全，不启动后台协程。

```go
func (c *Client) GetSessionManager() (*SessionManager, error)
```

失败时为 `*Error{Code: CodeInvalidRequest}`（`TencentCloudSecretID` / `TencentCloudSecretKey` 任一缺失），不发请求。详见 [会话管理（SessionManager）](#会话管理sessionmanager)。

### GetResManager

获取**资源管理**门面。与 `CreateAvatarSession`、`GetSessionManager` 同级，无状态、可长期复用、并发安全，不启动后台协程。

```go
func (c *Client) GetResManager() (*ResManager, error)
```

失败时为 `*Error{Code: CodeInvalidRequest}`（凭证缺失），不发请求。详见 [资源管理（ResManager）](#资源管理resmanager)。

```go
client, err := avatarkit.NewClient(avatarkit.ClientOptions{
	SDKAppID:              1400000000,
	SecretKey:             os.Getenv("TRTC_SDK_SECRET_KEY"),
	TencentCloudSecretID:  os.Getenv("TENCENTCLOUD_SECRET_ID"),
	TencentCloudSecretKey: os.Getenv("TENCENTCLOUD_SECRET_KEY"),
})
if err != nil {
	return err
}
sessionMgr, err := client.GetSessionManager()
if err != nil {
	return err
}
resMgr, err := client.GetResManager()
if err != nil {
	return err
}
```

---

## 创建会话


### CreateAvatarSession

创建一个实时虚拟人特效任务，返回处于 `StateConnecting` 的 `*Session`。业务后端代表 APP 创建任务前，应先认证调用者，再确认其有权使用所请求的用户身份和资源。

建流在服务端后台异步进行；SDK 在返回前已启动内部轮询协程（supervisor），调用方不需要、也不应该自己写轮询循环。创建即开始。

```go
func (c *Client) CreateAvatarSession(ctx context.Context, opts SessionOptions) (*Session, error)
```

#### 参数

| 字段     | 类型                | 是否必填 | 说明           |
| ------ | ----------------- | ---- | ------------ |
| `ctx`  | `context.Context` | 是    | 控制本次 HTTP 请求 |
| `opts` | `SessionOptions`  | 是    | 业务参数，见下      |

`SessionOptions` 结构：

```go
type SessionOptions struct {
	UserID     string
	Model      Model
	Avatar     AvatarSpec
	TTSConfig  TTSConfig
	MediaConfig MediaConfig
	LLMConfig  *LLMConfig
	VAD        *VADConfig
	Recording  bool
	Moderation Moderation
	RequestID  string
}
```

| 字段            | 类型            | 是否必填 | 默认值 / 说明                                                                                |
| ------------- | ------------- | ---- | --------------------------------------------------------------------------------------- |
| `UserID`      | `string`      | 否    | 业务侧用户标识，用于签发 `UserSig`。留空时 SDK 自动填充固定占位值 `__avatar_sign_user__`（仅用于签名 identifier，不影响业务） |
| `Model`       | `Model`       | 否    | 后端模型。`""` 表示服务端默认 `avatar_vu_v1`，见 [Model](#model)                                      |
| `Avatar`      | `AvatarSpec`  | 是    | 实时虚拟人形象与人设，见 [AvatarSpec](#avatarspec)                                                  |
| `TTSConfig`   | `TTSConfig`   | 是    | 语音模型与音色，见 [TTSConfig](#ttsconfig)                                                       |
| `MediaConfig` | `MediaConfig` | 否    | 媒体参数，见 [MediaConfig](#mediaconfig)                                                      |
| `LLMConfig`   | `*LLMConfig`  | 否    | 大模型配置。`nil` 表示不传该字段，交给服务端默认                                                             |
| `VAD`         | `*VADConfig`  | 否    | 说话结束/轮次判断参数。`nil` 表示不传该字段，交给服务端默认                                                       |
| `Recording`   | `bool`        | 否    | 是否开启录制，默认 `false`                                      |
| `Moderation`  | `Moderation`  | 否    | 内容审核模式。默认 `""`（服务端默认策略）                                                                 |
| `RequestID`   | `string`      | 否    | 幂等标识。为空时自动生成；创建阶段重试时复用同一个                                                               |

各嵌套结构的本地校验规则：

| 字段                                                  | 必填  | 本地校验                                                                                    |
| --------------------------------------------------- | --- | --------------------------------------------------------------------------------------- |
| `Avatar.Persona`                                    | 是   | 非空，≤5000 个 UTF-8 字符                                                                     |
| `Avatar.AvatarResourceName` / `Avatar.ImageUrl`     | 二选一 | 同时提供或都未提供 → `CodeInvalidRequest`，不发请求                                                   |
| `Avatar.ImageUrl`                                   | —   | 必须以 `http://` 或 `https://` 开头 → 否则 `CodeInvalidRequest`。**推荐优先使用 `AvatarResourceName`** |
| `TTSConfig.Model`                                   | 是   | 只能是 `TTSModelQwenOmni`(0) / `TTSModelDoubao`(1)                                         |
| `TTSConfig.VoiceResourceName` / `TTSConfig.VoiceId` | 二选一 | 同时提供或都未提供 → `CodeInvalidRequest`，不发请求                                                   |
| `TTSConfig.WelcomeMessage`                          | 否   | ≤200 个 UTF-8 字符                                                                         |
| `MediaConfig.Resolution`                            | 否   | `""` / `720p` / `1080p` / `2k`                                                          |
| `MediaConfig.CallMode`                              | 否   | `""`（=video）/ `video` / `audio`                                                         |
| `LLMConfig.Temperature`                             | 否   | `[0.0, 2.0)`（仅 `LLMConfig != nil` 时校验）                                                  |
| `LLMConfig.MaxTokens`                               | 否   | `[1, 65536]`（仅 `LLMConfig != nil` 时校验）                                                  |
| `VAD.Mode`                                          | 否   | 只能是 `VADModeFilter`(0) / `VADModeInterrupt`(1)（仅 `VAD != nil` 时校验）                      |
| `VAD.Threshold`                                     | 否   | `[0, 1.0]`。仅 `Mode=0` 时服务端生效，但 SDK 不因 `Mode=1` 而跳过范围校验                                  |
| `VAD.AudioFinishDelayMs`                            | 否   | `[200, 6000]`                                                                           |
| `VAD.ProactiveChatDelayMs`                          | 否   | `0` 或 `[500, 30000]`                                                                    |
| `Recording`                                         | 否   | 无额外校验                                                                                   |
| `Moderation`                                        | 否   | `""` / `strict` / `disabled`                                                            |

#### 返回值

| 类型         | 说明                                                |
| ---------- | ------------------------------------------------- |
| `*Session` | 状态为 `StateConnecting`：任务已创建，服务端正在异步建流；SDK 内部已启动轮询 |
| `error`    | 失败时为 `*Error`，`Phase` 为 `"create"`                |

#### 失败条件

| 条件                                                             | 结果                                                     |
| -------------------------------------------------------------- | ------------------------------------------------------ |
| `Avatar.Persona` 为空或超过 5000 个 UTF-8 字符                         | `*Error{Code: CodeInvalidRequest}`，不发请求                |
| `Avatar.AvatarResourceName` 与 `Avatar.ImageUrl` 同时提供或都未提供      | `*Error{Code: CodeInvalidRequest}`，不发请求                |
| `Avatar.ImageUrl` 不是 `http://` / `https://` 开头                 | `*Error{Code: CodeInvalidRequest}`，不发请求                |
| `TTSConfig.Model` 不是 `0` / `1`                                 | `*Error{Code: CodeInvalidRequest}`，不发请求                |
| `TTSConfig.VoiceResourceName` 与 `TTSConfig.VoiceId` 同时提供或都未提供  | `*Error{Code: CodeInvalidRequest}`，不发请求                |
| `WelcomeMessage` / `Resolution` / `CallMode` / `Moderation` 非法 | `*Error{Code: CodeInvalidRequest}`，不发请求                |
| `LLMConfig` / `VAD` 中的字段越界                                     | `*Error{Code: CodeInvalidRequest}`，不发请求                |
| 签名生成失败                                                         | `*Error{Code: CodeSigGenerateFailed, Phase: "create"}` |
| 服务端返回业务错误（HTTP 仍为 200）                                         | `*Error`，`Code` 为服务端错误码                                |

```go
session, err := client.CreateAvatarSession(ctx, avatarkit.SessionOptions{
	Avatar: avatarkit.AvatarSpec{
		Persona:            "你是一位实时虚拟人助手",
		AvatarResourceName: "res_avatar_001",
	},
	TTSConfig: avatarkit.TTSConfig{
		Model:             avatarkit.TTSModelDoubao,
		VoiceResourceName: "res_voice_001",
	},
})
if err != nil {
	var e *avatarkit.Error
	if errors.As(err, &e) && e.Code == avatarkit.CodeInvalidParameter {
		// 服务端参数错误
	}
	return err
}
defer session.Close(context.Background())
```

> **HTTP 恒返回 200**：成败只看响应体里的 `Error` 字段，`error` 非 nil 即失败。SDK 已完成解包，你不需要判断状态码。
>
> `CreateAvatarEffect` 响应**不含任何进房信息**，进房凭证只能通过 `EventStateChanged`（首次 `StateLive`）或 `LiveInfo()` 获取。

---

### AvatarSpec

实时虚拟人形象与人设。

```go
type AvatarSpec struct {
	Persona            string
	AvatarResourceName string
	ImageUrl           string
}
```

| 字段                   | 类型       | 是否必填 | 说明                                                                                                     |
| -------------------- | -------- | ---- | ------------------------------------------------------------------------------------------------------ |
| `Persona`            | `string` | 是    | 人设提示词（角色性格/语气等），非空，≤5000 个 UTF-8 字符                                                                    |
| `AvatarResourceName` | `string` | 条件必填 | 资源库中的**实时虚拟人资源名**。与 `ImageUrl` **二选一**。**推荐使用**，生效延迟低                                                  |
| `ImageUrl`           | `string` | 条件必填 | 自定义形象图片地址，仅支持 `http(s)://`。与 `AvatarResourceName` **二选一**。会触发服务端**同步内容审核**，生效延迟更高，审核不可用或不通过可能导致请求/任务失败 |

```go
// 使用资源库实时虚拟人资源（推荐）
avatarkit.AvatarSpec{Persona: "你是一位实时虚拟人助手", AvatarResourceName: "<avatar-resource-name>"}

// 使用自定义图片（触发同步审核）
avatarkit.AvatarSpec{Persona: "你是一位实时虚拟人助手", ImageUrl: "https://example.com/avatar.png"}
```

---

### Model

后端模型。

```go
type Model string

const (
	ModelDefault    Model = ""              // 服务端默认
	ModelAvatarVUV1 Model = "avatar_vu_v1"
	ModelAvatarVUV2 Model = "avatar_vu_v2"
)
```

| 常量                | 值                | 说明           |
| ----------------- | ---------------- | ------------ |
| `ModelDefault`    | `""`             | 不设置，使用服务端默认值 |
| `ModelAvatarVUV1` | `"avatar_vu_v1"` | avatar_vu_v1 |
| `ModelAvatarVUV2` | `"avatar_vu_v2"` | avatar_vu_v2 |

---

### TTSModel

语音模型。**创建后不可修改**（`Update` 不支持修改 `Model` 与 `WelcomeMessage`）。

```go
type TTSModel int

const (
	TTSModelQwenOmni TTSModel = 0 // qwen_omni
	TTSModelDoubao   TTSModel = 1 // doubao
)
```

不同模型对文本类指令的支持不同：

| 指令                               | `Model=0`（qwen_omni） | `Model=1`（doubao） |
| -------------------------------- | :------------------: | :---------------: |
| `Ask`（`TextQuery`）               |          支持          |        不支持        |
| `Speak`（`TextControl` + `voice`） |          不支持         |         支持        |
| `Action`（`TextControl` + `act`）  |          支持          |         支持        |

> 协议本身对不支持的组合**不做发送前拦截**（接口仍返回成功，但实际不会生效）。本 SDK 在本地提前拦截 `Speak` / `Ask` 的不支持组合，返回 `CodeUnsupportedOperation`；详见 [Speak](#speak) 与 [Ask](#ask)。`Action` / `Transition` / `Update` 不受此模型约束。

---

### TTSConfig

语音模型与音色。

```go
type TTSConfig struct {
	Model             TTSModel
	VoiceResourceName string
	VoiceId           string
	WelcomeMessage    string
}
```

| 字段                  | 类型         | 是否必填 | 说明                                           |
| ------------------- | ---------- | ---- | -------------------------------------------- |
| `Model`             | `TTSModel` | 是    | 语音模型：`0` = qwen_omni / `1` = doubao。创建后不可修改  |
| `VoiceResourceName` | `string`   | 条件必填 | 资源库中的**音色资源名**。与 `VoiceId` **二选一**，推荐使用   |
| `VoiceId`           | `string`   | 条件必填 | **平台公共预设音色**名称。与 `VoiceResourceName` **二选一** |
| `WelcomeMessage`    | `string`   | 否    | 实时虚拟人开场白指令，≤200 个 UTF-8 字符。创建后不可修改           |

---

### MediaConfig

媒体参数。

```go
type MediaConfig struct {
	Resolution Resolution
	CallMode   CallMode
}
```

#### Resolution

输出分辨率。均为小写。

```go
type Resolution string

const (
	ResolutionDefault Resolution = ""      // 省略该字段，服务端按 720p 处理
	Resolution720P    Resolution = "720p"
	Resolution1080P   Resolution = "1080p"
	Resolution2K      Resolution = "2k"
)
```

| 常量                  | 值         | 说明                 |
| ------------------- | --------- | ------------------ |
| `ResolutionDefault` | `""`      | 不设置，使用服务端默认 `720p` |
| `Resolution720P`    | `"720p"`  | 720p               |
| `Resolution1080P`   | `"1080p"` | 1080p              |
| `Resolution2K`      | `"2k"`    | 2K                 |

#### CallMode

会话形态。

```go
type CallMode string

const (
	CallModeDefault CallMode = ""      // 服务端按 video 处理
	CallModeVideo   CallMode = "video" // 实时虚拟人出画面 + 语音
	CallModeAudio   CallMode = "audio" // 仅语音、无视频轨
)
```

| 常量                | 值         | 说明                           |
| ----------------- | --------- | ---------------------------- |
| `CallModeDefault` | `""`      | 不设置，服务端按 `video` 处理          |
| `CallModeVideo`   | `"video"` | 实时虚拟人出画面 + 语音，客户端订阅 RTC 音视频流 |
| `CallModeAudio`   | `"audio"` | 仅语音、无视频轨，客户端只订阅音频流           |

---

### LLMConfig

大模型参数。**在 `SessionOptions` 中用指针承载（`*LLMConfig`）**。

```go
type LLMConfig struct {
	Temperature float64
	MaxTokens   int
}
```

| 字段            | 类型        | 是否必填 | 说明                                       |
| ------------- | --------- | ---- | ---------------------------------------- |
| `Temperature` | `float64` | 否    | 采样温度 `[0.0, 2.0)`，服务端默认 `0.7`            |
| `MaxTokens`   | `int`     | 否    | 单轮回复最大 token 数 `[1, 65536]`，服务端默认 `1024` |

> **为什么用指针**：`Temperature=0` 是合法的显式输入（代表完全确定性输出），不能用零值区分「未设置」。`nil` 表示不传该对象、交给服务端默认；非 `nil` 时对象内部字段按原值发送，SDK 不做零值猜测。

---

### VADMode

说话结束/打断的判断策略。

```go
type VADMode int

const (
	VADModeFilter    VADMode = 0 // 默认：过滤附和/背景音，不因附和声误打断
	VADModeInterrupt VADMode = 1 // 用户开口即打断当前响应
)
```

### VADConfig

说话结束与轮次判断参数。**在 `SessionOptions` 中用指针承载（`*VADConfig`）**。

```go
type VADConfig struct {
	Mode                 VADMode
	Threshold            float64
	AudioFinishDelayMs   int
	ProactiveChatDelayMs int
}
```

| 字段                     | 类型        | 是否必填 | 说明                                                              |
| ---------------------- | --------- | ---- | --------------------------------------------------------------- |
| `Mode`                 | `VADMode` | 否    | 轮次判断模式，默认 `0`（过滤附和和背景音，不因附和声误打断）；`1` = 用户开口即打断当前响应              |
| `Threshold`            | `float64` | 否    | 拟声词、嘈杂声屏蔽力度 `[0, 1.0]`，服务端默认 `0.5`；**仅 `Mode=0` 时生效**           |
| `AudioFinishDelayMs`   | `int`     | 否    | 语音结束后静音多久触发响应，单位毫秒 `[200, 6000]`，服务端默认 `400`；**仅 `Mode=0` 时生效** |
| `ProactiveChatDelayMs` | `int`     | 否    | 用户静默后多久主动发起对话，单位毫秒；`0` 表示不主动发起（默认，与零值一致），否则取值 `[500, 30000]`    |

> **为什么用指针**：一旦提供非 `nil` 的 `VADConfig`，`Threshold` 没显式赋值时会以 Go 零值 `0.0`（最严格的屏蔽力度）发送，而不是协议默认的 `0.5`。SDK 只负责范围校验，不替调用方猜测是否「忘了填」；`nil` 表示整块交给服务端默认。

---

### Moderation

内容审核模式。

```go
type Moderation string

const (
	ModerationDefault  Moderation = ""         // 服务端默认策略
	ModerationStrict   Moderation = "strict"   // 严格审核
	ModerationDisabled Moderation = "disabled" // 关闭审核
)
```

| 常量                   | 值            | 说明        |
| -------------------- | ------------ | --------- |
| `ModerationDefault`  | `""`         | 使用服务端默认策略 |
| `ModerationStrict`   | `"strict"`   | 严格审核      |
| `ModerationDisabled` | `"disabled"` | 关闭审核      |

---

## Session 方法

`Session` 代表一次实时虚拟人特效会话（一个服务端任务）。由 `CreateAvatarSession` 构造（`StateConnecting`），内部 supervisor 自动轮询建流、进入 `StateLive` 后自动保活。**只能通过方法访问，不能直接构造字面量**。

控制指令方法（`Update` / `Transition` / `ResetPose` / `Interrupt` / `Speak` / `Action` / `Ask`）**仅在 `StateLive` 可用**；其他状态在本地直接返回错误，不发请求。

### State

返回当前本地状态，原子读取，不阻塞，**不发 HTTP 请求**。

```go
func (s *Session) State() State
```

> 事件注册存在竞态：`CreateAvatarSession` 返回后 SDK 已立刻开始后台轮询，若轮询很快完成，注册较晚的 `On` 可能错过首次状态迁移。若只需「等到可下发指令」，直接使用 [`WaitLive`](#waitlive)，无需自行对齐；需要在进房瞬间响应时，注册 `On` 后调用一次 `State()` / `LiveInfo()` 对齐当前状态。

### WaitLive

阻塞直到会话进入 `StateLive`，返回进房信息（与 `LiveInfo()` 同一份数据）。**无注册竞态**：会话已 Live 时立即返回。

```go
func (s *Session) WaitLive(ctx context.Context) (*LiveInfo, error)
```

| 返回               | 含义                                       |
| ---------------- | ---------------------------------------- |
| `info, nil`      | 已 Live                                   |
| `nil, ctx.Err()` | 调用方 `ctx` 先结束（会话不受影响，可继续等待或 `Close`）     |
| `nil, *Error`    | 会话在 Live 前已进入终态（建流失败 / 轮询超时 / 被关闭），为终态原因 |

```go
info, err := session.WaitLive(ctx)
if err != nil {
	return err
}
deliverToApp(info.RTC)
```

### LiveInfo

返回进房信息；`StateConnecting` 或终态失败时为 `nil`。与 `Event.LiveInfo` 读到的是同一份数据（首次进入 `StateLive` 时写入，此后只读），**不发 HTTP 请求**。

```go
func (s *Session) LiveInfo() *LiveInfo
```

### TaskID

返回协议 `TaskId`。不敏感，可以出现在日志里，**不发 HTTP 请求**。

```go
func (s *Session) TaskID() string
```

> SDK **不暴露**主动查询 `DescribeAvatarEffect` 的方法：建流阶段由内部 supervisor 轮询独占，进入 `StateLive` 后改为 `KeepAliveAvatarEffect` 保活兼探活。

---

### Update

热更新会话配置，**或**添加/应用参考图，**或**清除全部参考图。

```go
func (s *Session) Update(ctx context.Context, opts UpdateOptions) error
```

**可用状态**：`StateLive`。

#### 参数

| 字段     | 类型                | 是否必填 | 说明           |
| ------ | ----------------- | ---- | ------------ |
| `ctx`  | `context.Context` | 是    | 控制本次 HTTP 请求 |
| `opts` | `UpdateOptions`   | 是    | 更新内容，见下      |

```go
type UpdateOptions struct {
	Persona              string
	VoiceResourceName    string
	VoiceId              string
	LLMConfig            *LLMConfig
	ReferenceImages      []ReferenceImage
	ClearReferenceImages bool
}
```

| 字段                     | 类型                 | 说明                                                                    |
| ---------------------- | ------------------ | --------------------------------------------------------------------- |
| `Persona`              | `string`           | 组 A（`UpdateSession`）。可选，`""` = 不更新；非空时 ≤5000 个 UTF-8 字符。**当前播报结束后生效** |
| `VoiceResourceName`    | `string`           | 组 A（`UpdateSession`）。与 `VoiceId` 二选一；都为空 = 不更新音色                      |
| `VoiceId`              | `string`           | 组 A（`UpdateSession`）。与 `VoiceResourceName` 二选一                        |
| `LLMConfig`            | `*LLMConfig`       | 组 A（`UpdateSession`）。`nil` = 不更新；下一轮生效                                |
| `ReferenceImages`      | `[]ReferenceImage` | 组 B（`ReferenceImageOperation`，`Operation="apply"`）。1~3 张参考图           |
| `ClearReferenceImages` | `bool`             | 组 C（`ReferenceImageOperation`，`Operation="clear"`）。`true` 时清除全部参考图    |

#### 三组互斥规则

`UpdateOptions` 的字段分为三组，**有且只能提供一组**，否则本地直接返回 `CodeInvalidRequest`，不发请求：

| 组   | 字段                                                                 | 对应协议指令                                                     |
| --- | ------------------------------------------------------------------ | ---------------------------------------------------------- |
| 组 A | `Persona` / `VoiceResourceName` / `VoiceId` / `LLMConfig` 中至少一个非零值 | `UpdateSession`                                            |
| 组 B | `ReferenceImages` 非空（1~3 张）                                        | `ReferenceImageOperation{Operation:"apply"}`               |
| 组 C | `ClearReferenceImages=true`                                        | `ReferenceImageOperation{Operation:"clear", RefImages:[]}` |

- 三组都未提供 → 拦截；
- 同时提供任意两组（例如 `Persona` 与 `ReferenceImages`）→ 拦截；调用方需要拆成两次 `Update` 分别下发；
- 组 A 中 `VoiceResourceName` 与 `VoiceId` 只要有一个非空，就必须恰好一个非空，否则拦截；
- 组 C 为整体清除（协议不支持定点删除）；与 `ReferenceImages` 同时提供按上条规则拦截。

#### 字段校验

- 组 A：`Persona` 非空时 ≤5000 个 UTF-8 字符；`LLMConfig` 非 `nil` 时 `Temperature ∈ [0.0, 2.0)`、`MaxTokens ∈ [1, 65536]`。
- 组 B：`1 <= len(ReferenceImages) <= 3`；每张参考图见 [ReferenceImage](#referenceimage)；
- 组 C：发出的请求体为 `Operation="clear"` 且 `RefImages=[]`。

#### 返回值

`error`：

- `nil` 表示服务端已受理并返回 `Status=on_live`，**不代表更新/参考图渲染已经执行完成**（协议原文：`ReferenceImageOperation` 仅返回受理结果，不同步等待最终渲染结果）；
- `*Error`，`Phase` 为 `"modify"`。

```go
// 组 A：热更新人设 / 音色 / 大模型参数
err := session.Update(ctx, avatarkit.UpdateOptions{
	Persona: "回答聚焦实时音视频场景，先给结论再补充要点",
	LLMConfig: &avatarkit.LLMConfig{
		Temperature: 0.7,
		MaxTokens:   1024,
	},
})

// 组 B：添加/应用参考图
err = session.Update(ctx, avatarkit.UpdateOptions{
	ReferenceImages: []avatarkit.ReferenceImage{
		{ResourceName: "<image-resource-name>", ImageId: "cup-1", SceneType: avatarkit.SceneTypeHandheld, Description: "让实时虚拟人手持一个钴蓝色陶瓷杯"},
		{ImageUrl: "https://example.com/jacket.png", ImageId: "jacket-1", SceneType: avatarkit.SceneTypeOutfit},
	},
})

// 组 C：清除全部参考图
err = session.Update(ctx, avatarkit.UpdateOptions{ClearReferenceImages: true})
```

---

### ReferenceImage

参考图条目，由 `UpdateOptions.ReferenceImages` 使用。

```go
type ReferenceImage struct {
	ResourceName string
	ImageUrl     string
	ImageId      string
	SceneType    SceneType
	Description  string
}
```

| 字段             | 类型          | 是否必填 | 说明                                                                |
| -------------- | ----------- | ---- | ----------------------------------------------------------------- |
| `ResourceName` | `string`    | 条件必填 | 资源库中的图片资源名。与 `ImageUrl` **二选一**，推荐使用                              |
| `ImageUrl`     | `string`    | 条件必填 | 参考图链接，协议要求为可访问的 `http(s)://` URL。与 `ResourceName` **二选一**；会触发同步审核 |
| `ImageId`      | `string`    | 是    | 参考图稳定标识，1~64 字符，**单次调用内不可重复**                                     |
| `SceneType`    | `SceneType` | 是    | 场景类型，三选一枚举                                                        |
| `Description`  | `string`    | 否    | 对参考图的自然语言描述，可为空，≤1000 个 UTF-8 字符                                  |

### SceneType

参考图的应用场景。

```go
type SceneType string

const (
	SceneTypeHandheld   SceneType = "handheld"   // 手持物
	SceneTypeOutfit     SceneType = "outfit"     // 换装
	SceneTypeBackground SceneType = "background" // 换背景
)
```

| 常量                    | 值              | 说明  |
| --------------------- | -------------- | --- |
| `SceneTypeHandheld`   | `"handheld"`   | 手持物 |
| `SceneTypeOutfit`     | `"outfit"`     | 换装  |
| `SceneTypeBackground` | `"background"` | 换背景 |

---

### Transition

切换实时虚拟人形象，可同时指定转场视频。**仅返回受理结果，不同步等待渲染完成**。

```go
func (s *Session) Transition(ctx context.Context, opts TransitionOptions) error
```

**可用状态**：`StateLive`。

#### 参数

```go
type TransitionOptions struct {
	AvatarResourceName string
	ImageUrl           string
	VideoResourceNames []string
}
```

| 字段                   | 类型         | 是否必填 | 说明                                                                    |
| -------------------- | ---------- | ---- | --------------------------------------------------------------------- |
| `AvatarResourceName` | `string`   | 条件必填 | 资源库中的**实时虚拟人资源名**。与 `ImageUrl` **二选一**，推荐使用                           |
| `ImageUrl`           | `string`   | 条件必填 | 目标实时虚拟人形象图片链接，仅支持 `http(s)://`。与 `AvatarResourceName` **二选一**；会触发同步审核 |
| `VideoResourceNames` | `[]string` | 否    | 资源库中的**转场视频资源名**数组，0~5 个；超过 5 个本地直接拒绝（`CodeInvalidRequest`）           |

#### 返回值

`error`：`nil` 仅表示服务端已受理，**不代表形象切换或转场视频已播放/渲染完成**；失败时为 `*Error`，`Phase` 为 `"modify"`。

> **不建议自动重试**：切换形象通常伴随一次性播放的转场视频，重试会让观众看到转场特效重复播放一次。调用方重试前应自行判断。

```go
err := session.Transition(ctx, avatarkit.TransitionOptions{
	AvatarResourceName: "<another-avatar-resource-name>",
	VideoResourceNames: []string{"<transition-video-resource-name>"},
})
```

---

### ResetPose

复位实时虚拟人到闭口静息态。

```go
func (s *Session) ResetPose(ctx context.Context) error
```

**可用状态**：`StateLive`。

| 字段    | 类型                | 是否必填 | 说明     |
| ----- | ----------------- | ---- | ------ |
| `ctx` | `context.Context` | 是    | 控制本次请求 |

`nil` 仅表示服务端已受理，**不代表复位已执行完成**。重复调用无副作用，调用方可安全重试（SDK 不内置自动重试）。

---

### Interrupt

打断实时虚拟人当前输出。

```go
func (s *Session) Interrupt(ctx context.Context) error
```

**可用状态**：`StateLive`。

| 字段    | 类型                | 是否必填 | 说明     |
| ----- | ----------------- | ---- | ------ |
| `ctx` | `context.Context` | 是    | 控制本次请求 |

`nil` 仅表示服务端已受理，**不代表输出已停止**。重复调用无副作用，调用方可安全重试（SDK 不内置自动重试）。

```go
if err := session.Interrupt(ctx); err != nil {
	log.Printf("interrupt not accepted: %v", err)
}
```

---

### Speak

直接播报指定文本，**不经过大模型、不进对话上下文**。

```go
func (s *Session) Speak(ctx context.Context, text string) error
```

**可用状态**：`StateLive`。**仅 `TTSConfig.Model == TTSModelDoubao` 可用**。

#### 参数

| 字段     | 类型                | 是否必填 | 说明                         |
| ------ | ----------------- | ---- | -------------------------- |
| `ctx`  | `context.Context` | 是    | 控制本次请求                     |
| `text` | `string`          | 是    | 要播报的文本，非空，≤1000 个 UTF-8 字符 |

#### 本地校验与失败条件

| 条件                                  | 结果                                                                               |
| ----------------------------------- | -------------------------------------------------------------------------------- |
| `TTSConfig.Model != TTSModelDoubao` | `*Error{Code: CodeUnsupportedOperation, Phase: "modify", Retry: DispFatal}`，不发请求 |
| `text` 为空或超过 1000 个 UTF-8 字符        | `*Error{Code: CodeInvalidRequest}`，不发请求                                          |
| 当前状态非 `StateLive`                   | 本地错误，不发请求                                                                        |

> **本地拦截的理由**：协议对不支持的模型组合不拦截，接口仍返回成功但实际不会生效（静默失败）。SDK 在创建时已记录不可变的 `TTSConfig.Model`，因此提前快速失败，避免线上出现「实时虚拟人为什么不说话」却无任何错误信号的排查成本。

`nil` 仅表示服务端已受理。**禁止自动重试**：重试等于让实时虚拟人把同一句话播两遍。

---

### Action

直接触发一个动作的自然语言描述，**不经过大模型**。

```go
func (s *Session) Action(ctx context.Context, text string) error
```

**可用状态**：`StateLive`。两种 `TTSConfig.Model` 均支持，不做本地模型拦截。

#### 参数

| 字段     | 类型                | 是否必填 | 说明                            |
| ------ | ----------------- | ---- | ----------------------------- |
| `ctx`  | `context.Context` | 是    | 控制本次请求                        |
| `text` | `string`          | 是    | 动作的自然语言描述，非空，≤1000 个 UTF-8 字符 |

`text` 为空或超过 1000 个 UTF-8 字符时本地返回 `CodeInvalidRequest`，不发请求。

`nil` 仅表示服务端已受理。**禁止自动重试**：重试等于让实时虚拟人把同一个动作做两次。

```go
if err := session.Action(ctx, "挥手"); err != nil {
	log.Printf("action not accepted: %v", err)
}
```

---

### Ask

把用户文本交给大模型作答。回复**必然产出语音**；`withAction` 控制是否同时触发动作。

```go
func (s *Session) Ask(ctx context.Context, text string, withAction bool) error
```

**可用状态**：`StateLive`。**仅 `TTSConfig.Model == TTSModelQwenOmni` 可用**。

#### 参数

| 字段           | 类型                | 是否必填 | 说明                                                               |
| ------------ | ----------------- | ---- | ---------------------------------------------------------------- |
| `ctx`        | `context.Context` | 是    | 控制本次请求                                                           |
| `text`       | `string`          | 是    | 用户输入文本，非空，≤1000 个 UTF-8 字符                                       |
| `withAction` | `bool`            | 是    | `false` → `Outputs=["voice"]`；`true` → `Outputs=["voice","act"]` |

#### 本地校验与失败条件

| 条件                                    | 结果                                                                               |
| ------------------------------------- | -------------------------------------------------------------------------------- |
| `TTSConfig.Model != TTSModelQwenOmni` | `*Error{Code: CodeUnsupportedOperation, Phase: "modify", Retry: DispFatal}`，不发请求 |
| `text` 为空或超过 1000 个 UTF-8 字符          | `*Error{Code: CodeInvalidRequest}`，不发请求                                          |
| 当前状态非 `StateLive`                     | 本地错误，不发请求                                                                        |

`nil` 仅表示服务端已受理。**禁止自动重试**：重试等于让实时虚拟人把同一个问题问模型两次。

```go
err := session.Ask(ctx, "TRTC 支持哪些平台", true)
```

---

### Close

结束任务。**唯一的关闭接口**，幂等、可重复调用。

```go
func (s *Session) Close(ctx context.Context) error
```

**可用状态**：任意。

#### 行为（按当前状态自动选择路径）

| 当前状态                            | 行为                                                                                                                                    |
| ------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| `StateConnecting` / `StateLive` | 停止内部 supervisor → 发送 `DeleteAvatarEffect` → 服务端返回成功或 `ResourceNotFound`（任务已不存在/已回收，属可预期结果）都转 `StateEnded`；其它错误**不改变本地状态**，原样返回，供调用方重试 |
| 已有关闭调用正在进行                      | 等待其完成；若本次 `ctx` 先结束，本次调用提前返回 `ctx.Err()`，不中止正在进行的那次调用                                                                                 |
| `StateEnded` / `StateFailed`    | 立即返回 `nil`，不发请求                                                                                                                       |

调用 `Close` 会停止内部轮询/保活协程；`DeleteAvatarEffect` 成功后服务端结束会话并释放资源，**立即停止计费**。

> **`Close` 失败时任务可能仍在远端运行**：例如纯网络错误导致 `DeleteAvatarEffect` 没有送达，此时 SDK 已停止本地保活，若调用方不重试 `Close`，远端会在保活阈值耗尽后由服务端自行回收，但**在被回收之前仍然计费**。遇到非 `ResourceNotFound` 错误时请重试 `Close`。

```go
closeCtx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
defer cancel()
if err := session.Close(closeCtx); err != nil {
	log.Printf("close: %v", err)
}
```

---

### On

注册事件监听。同一事件可注册多个 handler，按注册顺序**串行**调用。

```go
func (s *Session) On(event EventType, handler EventHandler)
```

#### 参数

| 字段        | 类型             | 是否必填 | 说明                                            |
| --------- | -------------- | ---- | --------------------------------------------- |
| `event`   | `EventType`    | 是    | 见 [事件类型](#事件类型)                               |
| `handler` | `EventHandler` | 是    | `func(Event)`，见 [EventHandler](#eventhandler) |

#### 约定

| 项        | 说明                                                                                                    |
| -------- | ----------------------------------------------------------------------------------------------------- |
| 建议注册时机   | `CreateAvatarSession` 返回后**立即注册**。SDK 在创建后已开始轮询，首次状态迁移可能在注册前发生；注册后用 `State()` / `LiveInfo()` 对齐一次当前状态 |
| 执行线程     | 由 SDK 的独立 dispatcher 协程**串行**调用，不持有任何内部锁                                                              |
| panic 隔离 | 每个 handler 单独 recover，不影响其他 handler，也不会中断 SDK                                                         |
| 反注册      | 不提供。`Session` 生命周期有界，handler 随 `*Session` 一起释放                                                        |
| 终态必达     | `StateEnded` / `StateFailed` 事件**永不丢弃**                                                               |
| 告警丢弃     | `EventWarning` 在队列拥塞时**可能被丢弃**，不可用于关键逻辑                                                               |

---

## 事件

### 事件类型

```go
type EventType uint8

const (
	EventStateChanged EventType = iota // 状态迁移；终态时 Event.Err 为 *Error
	EventWarning                       // 非致命告警：保活/轮询瞬时失败、限频退避等
)
```

| 常量                  | 触发时机    | 说明                                                            |
| ------------------- | ------- | ------------------------------------------------------------- |
| `EventStateChanged` | 每次状态迁移  | 终态时 `Event.Err` 非 nil；首次 `StateLive` 时 `Event.LiveInfo` 非 nil |
| `EventWarning`      | 出现非致命问题 | 建流轮询/保活瞬时失败、限频退避等；队列拥塞时**可能被丢弃**，不可用于关键逻辑                     |

> 协议里没有「连接」，因此只有这两种事件类型，没有 `EventReconnecting` / `EventReconnected`。

### Event

```go
type Event struct {
	Type     EventType
	State    State
	Err      error
	LiveInfo *LiveInfo
	TaskID   string
	Detail   string
	At       time.Time
}
```

| 字段         | 类型          | 说明                                         |
| ---------- | ----------- | ------------------------------------------ |
| `Type`     | `EventType` | 事件类型                                       |
| `State`    | `State`     | 仅 `EventStateChanged` 时有效                  |
| `Err`      | `error`     | 终态原因或非致命告警（`*Error`），否则 `nil`              |
| `LiveInfo` | `*LiveInfo` | **仅首次进入 `StateLive` 时非 nil**；其余状态变化为 `nil` |
| `TaskID`   | `string`    | 任务 ID                                      |
| `Detail`   | `string`    | 服务端补充信息或结束原因                               |
| `At`       | `time.Time` | 事件产生时间                                     |

### EventHandler

```go
type EventHandler func(Event)
```

handler 在 SDK 的独立 dispatcher 协程中执行，**不要在其中做长时间阻塞操作**。handler 内 panic 会被 recover，但不应依赖这一行为。

```go
session.On(avatarkit.EventStateChanged, func(e avatarkit.Event) {
	switch e.State {
	case avatarkit.StateLive:
		if e.LiveInfo != nil && e.LiveInfo.RTC != nil {
			deliverToApp(e.LiveInfo.RTC) // 托管 RTC：下发给 APP 端进房
		}
	case avatarkit.StateEnded, avatarkit.StateFailed:
		log.Printf("session ended: %v taskID=%s", e.Err, e.TaskID)
	}
})

session.On(avatarkit.EventWarning, func(e avatarkit.Event) {
	log.Printf("warning: %v", e.Err)
})
```

---

## 状态机

### State

`State` 是 SDK 本地的会话生命周期状态。

```go
type State uint8

const (
	StateConnecting State = iota // CreateAvatarSession 成功后的初始状态；轮询中
	StateLive                    // on_live，可下发指令
	StateEnded                   // 终态：正常结束（含 Close、远端到期/回收）
	StateFailed                  // 终态：建流失败或保活连续失败
)
```

| 常量                | 说明                                                                                                                                   | 是否终态 |
| ----------------- | ------------------------------------------------------------------------------------------------------------------------------------ | ---- |
| `StateConnecting` | `CreateAvatarSession` 的返回状态；服务端建流中，SDK 每 2s 轮询一次                                                                                     | 否    |
| `StateLive`       | 已开播，可调用 `Update` / `Transition` / `ResetPose` / `Interrupt` / `Speak` / `Action` / `Ask`；SDK 每 5s 保活                                 | 否    |
| `StateEnded`      | 会话正常结束：`Close` 成功、远端到期/回收（保活命中 `ResourceNotFound`）或建流期间直接 `ended`                                                                    | 是    |
| `StateFailed`     | 会话异常终结：建流失败（`Describe` 返回 `failed`）、建流轮询超时（`CodePollTimeout`），或 `StateLive` 阶段保活连续 3 次非 `ResourceNotFound` 失败（`CodeKeepAliveFailed`） | 是    |

### 状态迁移

```mermaid
stateDiagram-v2
    [*] --> StateConnecting: CreateAvatarSession 成功
    StateConnecting --> StateLive: Describe 命中 on_live（首次，事件携带 LiveInfo）
    StateConnecting --> StateFailed: Describe 命中 failed / 90s 轮询超时
    StateConnecting --> StateEnded: Describe 命中 ended（罕见） / Close(ctx)
    StateLive --> StateEnded: KeepAlive 命中 ResourceNotFound / Close(ctx) 成功
    StateLive --> StateFailed: 保活连续 3 次非 ResourceNotFound 失败
    StateFailed --> [*]
    StateEnded --> [*]
```

| 迁移                    | 触发条件                                                                      |
| --------------------- | ------------------------------------------------------------------------- |
| `[*] → Connecting`    | `CreateAvatarSession` 成功                                                  |
| `Connecting → Live`   | `DescribeAvatarEffect` 返回 `Status=on_live`（首次进入；事件携带 `LiveInfo`）          |
| `Connecting → Failed` | `DescribeAvatarEffect` 返回 `Status=failed`；或 90s 建流轮询超时（`CodePollTimeout`） |
| `Connecting → Ended`  | `DescribeAvatarEffect` 返回 `Status=ended`（罕见：到期早于建流完成）；或 `Close(ctx)` 成功   |
| `Live → Ended`        | 保活返回 `ResourceNotFound`（任务已不存在：正常结束/到期回收/被其它方式删除）；或 `Close(ctx)` 成功       |
| `Live → Failed`       | 保活连续 3 次非 `ResourceNotFound` 失败（`CodeKeepAliveFailed`）                    |
| `Ended` / `Failed`    | 终态，不再迁移                                                                   |

> 协议 `Status=failed` 专指「建流失败」，只在 `StateConnecting` 阶段出现；协议语义下 `StateLive` 之后任务只会以 `ended` 终结。但 SDK 在 `StateLive` 阶段若保活连续 3 次拿不到确定性应答（非 `ResourceNotFound`），也会在本地判定为 `StateFailed`（`CodeKeepAliveFailed`），避免无限期假装会话仍然健康。

### Status、State 与 ResourceStatus 不要混用

| 类型               | 含义                                                            | 取值                                                             |
| ---------------- | ------------------------------------------------------------- | -------------------------------------------------------------- |
| `Status`         | 服务端下发的**任务状态**，由 `SessionManager` 的返回值使用（见 [Status](#status)） | `connecting` / `on_live` / `ended` / `failed`                  |
| `State`          | SDK 本地的**会话生命周期状态**                                           | `StateConnecting` / `StateLive` / `StateEnded` / `StateFailed` |
| `ResourceStatus` | **资源状态**，由 `ResManager` 的返回值使用                                | `Processing` / `Ready` / `Fail` / `DELETED`                    |

`Status` 与 `ResourceStatus` 均区分大小写，值域与用途都不同，刻意不复用。

---

## 结果类型

### LiveInfo

会话进房信息。**首次进入 `StateLive` 时经 `Event.LiveInfo` 下发，也可经 `Session.LiveInfo()` 查询**。

```go
type LiveInfo struct {
	ExpireTime time.Time
	RTC        *RTCInfo
}
```

| 字段           | 类型          | 说明                                       |
| ------------ | ----------- | ---------------------------------------- |
| `ExpireTime` | `time.Time` | 任务到期时间。服务端未返回时为零值                        |
| `RTC`        | `*RTCInfo`  | 托管 RTC 进房信息。**本协议恒为托管 RTC，此字段永远非 `nil`** |

> 虽然 `RTC` 定义为指针类型，但本协议没有自有 RTC 分支，调用方可以认为它永远有值；SDK 的文档与测试断言均保证这一点。

### RTCInfo

APP 使用 `AppId`、`RoomId`、`UserId` 和 `Token` 加入托管 RTC 房间。`TokenExpireAt` 只表示过期时间，不是进房参数。

```go
type RTCInfo struct {
	AppId         string
	RoomId        string
	UserId        string
	Token         string
	TokenExpireAt time.Time
}
```

| 字段              | 类型          | 说明                                         |
| --------------- | ----------- | ------------------------------------------ |
| `AppId`         | `string`    | RTC 应用 ID（协议字段 `AppId`）                    |
| `RoomId`        | `string`    | 房间 ID（协议字段 `ChannelId`）                    |
| `UserId`        | `string`    | 客户端进房使用的用户 ID，不是实时虚拟人流的用户 ID               |
| `Token`         | `string`    | 与 `UserId` 匹配的进房凭证                         |
| `TokenExpireAt` | `time.Time` | 凭证过期时刻。协议字段 `TokenExpireAt` 可能为空串；为空时此处为零值 |

> SDK 将协议 JSON 字段 `ChannelId` 映射到公开字段 `RoomId`。**不要记录 RTC Token。**

---

## 会话管理（SessionManager）

`SessionManager` 提供 3 个**任务信息只读查询**方法

| SDK 方法                | 说明                   |
| --------------------- | -------------------- |
| `DescribeSession`     | 按 `TaskId` 查询单个任务信息  |
| `DescribeSessionList` | 按时间范围、录制开关分页查询任务信息列表 |
| `DescribeVideoRecord` | 按 `TaskId` 查询录制文件信息  |

### Status

服务端任务状态原文，**区分大小写**。`State` 是 SDK 本地会话状态机，`ResourceStatus` 是资源状态，三者不混用。

```go
type Status string

const (
	StatusConnecting Status = "connecting" // 建流中
	StatusOnLive     Status = "on_live"    // 开播中，PLiveId 已写入
	StatusEnded      Status = "ended"      // 终态：已结束
	StatusFailed     Status = "failed"     // 终态：建流失败，从未开播
)
```

| 常量                 | 值              | 说明                   |
| ------------------ | -------------- | -------------------- |
| `StatusConnecting` | `"connecting"` | 建流中                  |
| `StatusOnLive`     | `"on_live"`    | 开播中                  |
| `StatusEnded`      | `"ended"`      | 终态（对应 `StateEnded`）  |
| `StatusFailed`     | `"failed"`     | 终态（对应 `StateFailed`） |

`StatusEnded` / `StatusFailed` 为终态，直接用 `==` 与常量比较即可。

### SessionInfo

单条任务信息与 `SessionListResult.List` 的元素。

```go
type SessionInfo struct {
	TaskID    string
	Type      string
	Model     Model
	StartTime time.Time
	Status    Status
	Recording bool
}
```

| 字段          | 类型          | 说明                                    |
| ----------- | ----------- | ------------------------------------- |
| `TaskID`    | `string`    | 协议 `TaskId`，不透明标识                     |
| `Type`      | `string`    | 任务类型；始终返回，可能为空串（如 `realtime`）         |
| `Model`     | `Model`     | 模型名；始终返回，可能为空串                        |
| `StartTime` | `time.Time` | 协议 `StartTime`（UNIX 秒）转成的 UTC 时间，精度为秒 |
| `Status`    | `Status`    | 任务状态                                  |
| `Recording` | `bool`      | 是否开启录制                                |

### DescribeSession

按 `TaskId` 查询单个任务信息，只读、不修改任务。

```go
func (m *SessionManager) DescribeSession(ctx context.Context, taskID string) (*SessionInfo, error)
```

#### 参数

| 字段       | 类型                | 是否必填 | 说明                                              |
| -------- | ----------------- | ---- | ----------------------------------------------- |
| `ctx`    | `context.Context` | 是    | 控制本次请求                                          |
| `taskID` | `string`          | 是    | 协议 `TaskId`。非空、≤255 字符，只允许 `[0-9A-Za-z\-_+/=.]` |

#### 返回值与失败条件

| 条件                              | 结果                                                               |
| ------------------------------- | ---------------------------------------------------------------- |
| `taskID` 为空、超长或含非法字符            | `*Error{Code: CodeInvalidRequest}`，不发请求                          |
| `TaskId` 不存在或与当前 `SdkAppId` 不匹配 | `*Error{Code: CodeResourceNotFound}`（`task not found`），协议不区分两种情况 |
| 其它服务端错误                         | `*Error`，`Phase` 为 `"describeSession"`                           |

成功返回 `*SessionInfo`。

```go
info, err := sessionMgr.DescribeSession(ctx, session.TaskID())
if err != nil {
	var e *avatarkit.Error
	if errors.As(err, &e) && e.Code == avatarkit.CodeResourceNotFound {
		// 任务不存在或不属于当前 SDKAppID
	}
	return err
}
if info.Status == avatarkit.StatusEnded || info.Status == avatarkit.StatusFailed {
	// 任务已结束
}
```

### DescribeSessionList

分页查询当前 `SdkAppId` 下的任务信息列表。

```go
func (m *SessionManager) DescribeSessionList(ctx context.Context, opts SessionListOptions) (*SessionListResult, error)

type SessionListOptions struct {
	StartTimeFrom time.Time
	StartTimeTo   time.Time
	Recording     *bool
	Offset        uint32
	Limit         uint32
}

type SessionListResult struct {
	TotalCount uint32
	List       []SessionInfo
}
```

#### 参数

| 字段              | 类型          | 是否必填 | 默认值 / 说明                                                        |
| --------------- | ----------- | ---- | --------------------------------------------------------------- |
| `StartTimeFrom` | `time.Time` | 否    | 开始时间下界（含）。零值 = 不传该侧                                             |
| `StartTimeTo`   | `time.Time` | 否    | 开始时间上界（含）。零值 = 不传该侧                                             |
| `Recording`     | `*bool`     | 否    | `nil` = 不过滤；非 `nil` 时按值过滤，**`false` 也照传**（指针用于区分「不传」与「传 false」） |
| `Offset`        | `uint32`    | 否    | `0`–`10000`，零值 = 0                                              |
| `Limit`         | `uint32`    | 否    | `0` = 服务端默认 `20`；非零必须在 `1`–`100`                                |

#### 本地校验

不满足时返回 `*Error{Code: CodeInvalidRequest}`，不发请求：

- 两侧时间都非零且 `StartTimeTo < StartTimeFrom`，或跨度超过 14 天；任一非零值早于 1970 年（仅传一侧不校验跨度）；
- `Offset` / `Limit` 超出上表范围。

#### 返回值与响应语义

| 字段           | 说明                                                      |
| ------------ | ------------------------------------------------------- |
| `TotalCount` | 满足过滤条件的记录总数                                             |
| `List`       | 当前页列表，按 `StartTime` 倒序、同一时间按 `TaskId` 倒序（服务端排序，SDK 不重排） |

- 两侧时间都不传时服务端默认查询**最近 24 小时**；只查询当前 `SdkAppId` 下的数据；
- 无满足条件的数据时返回成功：`TotalCount=0`、`List` 为空切片，**不返回错误**；
- 判断是否还有下一页：`uint64(opts.Offset)+uint64(len(res.List)) < uint64(res.TotalCount)`；
- 失败时为 `*Error`，`Phase` 为 `"describeSessionList"`。

```go
recording := true
res, err := sessionMgr.DescribeSessionList(ctx, avatarkit.SessionListOptions{
	StartTimeFrom: time.Now().Add(-24 * time.Hour),
	StartTimeTo:   time.Now(),
	Recording:     &recording,
	Limit:         20,
})
```

### DescribeVideoRecord

按 `TaskId` 查询任务的录制文件信息。

```go
func (m *SessionManager) DescribeVideoRecord(ctx context.Context, taskID string) (*VideoRecord, error)

type VideoRecord struct {
	TaskID   string
	MediaURL string
	Detail   string
}
```

#### 参数与校验

| 字段       | 类型                | 是否必填 | 说明                                                  |
| -------- | ----------------- | ---- | --------------------------------------------------- |
| `ctx`    | `context.Context` | 是    | 控制本次请求                                              |
| `taskID` | `string`          | 是    | 与 `DescribeSession` 相同：非空、≤255、`[0-9A-Za-z\-_+/=.]` |

#### 返回值

| 字段         | 说明                                                      |
| ---------- | ------------------------------------------------------- |
| `TaskID`   | 任务标识                                                    |
| `MediaURL` | 协议 `MediaUrl`，录制文件地址；无录制文件时为空串                          |
| `Detail`   | 录制文件详情；无录制文件时为说明文本（如 `"record file not generated yet"`） |

**三种情况必须区分**（`Phase` 为 `"describeVideoRecord"`）：

| 情况                                                         | 返回                                                                             |
| ---------------------------------------------------------- | ------------------------------------------------------------------------------ |
| 任务存在但暂无录制文件（未开启或未生成）                                       | **成功**：`MediaURL=""`、`Detail` 为说明文本（如 `"record file not generated yet"`），不视为错误 |
| 任务不存在 / `TaskId` 与当前 `SdkAppId` 不匹配 / `PLiveId` 为空（尚未建流完成） | `*Error{Code: CodeResourceNotFound}`，协议不区分原因                                   |
| 录制文件查询失败（下游异常）                                             | `*Error{Code: CodeFailedOperation}`，`Retry=DispBackoff`，可稍后重试                  |

```go
rec, err := sessionMgr.DescribeVideoRecord(ctx, taskID)
if err != nil {
	return err
}
if rec.MediaURL != "" {
	// 录制文件已生成
}
```

> `SessionManager` 不做缓存、不自动轮询、不做结果订阅；需要跟踪本进程会话状态请用 `Session` 的事件与 `State()`。

---

## 资源管理（ResManager）

`ResManager` 提供资源库资源的创建、查询与删除。

### 资源枚举与 Resource

```go
type ResourceStatus string

const (
	ResourceStatusProcessing ResourceStatus = "Processing" // 处理中
	ResourceStatusReady      ResourceStatus = "Ready"      // 可用
	ResourceStatusFail       ResourceStatus = "Fail"       // 处理失败，不可用
	ResourceStatusDeleted    ResourceStatus = "DELETED"    // 已删除
)

type ResourceRequestType string

const (
	ResourceRequestTypeVoice  ResourceRequestType = "voice"  // 音色，MediaType 只能是 audio
	ResourceRequestTypeAvatar ResourceRequestType = "avatar" // 实时虚拟人形象，MediaType 只能是 image
	ResourceRequestTypeFile   ResourceRequestType = "file"   // 媒体文件，image/audio/video 均可
)

type ResourceMediaType string

const (
	ResourceTypeImage ResourceMediaType = "image"
	ResourceTypeAudio ResourceMediaType = "audio"
	ResourceTypeVideo ResourceMediaType = "video"
)

type Resource struct {
	ResourceName string
	RequestType  ResourceRequestType
	MediaType    ResourceMediaType
	Status       ResourceStatus
}
```

| 类型                    | 取值                                          | 说明                                                 |
| --------------------- | ------------------------------------------- | -------------------------------------------------- |
| `ResourceStatus`      | `Processing` / `Ready` / `Fail` / `DELETED` | 资源状态原文，**区分大小写**，与 `Status`（任务状态）、`State`（会话状态）不混用 |
| `ResourceRequestType` | `voice` / `avatar` / `file`                 | 资源类型                                               |
| `ResourceMediaType`   | `image` / `audio` / `video`                 | 媒体类型                                               |


### CreateAvatarResource

创建**实时虚拟人形象**资源，`imageURL` 为形象图片地址。

```go
func (m *ResManager) CreateAvatarResource(ctx context.Context, resourceName, imageURL string) (*ResourceResult, error)
```

```go
created, err := resMgr.CreateAvatarResource(
	ctx,
	"my-avatar-01", // 传 "" 则由服务端生成
	"https://example.com/avatar.png",
)
if err != nil {
	return err
}
_ = created.Status // Processing
```

### CreateVoiceResource

创建**音色/声纹**资源。

```go
func (m *ResManager) CreateVoiceResource(ctx context.Context, resourceName, audioURL string, ttsModel TTSModel, language string) (*ResourceResult, error)
```

| 参数         | 类型         | 是否必填    | 说明                                                      |
| ---------- | ---------- | ------- | ------------------------------------------------------- |
| `ttsModel` | `TTSModel` | 是（可传零值） | `0` = qwen_omni / `1` = doubao，复用 [TTSModel](#ttsmodel) |
| `language` | `string`   | 是（可传空串） | 语言（如 `zh` / `en` / `ja` / `ko`），≤16 个字符                 |


```go
created, err := resMgr.CreateVoiceResource(
	ctx,
	"my-voice-01",
	"https://example.com/voice.wav",
	avatarkit.TTSModelDoubao,
	"zh",
)

// 不传 AiEffectVoiceParams，由服务端取默认配置
created, err = resMgr.CreateVoiceResource(
	ctx,
	"my-voice-02",
	"https://example.com/voice2.wav",
	avatarkit.TTSModelQwenOmni,
	"",
)
```

### CreateFileResource

创建**媒体文件**资源，可用于创建转场视频文件。

```go
func (m *ResManager) CreateFileResource(ctx context.Context, resourceName, mediaURL string, mediaType ResourceMediaType) (*ResourceResult, error)
```

| 参数          | 类型                  | 是否必填 | 说明                                                                |
| ----------- | ------------------- | ---- | ----------------------------------------------------------------- |
| `mediaType` | `ResourceMediaType` | 是    | `image` / `audio` / `video` 三选一；非法或零值 → `CodeInvalidRequest`，不发请求 |


```go
created, err := resMgr.CreateFileResource(
	ctx,
	"my-transition-01",
	"https://example.com/transition.mp4",
	avatarkit.ResourceTypeVideo,
)
```

### DescribeResource

按 `ResourceName` 查询单个资源。

```go
func (m *ResManager) DescribeResource(ctx context.Context, resourceName string) (*Resource, error)
```

#### 参数与本地校验

| 字段             | 类型                | 是否必填 | 说明                                                         |
| -------------- | ----------------- | ---- | ---------------------------------------------------------- |
| `ctx`          | `context.Context` | 是    | 控制本次请求                                                     |
| `resourceName` | `string`          | 是    | 非空，必须匹配 `[A-Za-z0-9_-]{1,64}`；否则 `CodeInvalidRequest`，不发请求 |

#### 返回值与失败条件

| 条件                         | 结果                                                                    |
| -------------------------- | --------------------------------------------------------------------- |
| 资源为 `Processing` / `Ready` | `*Resource`                                                           |
| 资源不存在、已删除，或状态为 `Fail`      | `*Error{Code: CodeResourceNotFound}`，协议不区分；`Fail` 时 `Message` 为简要失败原因 |
| 其它服务端错误                    | `*Error`，`Phase` 为 `"describeResource"`                               |

```go
info, err := resMgr.DescribeResource(ctx, "my-avatar-01")
if err != nil {
	var e *avatarkit.Error
	if errors.As(err, &e) && e.Code == avatarkit.CodeResourceNotFound {
		// 资源不存在 / 已删除 / 处理失败不可用
	}
	return err
}
switch info.Status {
case avatarkit.ResourceStatusReady:
	// 可用于 CreateAvatarSession / Transition 等
case avatarkit.ResourceStatusProcessing:
	// 稍后再次查询
}
```

### DescribeResourceList

分页查询当前 `SdkAppId` 下的资源列表。

```go
func (m *ResManager) DescribeResourceList(ctx context.Context, offset, limit uint32) (*ResourceListResult, error)

type ResourceListResult struct {
	Total uint32
	Items []Resource
}
```

#### 参数与本地校验

| 参数       | 类型                | 是否必填    | 说明                               |
| -------- | ----------------- | ------- | -------------------------------- |
| `ctx`    | `context.Context` | 是       | 控制本次请求                           |
| `offset` | `uint32`          | 是（可传 0） | `0`–`5000`，`0` 表示第一页             |
| `limit`  | `uint32`          | 是（可传 0） | `0` = 服务端默认 `20`；非零必须在 `1`–`100` |

越界时返回 `*Error{Code: CodeInvalidRequest}`，不发请求。**协议不支持**按状态/类型/媒体类型过滤，方法也不提供这些参数。

#### 返回值与响应语义

| 字段      | 说明                                                                     |
| ------- | ---------------------------------------------------------------------- |
| `Total` | 该 `SdkAppId` 下资源总数；**不含 `DELETED`**，包含 `Processing` / `Ready` / `Fail` |
| `Items` | 当前页资源（协议 `AiEffectItems`），按创建时间倒序，数量不超过 `limit`                        |

- `Status=Fail` 的资源**正常返回**且计入 `Total`（与 `DescribeResource` 返回 `ResourceNotFound` 不同）；
- 无资源时返回成功：`Total=0`、`Items` 为空切片，不返回错误；
- 判断是否还有下一页：`uint64(offset)+uint64(len(res.Items)) < uint64(res.Total)`；
- 需要按 `RequestType` 分类查看时，调用方在本地对 `Items` 过滤，注意 `Total` 是全量总数；
- 失败时为 `*Error`，`Phase` 为 `"describeResourceList"`。

```go
list, err := resMgr.DescribeResourceList(ctx, 0, 20)

// limit 传 0 表示使用服务端默认值 20
list, err = resMgr.DescribeResourceList(ctx, 0, 0)
```

### DeleteResource

按 `ResourceName` 删除资源，**幂等**。

```go
func (m *ResManager) DeleteResource(ctx context.Context, resourceName string) (*ResourceResult, error)
```

#### 参数与本地校验

| 字段             | 类型                | 是否必填 | 说明                                                         |
| -------------- | ----------------- | ---- | ---------------------------------------------------------- |
| `ctx`          | `context.Context` | 是    | 控制本次请求                                                     |
| `resourceName` | `string`          | 是    | 非空，必须匹配 `[A-Za-z0-9_-]{1,64}`；否则 `CodeInvalidRequest`，不发请求 |

#### 返回值与失败条件

| 条件                     | 结果                                                   |
| ---------------------- | ---------------------------------------------------- |
| 删除成功或重复删除已删除资源         | `*ResourceResult`，`Status` 为 `ResourceStatusDeleted` |
| 该 `SdkAppId` 下从未创建过该资源 | `*Error{Code: CodeResourceNotFound}`                 |
| 其它服务端错误                | `*Error`，`Phase` 为 `"deleteResource"`                |

删除成功后：单项查询返回 `ResourceNotFound`，列表不返回且不计入 `Total`；可重新使用同名创建（删除处理未完成时可能短暂名称冲突，稍后重试即可）。

```go
del, err := resMgr.DeleteResource(ctx, "my-avatar-01")
if err != nil {
	return err
}
_ = del.Status // DELETED
```

> **资源管理与会话的衔接**：三个 `CreateXxxResource` 方法创建并查询到 `Ready` 得到的 `ResourceName`，可直接传给 `AvatarSpec.AvatarResourceName`、`TTSConfig.VoiceResourceName`、`TransitionOptions.AvatarResourceName` / `VideoResourceNames`、`ReferenceImage.ResourceName`。创建会话前 SDK 不校验资源是否已 `Ready`。

---

## 错误处理

### Error

所有错误统一为 `*Error`，实现 `Unwrap()`，可用 `errors.As` / `errors.Is` 取用。

```go
type Error struct {
	Code            Code
	Phase           string
	Message         string
	Detail          string
	Retry           Disposition
	TaskID          string
	ReqID           string
	ModerationLabel *ModerationLabel
}
```

| 字段                | 类型                 | 说明                                                                                                                                                                                                                                                                      |
| ----------------- | ------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Code`            | `Code`             | 协议错误码，或 `sdk*` 前缀的 SDK 自定义码                                                                                                                                                                                                                                             |
| `Phase`           | `string`           | 失败阶段，如 `create` / `connecting` / `modify` / `keepalive`；管理面为 `describeSession` / `describeSessionList` / `describeVideoRecord` / `createAvatarResource` / `createVoiceResource` / `createFileResource` / `describeResource` / `describeResourceList` / `deleteResource` |
| `Message`         | `string`           | 错误摘要                                                                                                                                                                                                                                                                    |
| `Detail`          | `string`           | 服务端补充信息                                                                                                                                                                                                                                                                 |
| `Retry`           | `Disposition`      | 处置建议，见 [Disposition](#disposition)                                                                                                                                                                                                                                      |
| `TaskID`          | `string`           | 相关任务 ID                                                                                                                                                                                                                                                                 |
| `ReqID`           | `string`           | 相关请求 ID                                                                                                                                                                                                                                                                 |
| `ModerationLabel` | `*ModerationLabel` | 仅当 `Code=InvalidParameter` 且 `Message` 命中 `label:N` 模式时非 nil，见 [ModerationLabel](#moderationlabel)                                                                                                                                                                      |

方法：

| 方法          | 签名                                 | 说明                   |
| ----------- | ---------------------------------- | -------------------- |
| `Error`     | `func (e *Error) Error() string`   | 实现 `error`           |
| `Unwrap`    | `func (e *Error) Unwrap() error`   | 返回底层原因               |
| `Temporary` | `func (e *Error) Temporary() bool` | `Retry != DispFatal` |

```go
var e *avatarkit.Error
if errors.As(err, &e) {
	log.Printf("code=%s phase=%s taskID=%s retry=%v detail=%s",
		e.Code, e.Phase, e.TaskID, e.Retry, e.Detail)

	switch e.Retry {
	case avatarkit.DispFatal:
		// 参数、权限或本地校验问题，不要重试
	case avatarkit.DispRetry:
		// 原参数重试
	case avatarkit.DispRecreate:
		// 需要重新 CreateAvatarSession
	case avatarkit.DispBackoff:
		// 退避后重试
	}
}
```

### Code

```go
type Code string
```

**协议错误码**（服务端返回，`Response.Error.Code`）：

| 常量                          | 值                       | 说明                                                                     |
| --------------------------- | ----------------------- | ---------------------------------------------------------------------- |
| `CodeMissingParameter`      | `MissingParameter`      | 缺少必填字段（字段没传）                                                           |
| `CodeInvalidParameter`      | `InvalidParameter`      | 参数非法：空串、类型错误、取值越界、枚举未收录、字段冲突、内容未通过安全审核、`Timestamp` 与服务端时间偏差过大等         |
| `CodeInvalidAction`         | `InvalidAction`         | `Action` 字段缺失，或服务端不认识该 Action                                          |
| `CodeUnauthorizedOperation` | `UnauthorizedOperation` | `UserSig` 校验失败                                                         |
| `CodeRequestLimitExceeded`  | `RequestLimitExceeded`  | 触发限频（按 `Action` + `SdkAppId`）                                          |
| `CodeResourceNotFound`      | `ResourceNotFound`      | 任务不存在、已结束/已回收；或任务未开播时调用 `ModifyAvatarEffect` / `KeepAliveAvatarEffect` |
| `CodeOperationDenied`       | `OperationDenied`       | 资源存在，但不属于当前调用方，或当前身份无权使用该资源                                            |
| `CodeUnsupportedOperation`  | `UnsupportedOperation`  | `Action` 已注册但当前不允许（功能开关关闭，或该操作不被支持）。SDK 本地能力校验（`Speak`/`Ask`）也会复用此码    |
| `CodeInternalError`         | `InternalError`         | 服务内部错误，可短暂重试并携带 `RequestId`                                            |
| `CodeFailedOperation`       | `FailedOperation`       | 下游依赖拒绝（如渲染未就绪、并发额度超限、进房失败、录制文件查询失败）；**具体原因见 `Error.Message`**          |

**云 API 3.0 鉴权错误**（`SessionManager` / `ResManager` 可能返回）：如 `AuthFailure.SignatureFailure`、`AuthFailure.SignatureExpire`、`AuthFailure.SecretIdNotFound`、`AuthFailure.UnauthorizedOperation`。SDK **不改写** `Error.Code`，原样保留完整字符串，`Retry` 统一为 `DispFatal`。排查方向：检查 `TencentCloudSecretID` / `TencentCloudSecretKey` 是否配对、`X-TC-Version` / `X-TC-Region` 是否正确、服务器时钟偏差是否超过 5 分钟。这些码没有对应的 `Code` 常量，请用 `e.Code` 与字符串比较。

**SDK 自定义码**（`sdk` 前缀，本地判定，责任方一眼可辨）：

| 常量                      | 值                      | 说明                                                                                                               |
| ----------------------- | ---------------------- | ---------------------------------------------------------------------------------------------------------------- |
| `CodeInvalidRequest`    | `sdkInvalidRequest`    | 本地参数校验失败，请求未发出                                                                                                   |
| `CodeSigGenerateFailed` | `sdkSigGenerateFailed` | 签名生成失败                                                                                                           |
| `CodePollTimeout`       | `sdkPollTimeout`       | 建流轮询超过本地兜底上限（90s），会话转为 `StateFailed`                                                                             |
| `CodeKeepAliveFailed`   | `sdkKeepAliveFailed`   | 保活连续失败（3 次非 `ResourceNotFound`），本地判定会话不可用，会话转为 `StateFailed`；`Unwrap()` 保留最后一次原始错误（如 `UnauthorizedOperation`）供排查 |

### Disposition

错误的处置建议。SDK 为每个 `Code` 挂一个固定的处置策略。

```go
type Disposition uint8

const (
	DispFatal    Disposition = iota // 不该重试：参数或权限问题
	DispRetry                       // 原参数重试
	DispRecreate                    // 需重新 CreateAvatarSession
	DispBackoff                     // 退避后重试
)
```

协议错误码的处置映射：

| 协议 `Code`                                                                                                                        | `Disposition`                                |
| -------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------- |
| `MissingParameter` / `InvalidParameter` / `InvalidAction` / `UnauthorizedOperation` / `OperationDenied` / `UnsupportedOperation` | `DispFatal`                                  |
| `RequestLimitExceeded` / `InternalError`                                                                                         | `DispBackoff`                                |
| `FailedOperation`                                                                                                                | `DispBackoff`（具体原因见 `Message`，SDK 不做更细的二级分类） |
| `ResourceNotFound`                                                                                                               | `DispRecreate`（`Close` 场景除外：内部已特殊处理为成功）      |

| 常量             | 建议动作                     | 典型 `Code`                                                                            |
| -------------- | ------------------------ | ------------------------------------------------------------------------------------ |
| `DispFatal`    | 不要重试，修正参数或权限             | `InvalidParameter`、`OperationDenied`、`CodeInvalidRequest`、`CodeUnsupportedOperation` |
| `DispRetry`    | 原参数重试                    | —                                                                                    |
| `DispRecreate` | 重新 `CreateAvatarSession` | `ResourceNotFound`、`CodePollTimeout`                                                 |
| `DispBackoff`  | 退避后重试                    | `RequestLimitExceeded`、`InternalError`、`FailedOperation`                             |

### ModerationLabel

内容审核 Label 解析（便利方法，非协议新增字段）。协议错误消息格式固定为 `<字段名> contains prohibited content, label:<N>`；SDK 在构造 `*Error` 时尝试用正则 `label:(\d+)` 从 `Message` 里解析出分类编码，写入 `Error.ModerationLabel`。

```go
type ModerationLabel int

const (
	LabelNormal  ModerationLabel = 0
	LabelAd      ModerationLabel = 1
	LabelAbuse   ModerationLabel = 2
	LabelIllegal ModerationLabel = 3
	LabelPorn    ModerationLabel = 4
	LabelTerror  ModerationLabel = 5
	LabelPolicy  ModerationLabel = 6
	LabelUnknown ModerationLabel = 101
)
```

| 常量             | 值     | 说明 |
| -------------- | ----- | -- |
| `LabelNormal`  | `0`   | 正常 |
| `LabelAd`      | `1`   | 广告 |
| `LabelAbuse`   | `2`   | 辱骂 |
| `LabelIllegal` | `3`   | 违法 |
| `LabelPorn`    | `4`   | 色情 |
| `LabelTerror`  | `5`   | 暴恐 |
| `LabelPolicy`  | `6`   | 政治 |
| `LabelUnknown` | `101` | 未知 |

```go
var e *avatarkit.Error
if errors.As(err, &e) && e.ModerationLabel != nil {
	log.Printf("content rejected by moderation, label=%d", *e.ModerationLabel)
}
```

> **这是解析服务端 `Message` 字符串的「尽力而为」功能，不保证稳定**：若协议未来调整错误消息格式，解析失败时 `ModerationLabel` 保持 `nil`，`Message` 原文本身不受影响——调用方永远可以回退到读原始 `Message`。不要把 `ModerationLabel` 当作协议契约强依赖。
>
> 字段冲突类的 `InvalidParameter`（如 `AvatarResourceName` 与 `ImageUrl` 冲突）不含 `label:N` 模式，正则不会命中；且这类冲突大多数已被 SDK 的本地二选一校验提前拦截、不会发出请求。

---

## 配置参考

### Region

服务部署区域。

```go
type Region uint8

const (
	RegionCN       Region = iota // 国内（零值，默认）
	RegionOverseas               // 海外
)
```

| 常量               | HTTP 端点                                          |
| ---------------- | ------------------------------------------------ |
| `RegionCN`（默认）   | `https://aieffect-cn-api.musiclibservice.com/`   |
| `RegionOverseas` | `https://aieffect-trtc-api.musiclibservice.com/` |

`ClientOptions.Region` **可选，零值即 `RegionCN`**：不设置等价于显式设置 `RegionCN`。传入上述两个常量之外的值（如 `Region(9)`）会令 `NewClient` 返回 error。本协议只有 HTTP 端点。

### 云 API 3.0 固定值（不可配置）

| 项               | 固定值                             |
| --------------- | ------------------------------- |
| 请求域名            | `trtc.tencentcloudapi.com`      |
| 请求协议            | `https`                         |
| `X-TC-Version`  | `2019-07-22`                    |
| `X-TC-Region`   | `ap-shanghai`                   |
| 签名算法            | `TC3-HMAC-SHA256`               |
| `SignedHeaders` | `content-type;host;x-tc-action` |
| `Service`（签名用）  | `trtc`                          |

### 默认值与固定值

| 项                                    | 值                      | 说明                                                                              |
| ------------------------------------ | ---------------------- | ------------------------------------------------------------------------------- |
| `UserSigExpire` 默认                   | `24h`                  | 上限 `30d`                                                                        |
| `RequestTimeout` 默认                  | `10s`                  | 单次 HTTP 请求超时；supervisor 的单次调用也复用该值                                              |
| `UserID` 默认占位                        | `__avatar_sign_user__` | `SessionOptions.UserID` 留空时填充，仅用于签名 identifier                                  |
| 建流轮询间隔                               | `2s`                   | `StateConnecting` 阶段调用 `DescribeAvatarEffect`                                   |
| 保活间隔                                 | `5s`                   | `StateLive` 阶段调用 `KeepAliveAvatarEffect`                                        |
| 建流轮询超时上限                             | `90s`                  | `connecting` 超过此时长仍未变化 → 本地判定 `CodePollTimeout`，终结为 `StateFailed`               |
| 保活连续失败升级阈值                           | `3` 次                  | 非 `ResourceNotFound` 的同类错误连续 3 次 → 本地判定 `CodeKeepAliveFailed`，终结为 `StateFailed` |
| `Persona` 上限                         | `5000` 个 UTF-8 字符      | 创建与 `Update` 通用                                                                 |
| `WelcomeMessage` 上限                  | `200` 个 UTF-8 字符       | 创建时校验                                                                           |
| 文本指令上限                               | `1000` 个 UTF-8 字符      | `Speak` / `Action` / `Ask`                                                      |
| 参考图数量                                | `1~3` 张                | `UpdateOptions.ReferenceImages`                                                 |
| `ImageId` 长度                         | `1~64` 字符              | 单次调用内不可重复                                                                       |
| `Description` 上限                     | `1000` 个 UTF-8 字符      | `ReferenceImage.Description`                                                    |
| 转场视频资源名数量                            | `0~5` 个                | `TransitionOptions.VideoResourceNames`                                          |
| `SessionListOptions.Limit` 默认        | `20`                   | 零值不传该字段；非零取值 `1~100`                                                            |
| `SessionListOptions.Offset` 上限       | `10000`                | 零值即 0                                                                           |
| `SessionListOptions` 时间跨度上限          | `14` 天                 | 两侧时间都非零时校验                                                                      |
| `DescribeResourceList` 的 `limit` 默认  | `20`                   | 传 `0` 表示不传该字段；非零取值 `1~100`                                                      |
| `DescribeResourceList` 的 `offset` 上限 | `5000`                 | `0` 表示第一页                                                                       |
| `ResourceName` 规则                    | `[A-Za-z0-9_-]{1,64}`  | 留空由服务端生成 16 位 base36 随机串                                                        |

### 不可配置项

以下行为由 SDK 按固定值运行，**不开放配置**——它们是协议建议值或内部容错策略的直接映射，开放配置只会增加误用面：

| 项          | 固定值 | 说明                                                     |
| ---------- | --- | ------------------------------------------------------ |
| 建流轮询间隔     | 2s  | 协议建议值                                                  |
| 保活间隔       | 5s  | 协议建议值；仅 `StateLive` 阶段发送                               |
| 建流轮询超时上限   | 90s | SDK 侧保护性兜底，避免轮询协程无限期空转                                 |
| 保活连续失败升级阈值 | 3 次 | 约为 15 秒的重试窗口；`ResourceNotFound` 不等待，立即终结为 `StateEnded` |

### 重试与幂等策略

十二个 Action（会话控制面 5 个、任务信息查询 3 个、资源管理 4 个）的重试语义不同，不能套用统一规则：

| Action / 方法                                                                                     | 默认重试                                                                      | 理由                                                                                                                     |
| ----------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| `CreateAvatarEffect`（`CreateAvatarSession`）                                                     | **不重试**（可通过 `ClientOptions.CreateRetryMaxAttempts` 显式开启，复用同一 `RequestID`） | 创建的是计费任务，盲重试会重复建任务                                                                                                     |
| `DescribeAvatarEffect`                                                                          | supervisor 内部对网络错误静默重试（下一次 tick 自然重试）                                     | 只读，无副作用                                                                                                                |
| `KeepAliveAvatarEffect`                                                                         | 同上，失败计入连续失败计数                                                             | 等下一个 5s tick 再打一次，不做同一 tick 内立即重试                                                                                      |
| `ResetPose` / `Interrupt` / `Update`                                                            | 调用方可安全重试（SDK 不内置自动重试）                                                     | 幂等：「设置到某个状态」而非「触发一次性动作」                                                                                                |
| `Transition`                                                                                    | **不建议自动重试**，调用方重试前应自行判断                                                   | 转场视频是一次性可见效果，重试会重复播放                                                                                                   |
| `Speak` / `Action` / `Ask`                                                                      | **禁止自动重试**，调用方重试前必须自行判断                                                   | 重试等于重复播报/重复动作/重复问答                                                                                                     |
| `DeleteAvatarEffect`（`Close`）                                                                   | 调用方可安全重试                                                                  | 幂等；`Close` 内部已把 `ResourceNotFound` 当作成功                                                                                |
| `DescribeAiEffectTaskInfo` / `DescribeAiEffectTaskInfoList` / `DescribeAiEffectTaskRecord`      | 只读幂等，SDK 不内置自动重试；调用方可重试 `InternalError` / `FailedOperation` / 网络错误        | 无副作用；列表/查询重试时复用同一分页与过滤参数；`ResourceNotFound` 重试无意义                                                                      |
| `CreateAiEffectResource`（`CreateAvatarResource` / `CreateVoiceResource` / `CreateFileResource`） | 不重试                                                                       | 有副作用；超时后如需重试，先 `DescribeResource` / `DescribeResourceList` 确认，或复用同一 `ResourceName`（同名冲突返回 `InvalidParameter`，不会产生重复资源） |
| `DescribeAiEffectResource` / `DescribeAiEffectResourceList`                                     | 只读幂等，SDK 不内置自动重试                                                          | 无副作用；SDK 不提供 `WaitReady`，轮询节奏由调用方决定                                                                                    |
| `DeleteAiEffectResource`（`DeleteResource`）                                                      | 调用方可安全重试                                                                  | 幂等；重复删除仍返回 `DELETED`                                                                                                   |

---

## 约束与限制

### 并发安全

| 资源                              | 说明                                                                                                        |
| ------------------------------- | --------------------------------------------------------------------------------------------------------- |
| `Client`                        | 无状态，可多 goroutine 并发调用                                                                                     |
| `SessionManager` / `ResManager` | 无自身可变状态，方法可并发调用，无需加锁；不启动后台协程、不缓存结果                                                                        |
| `Session`                       | `State()` / `LiveInfo()` / `TaskID()` 原子读，无锁；控制指令方法可并发调用，但同一 `TaskId` 的多次调用由服务端按接收顺序串行处理，客户端不应依赖并发请求的执行顺序 |
| `Close`                         | 并发调用时等待正在进行的那次关闭，不重复发送 `DeleteAvatarEffect`；若本次 `ctx` 先结束则提前返回 `ctx.Err()`                                |
| `On` 注册                         | 可与事件投递并发；建议在 `CreateAvatarSession` 返回后立即注册                                                                |
| handler 执行                      | 单协程串行，多个 handler 之间不并发                                                                                    |

### 线程与阻塞

| 项             | 说明                                                                                                       |
| ------------- | -------------------------------------------------------------------------------------------------------- |
| 后台协程          | 只有一个长期运行的后台 goroutine（supervisor），负责建流轮询与保活；`Close` 会停止它。`SessionManager` / `ResManager` 不启动任何 goroutine |
| 事件 dispatcher | 独立协程串行调用 handler；长时间阻塞会延迟后续事件投递                                                                          |
| `Close`       | 会等待 `DeleteAvatarEffect` 完成（受 `ctx` 与 `RequestTimeout` 约束）；可用 `ctx` 缩短等待                                 |
| 查询方法          | `State()` / `LiveInfo()` / `TaskID()` 均为本地只读，不发 HTTP、不阻塞                                                 |

### 安全注意

- **密钥与签名**：会话控制面用 `SecretKey` 签发 `UserSig`，管理面用 `TencentCloudSecretID` / `TencentCloudSecretKey` 生成 TC3 签名；两个 `SecretKey` 都是需要保管的秘密。`ClientOptions`、`UserSig`、`Authorization` 打印/记录时恒为 `[redacted]` 或不被记录，不会写入日志、指标与错误消息。请不要自行把密钥、`UserSig`、RTC `Token` 写入日志。
- **调用方鉴权**：业务后端在调用 `CreateAvatarSession` 之前必须完成自己的用户鉴权，并确认其有权使用所请求的用户身份和资源；SDK 只负责「用密钥签名」。
- **ImageUrl 与 SSRF**：若 `AvatarSpec.ImageUrl` / `TransitionOptions.ImageUrl` / `ReferenceImage.ImageUrl` 来自用户输入，须校验其来源可信，避免被用于访问内网地址。
- **优先使用 `ResourceName`**：`ImageUrl` 会触发服务端**同步内容审核**，延迟明显更大，审核不可用或不通过时可能直接导致请求/任务失败；`ResourceName` 需提前在资源库建好资源（状态 `Ready`），生效延迟更低，是协议推荐的默认路径。SDK 不强制拦截 `ImageUrl`，由调用方自行权衡。
