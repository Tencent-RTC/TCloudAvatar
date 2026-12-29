# AvatarKit Node.js SDK API 参考

> 本文档面向**业务后端接入方**，完整列出 `@tencent-rtc/avatarkit` 的导出类型、函数与方法。  

## 目录

- [概览](#概览)
- [快速开始](#快速开始)
- [Client](#client)
- [创建会话](#创建会话)
- [Session 方法](#session-方法)
- [事件与状态](#事件与状态)
- [结果类型](#结果类型)
- [资源管理（ResManager）](#资源管理resmanager)
- [错误处理](#错误处理)
- [其他导出](#其他导出)
- [约束与限制](#约束与限制)

---

## 概览

AvatarKit 是面向业务后端的 Node.js / TypeScript SDK，封装「实时虚拟人组件」协议。协议本身分为两段：

1. **HTTP**：创建任务，拿到 `taskId` 与 WebSocket 会话票据；
2. **WebSocket**：建立长连接，双向传输信令并上行发送 PCM 音频。虚拟人生成的音视频通过 RTC 下行。

SDK 对应提供两步显式调用：

| 步骤     | API                                      | 产生什么                         | 
| ------ | ---------------------------------------- | ---------------------------- |
| ① 创建任务 | `await client.createAvatarSession(opts)` | 一个**会话任务**（服务端 `connecting`） |
| ② 启动会话 | `await session.start()`                  | 一条 **WebSocket 长连接**         | 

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
- **进房信息**：托管 RTC 下，业务后端将 `liveInfo.rtc` 中的客户端进房凭证交给 APP。自有 RTC 下，APP 使用自己的凭证进房；`SessionOptions.rtc` 配置的是虚拟人发布端，不是 APP 的身份。
- **管理面**（业务后端 ⇄ 腾讯云 API 3.0）：`client.getResManager()` 返回 `ResManager`，提供资源库资源（实时虚拟人形象 / 音色 / 媒体文件）的创建、查询与删除，见 [资源管理（ResManager）](#资源管理resmanager)。该门面与创建会话走不同的鉴权与域名，需额外配置一组腾讯云 API 密钥。
- **资源引用**：`AvatarSpec.resourceName` 是资源库中的数字人资源名；可用 `ResManager` 的 `createAvatarResource` 创建、查询到 `Ready` 后传入。

#### 时序图

```mermaid
sequenceDiagram
    autonumber
    participant APP as APP 客户端
    participant BE as 业务后端 (AvatarKit SDK)
    participant AV as Avatar 后端服务
    participant RTC as RTC

    BE->>AV: HTTP createAvatarSession(avatar / resolution / rtc?)
    AV-->>BE: taskId + WebSocket 会话票据（State.Idle）
    Note over BE,AV: 需在 30 秒内调用 start，否则任务自动关闭

    BE->>AV: session.start（WebSocket 握手 + 初始化）
    AV-->>BE: 初始化回执（State.Live）
    Note over BE: EventType.StateChanged 携带 liveInfo<br/>托管 RTC：含 HostedRtcInfo<br/>自有 RTC：rtc 为 undefined

    alt 托管 RTC
        BE->>APP: 下发 APP 进房凭证（appId / roomId / userId / token）
        APP->>RTC: 使用托管凭证进房并订阅虚拟人流
    else 自有 RTC
        APP->>RTC: 使用自己的凭证进房并订阅 rtc.userId 下发布的虚拟人流
    end
    AV->>RTC: 实时虚拟人音视频流推送到房间
    RTC-->>APP: 播放实时虚拟人画面与声音

    loop 会话期间
        BE->>AV: sendAudio（24kHz / 单声道 / s16le PCM）
        BE->>AV: action / interrupt / resetPose（按需）
        AV->>RTC: 持续推送驱动后的音视频
        RTC-->>APP: 下行播放
    end

    BE->>AV: session.close 发送 Delete（连接可用时）
    AV-->>BE: DeleteAck（删除已受理）
    Note over BE,AV: SDK 等待 WebSocket 断开，或完成本地关闭；收到回执不代表已经停止推流
```

#### 托管 RTC 与自有 RTC

| 对比项         | 托管 RTC                   | 自有 RTC               |
| ----------- | -------------------------------------- | -------------------------------------------- |
| 房间由谁创建      | Avatar 后端服务分配                          | 你指定 `roomId` / `userId`，实时虚拟人进入你的房间           |
| 进房信息来源      | `EventType.StateChanged` 中的 `liveInfo.rtc`   | 你自己持有；`liveInfo.rtc` 为 `undefined`                 |
| APP 客户端如何进房 | 使用 `HostedRtcInfo` 的 `appId`、`roomId`、`userId` 和 `token` | 使用自己的 RTC 凭证进房，并订阅 `rtc.userId` 下发布的虚拟人流 |

### 安装与导入

**方式一：从本地 tgz 包安装（[下载地址](https://mediacloud-76607.gzc.vod.tencent-cloud.com/cloudeffect/download/TCloudAvatar/latest/tcloud-avatarkit-lite-nodejs-latest.tgz)）**

```bash

# 使用本地路径安装
npm install /path/to/tcloud-avatarkit-lite-nodejs-<version>.tgz

# 或使用 URL 安装（包托管在内网制品库 / 文件服务时）
npm install https://mediacloud-76607.gzc.vod.tencent-cloud.com/cloudeffect/download/TCloudAvatar/latest/tcloud-avatarkit-lite-nodejs-latest.tgz
```

- 安装后 `package.json` 的 `dependencies` 中会记录为 `file:` 路径或 URL，运行期依赖 `ws`、`tls-sig-api-v2` 会自动安装（需要可用的 npm 源）。
- 升级时使用新版本的 tgz 重新执行 `npm install <新包路径>` 即可。
- 使用 pnpm / yarn 同理：`pnpm add /path/to/xxx.tgz`、`yarn add file:/path/to/xxx.tgz`。

**方式二（暂不支持）：从 npm 仓库安装**

```bash
npm install @tencent-rtc/avatarkit
```

导入方式与 npm 安装完全一致：

```ts
// TypeScript / ESM 风格
import {
  createClient, Region, EventType, State, AvatarKitError, Code,
  ResourceStatus, ResourceMediaType, TTSModel,
} from '@tencent-rtc/avatarkit';

// CommonJS
const { createClient, Region, EventType, State, ResourceStatus } = require('@tencent-rtc/avatarkit');
```

产物为 CommonJS（`dist/index.js`），并附带类型声明（`dist/index.d.ts`），TypeScript 项目无需额外安装类型包。

### 依赖与运行环境

| 项       | 说明                                                  |
| ------- | --------------------------------------------------- |
| Node.js | 18.0.0 及以上（依赖原生 `AbortController` / `AbortSignal`）   |
| 运行期依赖   | `ws`（WebSocket）、`tls-sig-api-v2`（腾讯云官方 UserSig 签发实现）；`ResManager` 的 `TC3-HMAC-SHA256` 签名只用 Node 内置 `crypto` / `https`，不引入腾讯云官方 SDK |
| 原生模块    | 不需要                                                 |
| 音频编码    | 不提供。SDK 只接受原始 PCM 字节（`Uint8Array` / `Buffer`）       |

### 通用约定

| 约定    | 说明                                                                   |
| ----- | -------------------------------------------------------------------- |
| 异步    | 除 `createClient`、`getResManager` 与 `on` 外，所有方法均返回 `Promise`                           |
| 失败    | 统一抛出 / reject `AvatarKitError`，见 [错误处理](#错误处理)                       |
| 取消与超时 | 方法可选接收 `AbortSignal`（如 `AbortSignal.timeout(ms)`），用于取消等待或收紧超时上限；`ResManager` 的六个方法同样支持 |
| 时长单位  | 所有时长配置均为**毫秒**（`userSigExpireMs`、`requestTimeoutMs`、`createRetryBackoffMs`） |
| 时间类型  | 时间点均为 `Date`；无值时为 `undefined`                                       |

---

## 快速开始

```ts
import { createClient, EventType, Region, State } from '@tencent-rtc/avatarkit';

async function main() {
  // ① 启动期：配置一个应用（sdkAppId + 该应用的 SDK 密钥），配置错误在此同步抛出
  const client = createClient({
    region: Region.CN, // 海外必须显式设置 Region.Overseas
    sdkAppId: 1400000000,
    secretKey: process.env.TRTC_SDK_SECRET_KEY!,

    // 以下两个字段从腾讯云控制台获取，仅供 getResManager 使用（腾讯云 API 3.0）。
    // 不调用 getResManager 时全部可不填，不影响本示例。
    tencentCloudSecretId: process.env.TENCENTCLOUD_SECRET_ID,
    tencentCloudSecretKey: process.env.TENCENTCLOUD_SECRET_KEY,
  });

  // ② 创建任务：返回 State.Idle 的 Session
  const session = await client.createAvatarSession({
    avatar: { persona: '你是一位实时虚拟人助手', imageUrl: 'https://example.com/avatar.png' }, // resourceName 与 imageUrl 二选一
  });

  // ③ 注册事件：必须在 start() 之前，否则会漏掉首次状态迁移与进房信息
  session.on(EventType.StateChanged, (e) => {
    if (e.state === State.Live && e.liveInfo?.rtc) {
      deliverToApp(e.liveInfo.rtc); // 托管 RTC：下发给 APP 端进房
    }
    if (e.state === State.Ended || e.state === State.Failed) {
      console.log('session ended:', e.err?.message);
    }
  });

  try {
    // ④ 启动会话：建 WebSocket 连接并完成初始化
    await session.start();

    // ⑤ 交互
    await session.sendAudio(pcmChunk); // 上行原始 PCM（24kHz / 单声道 / s16le）
    await session.action('挥手');       // 让实时虚拟人做动作
  } finally {
    // ⑥ 结束会话（幂等，任何状态下都可安全调用）
    await session.close();
  }
}
```

---

## Client

### createClient

创建 SDK 客户端。**这是唯一会因配置错误抛出异常的地方**，配置缺失在启动期即暴露。`Client` 无状态、可在多个并发请求间共享、可长期复用；一个 `Client` 对应一个 TRTC 应用（一个 `sdkAppId` + 一把密钥）；若使用 `ResManager`，再配一组腾讯云 API 密钥。

```ts
function createClient(opts: ClientOptions): Client;
// 等价于
Client.create(opts: ClientOptions): Client;
```

#### 失败条件

| 条件                                                   | 抛出                                              |
| ---------------------------------------------------- | ----------------------------------------------- |
| `sdkAppId` 缺失或为 `0`                                  | 普通 `Error`                                      |
| `secretKey` 缺失或为空字符串                                 | `AvatarKitError{ code: Code.SigSecretMissing }` |
| `userSigExpireMs` 小于 `0` 或大于 30 天（`2592000000`）     | `AvatarKitError{ code: Code.SigExpireInvalid }` |
| `region` 为未知枚举值（不是 `Region.CN` / `Region.Overseas`） | 普通 `Error`                                      |
| `requestTimeoutMs` 小于 `0`                            | 不抛出，使用默认值并通过 `logger.warn` 记录                   |

```ts
const client = createClient({
  sdkAppId: Number(process.env.TRTC_SDK_APP_ID),
  secretKey: process.env.TRTC_SDK_SECRET_KEY!,
}); // region 省略即 Region.CN
```

### ClientOptions

```ts
interface ClientOptions {
  region?: Region;
  sdkAppId: number;
  secretKey: string;
  userSigExpireMs?: number;
  requestTimeoutMs?: number;
  httpAgent?: https.Agent;

  // 以下两个字段仅供 getResManager 使用（腾讯云 API 3.0）。
  // 不调用 getResManager 时可不填。
  tencentCloudSecretId?: string;
  tencentCloudSecretKey?: string;

  createRetryMaxAttempts?: number;
  createRetryBackoffMs?: number[];
  logger?: Logger;
}
```

`createClient` 的参数。**除 `sdkAppId`、`secretKey` 外，其余字段缺省表示「使用默认值」**；`tencentCloudSecretId` / `tencentCloudSecretKey` 缺省表示「不启用腾讯云 API 3.0 管理面」。

| 字段                       | 类型            | 是否必填 | 说明                                                                             |
| ------------------------ | ------------- | ---- | ------------------------------------------------------------------------------ |
| `region`                 | `Region`      | 否    | 服务部署区域，默认 `Region.CN`；海外须设为 `Region.Overseas`，见 [Region](#region)            |
| `sdkAppId`               | `number`      | 是    | TRTC 应用 ID                                                                     |
| `secretKey`              | `string`      | 是    | 该应用的 SDK 密钥（控制台「应用管理 → 应用信息 → 应用概览 → SDK 密钥」）                                  |
| `userSigExpireMs`        | `number`      | 否    | 签名有效期（毫秒）。默认 `86400000`（24h），上限 30 天；有效值至少 `1000`（签发以秒为单位）                      |
| `requestTimeoutMs`       | `number`      | 否    | 单次 HTTP 请求超时（毫秒）。默认 `15000`；创建会话与 `ResManager` 共用                           |
| `httpAgent` | `https.Agent` | 否 | 覆盖 SDK 的 keep-alive Agent，**用于 HTTPS 创建任务与 `ResManager` 的云 API 请求**。WebSocket 连接不使用此 Agent |
| `tencentCloudSecretId`   | `string`      | 条件必填 | 腾讯云 API 密钥 `SecretId`，用于 `TC3-HMAC-SHA256` 签名的 `Credential`。**使用 `ResManager` 时必填**；`createClient` 不校验 |
| `tencentCloudSecretKey`  | `string`      | 条件必填 | 腾讯云 API 密钥 `SecretKey`，TC3 签名密钥。**与 `secretKey` 不是同一凭证，不能互相替代**；使用 `ResManager` 时必填；`createClient` 不校验 |
| `createRetryMaxAttempts` | `number`      | 否    | `createAvatarSession` HTTP 创建阶段的总尝试次数。缺省、`0` 或 `1` 表示不重试                       |
| `createRetryBackoffMs`   | `number[]`    | 否    | 每次重试前的等待时长（毫秒）；用尽后复用最后一个值；为空表示立即重试                                             |
| `logger`                 | `Logger`      | 否    | 结构化日志器，见 [Logger](#logger)。默认写 `console`，`debug` 级别静默                          |

#### region

> **海外接入方务必显式设置 `Region.Overseas`**。忘记设置时 SDK 会静默使用国内域名，表现为「能启动但连不上」或鉴权失败，而不会在 `createClient` 报错。

#### secretKey

> **这是会话侧唯一需要你保管的秘密**。密钥用于签发 `UserSig`（HTTP 与 WebSocket 鉴权）以及自有 RTC 场景下的进房 `Token`。SDK 不会把它写入日志与错误消息。  
> **不要直接打印 `ClientOptions` 对象**（`console.log` / `JSON.stringify` 会原样输出密钥）。需要描述配置时使用 `describeClientOptions(opts)`，它会把 `secretKey` 与 `tencentCloudSecretKey` 输出为 `[redacted]`。
>
> 若还使用 `ResManager`，需**另行**配置腾讯云 API 密钥 `tencentCloudSecretId` / `tencentCloudSecretKey`，见下。两套凭证互不替代。

#### userSigExpireMs

> 签名有效期越长，被截获后的可利用窗口越长，短有效期是更好的实践。签名过期**不影响**已建立的会话，重连也照常可用。

#### tencentCloudSecretId / tencentCloudSecretKey

**仅在使用 `ResManager` 时需要**。`ResManager` 按腾讯云 API 3.0 调用，`tencentCloudSecretId` / `tencentCloudSecretKey` 是云 API 密钥，用于 `TC3-HMAC-SHA256` 签名。**请求体不需要调用方账号 ID `AppId`**；账号归属由签名凭证与服务端校验，`SdkAppId` 由 `sdkAppId` 自动填充。

```ts
const client = createClient({
  sdkAppId: 1400000000,
  secretKey: process.env.TRTC_SDK_SECRET_KEY!,
  tencentCloudSecretId: process.env.TENCENTCLOUD_SECRET_ID,
  tencentCloudSecretKey: process.env.TENCENTCLOUD_SECRET_KEY,
});
```

| 项 | 说明 |
|---|---|
| `createClient` 校验 | **不校验**这两个字段，缺省合法（只使用 `createAvatarSession` 时无需配置） |
| `getResManager` 校验 | 两者必须齐全（均为非空字符串），任一缺失抛出 `AvatarKitError{ code: Code.InvalidRequest }`，不发请求 |
| 与 `region` 的关系 | 域名固定 `https://trtc.tencentcloudapi.com/`；`X-TC-Region` 随 `region` 变化：`Region.CN`（默认）使用 `ap-shanghai`，`Region.Overseas` 使用 `ap-singapore` |
| 脱敏 | `tencentCloudSecretKey` 与 `secretKey` 同样脱敏；`tencentCloudSecretId` 不属密钥，但日志中也不主动打印 |

> **服务器时钟**：`X-TC-Timestamp` 与服务端时间偏差超过 5 分钟会返回 `AuthFailure.SignatureExpire`。

#### httpAgent

可用于注入自定义 Agent / 代理 / 测试环境域名重写。**会话控制面与云 API 3.0 管理面共用该 Agent 与 `requestTimeoutMs`**，但请求域名不同；WebSocket 连接不使用此 Agent。

#### createRetryMaxAttempts / createRetryBackoffMs

配置 `createAvatarSession` 的 HTTP 创建阶段重试。**默认不重试**。`ResManager` 的六个方法不受这两个字段影响，见 [资源管理（ResManager）](#资源管理resmanager)。

```ts
const client = createClient({
  region: Region.CN,
  sdkAppId: Number(process.env.TRTC_SDK_APP_ID),
  secretKey: process.env.TRTC_SDK_SECRET_KEY!,
  createRetryMaxAttempts: 3,
  createRetryBackoffMs: [0, 500, 1000],
});
```

**仅在以下错误码上重试**：`RequestLimitExceeded`、`InternalError`，且全程复用同一个 `requestId`（幂等键）。其余错误码一律不重试。重试等待期间 `signal` 被取消时抛出 `Code.Timeout`。

#### Logger

```ts
interface Logger {
  debug(msg: string, meta?: Record<string, unknown>): void;
  info(msg: string, meta?: Record<string, unknown>): void;
  warn(msg: string, meta?: Record<string, unknown>): void;
  error(msg: string, meta?: Record<string, unknown>): void;
}
```

可直接适配 pino / winston 等日志库。SDK 保证日志中不出现密钥、`UserSig`、`Authorization`、会话票据与完整连接 URL。

```ts
import pino from 'pino';
const log = pino();
const client = createClient({
  sdkAppId,
  secretKey,
  logger: {
    debug: (msg, meta) => log.debug(meta ?? {}, msg),
    info: (msg, meta) => log.info(meta ?? {}, msg),
    warn: (msg, meta) => log.warn(meta ?? {}, msg),
    error: (msg, meta) => log.error(meta ?? {}, msg),
  },
});
```

### getResManager

获取**资源管理**门面。与 `createAvatarSession` 同级，无状态、可长期复用、可在并发请求间共享，不启动后台定时器、不缓存结果。

```ts
class Client {
  getResManager(): ResManager;
}
```

凭证缺失时同步抛出 `AvatarKitError{ code: Code.InvalidRequest }`（`tencentCloudSecretId` / `tencentCloudSecretKey` 任一缺失），不发请求。详见 [资源管理（ResManager）](#资源管理resmanager)。

```ts
const client = createClient({
  sdkAppId: 1400000000,
  secretKey: process.env.TRTC_SDK_SECRET_KEY!,
  tencentCloudSecretId: process.env.TENCENTCLOUD_SECRET_ID,
  tencentCloudSecretKey: process.env.TENCENTCLOUD_SECRET_KEY,
});
const resMgr = client.getResManager();
```

---

## 创建会话

### createAvatarSession

创建一个实时虚拟人任务（HTTP 阶段），返回处于 `State.Idle` 的 `Session`。**必须再调用 `start()`**。业务后端代表 APP 创建任务前，应先认证调用者，再确认其有权使用所请求的用户身份和资源。

```ts
class Client {
  createAvatarSession(opts: SessionOptions, signal?: AbortSignal): Promise<Session>;
}
```

#### 参数

| 字段       | 类型               | 是否必填 | 说明                                               |
| -------- | ---------------- | ---- | ------------------------------------------------ |
| `opts`   | `SessionOptions` | 是    | 业务参数，见下                                          |
| `signal` | `AbortSignal`    | 否    | 取消本次 HTTP 请求（含重试等待）。单次请求另受 `requestTimeoutMs` 约束 |

#### 返回值

`Promise<Session>`：状态为 `State.Idle`，任务已建，WebSocket 尚未建连。

#### 失败条件

所有失败均抛出 `AvatarKitError`，`phase` 为 `"create"`：

| 条件                                                 | `code`                                       |
| -------------------------------------------------- | -------------------------------------------- |
| `userId` 为空                                        | `Code.MissingParameter`，不发请求                 |
| `avatar.persona` 为空                                | `Code.MissingParameter`，不发请求                 |
| `avatar.resourceName` 与 `avatar.imageUrl` 同时提供或都未提供 | `Code.InvalidRequest`，不发请求                   |
| `resolution` 不是 `''` / `'720p'` / `'1080p'` / `'2k'` | `Code.InvalidRequest`，不发请求                   |
| `moderation` 不是 `''` / `'strict'` / `'disabled'`    | `Code.InvalidRequest`，不发请求                   |
| `rtc` 已设置但 `roomId` 或 `userId` 为空                  | `Code.InvalidRequest`，不发请求                   |
| 签名生成失败                                             | `Code.SigGenerateFailed`                     |
| 网络错误 / 请求超时 / `signal` 取消                          | `Code.Transport`                             |
| 服务端返回业务错误（HTTP 仍为 200）                              | 服务端错误码（如 `InvalidParameter`）                 |
| 服务端拒绝签名                                            | `Code.AuthRejected`，不可重试，应用新密钥重建 `Client`     |
| 服务端返回任务状态 `failed`                                 | `Code.OperationFailed`                       |
| 响应非 200 或无法解析                                      | `Code.InternalError`（401/403 归为 `AuthRejected`） |

```ts
import { AvatarKitError, Code, Moderation, Resolution } from '@tencent-rtc/avatarkit';

let session;
try {
  session = await client.createAvatarSession({
    userId: 'user_001',
    avatar: { persona: '你是一位实时虚拟人助手', resourceName: 'my-avatar-01' },
    resolution: Resolution.P720,
    moderation: Moderation.Strict,
  });
} catch (err) {
  if (err instanceof AvatarKitError && err.code === Code.AuthRejected) {
    // 密钥不正确：用新密钥重建 Client，重试无意义
  }
  throw err;
}
```

> **HTTP 恒返回 200**：成败只看响应体里的 `Error` 字段，SDK 已完成解包，Promise reject 即失败。

### SessionOptions

```ts
interface SessionOptions {
  userId: string;
  avatar: AvatarSpec;
  resolution?: Resolution;
  moderation?: Moderation;
  rtc?: RtcInfo;
  requestId?: string;
}
```

| 字段           | 类型           | 是否必填 | 说明                                                |
| ------------ | ------------ | ---- | ------------------------------------------------- |
| `userId`     | `string`     | 是    | 业务侧用户标识，非空。用于签发 `UserSig`，**不要与 `rtc.userId` 混用** |
| `avatar`     | `AvatarSpec` | 是    | 实时虚拟人形象与设定，见 [AvatarSpec](#avatarspec)              |
| `resolution` | `Resolution` | 否    | 输出分辨率。缺省由服务端按 `720p` 处理                           |
| `moderation` | `Moderation` | 否    | 内容审核模式。缺省为服务端默认策略                                 |
| `rtc`        | `RtcInfo`    | 否    | 自有 RTC 的进房信息。缺省（`undefined`）表示使用托管 RTC            |
| `requestId`  | `string`     | 否    | 幂等标识。缺省时自动生成；重试时复用同一个                             |

### AvatarSpec

```ts
interface AvatarSpec {
  persona: string;
  resourceName?: string;
  imageUrl?: string;
}
```

| 字段            | 类型       | 是否必填 | 说明                                    |
| ------------- | -------- | ---- | ------------------------------------- |
| `persona`     | `string` | 是    | 人设提示词，非空，建议上限 5000 字符                 |
| `resourceName` | `string` | 条件必填 | 资源库中的数字人资源名，仅支持数字人类型资源。与 `imageUrl` **二选一** |
| `imageUrl`    | `string` | 条件必填 | 自定义形象图片地址。与 `resourceName` **二选一**        |

```ts
// 使用资源库形象
{ persona: '你是一位实时虚拟人助手', resourceName: 'my-avatar-01' }

// 使用自定义图片
{ persona: '你是一位实时虚拟人助手', imageUrl: 'https://example.com/avatar.png' }
```

> `resourceName` 可用 [ResManager](#资源管理resmanager) 的 `createAvatarResource` 创建、查询到 `ResourceStatus.Ready` 后取 `resourceName` 填入。SDK 只做「与 `imageUrl` 二选一」的本地校验，不校验资源名格式与状态；服务端按下表透传错误码（`phase` 为 `"create"`）：
>
> | 情况 | 服务端 `code` |
> | --- | --- |
> | 资源名格式非法或资源类型不匹配 | `Code.InvalidParameter` |
> | 资源不存在 | `Code.ResourceNotFound` |
> | 资源不是 `Ready` | `FailedOperation`（无对应 `Code` 成员，用 `e.code` 与字符串比较） |
> | 资源归属不符（私人资源不属于当前应用与当前用户，或公共资源不属于当前应用） | `Code.OperationDenied` |

### Resolution

输出分辨率，均为小写。

```ts
enum Resolution {
  Default = '',  // 省略该字段，服务端按 720p 处理
  P720 = '720p',
  P1080 = '1080p',
  K2 = '2k',
}
```

### Moderation

内容审核模式。

```ts
enum Moderation {
  Default = '',          // 服务端默认策略
  Strict = 'strict',     // 严格审核
  Disabled = 'disabled', // 关闭审核
}
```

### RtcInfo

自有 RTC 的创建参数：指定 RTC 房间 ID 和虚拟人发布流时使用的用户 ID。

```ts
interface RtcInfo {
  roomId: string;
  userId: string;
}
```

| 字段 | 类型 | 是否必填 | 说明 |
| --- | --- | --- | --- |
| `roomId` | `string` | 是 | 虚拟人发布端与 APP 使用的同一个房间 ID |
| `userId` | `string` | 是 | 虚拟人流的发布身份，APP 按该身份订阅 |

SDK 从 `ClientOptions.sdkAppId` 取得 `AppId`，并以 `rtc.userId` 为虚拟人发布端签发 `Token`。这个 Token 不是 APP 的进房凭证。

```ts
const session = await client.createAvatarSession({
  userId: 'user_001',
  avatar: { persona: '你是一位实时虚拟人助手', resourceName: 'my-avatar-01' },
  rtc: { roomId: 'room_8888', userId: 'avatar_stream' },
});
```

> **两个 `userId` 不要混用**：`SessionOptions.userId` 是**业务后端身份**，用于 HTTP 与 WebSocket 鉴权；`rtc.userId` 是**实时虚拟人画面流身份**，用于进房 Token。SDK 会分别以两者各签一次名。
>
> 自有 RTC 时，`liveInfo.rtc` 为 `undefined`。你需要为 APP 提供它自己的进房凭证；`rtc.userId` 只用于标识 APP 要订阅的虚拟人流。

---

## Session 方法

`Session` 代表一次实时虚拟人会话：协议里的「任务」+ 一条 WebSocket 连接的状态机。只能由 `client.createAvatarSession()` 构造（`State.Idle`），由 `start()` 启动（`State.Live`）。不提供 `getState()` / `taskId` 等读取接口，状态、`taskId`、`connId` 只经事件推送。

| 方法                                                          | 可用状态   | resolve 的含义                           |
| ----------------------------------------------------------- | ------ | ------------------------------------- |
| `start(signal?: AbortSignal): Promise<void>` | `Idle`、`Live` | 会话处于 `Live`；已经处于 `Live` 时不重复建连 |
| `sendAudio(p: Uint8Array): Promise<void>`                   | `Live` | 音频已全部写入发送队列                           |
| `action(text: string, signal?: AbortSignal): Promise<void>` | `Live` | 指令**已受理**，不代表动作完成                     |
| `interrupt(signal?: AbortSignal): Promise<void>`            | `Live` | 指令**已受理**，不代表输出已停止                    |
| `resetPose(signal?: AbortSignal): Promise<void>`            | `Live` | 复位**已完成**                             |
| `close(signal?: AbortSignal): Promise<void>` | 任意 | 本地关闭已完成；若正在等待另一个关闭调用，`signal` 也可能使本次调用提前返回 |
| `on(event: EventType, handler: EventHandler): void`         | 任意     | —                                     |

### start

启动会话：建立 WebSocket 连接并完成初始化握手。

```ts
start(signal?: AbortSignal): Promise<void>;
```

**可用状态**：`State.Idle` 时启动会话；`State.Live` 时幂等返回，不重复启动。

#### 参数

| 字段       | 类型            | 是否必填 | 说明              |
| -------- | ------------- | ---- | --------------- |
| `signal` | `AbortSignal` | 否    | 取消建连与握手阶段的等待 |

#### 行为

1. 建立 WebSocket 连接（握手超时 5s）；
2. 发送初始化请求并等待回执（等待上限 35s）；
3. 成功后进入 `State.Live`，**并且要等首个 `StateChanged(Live)` 事件的 handler 执行完毕（最长 5s）才 resolve**，因此 `await start()` 返回时 `liveInfo` 已交给你的 handler。

#### 失败条件

失败时抛出 `AvatarKitError`，`phase` 为 `"handshake"` 或 `"init"`：

| 条件                                                 | 结果                                                                             |
| -------------------------------------------------- | ------------------------------------------------------------------------------ |
| 当前状态为 `State.Live`                                 | 幂等 resolve，不重复推送事件                                                             |
| 当前状态为 `State.Starting` / `State.Initializing` | 抛出 `Code.Starting`（`sdkStarting`，`Disposition.Backoff`），不重复建连 |
| 当前状态为 `State.Ending` / `State.Ended` / `State.Failed` | 抛出 `Code.NotLive` |
| 握手返回 HTTP 502 / 503 或可识别为误路由的 HTTP 200，或服务端返回 `InitTimeout` | 总共最多尝试两次：SDK 等待 1 秒后新建连接，仅重试一次。第二次仍失败时 `start()` 会 reject。 |
| SDK 在本地等待初始化回执超时 | 抛出 `Code.Timeout`，不自动重试 |
| 握手被拒（400 / 401 等）或拨号失败 | 抛出 `Code.Transport`；`httpStatus` 为握手状态码（拨号失败为 `0`）。HTTP 400 → `Fatal`，HTTP 401 → `Recreate`。 |
| 服务端返回 `UpstreamUnavailable` / `ResourceUnavailable` | 不自动重试，抛出的错误带 `phase: "init"` |
| `signal` 被取消 | 停止启动；错误码取决于取消原因及当时的阶段 |
| 启动过程中被 `close()` | 抛出 `Code.Closed` |

```ts
try {
  await session.start(AbortSignal.timeout(40_000));
} catch (err) {
  if (err instanceof AvatarKitError) {
    console.log(`start failed: phase=${err.phase} code=${err.code} retry=${err.retry}`);
  }
  throw err;
}
```

> 首次启动失败后，本地会话通常回到 `State.Idle`，但不保证任务或票据仍有效。重试前先检查错误的 `retry` 建议；如不再使用该会话，调用 `close()` 进行本地清理。

### sendAudio

上行音频。入参是**原始 PCM**，SDK 不做重采样、不做编码。

```ts
sendAudio(p: Uint8Array): Promise<void>;
```

**可用状态**：`State.Live`

#### 参数

| 字段  | 类型           | 是否必填 | 说明                                                                       |
| --- | ------------ | ---- | ------------------------------------------------------------------------ |
| `p` | `Uint8Array` | 是    | 24 kHz / 单声道 / s16le 小端的 PCM 数据，可直接传 `Buffer`。SDK 内部按 960 字节（20 ms）切分并加帧头 |

#### 返回值与背压

| 情况                                | 结果                      |
| --------------------------------- | ----------------------- |
| 正常受理                              | resolve                 |
| `p.length === 0`                  | 直接 resolve，不发送          |
| 单次数据超过 1 MiB（扣除 18 字节帧开销）         | 抛出 `Code.FrameTooLarge` |
| 当前状态非 `State.Live`，或 `close()` 已调用 | 抛出 `Code.NotLive`       |
| 正在重连                              | 抛出 `Code.Reconnecting`  |
| 写队列满，等待 3s 后仍无空位                  | 抛出 `Code.Backpressure`  |

所有错误的 `phase` 均为 `"transport"`。

```ts
for await (const chunk of pcmStream) {
  try {
    await session.sendAudio(chunk);
  } catch (err) {
    if (err instanceof AvatarKitError && err.code === Code.Backpressure) {
      // 发送过快：由你控制速率，SDK 不会静默丢帧
      continue;
    }
    throw err;
  }
}
```

> **背压语义是阻塞，不是丢帧**。reject 表示这段音频**没有**完整送出，需要你自己决定重试还是丢弃。要求「丢旧保新」时应在你的推流侧完成，而不是依赖 SDK。
>
> - 需要感知背压时请 `await`；不关心结果时可 `void session.sendAudio(chunk)`，但需自行处理 reject，以免产生 unhandled rejection。
> - 多次并发调用按调用顺序串行发送，帧序有保证。
> - 单次调用传入超过 960 字节时，若中途背压失败，**失败分片之前的数据可能已入队**，失败分片及之后的数据未送出。

### action

驱动实时虚拟人做一段动作。**只保证已受理，不保证动作完成**；输出通道是动作（`act`）而非语音。等待回执上限 15s。

```ts
action(text: string, signal?: AbortSignal): Promise<void>;
```

**可用状态**：`State.Live`

| 字段       | 类型            | 是否必填 | 说明                           |
| -------- | ------------- | ---- | ---------------------------- |
| `text`   | `string`      | 是    | 动作描述文本，非空，不超过 2000 个字符（按码点计） |
| `signal` | `AbortSignal` | 否    | 取消等待                         |

```ts
await session.action('挥手');
```

> 这里的 `action` 是方法名，与协议公共参数里的 `Action`（固定为 `CreateAvatarComponent`）无关。

### interrupt

打断当前输出。**只保证已受理，不保证输出已停止**。等待回执上限 15s。

```ts
interrupt(signal?: AbortSignal): Promise<void>;
```

**可用状态**：`State.Live`

| 字段       | 类型            | 是否必填 | 说明   |
| -------- | ------------- | ---- | ---- |
| `signal` | `AbortSignal` | 否    | 取消等待 |

```ts
await session.interrupt().catch((err) => console.log('interrupt not accepted:', err.message));
```

### resetPose

复位实时虚拟人姿态，**等待最终执行结果**（协议上限 10s，SDK 另留 2s 余量）。

```ts
resetPose(signal?: AbortSignal): Promise<void>;
```

**可用状态**：`State.Live`

| 字段       | 类型            | 是否必填 | 说明              |
| -------- | ------------- | ---- | --------------- |
| `signal` | `AbortSignal` | 否    | 可用于收紧等待上限 |

resolve 表示复位**已完成**，与 `interrupt` / `action` 的「仅受理」语义不同。

#### action / interrupt / resetPose 的失败条件

所有错误的 `phase` 均为 `"modify"`：

| 条件                                | `code`                                    |
| --------------------------------- | ----------------------------------------- |
| `action` 的 `text` 为空或超过 2000 字符   | `Code.InvalidCommand`，不发请求                 |
| 当前状态非 `State.Live`，或 `close()` 已调用 | `Code.NotLive`                            |
| 正在重连                              | `Code.Reconnecting`                       |
| 写队列满                              | `Code.Backpressure`                       |
| 等待回执超时，或 `signal` 被取消             | `Code.Timeout`                            |
| 等待期间会话关闭 / 断线                     | `Code.Closed` 或传输层错误（断线前未确认的指令**不会自动重放**） |
| 服务端返回业务错误                         | 服务端错误码                                    |

### close

关闭会话。**唯一的关闭接口**，幂等。

```ts
close(signal?: AbortSignal): Promise<void>;
```

**可用状态**：任意

#### 行为（按当前状态自动选择路径）

| 当前状态 | 行为 |
| --- | --- |
| `State.Live` 且连接可用 | 发送 `Delete`，最多等待 `DeleteAck` 10 秒。服务端受理后，再最多等待 10 秒，直到服务端关闭 WebSocket 或本地会话进入终态。如果第二阶段等待超时或被 `signal` 取消，SDK 会在本地关闭。 |
| 已有关闭调用正在进行（包括 `State.Ending`） | 等待本地终态。若本次调用的 `signal` 先被取消，本次调用会提前 resolve，不会中止正在进行的关闭。 |
| `State.Ended` / `State.Failed` | 立即 resolve。 |
| `State.Idle` / `State.Starting` / `State.Initializing`，或无可用连接 | 只在本地关闭，不发送 `Delete`。 |

#### 返回值

实际执行关闭的调用会先完成本地清理，再 resolve 或 reject。服务端拒绝 `Delete` 或等待回执超时时，SDK 会在本地关闭并 reject，终态事件也会携带错误。连接已不可用，或服务端返回 `ResourceNotFound` / `ResourceUnavailable` 时，即使未收到成功的 `DeleteAck`，也可以在本地清理后 resolve。

```ts
try {
  await session.close(AbortSignal.timeout(12_000));
} catch (err) {
  console.error('close:', (err as Error).message);
}
```

> `signal` 可以缩短等待；整个调用并没有统一的 10 秒上限。成功的 `DeleteAck` 只表示服务端已受理删除。`close()` resolve 或本地进入终态，都不能证明远端任务已经停止。

### on

注册事件监听。同一事件可注册多个 handler，按注册顺序**串行**调用。

```ts
on(event: EventType, handler: EventHandler): void;
```

| 字段        | 类型             | 是否必填 | 说明                                 |
| --------- | -------------- | ---- | ---------------------------------- |
| `event`   | `EventType`    | 是    | 见 [EventType](#eventtype)          |
| `handler` | `EventHandler` | 是    | `(e: Event) => void`，见 [EventHandler](#eventhandler) |

#### 约定

| 项          | 说明                                                                                     |
| ---------- | -------------------------------------------------------------------------------------- |
| 建议注册时机     | `createAvatarSession` 之后、`start()` 之前，以免漏掉首次状态迁移与进房信息                                 |
| 执行方式       | SDK 内部串行事件队列依次调用，多个 handler 之间不并发                                                     |
| 异常隔离       | handler **同步抛出**的异常会被捕获并通过 `logger.error` 记录，不影响其他 handler 与 SDK                       |
| 异步 handler | handler 的返回值被忽略：`async` handler 返回的 Promise **不会被等待**，其 reject 也**不会被 SDK 捕获**，请自行 `try/catch` |
| 反注册        | 不提供。handler 随 `Session` 一起释放                                                          |
| 终态必达       | `State.Ended` / `State.Failed` 事件**永不丢弃**                                               |

> **`on` 是获取 `taskId` 与 `connId` 的唯一途径**。`connId` 每次重连都会变，不要把它当稳定标识使用。

---

## 事件与状态

### EventType

```ts
enum EventType {
  StateChanged = 0, // 状态迁移；终态时 event.err 为 AvatarKitError
  Reconnecting = 1, // 断线重连开始
  Reconnected = 2,  // 重连成功，重新进入 State.Live
  Warning = 3,      // 非致命告警（背压、保活注入失败等）
}
```

| 成员                       | 触发时机        | 说明                                           |
| ------------------------ | ----------- | -------------------------------------------- |
| `EventType.StateChanged` | 每次状态迁移      | 终态时 `err` 有值；首次 `State.Live` 时 `liveInfo` 有值 |
| `EventType.Reconnecting` | 检测到断线且判定可重连 | 与 `Reconnected` 成对出现；`err` 为断线原因            |
| `EventType.Reconnected`  | 重连成功        | 此时 `liveInfo` 为 `undefined`（房间未变）            |
| `EventType.Warning`      | 出现非致命问题     | 队列拥塞时**可能被丢弃**，不可用于关键逻辑                      |

`eventTypeToString(t)` 返回 `'state_changed'` / `'reconnecting'` / `'reconnected'` / `'warning'`。

### Event

```ts
interface Event {
  type: EventType;
  state?: State;
  err?: AvatarKitError;
  liveInfo?: LiveInfo;
  taskId: string;
  connId: number;
  detail: string;
  at: Date;
}
```

| 字段         | 类型               | 说明                                                          |
| ---------- | ---------------- | ----------------------------------------------------------- |
| `type`     | `EventType`      | 事件类型                                                        |
| `state`    | `State`          | 仅 `EventType.StateChanged` 时有值                              |
| `err`      | `AvatarKitError` | 终态原因、重连原因（`Reconnecting`）或非致命告警（`Warning`），否则 `undefined` |
| `liveInfo` | `LiveInfo`       | **仅首次进入 `State.Live` 时有值**；重连成功时为 `undefined`               |
| `taskId`   | `string`         | 任务 ID                                                       |
| `connId`   | `number`         | 当前连接序号，每次重连递增                                               |
| `detail`   | `string`         | 服务端补充信息或结束原因（已脱敏）                                           |
| `at`       | `Date`           | 事件产生时间                                                      |

### EventHandler

```ts
type EventHandler = (e: Event) => void;
```

handler 在 SDK 事件队列中同步执行，**不要在其中做长时间阻塞操作**。

```ts
session.on(EventType.StateChanged, (e) => {
  switch (e.state) {
    case State.Live:
      if (e.liveInfo?.rtc) {
        deliverToApp(e.liveInfo.rtc); // 托管 RTC：下发给 APP 端进房
      }
      // liveInfo 为 undefined 表示重连成功，房间未变，无需重新下发
      break;
    case State.Ended:
    case State.Failed:
      console.log(`session ended: ${e.err?.message} taskId=${e.taskId}`);
      break;
  }
});

session.on(EventType.Reconnecting, (e) => console.log(`reconnecting, connId=${e.connId}: ${e.err?.message}`));
session.on(EventType.Reconnected, (e) => console.log(`reconnected, connId=${e.connId}`));
session.on(EventType.Warning, (e) => console.log(`warning: ${e.err?.message}`));
```

### State

`State` 是 SDK 本地的**连接生命周期状态**，只作为 `event.state` 的载荷出现，SDK 不提供查询方法。

```ts
enum State {
  Idle = 0,         // 任务已建（HTTP 成功），WebSocket 尚未建连
  Starting = 1,     // WebSocket 建连中（含重连）
  Initializing = 2, // 已发初始化请求，等待回执
  Live = 3,         // 会话就绪，可下发指令与音频
  Ending = 4,       // 结束请求已受理
  Ended = 5,        // 终态：正常结束
  Failed = 6,       // 终态：会话异常结束
}
```

| 成员                   | 说明                                                              | 是否终态 |
| -------------------- | --------------------------------------------------------------- | ---- |
| `State.Idle`         | `createAvatarSession` 的返回状态。任务已建、尚未启动                           | 否    |
| `State.Starting`     | WebSocket 建连中（含重连）                                              | 否    |
| `State.Initializing` | 已发初始化请求，等待回执                                                    | 否    |
| `State.Live`         | 会话就绪，可调用 `sendAudio` / `action` / `interrupt` / `resetPose`     | 否    |
| `State.Ending` | 删除已受理，SDK 正在等待服务端关闭 WebSocket 或本地进入终态 | 否 |
| `State.Ended` | 会话结束，未进入失败态；也可能由本地关闭产生 | 是 |
| `State.Failed` | 会话异常结束，例如服务端报告任务失败或重连耗尽 | 是 |

辅助函数：

| 函数                                   | 说明                                              |
| ------------------------------------ | ----------------------------------------------- |
| `stateToString(s: State): string`    | 返回 `'idle'` / `'starting'` / … / `'failed'`     |
| `isTerminalState(s: State): boolean` | `s` 为 `State.Ended` 或 `State.Failed` 时返回 `true` |

### 状态迁移

```text
[*] ──createAvatarSession──▶ Idle
                              │
            start() ──────────┼──────────────────▶ Starting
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
                              └──close()──▶ [*]    Failed
```

| 迁移                               | 触发条件                                               |
| -------------------------------- | -------------------------------------------------- |
| `[*] → Idle`                     | `createAvatarSession` 成功                           |
| `Idle → Starting`                | 调用 `start()`                                       |
| `Starting → Initializing`        | WebSocket 握手成功（101）                                |
| `Initializing → Live`            | 初始化回执为 `on_live`，`start()` resolve，事件携带 `liveInfo` |
| `Initializing → Starting` | 初始化失败，SDK 丢弃此连接；符合重试条件时会新建连接 |
| `Starting / Initializing → Idle` | 首次启动失败且不再尝试，`start()` reject |
| `Live → Ending` | 成功的 `DeleteAck` 确认服务端已受理删除 |
| `Live → Ended` | 服务端正常结束任务，或 `close()` 改为本地清理 |
| `Live → Starting` | 断线重连（窗口内） |
| `Live → Failed` | 服务端报告任务失败 |
| `Starting / Initializing → Failed` | 重连次数耗尽或 25 秒窗口到期 |
| `Ending → Ended` | 服务端关闭 WebSocket，或 `close()` 停止等待并完成本地关闭 |
| `Idle → Ended` | `close()` 在本地关闭会话 |

> 首次启动失败后的 `Idle` 是本地状态，不保证远端任务或票据仍有效。

### Status 与 State 不要混用

| 类型       | 含义                | 取值                                                       |
| -------- | ----------------- | -------------------------------------------------------- |
| `Status` | 协议下发的**任务状态**     | `on_live` / `ending` / `ended` / `failed` / `connecting` |
| `State`  | SDK 本地的**连接生命周期状态** | `State.Idle` / `State.Live` / `State.Ended` …            |

---

## 结果类型

### LiveInfo

会话初始化结果，**只经 `event.liveInfo` 下发，不是任何方法的返回值**。

```ts
interface LiveInfo {
  expireTime?: Date;
  rtc?: HostedRtcInfo;
}
```

| 字段           | 类型              | 说明                                           |
| ------------ | --------------- | -------------------------------------------- |
| `expireTime` | `Date`          | 任务到期时间。`undefined` 表示不限时长                     |
| `rtc`        | `HostedRtcInfo` | **托管 RTC 才有**；自有 RTC（传了 `rtc`）时为 `undefined` |

> `liveInfo` 只在**首次** `State.Live` 事件上有值。房间由服务端在首次初始化时分配，重连不会换房间，**不要重新下发进房信息**。

### HostedRtcInfo

APP 使用 `appId`、`roomId`、`userId` 和 `token` 加入托管 RTC 房间。`tokenExpireAt` 是可选的过期时间，不是进房参数。

```ts
interface HostedRtcInfo {
  appId: string;
  roomId: string;
  userId: string;
  token: string;
  tokenExpireAt?: Date;
}
```

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `appId` | `string` | RTC 应用 ID |
| `roomId` | `string` | 房间 ID |
| `userId` | `string` | APP 自己的进房用户 ID，不是虚拟人流的用户 ID |
| `token` | `string` | 与 APP 的 `userId` 匹配的进房 Token |
| `tokenExpireAt` | `Date` | 可选的 Token 过期时间；服务端未下发时为 `undefined` |

`HostedRtcInfo` 提供的是 APP 的进房凭证；自有 RTC 的 `RtcInfo` 指定的是房间和虚拟人的发布身份。APP 使用自己的凭证进房，再订阅 `rtc.userId` 下发布的虚拟人流。**不要记录 RTC Token。**

---

## 资源管理（ResManager）

`ResManager` 提供资源库资源的创建、查询与删除，创建过程异步处理，最终状态可调用 `DescribeResource` 轮询到 `Ready`。

### 资源枚举与 Resource

```ts
enum ResourceStatus {
  Processing = 'Processing', // 处理中
  Ready = 'Ready',           // 可用
  Fail = 'Fail',             // 处理失败，不可用
  Deleted = 'DELETED',       // 已删除
}

enum ResourceRequestType {
  Voice = 'voice',   // 音色，mediaType 只能是 audio
  Avatar = 'avatar', // 实时虚拟人形象，mediaType 只能是 image
  File = 'file',     // 媒体文件，image/audio/video 均可
}

enum ResourceMediaType {
  Image = 'image',
  Audio = 'audio',
  Video = 'video',
}

// 仅用于 createVoiceResource 标注音色资源的训练模型；
// 渲染版当前的 createAvatarSession 不暴露语音模型配置，创建资源时仍需指定。
enum TTSModel {
  QwenOmni = 0, // qwen_omni
  Doubao = 1,   // doubao
}

interface Resource {
  resourceName: string;
  requestType: ResourceRequestType;
  mediaType: ResourceMediaType;
  status: ResourceStatus;
}

interface ResourceResult {
  resourceName: string; // 服务端返回的资源名（传入或系统生成）
  status: ResourceStatus; // 创建时恒为 Processing；删除时恒为 DELETED
}

interface ResourceListResult {
  total: number;
  items: Resource[];
}
```

| 类型 | 取值 | 说明 |
|---|---|---|
| `ResourceStatus` | `Processing` / `Ready` / `Fail` / `DELETED` | 资源状态原文，**区分大小写**，与 `Status`（任务状态）、`State`（连接生命周期状态）不混用 |
| `ResourceRequestType` | `voice` / `avatar` / `file` | 资源类型 |
| `ResourceMediaType` | `image` / `audio` / `video` | 媒体类型 |
| `TTSModel` | `QwenOmni` = `0` / `Doubao` = `1` | 音色资源的语音模型 |

`describeResource` 的正常响应只会是 `Processing` 或 `Ready`，不会返回 `Fail` / `DELETED`。

### createAvatarResource

创建**实时虚拟人形象**资源，`imageUrl` 为形象图片地址。

```ts
createAvatarResource(resourceName: string, imageUrl: string, signal?: AbortSignal): Promise<ResourceResult>;
```

以下示例省略 `import`（需 `createClient`、`ResourceStatus`）；后续各小节的 `client` / `resMgr` 均沿用此处初始化。

```ts
const signal = AbortSignal.timeout(5 * 60 * 1000); // 5 分钟总超时

const client = createClient({
  sdkAppId: 1400000000,
  secretKey: process.env.TRTC_SDK_SECRET_KEY!,

  // 仅 getResManager（腾讯云 API 3.0）需要，与 secretKey 不是同一凭证。
  tencentCloudSecretId: process.env.TENCENTCLOUD_SECRET_ID,
  tencentCloudSecretKey: process.env.TENCENTCLOUD_SECRET_KEY,
});
const resMgr = client.getResManager(); // 云 API 密钥缺失时同步抛出 Code.InvalidRequest，不发请求

const created = await resMgr.createAvatarResource(
  'my-avatar-01', // 传 '' 则由服务端生成，须用 created.resourceName 取回
  'https://example.com/avatar.png',
  signal,
);
console.log(created.status); // 恒为 Processing：异步受理，不代表已可用

// 创建异步完成：轮询到 Ready 后才能用于 avatar.resourceName。
// 处理失败 / 不存在时 describeResource 抛出 Code.ResourceNotFound。
for (;;) {
  const info = await resMgr.describeResource(created.resourceName, signal);
  if (info.status === ResourceStatus.Ready) {
    // 创建成功
    break;
  }
  await new Promise((resolve) => setTimeout(resolve, 2000));
}
```

#### 本地校验

| 参数 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `resourceName` | `string` | 是（可传空串） | 允许 `''`：由服务端生成 16 位 base36 随机串；非空须匹配 `[A-Za-z0-9_-]{1,64}` |
| `imageUrl` | `string` | 是 | 只能是 `http(s)://`，≤2048 字符，端口 80/443，且不能是私有/回环/保留 IP 字面量（SSRF 防护；域名解析与公网可达性由服务端校验） |
| `signal` | `AbortSignal` | 否 | 控制本次请求 |

### createVoiceResource

创建**音色/声纹**资源。

```ts
createVoiceResource(resourceName: string, audioUrl: string, ttsModel: TTSModel, language: string, signal?: AbortSignal): Promise<ResourceResult>;
```

| 参数 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `ttsModel` | `TTSModel` | 是（可传零值） | `TTSModel.QwenOmni` / `TTSModel.Doubao`；其它值 → `Code.InvalidRequest`，不发请求 |
| `language` | `string` | 是（可传空串） | 语言（如 `zh` / `en` / `ja` / `ko`），≤16 个字符 |

```ts
const created = await resMgr.createVoiceResource(
  'my-voice-01',
  'https://example.com/voice.wav',
  TTSModel.Doubao,
  'zh',
);

// 不传 AiEffectVoiceParams，由服务端取默认配置
const created2 = await resMgr.createVoiceResource(
  'my-voice-02',
  'https://example.com/voice2.wav',
  TTSModel.QwenOmni,
  '',
);
```

### createFileResource

创建**媒体文件**资源。

```ts
createFileResource(resourceName: string, mediaUrl: string, mediaType: ResourceMediaType, signal?: AbortSignal): Promise<ResourceResult>;
```

| 参数 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `mediaType` | `ResourceMediaType` | 是 | `image` / `audio` / `video` 三选一；非法或零值 → `Code.InvalidRequest`，不发请求 |

```ts
const created = await resMgr.createFileResource(
  'my-file-01',
  'https://example.com/file.mp4',
  ResourceMediaType.Video,
);
```

### describeResource

按 `ResourceName` 查询单个资源。

```ts
describeResource(resourceName: string, signal?: AbortSignal): Promise<Resource>;
```

#### 参数与本地校验

| 字段 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `resourceName` | `string` | 是 | 非空，必须匹配 `[A-Za-z0-9_-]{1,64}`；否则 `Code.InvalidRequest`，不发请求 |
| `signal` | `AbortSignal` | 否 | 控制本次请求 |

#### 返回值与失败条件

| 条件 | 结果 |
|---|---|
| 资源为 `Processing` / `Ready` | `Resource` |
| 资源不存在、已删除，或状态为 `Fail` | `AvatarKitError{ code: Code.ResourceNotFound }`，协议不区分；`Fail` 时 `message` 为简要失败原因 |
| 其它服务端错误 | `AvatarKitError`，`phase` 为 `"describeResource"` |

```ts
import { asAvatarKitError, Code, ResourceStatus } from '@tencent-rtc/avatarkit';

try {
  const info = await resMgr.describeResource('my-avatar-01');
  switch (info.status) {
    case ResourceStatus.Ready:
      // 可用于 createAvatarSession
      break;
    case ResourceStatus.Processing:
      // 稍后再次查询
      break;
  }
} catch (err) {
  const e = asAvatarKitError(err);
  if (e?.code === Code.ResourceNotFound) {
    // 资源不存在 / 已删除 / 处理失败不可用
  }
  throw err;
}
```

### describeResourceList

分页查询当前 `SdkAppId` 下的资源列表。

```ts
describeResourceList(offset?: number, limit?: number, signal?: AbortSignal): Promise<ResourceListResult>;
```

#### 参数与本地校验

| 参数 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `offset` | `number` | 否（可传 0） | 非负整数，`0`–`5000`，`0` 表示第一页 |
| `limit` | `number` | 否（可传 0） | 非负整数，`0` = 服务端默认 `20`；非零必须在 `1`–`100` |
| `signal` | `AbortSignal` | 否 | 控制本次请求 |

#### 返回值与响应语义

| 字段 | 说明 |
|---|---|
| `total` | 该 `SdkAppId` 下资源总数；**不含 `DELETED`**，包含 `Processing` / `Ready` / `Fail` |
| `items` | 当前页资源（协议 `AiEffectItems`），按创建时间倒序，数量不超过 `limit` |

```ts
const list = await resMgr.describeResourceList(0, 20);

// limit 传 0 表示使用服务端默认值 20
const list2 = await resMgr.describeResourceList(0, 0);
```

### deleteResource

按 `ResourceName` 删除资源，**幂等**（对应 `DeleteAiEffectResource`）。

```ts
deleteResource(resourceName: string, signal?: AbortSignal): Promise<ResourceResult>;
```

#### 参数与本地校验

| 字段 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `resourceName` | `string` | 是 | 非空，必须匹配 `[A-Za-z0-9_-]{1,64}`；否则 `Code.InvalidRequest`，不发请求 |
| `signal` | `AbortSignal` | 否 | 控制本次请求 |

#### 返回值与失败条件

| 条件 | 结果 |
|---|---|
| 删除成功或重复删除已删除资源 | `ResourceResult`，`status` 为 `ResourceStatus.Deleted` |
| 该 `SdkAppId` 下从未创建过该资源 | `AvatarKitError{ code: Code.ResourceNotFound }` |
| 其它服务端错误 | `AvatarKitError`，`phase` 为 `"deleteResource"` |

```ts
const del = await resMgr.deleteResource('my-avatar-01');
console.log(del.status); // DELETED
```

---

## 错误处理

### AvatarKitError

SDK 的所有失败均以 `AvatarKitError`（继承自 `Error`）抛出或作为 Promise 的 reject 原因。唯一例外是 `createClient` 中 `sdkAppId` 缺失与 `region` 非法，抛出普通 `Error`。

```ts
class AvatarKitError extends Error {
  code: Code | string;
  phase: string;
  summary: string;
  detail: string;
  retry: Disposition;
  httpStatus?: number;
  closeCode?: number;
  closeReason?: string;
  taskId?: string;
  connId?: number;
  reqId?: string;
  cause?: unknown;
  readonly message: string;
  readonly temporary: boolean;
}
```

| 字段            | 类型                | 说明                                                                                  |
| ------------- | ----------------- | ----------------------------------------------------------------------------------- |
| `code`        | `Code \| string`  | 协议错误码，或 `sdk*` 前缀的 SDK 自定义码；服务端返回未收录的码时为原始字符串                                        |
| `phase`       | `string`          | 失败阶段：`create` / `handshake` / `init` / `modify` / `delete` / `transport` / `keepalive`；`ResManager` 为 `createAvatarResource` / `createVoiceResource` / `createFileResource` / `describeResource` / `describeResourceList` / `deleteResource` |
| `summary`     | `string`          | 错误摘要                                                                                |
| `message`     | `string`          | 完整格式化描述（每次读取时由当前字段计算），形如 `avatarkit init: InitTimeout: ... task=xxx`                   |
| `detail`      | `string`          | 服务端补充信息（已脱敏）                                                                        |
| `retry`       | `Disposition`     | 处置建议，见 [Disposition](#disposition)                                                 |
| `httpStatus`  | `number`          | 仅 HTTP 创建 / 握手 / 云 API 3.0 请求错误有值                                                    |
| `closeCode`   | `number`          | 仅连接错误有值                                                                             |
| `closeReason` | `string`          | 仅连接错误有值                                                                             |
| `taskId`      | `string`          | 相关任务 ID                                                                             |
| `connId`      | `number`          | 相关连接序号                                                                              |
| `reqId`       | `string`          | 相关请求 ID                                                                             |
| `cause`       | `unknown`         | 底层原因                                                                                |
| `temporary`   | `boolean`（getter） | 是否值得重试，即 `retry !== Disposition.Fatal`                                              |

辅助函数：

| 函数                                                            | 说明                                       |
| ------------------------------------------------------------- | ---------------------------------------- |
| `isAvatarKitError(err: unknown): err is AvatarKitError`       | 类型守卫，等价于 `err instanceof AvatarKitError` |
| `asAvatarKitError(err: unknown): AvatarKitError \| undefined` | 收窄为 `AvatarKitError`，否则返回 `undefined`    |
| `dispositionOf(code: Code \| string): Disposition`            | 查询某个错误码的固定处置策略；未收录的码返回 `Fatal`           |

```ts
import { asAvatarKitError, Disposition } from '@tencent-rtc/avatarkit';

const e = asAvatarKitError(err);
if (e) {
  console.log(`code=${e.code} phase=${e.phase} taskId=${e.taskId} retry=${e.retry} detail=${e.detail}`);
  switch (e.retry) {
    case Disposition.Fatal:    // 参数或权限问题，不要重试
      break;
    case Disposition.Retry:    // 同连接重试
      break;
    case Disposition.Recreate: // 需要重新 createAvatarSession
      break;
    case Disposition.Backoff:  // 退避后重试
      break;
  }
}
```

### Code

**协议错误码**（服务端返回）：

| 枚举成员                        | 值                      | 说明                   |
| --------------------------- | ---------------------- | -------------------- |
| `Code.MissingParameter`     | `MissingParameter`     | 缺少必填参数               |
| `Code.InvalidParameter`     | `InvalidParameter`     | 参数非法                 |
| `Code.OperationDenied`      | `OperationDenied`      | 操作被拒绝（常见于鉴权失败）       |
| `Code.ResourceNotFound`     | `ResourceNotFound`     | 资源不存在                |
| `Code.ResourceUnavailable`  | `ResourceUnavailable`  | 资源不可用                |
| `Code.UnsupportedOperation` | `UnsupportedOperation` | 不支持的操作               |
| `Code.OperationFailed`      | `OperationFailed`      | 操作失败                 |
| `Code.OperationTimeout`     | `OperationTimeout`     | 操作超时                 |
| `Code.RequestLimitExceeded` | `RequestLimitExceeded` | 请求频率超限               |
| `Code.InternalError`        | `InternalError`        | 服务端内部错误              |
| `Code.InitTimeout`          | `InitTimeout`          | 初始化超时（初始化回执专属）       |
| `Code.UpstreamUnavailable`  | `UpstreamUnavailable`  | 上游不可用（初始化回执专属）       |
| `Code.Superseded`           | `Superseded`           | 已被新连接取代（当前服务端不发送，保留） |
| `Code.InvalidRequest`       | `sdkInvalidRequest`    | 本地参数校验失败，请求未发出       |

> `Code.ResourceNotFound` 在 `ResManager` 场景下同样表示「资源不存在、已删除，或处理失败不可用」，协议不区分三者。

**云 API 3.0 鉴权错误**（`ResManager` 可能返回）：如 `AuthFailure.SignatureFailure`、`AuthFailure.SignatureExpire`、`AuthFailure.SecretIdNotFound`、`AuthFailure.UnauthorizedOperation`。SDK **不改写** `AvatarKitError.code`，原样保留完整字符串，`retry` 统一为 `Disposition.Fatal`。排查方向：检查 `tencentCloudSecretId` / `tencentCloudSecretKey` 是否配对、`X-TC-Version` / `X-TC-Region` 是否正确、服务器时钟偏差是否超过 5 分钟。这些码没有对应的 `Code` 成员，请用 `e.code` 与字符串比较。

**SDK 自定义码**（`sdk` 前缀，本地判定）：

| 枚举成员                     | 值                      | 说明                                                       |
| ------------------------ | ---------------------- | -------------------------------------------------------- |
| `Code.NotLive` | `sdkNotLive` | 当前状态不允许该操作 |
| `Code.Starting` | `sdkStarting` | 已有启动或重连正在进行（`Disposition.Backoff`） |
| `Code.Backpressure`      | `sdkBackpressure`      | 写队列满，本次音频 / 指令未送出                                        |
| `Code.Reconnecting`      | `sdkReconnecting`      | 正在重连                                                     |
| `Code.ConnIdStale`       | `sdkConnIdStale`       | 连接已被新连接取代                                                |
| `Code.PongTimeout`       | `sdkPongTimeout`       | 心跳超时，连接已失效                                               |
| `Code.FrameTooLarge`     | `sdkFrameTooLarge`     | 单帧超 1 MiB                                                |
| `Code.MalformedEnvelope` | `sdkMalformedEnvelope` | 收到无法解析的信令                                                |
| `Code.InvalidCommand`    | `sdkInvalidCommand`    | 控制指令构造非法（如 `action` 文本为空或超长）                             |
| `Code.Timeout`           | `sdkTimeout`           | 等待回执超时，或 `AbortSignal` 被取消                                |
| `Code.Closed`            | `sdkClosed`            | 会话已关闭                                                    |
| `Code.Transport`         | `sdkTransport`         | HTTP 请求失败、WebSocket 握手被拒（带 `httpStatus`）或拨号 / 传输失败、重连耗尽 |
| `Code.SigSecretMissing`  | `sdkSigSecretMissing`  | 未配置 SDK 密钥                                               |
| `Code.SigGenerateFailed` | `sdkSigGenerateFailed` | 签名生成失败                                                   |
| `Code.SigExpireInvalid`  | `sdkSigExpireInvalid`  | 签名有效期越界（超 30 天）                                          |
| `Code.AuthRejected`      | `sdkAuthRejected`      | 服务端拒绝签名；重试无意义，应重建 `Client`                                |

### Disposition

错误的处置建议。SDK 为每个 `Code` 挂一个固定的处置策略。

```ts
enum Disposition {
  Fatal = 'fatal',       // 不该重试：参数或权限问题
  Retry = 'retry',       // 同连接重试
  Recreate = 'recreate', // 需重新 createAvatarSession
  Backoff = 'backoff',   // 退避后重试
}
```

枚举值为字符串，可直接用于日志与指标标签。

| 成员                     | 建议动作                    | 典型 `code`                                                      |
| ---------------------- | ----------------------- | -------------------------------------------------------------- |
| `Disposition.Fatal`    | 不要重试，修正参数或密钥            | `InvalidParameter`、`OperationDenied`、`AuthRejected`、握手 400      |
| `Disposition.Retry`    | 在同一连接上重试                | `InitTimeout`、`Timeout`、`PongTimeout`                           |
| `Disposition.Recreate` | 重新 `createAvatarSession` | `UpstreamUnavailable`、`ResourceNotFound`、握手 401、重连耗尽            |
| `Disposition.Backoff`  | 退避后重试                   | `RequestLimitExceeded`、`InternalError`、`Backpressure`、`Transport` |

> **`Code.AuthRejected` 没有本地自愈路径**：每次创建都用当前 `Client` 的密钥现签，用同一个 `Client` 重试只会得到同样无效的签名。正确做法是**用新密钥重建 `Client`**。

---

## 其他导出

### Region

服务部署区域，决定 HTTP 与 WebSocket 的域名（两者由同一个值推导）。

```ts
enum Region {
  CN = 0,       // 国内（默认）
  Overseas = 1, // 海外
}

function regionToString(r: Region): string; // 'cn' / 'overseas' / 'unknown'
```

| 成员                | `regionToString()` | HTTP 端点                                          | WebSocket 端点                                           |
| ----------------- | ------------------ | ------------------------------------------------ | ------------------------------------------------------ |
| `Region.CN`（默认）   | `'cn'`             | `https://aieffect-cn-api.musiclibservice.com/`   | `wss://aieffect-cn-api.musiclibservice.com/ws-conn/`   |
| `Region.Overseas` | `'overseas'`       | `https://aieffect-trtc-api.musiclibservice.com/` | `wss://aieffect-trtc-api.musiclibservice.com/ws-conn/` |

### Status

协议下发的**任务状态**，以字符串字面量类型与常量导出：

```ts
type Status = 'connecting' | 'on_live' | 'ending' | 'ended' | 'failed';

const StatusConnecting: Status; // 'connecting'
const StatusOnLive: Status;     // 'on_live'
const StatusEnding: Status;     // 'ending'
const StatusEnded: Status;      // 'ended'
const StatusFailed: Status;     // 'failed'
```

### describeClientOptions

以脱敏形式描述 `ClientOptions`，用于日志输出。

```ts
function describeClientOptions(o: ClientOptions): string;
```

返回形如 `ClientOptions{region=cn sdkAppId=1400000000 secretKey=[redacted] ...}` 的字符串：把 `secretKey` 与 `tencentCloudSecretKey` 整值替换为 `[redacted]`，其余字段以明文输出以便排查配置问题；`tencentCloudSecretId` 不属密钥，但也只以 `set` / `unset` 形式出现，不输出值。

### 导出清单

| 类别 | 导出                                                                                                                                     |
| -- | -------------------------------------------------------------------------------------------------------------------------------------- |
| 类  | `Client`、`Session`、`ResManager`、`AvatarKitError`                                                                                           |
| 函数 | `createClient`、`describeClientOptions`、`regionToString`、`stateToString`、`isTerminalState`、`eventTypeToString`、`isAvatarKitError`、`asAvatarKitError`、`dispositionOf` |
| 枚举 | `Region`、`Resolution`、`Moderation`、`State`、`EventType`、`Code`、`Disposition`、`ResourceStatus`、`ResourceRequestType`、`ResourceMediaType`、`TTSModel` |
| 常量 | `StatusConnecting`、`StatusOnLive`、`StatusEnding`、`StatusEnded`、`StatusFailed`                                                          |
| 类型 | `ClientOptions`、`Logger`、`SessionOptions`、`AvatarSpec`、`RtcInfo`、`Event`、`EventHandler`、`LiveInfo`、`HostedRtcInfo`、`Status`、`Resource`、`ResourceResult`、`ResourceListResult` |

---

## 约束与限制

### 常量

| 项                | 值                                           |
| ---------------- | ------------------------------------------- |
| 音频采样格式           | 24 kHz / 单声道 / s16le                         |
| 音频分片大小           | 960 字节（20 ms），单帧上限 1 MiB                    |
| WebSocket 握手超时   | 5s                                          |
| 初始化等待上限          | 35s                                         |
| 控制指令等待上限         | 15s（`action` / `interrupt`）                 |
| `resetPose` 等待上限 | 10s（SDK 另留 2s 余量）                           |
| `close()` 等待上限 | 等待 `DeleteAck` 最多 10 秒，受理后再最多等待 10 秒，直到 WebSocket 关闭或本地进入终态 |
| 单条消息写超时          | 3s                                          |
| `ResourceName` 规则 | `[A-Za-z0-9_-]{1,64}` | 三个创建方法留空由服务端生成 16 位 base36 随机串；查询 / 删除必须非空 |
| 资源素材地址长度上限 | 2048 字符 | 三个创建方法的 URL 参数；仅允许 `http(s)://`、端口 80/443，禁止私有/回环/保留 IP 字面量（SSRF 防护） |
| 音色语言长度上限 | 16 个字符（按码点） | `createVoiceResource` 的 `language` |
| `describeResourceList` 的 `limit` 默认 | 20 | 传 `0` 表示不传该字段；非零取值 `1`–`100` |
| `describeResourceList` 的 `offset` 上限 | 5000 | `0` 表示第一页 |

### 不可配置项

以下行为由 SDK 按固定值运行，**不开放配置**：

| 项      | 固定值                                     | 说明                       |
| ------ | --------------------------------------- | ------------------------ |
| 业务帧保活  | 20s 无上行即注入静音帧                           | 协议上限 30s，留余量；静音是唯一无副作用的业务帧 |
| 心跳     | 每 10s 发送 ping，20s 无任何入站数据判定连接失效         | —                        |
| 重连     | 3 次 / 25s 窗口 / `[0, 500ms, 2s]` 退避      | 始终开启，不可关闭                |
| 首次启动重试 | 总共最多尝试两次，重试前等 1 秒 | 仅对握手 HTTP 502/503、可识别为误路由的 HTTP 200 或服务端 `InitTimeout` 生效 |
| 背压策略   | 阻塞至写超时                                  | 不提供丢帧模式                  |
| 媒体模式   | 固定 `video`                              | 协议无第二种合法取值               |

### 并发与事件循环

| 项         | 说明                                                                       |
| --------- | ------------------------------------------------------------------------ |
| `Client`  | 无状态，可在任意多个并发请求间共享                                                        |
| `ResManager` | 无自身可变状态，方法可并发调用，无需加锁；不启动后台定时器、不缓存结果 |
| `Session` | 方法可并发调用（多个 Promise 同时进行）；`sendAudio` 内部加锁串行，保证帧序                          |
| handler   | 在 SDK 事件队列中同步串行执行，**长时间同步计算会阻塞整个事件循环**，耗时操作请异步化                           |
| 进程退出      | SDK 内部定时器均 `unref()`，不会单独阻止进程退出；但活跃的 WebSocket 连接会保持进程存活，退出前请 `close()`。`ResManager` 不启动任何定时器 |

### 安全注意

- **密钥与签名**：会话控制面用 `secretKey` 签发 `UserSig`，管理面用 `tencentCloudSecretId` / `tencentCloudSecretKey` 生成 TC3 签名；两个 `SecretKey` 都是需要保管的秘密。不要直接打印 `ClientOptions`（用 `describeClientOptions`），`UserSig` / `Authorization` 不会写入日志、指标与错误消息。
- **调用方鉴权**：业务后端在调用 `createAvatarSession` 之前必须完成自己的用户鉴权，并确认其有权使用所请求的用户身份和资源；SDK 只负责「用密钥签名」。
- **素材 URL 与 SSRF**：`ResManager` 的三个创建方法已在本地拒绝私有/回环/保留 IP 的字面量 host，但域名解析后的地址由服务端拉取，调用方仍须自行把关来源可信性；`AvatarSpec.imageUrl` 同理。

