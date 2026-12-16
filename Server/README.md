简体中文 | [English](./README.en.md)

# AvatarKit 服务端 SDK

AvatarKit 是面向**后端开发者**的实时虚拟人 SDK，封装「实时虚拟人组件」协议，提供 Go 与 Node.js（TypeScript）两个语言版本。后端开发者通过 SDK 创建实时虚拟人会话、上行音频、下发动作与控制指令，并接收进房信息、状态变化等事件。

## 目录

- [SDK 版本与集成指引](#sdk-版本与集成指引)
- [接入前准备](#接入前准备)
- [快速开始](#快速开始)
- [核心概念](#核心概念)
- [注意事项](#注意事项)

---

## SDK 版本与集成指引

| 语言 | 包名 | 运行环境 | 下载 | API 参考与集成指引 |
| --- | --- | --- | --- | --- |
| Go | `github.com/Tencent-RTC/tcloud-avatarkit-lite-go` | Go 1.21+ | [tcloud-avatarkit-lite-go-latest.zip](https://mediacloud-76607.gzc.vod.tencent-cloud.com/cloudeffect/download/TCloudAvatar/latest/tcloud-avatarkit-lite-go-latest.zip) | [avatarkit_api_reference_go.md](./reference/avatarkit_api_reference_go.md) |
| Node.js | `@tencent-rtc/avatarkit` | Node.js 18+ | [tencent-rtc-avatarkit-nodejs-lastest.tgz](https://mediacloud-76607.gzc.vod.tencent-cloud.com/cloudeffect/download/TCloudAvatar/latest/tencent-rtc-avatarkit-nodejs-lastest.tgz) | [avatarkit_api_reference_nodejs.md](./reference/avatarkit_api_reference_nodejs.md) |

> 目前仅支持通过下载安装包的方式本地引入，暂不支持 `go get` / `npm install` 远程仓库安装。详细步骤见各语言的 API 参考文档中「包导入 / 安装与导入」一节。

```text
Server/
├── README.md
├── tcloud-avatarkit-lite-go/               # Go SDK 源码
├── tcloud-avatarkit-lite-js/               # Node.js SDK 源码
└── reference/
    ├── avatarkit_api_reference_go.md       # Go SDK API 参考
    └── avatarkit_api_reference_nodejs.md   # Node.js SDK API 参考
```

---

## 接入前准备

1. 在 TRTC 控制台获取应用的 `SDKAppID` 与 `SDK 密钥`（控制台「应用管理 → 应用信息 → 应用概览 → SDK 密钥」）。
2. 确认服务部署区域：国内使用默认 `RegionCN` / `Region.CN`；**海外必须显式设置** `RegionOverseas` / `Region.Overseas`。
3. 准备实时虚拟人形象：使用公共形象资源 ID（`ResourceId` / `resourceId`）或自定义图片地址（`ImageUrl` / `imageUrl`），**二选一**。
4. 准备音频：SDK 仅接受原始 PCM，格式为 **24 kHz / 单声道 / s16le**，不提供重采样与编码。
5. 密钥通过环境变量或密钥管理服务注入，不要硬编码。

---

## 快速开始

### Go

```go
client, err := avatarkit.NewClient(avatarkit.ClientOptions{
	Region:    avatarkit.RegionCN,
	SDKAppID:  140000000,
	SecretKey: os.Getenv("TRTC_SDK_SECRET_KEY"),
})
if err != nil {
	log.Fatal(err)
}

session, err := client.CreateAvatarSession(ctx, avatarkit.SessionOptions{
	Avatar: avatarkit.AvatarSpec{Persona: "你是一位实时虚拟人助手", ResourceId: "res_001"},
})
if err != nil {
	log.Fatal(err)
}

// 必须在 Start 之前注册事件
session.On(avatarkit.EventStateChanged, func(e avatarkit.Event) {
	if e.State == avatarkit.StateLive && e.LiveInfo != nil && e.LiveInfo.RTC != nil {
		deliverToApp(e.LiveInfo.RTC) // 下发给 APP 端进房
	}
})

if err := session.Start(ctx); err != nil {
	log.Fatal(err)
}
defer session.Close(ctx)

_ = session.SendAudio(pcmChunk)  // 上行原始 PCM
_ = session.Action(ctx, "挥手")   // 让实时虚拟人做动作
```

完整说明见 [Go SDK API 参考](./reference/avatarkit_api_reference_go.md)。

### Node.js

```ts
import { createClient, EventType, Region, State } from '@tencent-rtc/avatarkit';

const client = createClient({
  region: Region.CN,
  sdkAppId: 1400000000,
  secretKey: process.env.TRTC_SDK_SECRET_KEY!,
});

const session = await client.createAvatarSession({
  avatar: { persona: '你是一位实时虚拟人助手', resourceId: 'res_001' },
});

// 必须在 start() 之前注册事件
session.on(EventType.StateChanged, (e) => {
  if (e.state === State.Live && e.liveInfo?.rtc) {
    deliverToApp(e.liveInfo.rtc); // 下发给 APP 端进房
  }
});

try {
  await session.start();
  await session.sendAudio(pcmChunk); // 上行原始 PCM
  await session.action('挥手');       // 让实时虚拟人做动作
} finally {
  await session.close();
}
```

完整说明见 [Node.js SDK API 参考](./reference/avatarkit_api_reference_nodejs.md)。

---

## 核心概念

### 会话方法

| 能力 | Go | Node.js | 语义 |
| --- | --- | --- | --- |
| 上行音频 | `SendAudio(p)` | `sendAudio(p)` | 原始 PCM；背压时阻塞至写超时（3s）后报错，不会静默丢帧 |
| 动作 | `Action(ctx, text)` | `action(text)` | 仅保证已受理，不保证动作完成 |
| 打断 | `Interrupt(ctx)` | `interrupt()` | 仅保证已受理，不保证输出已停止 |
| 复位姿态 | `ResetPose(ctx)` | `resetPose()` | 等待执行完成（最长 10s） |
| 关闭会话 | `Close(ctx)` | `close()` | 幂等；按当前状态自动选择优雅结束或本地关闭 |
| 注册事件 | `On(event, handler)` | `on(event, handler)` | 建议在启动会话前注册 |

### 会话状态

`Idle → Starting → Initializing → Live → Ending → Ended`，异常终止为 `Failed`。

- 首次启动失败会回到 `Idle`，任务仍有效，可再次启动或关闭放弃。
- 仅「曾经 `Live` 且重连耗尽」才会进入 `Failed`。
- 状态、任务 ID、连接 ID 只通过事件推送，SDK 不提供查询方法。

### 事件

| 事件 | 说明 |
| --- | --- |
| 状态迁移 | 首次进入 `Live` 时携带 `LiveInfo`（托管 RTC 的进房凭证）；终态时携带错误原因 |
| 重连中 / 重连成功 | 成对出现；重连成功时 `LiveInfo` 为空，房间不变，无需重新下发进房信息 |
| 告警 | 非致命问题，可能被丢弃，不可用于关键逻辑 |

### RTC 模式

| 模式 | 触发方式 | 进房信息 |
| --- | --- | --- |
| 托管 RTC | 不传 RTC 参数 | 服务端分配，经事件中的 `LiveInfo.RTC` 下发，由后端转交 APP 端 |
| 自有 RTC | 传入 `RtcInfo`（`RoomId` + `UserId`） | 由接入方自行提供；`AppId` 与 `Token` 由 SDK 自动填充 |

> `SessionOptions` 中的用户 ID 是**后端身份**（用于鉴权签名），与 RTC 的 `UserId`（实时虚拟人画面流身份）不要混用。

### 错误处理

所有错误统一为 SDK 自定义错误类型（Go：`*avatarkit.Error`；Node.js：`AvatarKitError`），携带 `Code`、`Phase`、`TaskID`、`Retry`（处置建议）等字段。

| 处置建议 | 含义 |
| --- | --- |
| `Fatal` | 参数或权限问题，不要重试 |
| `Retry` | 在同一连接上重试 |
| `Recreate` | 重新创建会话 |
| `Backoff` | 退避后重试 |

> 服务端拒绝签名（`AuthRejected`）重试无意义，需用新密钥重建 `Client`。

### 内置行为（不可配置）

| 项 | 行为 |
| --- | --- |
| 业务帧保活 | 20s 无上行自动注入静音帧 |
| 断线重连 | 3 次 / 25s 窗口 / 退避 `[0, 500ms, 2s]`，始终开启 |
| 首次建连重试 | 2 次 / 退避 `[0, 1s]`，仅对 502 / 503 / 初始化超时生效 |
| 音频分片 | 按 960 字节（20 ms）切分，单次写入上限 1 MiB |

---

## 注意事项

- **用户鉴权由接入方负责**：SDK 只负责「用密钥签名」。请在创建会话前完成自己的用户鉴权，避免把签名能力暴露给未鉴权的调用者。
- **密钥安全**：`SecretKey` 是唯一需要保管的秘密。密钥、`UserSig`、会话票据、进房 `Token` 及包含它们的完整连接 URL，均不得写入日志、错误消息、指标或链路追踪。
- **海外区域**：忘记设置 `Overseas` 时，SDK 会静默使用国内域名，表现为「能启动但连不上」或鉴权失败，而不会在创建客户端时报错。
- **事件注册时机**：务必在启动会话之前注册事件，否则会漏掉首次状态迁移与进房信息。
- **事件回调不要阻塞**：回调运行在 SDK 内部分发通道中，长时间阻塞会延迟后续事件投递。
- **会话收尾**：退出前请调用关闭会话方法，并建议传入带超时的 `ctx` / `AbortSignal`（如 12s）。关闭返回不代表服务端任务已停止，终态以终态事件为准。
