# AvatarKit Go SDK API 参考

> 本文档面向**业务后端接入方**，完整列出 `avatarkit` 包的导出类型、函数与方法。  

## 目录

- [概览](#概览)
- [快速开始](#快速开始)
- [Client](#client)
- [创建会话](#创建会话)
- [Session 方法](#session-方法)
- [事件](#事件)
- [状态机](#状态机)
- [结果类型](#结果类型)
- [资源管理（ResManager）](#资源管理resmanager)
- [错误处理](#错误处理)
- [配置参考](#配置参考)
- [约束与限制](#约束与限制)

---

## 概览

AvatarKit 是面向业务后端的 Go SDK，封装「实时虚拟人组件」协议。协议本身分为两段：

1. **HTTP**：创建任务，拿到 `TaskId` 与 WebSocket 会话票据；
2. **WebSocket**：建立长连接，双向传输信令并上行发送 PCM 音频。虚拟人生成的音视频通过 RTC 下行。

SDK 对应提供两步显式调用：

| 步骤     | API                          | 产生什么                         | 
| ------ | ---------------------------- | ---------------------------- 
| ① 创建任务 | `Client.CreateAvatarSession` | 一个**会话任务**（服务端 `connecting`） | 
| ② 启动会话 | `Session.Start`              | 一条 **WebSocket 长连接**         | 

> 注：创建任务后需要在30秒内调用Start启动会话，否则会自动关闭会话。

整体涉及四个角色：

| 角色                  | 说明                                                                                  |
| ------------------- | ----------------------------------------------------------------------------------- |
| **APP 客户端**         | 终端用户侧应用。通过 RTC **订阅并播放**实时虚拟人音视频流   |
| **业务后端 + AvatarKit SDK** | 你的服务端，集成本SDK。负责创建任务、建立 WebSocket、上行音频与控制指令，并把进房信息交给 APP 客户端                  |
| **Avatar 后端服务**     | 实时虚拟人渲染服务。接收 SDK 的 HTTP / WebSocket 请求，驱动实时虚拟人生成音视频，并**推流到 RTC 房间**                  |
| **RTC**             | 实时音视频通道。承载实时虚拟人画面与声音的下行传输。分为**托管 RTC**（由 Avatar 服务分配房间）与**自有 RTC**（由你提供房间信息） |

#### 核心流程

- **控制面**（业务后端 ⇄ Avatar 后端服务）：HTTP 创建任务 + WebSocket 长连接，由 AvatarKit SDK 封装。
- **媒体面**（Avatar 后端服务 → RTC → APP 客户端）：实时虚拟人音视频不经过业务后端，由 Avatar 服务直接推到 RTC，APP 客户端通过 RTC SDK 订阅。
- **进房信息**：托管 RTC 下，业务后端将 `LiveInfo.RTC` 中的客户端进房凭证交给 APP。自有 RTC 下，APP 使用自己的凭证进房；`SessionOptions.Rtc` 配置的是虚拟人发布端，不是 APP 的身份。
- **管理面**（业务后端 ⇄ 腾讯云 API 3.0）：`Client.GetResManager()` 返回 `ResManager`，提供资源库资源（实时虚拟人形象 / 音色 / 媒体文件）的创建、查询与删除，见 [资源管理（ResManager）](#资源管理resmanager)。该门面与创建会话走不同的鉴权与域名，需额外配置一组腾讯云 API 密钥。
- **资源引用**：`AvatarSpec.ResourceName` 是资源库中的数字人资源名；可用 `ResManager.CreateAvatarResource` 创建、查询到 `Ready` 后传入。

#### 时序图

```mermaid
sequenceDiagram
    autonumber
    participant APP as APP 客户端
    participant BE as 业务后端 (AvatarKit SDK)
    participant AV as Avatar 后端服务
    participant RTC as RTC

    BE->>AV: HTTP CreateAvatarSession(Avatar / Resolution / Rtc?)
    AV-->>BE: TaskId + WebSocket 会话票据（Session: StateIdle）
    Note over BE,AV: 需在 30 秒内调用 Start，否则任务自动关闭

    BE->>AV: Session.Start（WebSocket 握手 + 初始化）
    AV-->>BE: 初始化回执（Session: StateLive）
    Note over BE: EventStateChanged 携带 LiveInfo<br/>托管 RTC：含 HostedRtcInfo<br/>自有 RTC：RTC 为 nil

    alt 托管 RTC
        BE->>APP: 下发 APP 进房凭证（AppId / RoomId / UserId / Token）
        APP->>RTC: 使用托管凭证进房并订阅虚拟人流
    else 自有 RTC
        APP->>RTC: 使用自己的凭证进房并订阅 Rtc.UserId 下发布的虚拟人流
    end
    AV->>RTC: 实时虚拟人音视频流推送到房间
    RTC-->>APP: 播放实时虚拟人画面与声音

    loop 会话期间
        BE->>AV: SendAudio（24kHz / 单声道 / s16le PCM）
        BE->>AV: Action / Interrupt / ResetPose（按需）
        AV->>RTC: 持续推送驱动后的音视频
        RTC-->>APP: 下行播放
    end

    BE->>AV: Session.Close 发送 Delete（连接可用时）
    AV-->>BE: DeleteAck（删除已受理）
    Note over BE,AV: SDK 等待 WebSocket 断开，或完成本地关闭；收到回执不代表已经停止推流
```

#### 托管 RTC 与自有 RTC

| 对比项         | 托管 RTC                   | 自有 RTC               |
| ----------- | -------------------------------------- | -------------------------------------------- |
| 房间由谁创建      | Avatar 后端服务分配                          | 你指定 `RoomId` / `UserId`，实时虚拟人进入你的房间           |
| 进房信息来源      | `EventStateChanged` 中的 `LiveInfo.RTC`   | 你自己持有；`LiveInfo.RTC` 为 `nil`                 |
| APP 客户端如何进房 | 使用 `HostedRtcInfo` 的 `AppId`、`RoomId`、`UserId` 和 `Token` | 使用自己的 RTC 凭证进房，并订阅 `Rtc.UserId` 下发布的虚拟人流 |

### 包导入

```go
import "github.com/Tencent-RTC/tcloud-avatarkit-lite-go"
```

包名 `avatarkit`。

#### 方式一：本地引用（[下载 zip 包](https://mediacloud-76607.gzc.vod.tencent-cloud.com/cloudeffect/download/TCloudAvatar/latest/tcloud-avatarkit-lite-go-latest.zip) ）

**1. 下载并解压**

下载 `tcloud-avatarkit-lite-go.zip`，解压到任意本地目录（下文以 `/path/to/tcloud-avatarkit-lite-go` 为例，该目录下应能看到 `go.mod`）：

```bash
unzip tcloud-avatarkit-lite-go.zip -d /path/to/
```

**2. 在你的项目中引用**

在你自己的项目根目录（`go.mod` 所在目录）执行，用 `replace` 把 SDK 模块指向本地目录：

```bash
go mod edit -require=github.com/Tencent-RTC/tcloud-avatarkit-lite-go@v0.0.0
go mod edit -replace=github.com/Tencent-RTC/tcloud-avatarkit-lite-go=/path/to/tcloud-avatarkit-lite-go
go mod tidy
```

也可以直接编辑你项目的 `go.mod`，效果相同：

```go
require github.com/Tencent-RTC/tcloud-avatarkit-lite-go v0.0.0

replace github.com/Tencent-RTC/tcloud-avatarkit-lite-go => /path/to/tcloud-avatarkit-lite-go
```

> `replace` 右侧可以是绝对路径，也可以是相对于你项目 `go.mod` 的相对路径（如 `../tcloud-avatarkit-lite-go`）。路径必须是 `go.mod` 所在目录，且以 `./`、`../` 或 `/` 开头。


#### 方式二（暂不支持）：远程引用（`go get`）

```bash
go get github.com/Tencent-RTC/tcloud-avatarkit-lite-go@latest
```

**3. 在代码中导入**

import 路径与远程引用完全一致，业务代码无需任何修改：

```go
import avatarkit "github.com/Tencent-RTC/tcloud-avatarkit-lite-go"
```

**可选：使用 Go workspace（不修改项目 `go.mod`）**

```bash
cd /path/to/your-project
go work init . /path/to/tcloud-avatarkit-lite-go
```

该命令会生成 `go.work`，仅用于本机开发，不建议提交到版本库。

**注意事项**

- 第一次执行 `go mod tidy` 仍需联网拉取 SDK 的第三方依赖（如 `github.com/gorilla/websocket`）。完全离线时，请先配置内部代理 `GOPROXY`，或使用 `go mod vendor`。
- 不要导入 SDK 的 `internal/` 目录，Go 不允许，只能使用根包 `avatarkit` 与 `wire` 包。
- 改用远程引用时，删除 `replace` 这一行，并把 `require` 中的版本号改为实际发布的版本，再执行 `go mod tidy`。

### 依赖与运行环境

| 项     | 说明                                    |
| ----- | ------------------------------------- |
| Go 版本 | 1.23 及以上 |
| 第三方运行依赖 | `github.com/gorilla/websocket`、`github.com/tencentyun/tls-sig-api-v2-golang`（`ResManager` 的 `TC3-HMAC-SHA256` 签名只用标准库，不引入腾讯云官方 SDK） |
| cgo   | 不需要                                   |
| 音频编码  | 不提供。SDK 只接受原始 PCM 字节                  |

---

## 快速开始

运行此托管 RTC 示例前，请设置 `TRTC_SDK_SECRET_KEY`。示例使用一帧静音 PCM 演示 `SendAudio`，不会下发 RTC 凭证。业务后端创建会话前，应先认证调用者，再确认其有权使用所请求的用户身份和资源；若 `ImageUrl` 来自用户输入，须校验其来源可信，避免被用于访问内网地址（SSRF）。示例省略可选的 `SessionOptions.UserID`，使用 SDK 默认值。示例中的 `TENCENTCLOUD_SECRET_ID` / `TENCENTCLOUD_SECRET_KEY` 仅在额外使用 `ResManager` 时需要，未设置不影响本示例。

```go
package main

import (
	"context"
	"log"
	"os"
	"time"

	avatarkit "github.com/Tencent-RTC/tcloud-avatarkit-lite-go"
)

func main() {
	ctx := context.Background()

	client, err := avatarkit.NewClient(avatarkit.ClientOptions{
		Region:    avatarkit.RegionCN,
		SDKAppID:  1400000000,
		SecretKey: os.Getenv("TRTC_SDK_SECRET_KEY"),

		// 以下两个字段从腾讯云控制台获取，仅供 ResManager 使用（腾讯云 API 3.0）。
		// 不调用 GetResManager 时全部可不填。
		TencentCloudSecretID:  os.Getenv("TENCENTCLOUD_SECRET_ID"),
		TencentCloudSecretKey: os.Getenv("TENCENTCLOUD_SECRET_KEY"),
	})
	if err != nil {
		log.Print("初始化客户端失败")
		return
	}

	session, err := client.CreateAvatarSession(ctx, avatarkit.SessionOptions{
		Avatar: avatarkit.AvatarSpec{Persona: "你是一位实时虚拟人助手", ImageUrl: "https://example.com/avatar.png"},
	})
	if err != nil {
		log.Print("创建会话失败")
		return
	}
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		if err := session.Close(closeCtx); err != nil {
			log.Print("关闭会话失败")
		}
	}()

	session.On(avatarkit.EventStateChanged, func(e avatarkit.Event) {
		if e.State == avatarkit.StateLive && e.LiveInfo != nil && e.LiveInfo.RTC != nil {
			// 实际接入时，仅向获授权的 APP 下发 e.LiveInfo.RTC。
			log.Print("托管 RTC 进房凭证已就绪")
		}
	})
	if err := session.Start(ctx); err != nil {
		log.Print("启动会话失败")
		return
	}

	// 20 ms 静音帧：24 kHz、单声道、有符号 16 位小端序 PCM。
	pcmChunk := make([]byte, 960)
	if err := session.SendAudio(pcmChunk); err != nil {
		log.Print("发送音频失败")
		return
	}
	if err := session.Action(ctx, "挥手"); err != nil {
		log.Print("发送动作指令失败")
	}
}
```

---

## Client

`Client` 是应用级门面，**无状态、并发安全、可长期复用**。一个 `Client` 对应一个 TRTC 应用（一个 `SDKAppID` + 一把密钥）；若使用 `ResManager`，再配一组腾讯云 API 密钥。

### NewClient

创建 SDK 客户端。**这是唯一会因配置错误返回 error 的地方**，配置缺失在启动期即暴露。

```go
func NewClient(opts ClientOptions) (*Client, error)
```

#### 参数

| 字段     | 类型              | 是否必填 | 说明                                                                      |
| ------ | --------------- | ---- | ----------------------------------------------------------------------- |
| `opts` | `ClientOptions` | 是    | 客户端配置，按值传入，见 [ClientOptions](#clientoptions)。其中 `SDKAppID`、`SecretKey` 为必填 |

#### 返回值

| 类型        | 说明             |
| --------- | -------------- |
| `*Client` | 可复用的客户端实例      |
| `error`   | 配置非法时非 nil，见下表 |

#### 失败条件

| 条件                                     | 结果               |
| -------------------------------------- | ---------------- |
| `Region` 为未知枚举值（不是 `RegionCN` / `RegionOverseas`） | 返回 error         |
| `SDKAppID` 为 `0`                       | 返回 error         |
| `SecretKey` 为空字符串                      | 返回 error         |
| `UserSigExpire` 小于 `0` 或大于 `30d`       | 返回 error         |
| `RequestTimeout` 小于 `0`                | 使用默认值并记录 warn 日志 |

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
	Region                 Region
	SDKAppID               uint32
	SecretKey              string
	UserSigExpire          time.Duration
	RequestTimeout         time.Duration
	HTTPClient             *http.Client

	// 以下两个字段仅供 ResManager 使用（腾讯云 API 3.0）。
	// 不调用 GetResManager 时可不填。
	TencentCloudSecretID  string
	TencentCloudSecretKey string

	CreateRetryMaxAttempts int
	CreateRetryBackoff     []time.Duration
	Logger                 *slog.Logger
}
```

| 字段                       | 类型                | 是否必填 | 说明                                                                                  |
| ------------------------ | ----------------- | ---- | ----------------------------------------------------------------------------------- |
| `Region`                 | `Region`          | 否    | 服务部署区域，见 [Region](#region)。默认 `RegionCN`（国内）；海外须设为 `RegionOverseas`。未知枚举值会令 `NewClient` 返回 error |
| `SDKAppID`               | `uint32`          | 是    | TRTC 应用 ID，取值 `1`–`4294967295`。为 `0` 时 `NewClient` 返回 error                          |
| `SecretKey`              | `string`          | 是    | 该应用的 SDK 密钥。为空时 `NewClient` 返回 error                                                 |
| `UserSigExpire`          | `time.Duration`   | 否    | 签名有效期。默认 `24h`，上限 `30d`；超出上限返回 error                                                 |
| `RequestTimeout`         | `time.Duration`   | 否    | 单次 HTTP 请求超时。默认 `15s`                                                              |
| `HTTPClient`             | `*http.Client`    | 否    | 覆盖内部构造的 HTTP 客户端。默认由 SDK 内部构造并复用连接                                                  |
| `TencentCloudSecretID`   | `string`          | 条件必填 | 腾讯云 API 密钥 `SecretId`，用于 `TC3-HMAC-SHA256` 签名的 `Credential`。**使用 `ResManager` 时必填**；`NewClient` 不校验 |
| `TencentCloudSecretKey`  | `string`          | 条件必填 | 腾讯云 API 密钥 `SecretKey`，TC3 签名密钥。**与 `SecretKey` 不是同一凭证，不能互相替代**；使用 `ResManager` 时必填；`NewClient` 不校验 |
| `CreateRetryMaxAttempts` | `int`             | 否    | `CreateAvatarSession` HTTP 创建阶段的总尝试次数。零值或 `1` 表示不重试                                  |
| `CreateRetryBackoff`     | `[]time.Duration` | 否    | 每次重试前的等待时长列表；用尽后复用最后一个值                                                             |
| `Logger`                 | `*slog.Logger`    | 否    | 结构化日志器。默认 `slog.Default()`                                                          |

**`ClientOptions` 自身是脱敏的**：它实现了 `String()` 与 `GoString()`，`%v` / `%+v` / `%s` / `%#v` 以及 `slog` 打印时只输出 `ClientOptions{[redacted]}`，不会泄露 `SecretKey` 与 `TencentCloudSecretKey`。但这只是兜底，请不要主动把密钥传给日志。

#### Region

**可选，默认 `RegionCN`（国内）**。`Region` 决定 HTTP 与 WebSocket 的域名，两者由同一个值推导，不存在「只改了一个」的半配置状态。

```go
// 国内：可省略 Region
avatarkit.ClientOptions{ /* ... */ }

// 海外：必须显式设置
avatarkit.ClientOptions{Region: avatarkit.RegionOverseas, /* ... */}
```

> **海外接入方务必显式设置 `RegionOverseas`**。忘记设置时 SDK 会静默使用国内域名，表现为「能启动但连不上」或鉴权失败，而不会在 `NewClient` 报错。

#### SDKAppID

`SDKAppID` 标识应用，同时决定计费归属与密钥归属，因此必须与 `SecretKey` 成对配置。它也用于自动填充自有 RTC 场景下的 `RtcInfo.AppId`，两者不可能错配。


#### SecretKey

取自 TRTC 控制台「应用管理 → 应用信息 → 应用概览 → SDK 密钥」。

> **这是整个 SDK 唯一需要你保管的秘密**。密钥用于签发 `UserSig`（HTTP 与 WebSocket 鉴权）以及自有 RTC 场景下的进房 `Token`。SDK 内部以不可导出类型承载，`%v` / `%+v` / `%s` / `%#v` 打印时恒为 `[redacted]`，也不会写入日志、指标与错误消息。
>
> 若还使用 `ResManager`，需**另行**配置腾讯云 API 密钥 `TencentCloudSecretID` / `TencentCloudSecretKey`，见下。两套凭证互不替代。

#### UserSigExpire

```go
avatarkit.ClientOptions{UserSigExpire: 2 * time.Hour, /* ... */}
```

> 签名有效期越长，被截获后的可利用窗口越长。短有效期是更好的实践。签名过期**不影响**已建立的会话：WebSocket 建连不校验签名内容，重连也照常可用。

#### HTTPClient

可用于注入自定义 Transport、代理或测试环境域名重写。**创建会话与 `ResManager` 共用该 HTTP 客户端与 `RequestTimeout`**，但请求域名不同。

#### TencentCloudSecretID / TencentCloudSecretKey

**仅在使用 `ResManager` 时需要**。`ResManager` 按腾讯云 API 3.0 调用，`TencentCloudSecretID` / `TencentCloudSecretKey` 是云 API 密钥，用于 `TC3-HMAC-SHA256` 签名。**请求体不需要调用方账号 ID `AppId`**；账号归属由签名凭证与服务端校验，`SdkAppId` 由 `SDKAppID` 自动填充。

```go
client, err := avatarkit.NewClient(avatarkit.ClientOptions{
	SDKAppID:              1400000000,
	SecretKey:             os.Getenv("TRTC_SDK_SECRET_KEY"),
	TencentCloudSecretID:  os.Getenv("TENCENTCLOUD_SECRET_ID"),
	TencentCloudSecretKey: os.Getenv("TENCENTCLOUD_SECRET_KEY"),
})
```

| 项                     | 说明                                                                                                                                     |
| --------------------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| `NewClient` 校验        | **不校验**这两个字段，零值合法（只使用 `CreateAvatarSession` 时无需配置）                                                                                     |
| `GetResManager` 校验    | 两者必须齐全（`TencentCloudSecretID != ""`、`TencentCloudSecretKey != ""`），任一缺失返回 `*Error{Code: CodeInvalidRequest}`，不发请求                      |
| 与 `Region` 的关系        | 域名固定 `https://trtc.tencentcloudapi.com/`；`X-TC-Region` 随 `Region` 变化：`RegionCN`（默认）使用 `ap-shanghai`，`RegionOverseas` 使用 `ap-singapore` |
| 脱敏                    | `TencentCloudSecretKey` 与 `SecretKey` 同样脱敏；`TencentCloudSecretID` 不属密钥，但日志中也不主动打印                                                      |

> **服务器时钟**：`X-TC-Timestamp` 与服务端时间偏差超过 5 分钟会返回 `AuthFailure.SignatureExpire`。

#### CreateRetryMaxAttempts / CreateRetryBackoff

配置 `CreateAvatarSession` 的 HTTP 创建阶段重试。**默认不重试**。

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

传 `nil`（零值）时回退 `slog.Default()`。SDK 保证日志中不出现密钥、`UserSig`、会话票据与完整连接 URL。

### GetResManager

获取**资源管理**门面。与 `CreateAvatarSession` 同级，无状态、可长期复用、并发安全，不启动后台协程、不缓存结果。

```go
func (c *Client) GetResManager() (*ResManager, error)
```

失败时为 `*Error{Code: CodeInvalidRequest}`（`TencentCloudSecretID` / `TencentCloudSecretKey` 任一缺失），不发请求。详见 [资源管理（ResManager）](#资源管理resmanager)。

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
resMgr, err := client.GetResManager()
if err != nil {
	return err
}
```

---

## 创建会话

### CreateAvatarSession

创建一个实时虚拟人任务（HTTP 阶段），返回处于 `StateIdle` 的 `*Session`。业务后端代表 APP 创建任务前，应先认证调用者，再确认其有权使用所请求的用户身份和资源。

```go
func (c *Client) CreateAvatarSession(ctx context.Context, opts SessionOptions) (*Session, error)
```

#### 参数

| 字段     | 类型                | 是否必填 | 说明           |
| ------ | ----------------- | ---- | ------------ |
| `ctx`  | `context.Context` | 是    | 控制本次 HTTP 请求 |
| `opts` | `SessionOptions`  | 是    | 业务参数，见下      |

`SessionOptions` 字段：

| 字段           | 类型           | 是否必填 | 说明                                                |
| ------------ | ------------ | ---- | ------------------------------------------------- |
| `UserID`     | `string`     | 否    | 业务侧用户标识。用于签发 `UserSig`，**不要与 `Rtc.UserId` 混用**。留空时 SDK 自动填充固定值 `__avatar_sign_user__` |
| `Avatar`     | `AvatarSpec` | 是    | 实时虚拟人形象与设定，见 [AvatarSpec](#avatarspec)              |
| `Resolution` | `Resolution` | 否    | 输出分辨率。默认 `""`，由服务端按 `720p` 处理                     |
| `Moderation` | `Moderation` | 否    | 内容审核模式。默认 `""`（服务端默认策略）                           |
| `Rtc`        | `*RtcInfo`   | 否    | 自有 RTC 的进房信息。`nil` 表示使用托管 RTC                     |
| `RequestID`  | `string`     | 否    | 幂等标识。为空时自动生成；重试时复用同一个                             |

#### 返回值

| 类型         | 说明                                                    |
| ---------- | ----------------------------------------------------- |
| `*Session` | 状态为 `StateIdle`：任务已建，WebSocket 尚未建连。**必须再调用 `Start`** |
| `error`    | `*Error`，`Phase` 为 `"create"`                         |

#### 失败条件

| 条件                                                | 结果                                                     |
| ------------------------------------------------- | ------------------------------------------------------ |
| `Avatar.Persona` 为空                               | `*Error{Code: CodeMissingParameter, Phase: "create"}`  |
| `Avatar.ResourceName` 与 `Avatar.ImageUrl` 同时提供或都未提供 | `*Error{Code: CodeInvalidRequest}`，不发请求                |
| `Resolution` 不是 `""` / `720p` / `1080p` / `2k`    | `*Error{Code: CodeInvalidRequest}`，不发请求                |
| `Rtc` 非 nil 但 `RoomId` 或 `UserId` 为空              | `*Error{Code: CodeInvalidRequest}`，不发请求                |
| 服务端返回业务错误（HTTP 仍为 200）                            | `*Error`，`Code` 为服务端错误码                                |
| 签名生成失败                                            | `*Error{Code: CodeSigGenerateFailed, Phase: "create"}` |
| 服务端拒绝签名                                           | `*Error{Code: CodeAuthRejected, Phase: "create"}`，不可重试 |

```go
session, err := client.CreateAvatarSession(ctx, avatarkit.SessionOptions{
	UserID:     "user_001",
	Avatar:     avatarkit.AvatarSpec{Persona: "你是一位实时虚拟人助手", ResourceName: "my-avatar-01"},
	Resolution: avatarkit.Resolution720P,
	Moderation: avatarkit.ModerationStrict,
})
if err != nil {
	var e *avatarkit.Error
	if errors.As(err, &e) && e.Code == avatarkit.CodeAuthRejected {
		// 密钥不正确：用新密钥重建 Client，重试无意义
	}
	return err
}
defer session.Close(ctx)
```


> **HTTP 恒返回 200**：成败只看响应体里的 `Error` 字段，`error` 非 nil 即失败。SDK 已完成解包，你不需要判断状态码。

---

### AvatarSpec

实时虚拟人的形象与设定。

```go
type AvatarSpec struct {
	Persona      string
	ResourceName string
	ImageUrl     string
}
```

| 字段            | 类型       | 是否必填 | 说明                                    |
| ------------- | -------- | ---- | ------------------------------------- |
| `Persona`     | `string` | 是    | 人设提示词，非空，建议上限 5000 字符                 |
| `ResourceName` | `string` | 条件必填 | 资源库中的数字人资源名，仅支持数字人类型资源。与 `ImageUrl` **二选一** |
| `ImageUrl`    | `string` | 条件必填 | 自定义形象图片地址。与 `ResourceName` **二选一**        |

```go
// 使用资源库形象
avatarkit.AvatarSpec{Persona: "你是一位实时虚拟人助手", ResourceName: "my-avatar-01"}

// 使用自定义图片
avatarkit.AvatarSpec{Persona: "你是一位实时虚拟人助手", ImageUrl: "https://example.com/avatar.png"}
```

> `ResourceName` 可用 [ResManager](#资源管理resmanager) 的 `CreateAvatarResource` 创建、查询到 `Ready` 后取 `ResourceName` 填入。SDK 只做「与 `ImageUrl` 二选一」的本地校验，不校验资源名格式与状态；服务端按下表透传错误码（`Phase` 为 `"create"`）：
>
> | 情况 | 服务端 `Code` |
> | --- | --- |
> | 资源名格式非法或资源类型不匹配 | `CodeInvalidParameter` |
> | 资源不存在 | `CodeResourceNotFound` |
> | 资源不是 `Ready` | `FailedOperation`（无对应 `Code` 常量，用 `e.Code` 与字符串比较） |
> | 资源归属不符（私人资源不属于当前应用与当前用户，或公共资源不属于当前应用） | `CodeOperationDenied` |

---

### Resolution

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

### RtcInfo

自有 RTC 的创建参数：指定 RTC 房间 ID 和虚拟人发布流时使用的用户 ID。

```go
type RtcInfo struct {
	RoomId string
	UserId string
}
```

| 字段 | 类型 | 是否必填 | 说明 |
| --- | --- | --- | --- |
| `RoomId` | `string` | 是 | 虚拟人发布端与 APP 使用的同一个房间 ID |
| `UserId` | `string` | 是 | 虚拟人流的发布身份，APP 按该身份订阅 |

SDK 自动填充 `AppId`，并为虚拟人发布端签发 `Token`。这个 Token 不是 APP 的进房凭证。

| 协议字段        | 谁提供                            |
| ----------- | ------------------------------ |
| `AppId`     | SDK，取自 `ClientOptions.SDKAppID`          |
| `ChannelId` | 调用方（`RtcInfo.RoomId`）               |
| `UserId`    | 调用方                            |
| `Token`     | SDK，以 `Rtc.UserId` 为标识、用你的密钥现签 |

> SDK 将公开字段 `RoomId` 映射到协议 JSON 字段 `ChannelId`。

```go
session, err := client.CreateAvatarSession(ctx, avatarkit.SessionOptions{
	UserID: "user_001",
	Avatar: avatarkit.AvatarSpec{Persona: "你是一位实时虚拟人助手", ResourceName: "my-avatar-01"},
	Rtc: &avatarkit.RtcInfo{
		RoomId: "room_8888",
		UserId: "avatar_stream",
	},
})
```

> **两个 `UserId` 不要混用**：`SessionOptions.UserID` 是**业务后端身份**，用于 HTTP 与 WebSocket 鉴权；`Rtc.UserId` 是**实时虚拟人画面流身份**，用于进房 Token。SDK 会分别以两者各签一次名，不会复用同一个签名。
>
> 自有 RTC 时，`LiveInfo.RTC` 为 `nil`。你需要为 APP 提供它自己的进房凭证；`Rtc.UserId` 只用于标识 APP 要订阅的虚拟人流。

---

## Session 方法

`Session` 代表一次实时虚拟人会话：协议里的「任务」+ 一条 WebSocket 连接的状态机。由 `CreateAvatarSession` 构造（`StateIdle`），由 `Start` 启动（`StateLive`）。**只能通过方法访问，不能直接构造字面量**。

### Start

启动会话：建立 WebSocket 连接并完成初始化握手。

```go
func (s *Session) Start(ctx context.Context) error
```

**可用状态**：`StateIdle` 时启动会话；`StateLive` 时幂等返回，不重复启动。

#### 参数

| 字段    | 类型                | 是否必填 | 说明        |
| ----- | ----------------- | ---- | --------- |
| `ctx` | `context.Context` | 是    | 控制建连与握手阶段 |

#### 返回值

`error`：失败时为 `*Error`，`Phase` 为 `"handshake"` 或 `"init"`。

#### 行为

1. 建立 WebSocket 连接（握手超时 5s）；
2. 发送初始化请求并等待回执（等待上限 35s）；
3. 成功后状态迁移到 `StateLive`，并**同步推送**一条 `EventStateChanged`，其中 `Event.LiveInfo` 非空。

#### 失败条件

| 条件                                                                  | 结果                                                          |
| ------------------------------------------------------------------- | ----------------------------------------------------------- |
| 当前状态为 `StateLive`                                                   | 幂等返回 `nil`，不重复推送事件                                          |
| 当前状态为 `StateEnding` / `StateEnded` / `StateFailed` | `CodeNotLive` |
| 当前状态为 `StateStarting` / `StateInitializing` | `CodeStarting`（`sdkStarting`，`DispBackoff`），不重复建连 |
| 握手返回 HTTP 502 / 503 或可识别为误路由的 HTTP 200，或服务端返回 `InitTimeout` | 总共最多尝试两次：SDK 等待 1 秒后新建连接，仅重试一次。第二次仍失败时，`Start` 返回错误。 |
| SDK 在本地等待初始化回执超时 | `CodeTimeout`，不自动重试 |
| 握手返回 HTTP 400 / 401 | 不自动重试。HTTP 400 → `DispFatal`，HTTP 401 → `DispRecreate`。 |
| 服务端返回 `UpstreamUnavailable` / `ResourceUnavailable` | 不自动重试，`Retry` 为 `DispRecreate` |

```go
if err := session.Start(ctx); err != nil {
	var e *avatarkit.Error
	if errors.As(err, &e) {
		log.Printf("start failed: phase=%s code=%s retry=%s", e.Phase, e.Code, e.Retry)
	}
	return err
}
```

> 首次启动失败后，本地会话通常回到 `StateIdle`，但不保证任务或票据仍有效。重试前先检查错误的 `Retry` 建议；如不再使用该会话，调用 `Close(ctx)` 进行本地清理。

---

### SendAudio

上行音频。入参是**原始 PCM**，SDK 不做重采样、不做编码。

```go
func (s *Session) SendAudio(p []byte) error
```

**可用状态**：`StateLive`

#### 参数

| 字段  | 类型       | 是否必填 | 说明                                                          |
| --- | -------- | ---- | ----------------------------------------------------------- |
| `p` | `[]byte` | 是    | 24 kHz / 单声道 / s16le 小端的 PCM 数据。SDK 内部按 960 字节（20 ms）切分并加帧头 |

#### 返回值与背压

| 情况                    | 结果                                |
| --------------------- | --------------------------------- |
| 正常受理                  | `nil`                             |
| 写队列满，阻塞至写超时（3s）后仍无法写入 | `*Error{Code: CodeBackpressure}`  |
| 单次数据超 1 MiB           | `*Error{Code: CodeFrameTooLarge}` |
| 当前状态非 `StateLive`     | `*Error{Code: CodeNotLive}`       |
| 正在重连                  | `*Error{Code: CodeReconnecting}`  |

```go
for {
	select {
	case chunk := <-pcmCh:
		if err := session.SendAudio(chunk); err != nil {
			var e *avatarkit.Error
			if errors.As(err, &e) && e.Code == avatarkit.CodeBackpressure {
				// 发送过快：由你控制速率，SDK 不会静默丢帧
			}
		}
	case <-ctx.Done():
		return
	}
}
```

> **背压语义是阻塞，不是丢帧**。`SendAudio` 返回错误时表示这段音频**没有**送出去，需要你自己决定重试还是丢弃。要求「丢旧保新」时应在你的推流侧完成，而不是依赖 SDK。

---

### Action

驱动实时虚拟人做一段动作。**只保证已受理，不保证动作完成**；输出通道是动作（`Outputs=["act"]`）而非语音。

```go
func (s *Session) Action(ctx context.Context, text string) error
```

**可用状态**：`StateLive`

#### 参数

| 字段     | 类型                | 是否必填 | 说明     |
| ------ | ----------------- | ---- | ------ |
| `ctx`  | `context.Context` | 是    | 控制本次请求 |
| `text` | `string`          | 是    | 动作描述文本 |

> 这里的 `Action` 是方法名，与协议公共参数里的 `Action`（固定为 `CreateAvatarComponent`）无关。

---

### Interrupt

打断当前输出。**只保证已受理，不保证输出已停止**。

```go
func (s *Session) Interrupt(ctx context.Context) error
```

**可用状态**：`StateLive`

| 字段    | 类型                | 是否必填 | 说明     |
| ----- | ----------------- | ---- | ------ |
| `ctx` | `context.Context` | 是    | 控制本次请求 |

```go
if err := session.Interrupt(ctx); err != nil {
	log.Printf("interrupt not accepted: %v", err)
}
```

---

### ResetPose

复位实时虚拟人姿态，**等待最终执行结果**（最长 10s）。

```go
func (s *Session) ResetPose(ctx context.Context) error
```

**可用状态**：`StateLive`

| 字段    | 类型                | 是否必填 | 说明            |
| ----- | ----------------- | ---- | ------------- |
| `ctx` | `context.Context` | 是    | 可用于收紧 10s 的上限 |

`nil` 表示复位**已完成**，与 `Interrupt` / `Action` 的「仅受理」语义不同。

---

### Close

关闭会话。**唯一的关闭接口**，幂等。

```go
func (s *Session) Close(ctx context.Context) error
```

**可用状态**：任意

#### 行为（按当前状态自动选择路径）

| 当前状态 | 行为 |
| --- | --- |
| `StateLive` 且连接可用 | 发送 `Delete`，最多等待 `DeleteAck` 10 秒。服务端受理后，再最多等待 10 秒，直到服务端关闭 WebSocket 或本地会话进入终态。如果第二阶段等待超时或 `ctx` 被取消，SDK 会在本地关闭。 |
| 已有关闭调用正在进行（包括 `StateEnding`） | 等待本地终态。若本次调用的 `ctx` 先结束，本次调用会提前返回 `nil`，不会中止正在进行的关闭。 |
| `StateEnded` / `StateFailed` | 立即返回 `nil`。 |
| `StateIdle` / `StateStarting` / `StateInitializing`，或无可用连接 | 只在本地关闭，不发送 `Delete`。 |

可用 `ctx` 缩短等待；整个调用并没有统一的 10 秒上限。服务端拒绝 `Delete` 或等待回执超时时，SDK 会在本地关闭并返回错误。连接已不可用，或服务端返回 `ResourceNotFound` / `ResourceUnavailable` 时，即使未收到成功的 `DeleteAck`，也可以在本地清理后返回 `nil`。

```go
closeCtx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
defer cancel()
if err := session.Close(closeCtx); err != nil {
	log.Printf("close: %v", err)
}
```

> 成功的 `DeleteAck` 只表示服务端已受理删除。`Close` 返回 `nil` 或本地进入终态，都不能证明远端任务已经停止。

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

| 项        | 说明                                                  |
| -------- | --------------------------------------------------- |
| 建议注册时机   | `CreateAvatarSession` 之后、`Start` 之前，以免漏掉首次状态迁移与进房信息 |
| 执行线程     | 由 SDK 的独立分发协程串行调用，**不阻塞读循环**，也不持有任何内部锁              |
| panic 隔离 | 每个 handler 单独 recover 并计数，不影响其他 handler，也不会中断 SDK   |
| 反注册      | 不提供。`Session` 生命周期有界，handler 随 `*Session` 一起释放      |
| 终态必达     | `StateEnded` / `StateFailed` 事件**永不丢弃**             |

> **`On` 是获取 `TaskID` 与 `ConnID` 的唯一途径**：事件里带这两个字段，SDK 不提供 `TaskID()` / `ConnID()` 这类 Getter。`ConnID` 每次重连都会变，不要把它当稳定标识使用。

---

## 事件

### 事件类型

```go
type EventType uint8

const (
	EventStateChanged EventType = iota // 状态迁移；终态时 Event.Err 为 *Error
	EventReconnecting                  // 断线重连开始
	EventReconnected                   // 重连成功，重新进入 StateLive
	EventWarning                       // 非致命告警（背压、保活注入失败等）
)
```

| 常量                  | 触发时机        | 说明                                                            |
| ------------------- | ----------- | ------------------------------------------------------------- |
| `EventStateChanged` | 每次状态迁移      | 终态时 `Event.Err` 非 nil；首次 `StateLive` 时 `Event.LiveInfo` 非 nil |
| `EventReconnecting` | 检测到断线且判定可重连 | 与 `EventReconnected` 成对出现                                     |
| `EventReconnected`  | 重连成功        | 此时 `Event.LiveInfo` 为 `nil`（房间未变）                             |
| `EventWarning`      | 出现非致命问题     | 队列拥塞时**可能被丢弃**，不可用于关键逻辑                                       |

### Event

```go
type Event struct {
	Type     EventType
	State    State
	Err      error
	LiveInfo *LiveInfo
	TaskID   string
	ConnID   uint64
	Detail   string
	At       time.Time
}
```

| 字段         | 类型          | 说明                                      |
| ---------- | ----------- | --------------------------------------- |
| `Type`     | `EventType` | 事件类型                                    |
| `State`    | `State`     | 仅 `EventStateChanged` 时有效               |
| `Err`      | `error`     | 终态原因或非致命告警（`*Error`），否则 `nil`           |
| `LiveInfo` | `*LiveInfo` | **仅首次进入 `StateLive` 时非 nil**；重连成功时为 nil |
| `TaskID`   | `string`    | 任务 ID                                   |
| `ConnID`   | `uint64`    | 当前连接序号，每次重连递增                           |
| `Detail`   | `string`    | 服务端补充信息或结束原因（已脱敏）                       |
| `At`       | `time.Time` | 事件产生时间                                  |

### EventHandler

```go
type EventHandler func(Event)
```

handler 在 SDK 的独立分发协程中执行，**不要在其中做长时间阻塞操作**。handler 内 panic 会被 recover，但不应依赖这一行为。

```go
session.On(avatarkit.EventStateChanged, func(e avatarkit.Event) {
	switch e.State {
	case avatarkit.StateLive:
		if e.LiveInfo != nil && e.LiveInfo.RTC != nil {
			deliverToApp(e.LiveInfo.RTC) // 托管 RTC：下发给 APP 端进房
		}
		// LiveInfo 为 nil 表示重连成功，房间未变，无需重新下发
	case avatarkit.StateEnded, avatarkit.StateFailed:
		log.Printf("session ended: %v taskID=%s", e.Err, e.TaskID)
	}
})

session.On(avatarkit.EventReconnecting, func(e avatarkit.Event) {
	log.Printf("reconnecting, connID=%d", e.ConnID)
})

session.On(avatarkit.EventWarning, func(e avatarkit.Event) {
	log.Printf("warning: %v", e.Err)
})
```

---

## 状态机

### State

`State` 是 SDK 本地的**连接生命周期状态**，只作为 `Event.State` 的载荷出现，SDK 不提供 `State()` 查询方法。

```go
type State uint8

const (
	StateIdle         State = iota // 任务已建（HTTP 成功），WebSocket 尚未建连
	StateStarting                  // WebSocket 建连中
	StateInitializing              // 已发初始化请求，等待回执
	StateLive                      // 会话就绪，可下发指令与音频
	StateEnding                    // 结束请求已受理
	StateEnded                     // 终态
	StateFailed                    // 终态
)
```


| 常量 | 说明 | 是否终态 |
|---|---|---|
| `StateIdle` | `CreateAvatarSession` 的返回状态。任务已建、尚未启动 | 否 |
| `StateStarting` | WebSocket 建连中（含重连） | 否 |
| `StateInitializing` | 已发初始化请求，等待回执 | 否 |
| `StateLive` | 会话就绪，可调用 `SendAudio` / `Action` / `Interrupt` / `ResetPose` | 否 |
| `StateEnding` | 删除已受理，SDK 正在等待服务端关闭 WebSocket 或本地进入终态 | 否 |
| `StateEnded` | 会话结束，未进入失败态；也可能由本地关闭产生 | 是 |
| `StateFailed` | 会话异常结束，例如服务端报告任务失败或重连耗尽 | 是 |

### 状态迁移

```text
[*] ──CreateAvatarSession──▶ Idle
                              │
              Start ──────────┼──────────────────▶ Starting
                              │                       │
                              │                  握手成功
                              │                       ▼
                              │                  Initializing
                              │                       │
                              │            初始化回执 on_live
                              │                       ▼
                              │                     Live ◀──┐
                              │                       │      │ 重连成功
                              │                  断线 │      │
                              │                       ▼      │
                              │                   Starting ──┘
                              │                       │
                              │              重连耗尽 ▼
                              └──Close──▶ [*]      Failed
```

| 迁移 | 触发条件 |
|---|---|
| `[*] → Idle` | `CreateAvatarSession` 成功 |
| `Idle → Starting` | 调用 `Start(ctx)` |
| `Starting → Initializing` | WebSocket 握手成功（101） |
| `Initializing → Live` | 初始化回执为 `on_live`，`Start` 返回 `nil`，事件携带 `LiveInfo` |
| `Initializing → Starting` | 初始化失败，SDK 丢弃此连接；符合重试条件时会新建连接 |
| `Starting / Initializing → Idle` | 首次启动失败且不再尝试，`Start` 返回错误 |
| `Live → Ending` | 成功的 `DeleteAck` 确认服务端已受理删除 |
| `Live → Ended` | 服务端正常结束任务，或 `Close` 改为本地清理 |
| `Live → Starting` | 断线重连（窗口内） |
| `Live → Failed` | 服务端报告任务失败 |
| `Starting / Initializing → Failed` | 重连次数耗尽或 25 秒窗口到期 |
| `Ending → Ended` | 服务端关闭 WebSocket，或 `Close` 停止等待并完成本地关闭 |
| `Idle → Ended` | `Close(ctx)` 在本地关闭会话 |

> 首次启动失败后的 `Idle` 是本地状态，不保证远端任务或票据仍有效。

### Status 与 State 不要混用

| 类型 | 含义 | 取值 |
|---|---|---|
| `Status` | 协议下发的**任务状态** | `on_live` / `ending` / `ended` / `failed` / `connecting` |
| `State` | SDK 本地的**连接生命周期状态** | `StateIdle` / `StateLive` / `StateEnded` … |

---

## 结果类型

### LiveInfo

会话初始化结果。**只经 `Event.LiveInfo` 下发，不是任何方法的返回值**。

```go
type LiveInfo struct {
	ExpireTime time.Time
	RTC        *HostedRtcInfo
}
```

| 字段 | 类型 | 说明 |
|---|---|---|
| `ExpireTime` | `time.Time` | 任务到期时间。零值表示不限时长 |
| `RTC` | `*HostedRtcInfo` | **托管 RTC 才有**；自有 RTC（传了 `RtcInfo`）时为 `nil` |

> `LiveInfo` 只在**首次** `StateLive` 事件上非空。重连成功后的 `StateLive` 事件里它为 `nil`——房间由服务端在首次初始化时分配，重连不会换房间，**不要重新下发进房信息**。

### HostedRtcInfo

APP 使用 `AppId`、`RoomId`、`UserId` 和 `Token` 加入托管 RTC 房间。`TokenExpireAt` 只表示过期时间，不是进房参数。

```go
type HostedRtcInfo struct {
	AppId         string
	RoomId        string
	UserId        string
	Token         string
	TokenExpireAt time.Time
}
```

| 字段 | 类型 | 说明 |
|---|---|---|
| `AppId` | `string` | RTC 应用 ID |
| `RoomId` | `string` | 房间 ID |
| `UserId` | `string` | APP 自己的进房用户 ID，不是虚拟人流的用户 ID |
| `Token` | `string` | 与 APP 的 `UserId` 匹配的进房 Token |
| `TokenExpireAt` | `time.Time` | Token 过期时间；服务端未下发时为零值 |

`HostedRtcInfo` 提供的是 APP 的进房凭证；自有 RTC 的 `RtcInfo` 指定的是房间和虚拟人的发布身份。APP 使用自己的凭证进房，再订阅 `Rtc.UserId` 下发布的虚拟人流。**不要记录 RTC Token。**

---

## 资源管理（ResManager）

`ResManager` 提供资源库资源的创建、查询与删除，创建过程异步处理，最终状态可调用 `DescribeResource` 轮询到 `Ready`。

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
| `ResourceStatus`      | `Processing` / `Ready` / `Fail` / `DELETED` | 资源状态原文，**区分大小写**，与 `State`（会话状态）不混用 |
| `ResourceRequestType` | `voice` / `avatar` / `file`                 | 资源类型                                               |
| `ResourceMediaType`   | `image` / `audio` / `video`                 | 媒体类型                                               |

### CreateAvatarResource

创建**实时虚拟人形象**资源，`imageURL` 为形象图片地址。

```go
func (m *ResManager) CreateAvatarResource(ctx context.Context, resourceName, imageURL string) (*ResourceResult, error)
```

示例代码

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
defer cancel()

client, err := avatarkit.NewClient(avatarkit.ClientOptions{
	SDKAppID:  1400000000,
	SecretKey: os.Getenv("TRTC_SDK_SECRET_KEY"),

	// 仅 ResManager（腾讯云 API 3.0）需要，与 SecretKey 不是同一凭证。
	TencentCloudSecretID:  os.Getenv("TENCENTCLOUD_SECRET_ID"),
	TencentCloudSecretKey: os.Getenv("TENCENTCLOUD_SECRET_KEY"),
})
if err != nil {
	return err
}
resMgr, err := client.GetResManager() // 云 API 密钥缺失时返回 CodeInvalidRequest，不发请求
if err != nil {
	return err
}

created, err := resMgr.CreateAvatarResource(
	ctx,
	"my-avatar-01", // 传 "" 则由服务端生成，须用 created.ResourceName 取回
	"https://example.com/avatar.png",
)
if err != nil {
	return err
}
_ = created.Status // 恒为 Processing：异步受理，不代表已可用

// 创建异步完成：轮询到 Ready 后才能用于 AvatarSpec.ResourceName。
// 处理失败 / 不存在时 DescribeResource 返回 CodeResourceNotFound。
for {
	info, err := resMgr.DescribeResource(ctx, created.ResourceName)
	if err != nil {
		return err
	}
	if info.Status == avatarkit.ResourceStatusReady {
		// 创建成功
		break
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(2 * time.Second):
	}
}
```

> `resourceName` 允许传 `""`：由服务端生成 16 位 base36 随机串；非空须匹配 `[A-Za-z0-9_-]{1,64}`。`imageURL` 必须是 `http(s)://`，≤2048 字符，端口只能 80/443，且不能是私有/回环/保留 IP 字面量（SSRF 防护；域名解析与公网可达性由服务端校验）。创建成功并查询到 `Ready` 后，`ResourceName` 可直接传给 `AvatarSpec.ResourceName`。

### CreateVoiceResource

创建**音色/声纹**资源。

```go
func (m *ResManager) CreateVoiceResource(ctx context.Context, resourceName, audioURL string, ttsModel TTSModel, language string) (*ResourceResult, error)
```

```go
type TTSModel int

const (
	TTSModelQwenOmni TTSModel = 0 // qwen_omni
	TTSModelDoubao   TTSModel = 1 // doubao
)
```

| 参数         | 类型         | 是否必填    | 说明                                                      |
| ---------- | ---------- | ------- | ------------------------------------------------------- |
| `ttsModel` | `TTSModel` | 是（可传零值） | `0` = `TTSModelQwenOmni` / `1` = `TTSModelDoubao`        |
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

创建**媒体文件**资源，可用于后续的转场、参考图等能力。

```go
func (m *ResManager) CreateFileResource(ctx context.Context, resourceName, mediaURL string, mediaType ResourceMediaType) (*ResourceResult, error)
```

| 参数          | 类型                  | 是否必填 | 说明                                                                |
| ----------- | ------------------- | ---- | ----------------------------------------------------------------- |
| `mediaType` | `ResourceMediaType` | 是    | `image` / `audio` / `video` 三选一；非法或零值 → `CodeInvalidRequest`，不发请求 |

```go
created, err := resMgr.CreateFileResource(
	ctx,
	"my-file-01",
	"https://example.com/file.mp4",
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
	// 可用于 CreateAvatarSession 等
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


#### 返回值与响应语义

| 字段      | 说明                                                                     |
| ------- | ---------------------------------------------------------------------- |
| `Total` | 该 `SdkAppId` 下资源总数；**不含 `DELETED`**，包含 `Processing` / `Ready` / `Fail` |
| `Items` | 当前页资源，按创建时间倒序，数量不超过 `limit`                        |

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

```go
del, err := resMgr.DeleteResource(ctx, "my-avatar-01")
if err != nil {
	return err
}
_ = del.Status // DELETED
```

## 错误处理

### Error

所有错误统一为 `*Error`，实现 `Unwrap()`，可用 `errors.As` / `errors.Is` 取用。

```go
type Error struct {
	Code        Code
	Phase       string
	Message     string
	Detail      string
	Retry       Disposition
	HTTPStatus  int
	CloseCode   int
	CloseReason string
	TaskID      string
	ConnID      uint64
	ReqID       string
}
```

| 字段 | 类型 | 说明 |
|---|---|---|
| `Code` | `Code` | 协议错误码，或 `sdk*` 前缀的 SDK 自定义码 |
| `Phase` | `string` | 失败阶段：`create` / `handshake` / `init` / `modify` / `delete` / `transport` / `keepalive`；`ResManager` 为 `createAvatarResource` / `createVoiceResource` / `createFileResource` / `describeResource` / `describeResourceList` / `deleteResource` |
| `Message` | `string` | 错误摘要 |
| `Detail` | `string` | 服务端补充信息（已脱敏） |
| `Retry` | `Disposition` | 处置建议，见 [Disposition](#disposition) |
| `HTTPStatus` | `int` | 仅握手错误有值 |
| `CloseCode` | `int` | 仅连接错误有值 |
| `CloseReason` | `string` | 仅连接错误有值 |
| `TaskID` | `string` | 相关任务 ID |
| `ConnID` | `uint64` | 相关连接序号 |
| `ReqID` | `string` | 相关请求 ID |

方法：

| 方法 | 签名 | 说明 |
|---|---|---|
| `Error` | `func (e *Error) Error() string` | 实现 `error` |
| `Unwrap` | `func (e *Error) Unwrap() error` | 返回底层原因 |
| `Temporary` | `func (e *Error) Temporary() bool` | `Retry != DispFatal` |

```go
var e *avatarkit.Error
if errors.As(err, &e) {
	log.Printf("code=%s phase=%s taskID=%s retry=%v detail=%s",
		e.Code, e.Phase, e.TaskID, e.Retry, e.Detail)

	switch e.Retry {
	case avatarkit.DispFatal:
		// 参数或权限问题，不要重试
	case avatarkit.DispRetry:
		// 同连接重试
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

**协议错误码**（服务端返回，`Payload.Error.Code`）：

| 常量 | 值 | 说明 |
|---|---|---|
| `CodeMissingParameter` | `MissingParameter` | 缺少必填参数 |
| `CodeInvalidParameter` | `InvalidParameter` | 参数非法 |
| `CodeOperationDenied` | `OperationDenied` | 操作被拒绝（常见于鉴权失败） |
| `CodeResourceNotFound` | `ResourceNotFound` | 资源不存在 |
| `CodeResourceUnavailable` | `ResourceUnavailable` | 资源不可用 |
| `CodeUnsupportedOperation` | `UnsupportedOperation` | 不支持的操作 |
| `CodeOperationFailed` | `OperationFailed` | 操作失败 |
| `CodeOperationTimeout` | `OperationTimeout` | 操作超时 |
| `CodeRequestLimitExceeded` | `RequestLimitExceeded` | 请求频率超限 |
| `CodeInternalError` | `InternalError` | 服务端内部错误 |
| `CodeInitTimeout` | `InitTimeout` | 初始化超时（初始化回执专属） |
| `CodeUpstreamUnavailable` | `UpstreamUnavailable` | 上游不可用（初始化回执专属） |
| `CodeSuperseded` | `Superseded` | 已被新连接取代（当前服务端不发送，保留） |
| `CodeInvalidRequest` | `sdkInvalidRequest` | 本地参数校验失败，请求未发出 |

> `CodeResourceNotFound` 在 `ResManager` 场景下同样表示「资源不存在、已删除，或处理失败不可用」，协议不区分三者。

**云 API 3.0 鉴权错误**（`ResManager` 可能返回）：如 `AuthFailure.SignatureFailure`、`AuthFailure.SignatureExpire`、`AuthFailure.SecretIdNotFound`、`AuthFailure.UnauthorizedOperation`。SDK **不改写** `Error.Code`，原样保留完整字符串，`Retry` 统一为 `DispFatal`。排查方向：检查 `TencentCloudSecretID` / `TencentCloudSecretKey` 是否配对、`X-TC-Version` / `X-TC-Region` 是否正确、服务器时钟偏差是否超过 5 分钟。这些码没有对应的 `Code` 常量，请用 `e.Code` 与字符串比较。

**SDK 自定义码**（`sdk` 前缀，本地判定，责任方一眼可辨）：

| 常量 | 值 | 说明 |
|---|---|---|
| `CodeNotLive` | `sdkNotLive` | 当前状态不允许该操作 |
| `CodeStarting` | `sdkStarting` | 已有启动或重连正在进行（`DispBackoff`） |
| `CodeBackpressure` | `sdkBackpressure` | 写队列满，本次音频未送出 |
| `CodeReconnecting` | `sdkReconnecting` | 正在重连，音频不接收 |
| `CodeConnIDStale` | `sdkConnIDStale` | 连接已被新连接取代 |
| `CodePongTimeout` | `sdkPongTimeout` | 心跳超时，连接已失效 |
| `CodeFrameTooLarge` | `sdkFrameTooLarge` | 单帧超 1 MiB |
| `CodeMalformedEnvelope` | `sdkMalformedEnvelope` | 收到无法解析的信令 |
| `CodeInvalidCommand` | `sdkInvalidCommand` | 控制指令构造非法 |
| `CodeTimeout` | `sdkTimeout` | 等待回执超时 |
| `CodeClosed` | `sdkClosed` | 会话已关闭 |
| `CodeSigSecretMissing` | `sdkSigSecretMissing` | 未配置 SDK 密钥 |
| `CodeSigGenerateFailed` | `sdkSigGenerateFailed` | 签名生成失败 |
| `CodeSigExpireInvalid` | `sdkSigExpireInvalid` | 签名有效期越界（超 30 天） |
| `CodeAuthRejected` | `sdkAuthRejected` | 服务端拒绝签名；重试无意义，应重建 `Client` |

### Disposition

错误的处置建议。SDK 为每个 `Code` 挂一个固定的处置策略。

```go
type Disposition uint8

const (
	DispFatal    Disposition = iota // 不该重试：参数或权限问题
	DispRetry                       // 同连接重试
	DispRecreate                    // 需重新 CreateAvatarSession
	DispBackoff                     // 退避后重试
)
```

| 常量 | 建议动作 | 典型 `Code` |
|---|---|---|
| `DispFatal` | 不要重试，修正参数或密钥 | `InvalidParameter`、`OperationDenied`、`CodeAuthRejected` |
| `DispRetry` | 在同一连接上重试 | `InitTimeout` |
| `DispRecreate` | 重新 `CreateAvatarSession` | `UpstreamUnavailable`、`ResourceNotFound` |
| `DispBackoff` | 退避后重试 | `RequestLimitExceeded`、`InternalError` |

> **`CodeAuthRejected` 没有本地自愈路径**：每次创建都用当前 `Client` 的密钥现签，用同一个 `Client` 重试只会得到同样无效的签名。正确做法是**用新密钥重建 `Client`**。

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

| 常量 | `String()` | HTTP 端点 | WebSocket 端点 |
|---|---|---|---|
| `RegionCN`（默认） | `"cn"` | `https://aieffect-cn-api.musiclibservice.com/` | `wss://aieffect-cn-api.musiclibservice.com/ws-conn/` |
| `RegionOverseas` | `"overseas"` | `https://aieffect-trtc-api.musiclibservice.com/` | `wss://aieffect-trtc-api.musiclibservice.com/ws-conn/` |

`ClientOptions.Region` **可选，零值即 `RegionCN`**：不设置等价于显式设置 `RegionCN`。传入上述两个常量之外的值（如 `Region(9)`）会令 `NewClient` 返回 error。

### 常量

| 常量 | 值 | 说明 |
|---|---|---|
| 音频采样格式 | 24 kHz / 单声道 / s16le | `SendAudio` 入参格式 |
| 音频分片大小 | 960 字节 | 20 ms，SDK 内部切分粒度，1 MiB 为单帧上限 |
| WebSocket 握手超时 | 5s | 协议硬约束 |
| 初始化等待上限 | 35s | 等待初始化回执 |
| `ResetPose` 等待上限 | 10s | 协议硬约束 |
| 控制指令等待上限 | 15s | `Action` / `Interrupt` |
| `Close` 等待上限 | 每阶段 10 秒 | 先等 `DeleteAck`；受理后另行等待 WebSocket 关闭或本地进入终态 |
| 单条消息写超时 | 3s | 协议硬约束 |
| `ResourceName` 规则 | `[A-Za-z0-9_-]{1,64}` | `ResManager` 创建方法：留空由服务端生成 16 位 base36 随机串 |
| 资源素材地址长度上限 | 2048 字符 | `CreateAvatarResource` / `CreateVoiceResource` / `CreateFileResource` 的 URL 参数；仅允许 `http(s)://`、端口 80/443，禁止私有/回环/保留 IP 字面量（SSRF 防护） |
| 音色语言长度上限 | 16 个字符 | `CreateVoiceResource` 的 `language` |
| `DescribeResourceList` 的 `limit` 默认 | 20 | 传 `0` 表示不传该字段；非零取值 `1`–`100` |
| `DescribeResourceList` 的 `offset` 上限 | 5000 | `0` 表示第一页 |

### 不可配置项

以下行为由 SDK 按固定值运行，**不开放配置**——它们是协议约束的直接推论，开放配置只会增加误用面：

| 项 | 固定值 | 说明 |
|---|---|---|
| 业务帧保活 | 20s 无上行即注入静音帧 | 协议上限 30s，留余量；静音是唯一无副作用的业务帧 |
| 重连 | 3 次 / 25s 窗口 / `[0, 500ms, 2s]` 退避 | 始终开启，不可关闭 |
| 首次启动重试 | 总共最多尝试两次，重试前等 1 秒 | 仅对握手 HTTP 502/503、可识别为误路由的 HTTP 200 或服务端 `InitTimeout` 生效 |
| 背压策略 | 阻塞至写超时 | 不提供丢帧模式 |
| 音频分片 | 960 字节 | 20 ms @ 24 kHz |
| 媒体模式 | 固定 `video` | 协议无第二种合法取值 |

---

## 约束与限制

### 并发安全

| 资源 | 说明 |
|---|---|
| `Client` | 无状态，可多 goroutine 并发调用 |
| `ResManager` | 无自身可变状态，方法可并发调用，无需加锁；不启动后台协程、不缓存结果 |
| `Session` | 方法可并发调用；`SendAudio` 的背压语义在并发下依然成立 |
| `On` 注册 | 可与事件投递并发；建议在 `Start` 之前注册完 |
| handler 执行 | 单协程串行，多个 handler 之间不并发 |

### 线程与阻塞

| 项 | 说明 |
|---|---|
| `SendAudio` | 背压时阻塞至写超时（3s）后返回错误 |
| `Close` | 可能分别等待 `DeleteAck` 和 WebSocket 关闭（每阶段最多 10 秒）；可用 `ctx` 缩短等待 |
| handler | 运行在 SDK 分发协程中，长时间阻塞会延迟后续事件投递 |

