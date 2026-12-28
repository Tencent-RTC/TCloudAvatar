简体中文 | [English](./README.en.md)

# AvatarKit 服务端 SDK（全链路版）

AvatarKit 是面向**后端开发者**的实时虚拟人 SDK，端到端版封装「实时虚拟人特效」协议，提供 Go 与 Node.js（TypeScript）两个语言版本。大模型对话、语音合成与形象渲染由服务端完成，业务后端通过 SDK 创建实时虚拟人会话、下发文本与控制指令，并接收托管 RTC 进房信息、状态变化等事件；音视频由服务端直接推流到 RTC，不经过业务后端。

## 目录

- [SDK 版本与集成指引](#sdk-版本与集成指引)
- [接入前准备](#接入前准备)
- [快速开始](#快速开始)
- [核心概念](#核心概念)
- [注意事项](#注意事项)

---

## SDK 版本与集成指引

| 语言      | 包名                                           | 运行环境        | 下载                                                                                                                                                                             | API 参考与集成指引                                                                           |
| ------- | -------------------------------------------- | ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------- |
| Go      | `github.com/Tencent-RTC/tcloud-avatarkit-go` | Go 1.23+    | [tcloud-avatarkit-go-latest.zip](https://mediacloud-76607.gzc.vod.tencent-cloud.com/cloudeffect/download/TCloudAvatar/latest/tcloud-avatarkit-go-latest.zip)                   | [avatarkit\_api\_reference\_go.md](./reference/avatarkit_api_reference_go.md)         |
| Node.js | `@tencent-rtc/avatarkit`                     | Node.js 18+ | [tencent-rtc-avatarkit-nodejs-latest.tgz](https://mediacloud-76607.gzc.vod.tencent-cloud.com/cloudeffect/download/TCloudAvatar/latest/tencent-rtc-avatarkit-nodejs-latest.tgz) | [avatarkit\_api\_reference\_nodejs.md](./reference/avatarkit_api_reference_nodejs.md) |

> 目前仅支持通过下载安装包的方式本地引入，暂不支持 `go get` / `npm install` 远程仓库安装。详细步骤见各语言的 API 参考文档中「包导入 / 安装与导入」一节。

```text
end-to-end/
├── README.md
└── reference/
    ├── avatarkit_api_reference_go.md         # Go SDK API 参考
    └── avatarkit_api_reference_nodejs.md     # Node.js SDK API 参考
```

---

## 接入前准备

1. 在 TRTC 控制台获取应用的 `SDKAppID` 与 `SDK 密钥`（控制台「应用管理 → 应用信息 → 应用概览 → SDK 密钥」）。
2. 确认服务部署区域：国内使用默认 `RegionCN` / `Region.CN`；**海外必须显式设置** `RegionOverseas` / `Region.Overseas`。
3. 准备形象与人设：`AvatarResourceName` / `avatarResourceName`（资源库资源，需提前创建至 `Ready`，推荐）或 `ImageUrl` / `imageUrl`（自定义图片，会触发同步内容审核），**二选一**；`Persona` / `persona` 必填（≤5000 个 UTF-8 字符）。
4. 准备语音模型与音色：`TTSConfig.Model` / `ttsConfig.model` 必填，`VoiceResourceName` / `VoiceId`（`voiceResourceName` / `voiceId`）**二选一**。`TTSModelDoubao` / `TTSModel.Doubao` 支持 `Speak` / `speak`，`TTSModelQwenOmni` / `TTSModel.QwenOmni` 支持 `Ask` / `ask`。
5. 如需任务信息查询或资源管理（`SessionManager` / `ResManager`），另备腾讯云 API 3.0 的 `TencentCloudSecretID` / `TencentCloudSecretKey`（`tencentCloudSecretId` / `tencentCloudSecretKey`），与 SDK 密钥**不是同一凭证**；仅创建会话时无需配置。
6. 密钥通过环境变量或密钥管理服务注入，不要硬编码。SDK 只做控制面 HTTP 封装，不处理音频/视频，无需准备 PCM 或编解码能力。

---

## 快速开始

### Go

```go
client, err := avatarkit.NewClient(avatarkit.ClientOptions{
	Region:    avatarkit.RegionCN,
	SDKAppID:  1400000000,
	SecretKey: os.Getenv("TRTC_SDK_SECRET_KEY"),
})
if err != nil {
	log.Fatal(err)
}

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
	log.Fatal(err)
}
defer session.Close(ctx)

// 创建后 SDK 已开始后台轮询，建议立即注册事件；注册后可用 State() / LiveInfo() 对齐当前状态
session.On(avatarkit.EventStateChanged, func(e avatarkit.Event) {
	if e.State == avatarkit.StateLive && e.LiveInfo != nil && e.LiveInfo.RTC != nil {
		deliverToApp(e.LiveInfo.RTC) // 托管 RTC 进房凭证下发给 APP
	}
})

waitCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
defer cancel()
if _, err := session.WaitLive(waitCtx); err != nil { // 阻塞等待开播，无注册竞态
	log.Fatal(err)
}

_ = session.Speak(ctx, "欢迎体验实时虚拟人演示") // 播报文本（TTSModelDoubao）
_ = session.Action(ctx, "挥手")                  // 让实时虚拟人做动作
```

完整说明见 [Go SDK API 参考](./reference/avatarkit_api_reference_go.md)。

### Node.js

```ts
import { createClient, EventType, Region, State, TTSModel } from '@tencent-rtc/avatarkit';

const client = createClient({
  region: Region.CN,
  sdkAppId: 1400000000,
  secretKey: process.env.TRTC_SDK_SECRET_KEY!,
});

const session = await client.createAvatarSession({
  avatar: { persona: '你是一位实时虚拟人助手', avatarResourceName: 'res_avatar_001' },
  ttsConfig: { model: TTSModel.Doubao, voiceResourceName: 'res_voice_001' },
});

// 创建后 SDK 已开始后台轮询，建议立即注册事件；注册后可用 session.state / session.liveInfo 对齐状态
session.on(EventType.StateChanged, (e) => {
  if (e.state === State.Live && e.liveInfo?.rtc) {
    deliverToApp(e.liveInfo.rtc); // 托管 RTC 进房凭证下发给 APP
  }
});

try {
  await session.waitLive(AbortSignal.timeout(90_000)); // 等待开播，无注册竞态
  await session.speak('欢迎体验实时虚拟人演示');          // 播报文本（TTSModel.Doubao）
  await session.action('挥手');                         // 让实时虚拟人做动作
} finally {
  await session.close(AbortSignal.timeout(12_000));
}
```

完整说明见 [Node.js SDK API 参考](./reference/avatarkit_api_reference_nodejs.md)。

---

## 核心概念

### 会话方法

`CreateAvatarSession` / `createAvatarSession` 返回时任务已创建，服务端异步建流；控制指令仅在 `StateLive` / `State.Live` 可用，其它状态在本地直接返回错误且不发请求。`nil` / resolve 仅代表服务端已受理，不代表指令执行完成。

| 能力            | Go                                                | Node.js                                         | 语义                                    |
| ------------- | ------------------------------------------------- | ----------------------------------------------- | ------------------------------------- |
| 等待开播 / 读取进房信息 | `WaitLive(ctx)`、`State()`、`LiveInfo()`、`TaskID()` | `waitLive(signal?)`、`state`、`liveInfo`、`taskId` | 本地只读或阻塞等待，不主动查询服务端；`WaitLive` 无事件注册竞态 |
| 播报文本          | `Speak(ctx, text)`                                | `speak(text)`                                   | 不经过大模型；仅 `TTSModelDoubao`；禁止自动重试      |
| 大模型问答         | `Ask(ctx, text, withAction)`                      | `ask(text, withAction)`                         | 仅 `TTSModelQwenOmni`；回复必然产出语音；禁止自动重试  |
| 动作            | `Action(ctx, text)`                               | `action(text)`                                  | 动作的自然语言描述，不经过大模型；两种模型均支持；禁止自动重试       |
| 打断            | `Interrupt(ctx)`                                  | `interrupt()`                                   | 仅保证已受理，不保证输出已停止                       |
| 复位姿态          | `ResetPose(ctx)`                                  | `resetPose()`                                   | 仅保证已受理                                |
| 热更新 / 参考图     | `Update(ctx, opts)`                               | `update(opts)`                                  | 人设/音色/大模型参数、应用参考图、清除参考图三组互斥，须分别下发     |
| 转场切换          | `Transition(ctx, opts)`                           | `transition(opts)`                              | 一次性可见效果，不建议自动重试                       |
| 关闭会话          | `Close(ctx)`                                      | `close(signal?)`                                | 幂等；停止内部轮询/保活，失败时需重试                   |
| 注册事件          | `On(event, handler)`                              | `on(event, handler)`                            | 建议创建会话后立即注册                           |

### 会话状态

`Connecting → Live → Ended`，异常终止为 `Failed`（Go：`StateConnecting` / `StateLive` / `StateEnded` / `StateFailed`；Node.js：`State.Connecting` / `State.Live` / `State.Ended` / `State.Failed`）。

- `Connecting` 为创建后的初始状态，SDK 每 2s 轮询建流状态；首次进入 `Live` 时携带进房信息。
- 建流失败或 90s 轮询超时进入 `Failed`；`Live` 阶段保活连续 3 次非 `ResourceNotFound` 失败也进入 `Failed`。
- `Ended` / `Failed` 为终态，不再迁移；与服务端任务 `Status`、资源 `ResourceStatus` 不要混用。
- 状态、任务 ID、进房信息可通过事件获取，也可用 `State()` / `LiveInfo()` / `TaskID()`（`state` / `liveInfo` / `taskId`）本地只读查询；会话侧不暴露主动查询 `DescribeAvatarEffect` 的方法，任务信息只读查询由 `SessionManager` 提供（需配置腾讯云 API 密钥）。

### 事件

| 事件                                                  | 说明                                                         |
| --------------------------------------------------- | ---------------------------------------------------------- |
| 状态迁移 `EventStateChanged` / `EventType.StateChanged` | 首次进入 `Live` 时携带 `LiveInfo`（托管 RTC 进房凭证）；终态时携带错误原因，终态事件永不丢弃 |
| 告警 `EventWarning` / `EventType.Warning`             | 建流轮询/保活瞬时失败、限频退避等非致命问题；队列拥塞时可能被丢弃，不可用于关键逻辑                 |

> 协议里没有「连接」，因此没有重连相关事件。handler 串行执行，不要在其中做长时间阻塞操作。

### RTC 模式

本协议**恒为托管 RTC，不支持自有 RTC**：`LiveInfo.RTC` / `liveInfo.rtc` 永远有值，`SessionOptions` 不提供 `Rtc` / `rtc` 字段，`Recording` / `recording` 始终有效。

| 项        | 说明                                                                                                      |
| -------- | ------------------------------------------------------------------------------------------------------- |
| 进房凭证     | 服务端分配，首次进入 `Live` 时经事件下发，也可由 `LiveInfo()` / `liveInfo` 读取；业务后端转交 APP 端                                  |
| APP 进房参数 | `AppId` / `RoomId` / `UserId` / `Token`（`appId` / `roomId` / `userId` / `token`）；`TokenExpireAt` 只是过期时间 |
| 媒体面      | 实时虚拟人音视频由服务端直接推送到 RTC 房间，APP 端订阅播放，不经过业务后端                                                              |

> `SessionOptions.UserID` / `userId` 是**业务侧用户标识**（用于签发 `UserSig`），与 RTC 的 `UserId`（APP 客户端进房身份）不要混用。

### 错误处理

所有错误统一为 SDK 自定义错误类型（Go：`*avatarkit.Error`，可用 `errors.As`；Node.js：`AvatarKitError`），携带 `Code` / `Phase` / `TaskID` / `Retry` 等字段（`code` / `phase` / `taskId` / `retry`）；`Retry` 为 `Disposition` 处置建议。SDK 本地判定错误使用 `sdk*` 前缀的自定义码，如 `CodePollTimeout` / `Code.PollTimeout`、`CodeKeepAliveFailed` / `Code.KeepAliveFailed`。

| 处置建议       | 含义                |
| ---------- | ----------------- |
| `Fatal`    | 参数、权限或本地校验问题，不要重试 |
| `Retry`    | 原参数重试             |
| `Recreate` | 重新创建会话            |
| `Backoff`  | 退避后重试             |

> HTTP 恒返回 200，成败只看响应体里的 `Error` 字段，SDK 已完成解包；服务端拒绝签名（`UnauthorizedOperation`）为 `Fatal`，需用新密钥重建 `Client`。

### 内置行为（不可配置）

| 项          | 行为                                                                                       |
| ---------- | ---------------------------------------------------------------------------------------- |
| 建流轮询       | `Connecting` 阶段每 2s 一次，由 SDK 内部 supervisor 自动执行                                          |
| 保活         | `Live` 阶段每 5s 一次，业务后端无需、也不能手动调用                                                          |
| 建流轮询超时上限   | 90s 未开播 → `CodePollTimeout` / `Code.PollTimeout`，终结为 `Failed`                            |
| 保活连续失败升级阈值 | 3 次非 `ResourceNotFound` 失败 → `CodeKeepAliveFailed` / `Code.KeepAliveFailed`，终结为 `Failed` |

> 创建会话默认不重试（创建的是计费任务）；如需开启，可配置 `CreateRetryMaxAttempts` / `createRetryMaxAttempts`，重试会复用同一 `RequestID` / `requestId`。

---

## 注意事项

- **用户鉴权由接入方负责**：SDK 只负责「用密钥签名」。请在创建会话前完成自己的用户鉴权，并确认调用者有权使用所请求的用户身份与资源，避免把签名能力暴露给未鉴权的调用者。
- **密钥安全**：`SecretKey` 与 `TencentCloudSecretKey` 是两组不同的秘密。密钥、`UserSig`、TC3 `Authorization`、进房 `Token` 及包含它们的完整连接 URL，均不得写入日志、错误消息、指标或链路追踪；`ClientOptions` 打印时恒为 `[redacted]`（Node.js 请使用 `describeClientOptions`）。
- **海外区域**：忘记设置 `Overseas` 时，SDK 会静默使用国内域名，表现为「能创建但连不上」或鉴权失败，而不会在创建客户端时报错。
- **事件注册时机**：创建返回后 SDK 已开始后台轮询，注册较晚可能错过首次状态迁移；用 `WaitLive` / `waitLive` 无竞态等待开播，或注册事件后调用 `State()` / `LiveInfo()`（`state` / `liveInfo`）对齐当前状态。
- **事件回调不要阻塞**：Go 的 handler 在独立 dispatcher 协程串行调用，Node.js 在事件队列中同步串行执行；长时间阻塞会延迟后续事件投递。
- **指令重试语义**：`Speak` / `Action` / `Ask` **禁止自动重试**（等于重复播报、重复动作、重复问答），`Transition` 不建议自动重试；`ResetPose` / `Interrupt` / `Update` / `Close` 幂等，可安全重试。
- **会话收尾**：退出前请调用关闭会话方法，并建议传入带超时的 `ctx` / `AbortSignal`（如 12s）。`Close` 失败时远端任务可能仍在运行并继续计费，遇到非 `ResourceNotFound` 错误请重试 `Close`。
- **优先使用资源库资源**：`ImageUrl` 会触发服务端同步内容审核，延迟明显更大，审核不可用或不通过可能导致请求/任务失败；`ResourceName` 需提前创建至 `Ready`，生效延迟更低。若 `ImageUrl` 来自用户输入，须校验来源可信，避免被用于访问内网地址。
