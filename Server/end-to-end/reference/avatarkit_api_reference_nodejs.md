# AvatarKit Node.js SDK API 参考

> 本文档面向**后端开发者**，完整列出 `@tencent-rtc/avatarkit` 的导出类型、函数与方法。  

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

AvatarKit 是面向后端开发者的 Node.js / TypeScript SDK，封装「实时虚拟人特效」协议。

整体涉及四个角色：

| 角色                          | 说明                                                        |
| --------------------------- | --------------------------------------------------------- |
| **APP 客户端**                 | 终端用户侧应用。通过 RTC **订阅并播放**实时虚拟人的音视频流                          |
| **业务后端 + AvatarKit SDK** | 你的服务端，集成本 SDK。负责创建任务、监听状态、下发控制/更新指令、关闭任务，并把进房信息交给 APP 客户端 |
| **实时虚拟人特效后端服务**               | 渲染服务。接收 SDK 的 HTTP 请求，驱动实时虚拟人生成音视频，并**推流到 RTC 房间**          |
| **RTC**                     | 实时音视频通道。承载实时虚拟人画面与声音的下行传输，**本协议恒为托管 RTC**                   |

#### 核心流程

- **控制面**（业务后端 ⇄ 实时虚拟人特效后端服务）：纯 HTTP 请求，由 AvatarKit SDK 封装；SDK 内部为每个会话维护一个独立的后台定时器（supervisor），负责建流轮询与保活心跳。
- **媒体面**（实时虚拟人特效后端服务 → RTC → APP 客户端）：实时虚拟人音视频不经过业务后端，由服务直接推到 RTC，APP 客户端通过 RTC SDK 订阅。
- **进房信息**：首次进入 `State.Live` 时，由 `Event.liveInfo.rtc` 下发；也可读取 `session.liveInfo` 或 `await session.waitLive()`。业务后端将其中的客户端进房凭证交给 APP。
- **管理面**（业务后端 ⇄ 腾讯云 API 3.0）：`client.getSessionManager()` 返回 `SessionManager`，提供任务信息只读查询；`client.getResManager()` 返回 `ResManager`，提供资源库资源的创建/查询/删除。
- **资源引用**：`resourceName` / `avatarResourceName` / `voiceResourceName` 在会话方法中仍是不透明字符串；可用 `ResManager` 的 `createAvatarResource` / `createVoiceResource` / `createFileResource` 创建、查询到 `Ready` 后传入。

#### 时序图

```mermaid
sequenceDiagram
    autonumber
    participant APP as APP 客户端
    participant BE as 业务后端 (AvatarKit SDK)
    participant AV as 实时虚拟人后端服务
    participant RTC as RTC

    BE->>AV: client.createAvatarSession(avatar / ttsConfig / mediaConfig / recording?)
    AV-->>BE: Session（State.Connecting，taskId 已返回）
    Note over BE,AV: 建流由服务端后台异步进行<br/>SDK 内部自动轮询状态

    BE->>BE: session.on(EventType.StateChanged, handler)
    Note over BE: 可读取 session.state / session.liveInfo 对齐当前状态<br/>避免事件注册晚于首次状态迁移
    AV-->>BE: EventType.StateChanged(State.Live, liveInfo)
    Note over BE: liveInfo.rtc 恒为托管 RTC 进房凭证

    BE->>APP: 下发 APP 进房凭证（appId / roomId / userId / token）
    APP->>RTC: 使用托管凭证进房并订阅实时虚拟人流
    AV->>RTC: 实时虚拟人音视频流推送到房间
    RTC-->>APP: 播放实时虚拟人画面与声音

    loop 会话期间（State.Live）
        BE->>AV: session.speak / action / ask（文本指令，按需）
        BE->>AV: session.update / transition / interrupt / resetPose（按需）
        AV-->>BE: 受理即 resolve，不同步等待执行结果
        AV->>RTC: 持续推送驱动后的音视频
        RTC-->>APP: 下行播放
    end

    Note over BE,AV: SDK 内部自动定时保活，无需业务后端调用<br/>保活瞬时失败通过 EventType.Warning 通知

    BE->>AV: await session.close()
    AV-->>BE: EventType.StateChanged(State.Ended)
    Note over BE,AV: close resolve 表示已结束或任务已不存在；失败时按错误重试 close
```

#### 托管 RTC

本协议**不支持自有 RTC**：`CreateAvatarEffect` 没有 RTC 入参，`DescribeAvatarEffect` 返回的 `RTCInfo` 恒为服务端分配的托管 RTC。因此：

- `liveInfo.rtc` 永远有值；
- `SessionOptions` 不提供 `rtc` 字段；
- `recording`（录制开关）在托管 RTC 场景下始终有效，无需额外判断。

### 安装与导入

**方式一：从本地 tgz 包安装（[下载地址](https://mediacloud-76607.gzc.vod.tencent-cloud.com/cloudeffect/download/TCloudAvatar/latest/tencent-rtc-avatarkit-nodejs-latest.tgz)）**

```bash
# 使用本地路径安装
npm install /path/to/tencent-rtc-avatarkit-nodejs-<version>.tgz

# 或使用 URL 安装（包托管在内网制品库 / 文件服务时）
npm install https://mediacloud-76607.gzc.vod.tencent-cloud.com/cloudeffect/download/TCloudAvatar/latest/tencent-rtc-avatarkit-nodejs-latest.tgz
```

- 安装后 `package.json` 的 `dependencies` 中会记录为 `file:` 路径或 URL，运行期依赖 `tls-sig-api-v2` 会自动安装（需要可用的 npm 源）。
- 升级时使用新版本的 tgz 重新执行 `npm install <新包路径>` 即可。
- 使用 pnpm / yarn 同理：`pnpm add /path/to/xxx.tgz`、`yarn add file:/path/to/xxx.tgz`。

**方式二（暂不支持）：从 npm 仓库安装**

```bash
npm install @tencent-rtc/avatarkit
```

导入方式与 npm 安装完全一致：

```ts
// TypeScript / ESM 风格
import { createClient, Region, EventType, State, AvatarKitError, Code } from '@tencent-rtc/avatarkit';

// CommonJS
const { createClient, Region, EventType, State } = require('@tencent-rtc/avatarkit');
```

产物为 CommonJS（`dist/index.js`），并附带类型声明（`dist/index.d.ts`），TypeScript 项目无需额外安装类型包。

### 依赖与运行环境

| 项       | 说明                                                                       |
| ------- | ------------------------------------------------------------------------ |
| Node.js | 18.0.0 及以上（依赖原生 `fetch` / `AbortController` / `AbortSignal`）                  |
| 运行期依赖   | `tls-sig-api-v2`（腾讯云官方 UserSig 签发实现）；TC3-HMAC-SHA256 签名使用 Node 内置 `crypto` |
| 媒体面     | 不涉及。SDK 只做控制面 HTTP 封装，不处理音频/视频                                           |

---

## 快速开始

运行示例前，请设置 `TRTC_SDK_SECRET_KEY`。示例中的 `TENCENTCLOUD_SECRET_ID` / `TENCENTCLOUD_SECRET_KEY` 仅在额外使用 `SessionManager` / `ResManager` 时需要，未设置不影响本示例。

```ts
import { createClient, EventType, Region, State, TTSModel } from '@tencent-rtc/avatarkit';

async function main() {
  // 启动期：配置一个应用（sdkAppId + 该应用的 SDK 密钥），配置错误在此同步抛出
  const client = createClient({
    region: Region.CN, // 可省略，默认国内；海外必须显式设置 Region.Overseas
    sdkAppId: 1400000000,
    secretKey: process.env.TRTC_SDK_SECRET_KEY!,

    // 以下两个字段从腾讯云控制台获取，仅供 getSessionManager / getResManager 使用（腾讯云 API 3.0）。
    // 不调用管理面门面时全部可不填
    tencentCloudSecretId: process.env.TENCENTCLOUD_SECRET_ID,
    tencentCloudSecretKey: process.env.TENCENTCLOUD_SECRET_KEY,
  });

  const session = await client.createAvatarSession({
    avatar: {
      persona: '你是腾讯云 TRTC 的产品助手小T',
      avatarResourceName: '<avatar-resource-name>',
    },
    ttsConfig: {
      model: TTSModel.Doubao,
      voiceResourceName: '<voice-resource-name>',
    },
    recording: true, // 是否开启录制
  });

  try {
    // 方式一：事件监听（异步回调）。状态变化时回调，进入 State.Live 后可获取托管 RTC 进房凭证。
    // 方式二见下方 waitLive（阻塞等待）。两种方式相互独立，按业务需要任选其一即可。
    session.on(EventType.StateChanged, (e) => {
      if (e.state === State.Live && e.liveInfo?.rtc) {
        // 实际接入时，仅向获授权的 APP 下发 e.liveInfo.rtc。
        console.log('托管 RTC 进房凭证已就绪');
      }
    });

    // 方式二：阻塞等待开播（同步）。无注册竞态；超时由 signal 控制（SDK 另有 90s 建流上限），
    // 建流失败/被关闭时 reject 终态 AvatarKitError。
    const info = await session.waitLive(AbortSignal.timeout(90_000));
    // 实际接入时，仅向获授权的 APP 下发 info.rtc。
    console.log('托管 RTC 进房凭证已就绪');

    // 控制指令在 State.Live 后可用。
    // TTSModel.Doubao 支持 speak；ask 需要 TTSModel.QwenOmni。
    await session.speak('欢迎体验实时虚拟人演示');
    await session.action('挥手'); // 动作控制
    await session.transition({    // 转场切换
      avatarResourceName: '<another-avatar-resource-name>',
      videoResourceNames: ['<transition-video-resource-name>'],
    });
  } finally {
    try {
      await session.close(AbortSignal.timeout(12_000));
    } catch (err) {
      console.error('关闭会话失败:', (err as Error).message);
    }
  }
}

main().catch((err) => console.error(err));
```

---

## Client

`Client` 是应用级门面，**无状态、可在任意多个并发请求间共享、可长期复用**。一个 `Client` 对应一个 TRTC 应用（一个 `sdkAppId` + 一把 `secretKey`）；若使用 `SessionManager` / `ResManager`，再配一组腾讯云 API 密钥。

### createClient

创建 SDK 客户端。**这是唯一会因配置错误同步抛出异常的地方**，配置缺失在启动期即暴露。`opts` 会被立即归一化，之后修改调用方手里的 `ClientOptions` 不影响已构造的 `Client`。

```ts
function createClient(opts: ClientOptions): Client;
// 等价于
Client.create(opts: ClientOptions): Client;
```

#### 参数

| 字段     | 类型              | 是否必填 | 说明                                                                                  |
| ------ | --------------- | ---- | ----------------------------------------------------------------------------------- |
| `opts` | `ClientOptions` | 是    | 客户端配置，见 [ClientOptions](#clientoptions)。其中 `sdkAppId`、`secretKey` 为必填             |

#### 返回值

| 类型      | 说明         |
| ------- | ---------- |
| `Client` | 可复用的客户端实例 |

#### 失败条件

| 条件                                                | 抛出                                    |
| ------------------------------------------------- | ------------------------------------- |
| `region` 为未知枚举值（不是 `Region.CN` / `Region.Overseas`） | 普通 `Error`                            |
| `sdkAppId` 缺失、为 `0` 或非 `uint32` 范围                  | 普通 `Error`                            |
| `secretKey` 缺失或为空字符串                                | `AvatarKitError{ code: Code.SigSecretMissing }` |
| `userSigExpireMs` 小于 `0` 或大于 `30d`（`2592000000`）     | `AvatarKitError{ code: Code.SigExpireInvalid }` |
| `requestTimeoutMs` 小于 `0`                            | 不抛出，使用默认值并通过 `logger.warn` 记录         |

```ts
// region 可省略，默认 Region.CN（国内）
const client = createClient({
  sdkAppId: Number(process.env.TRTC_SDK_APP_ID),
  secretKey: process.env.TRTC_SDK_SECRET_KEY!,
});
```

### ClientOptions

```ts
interface ClientOptions {
  region?: Region;
  fetchImpl?: typeof fetch;
  requestTimeoutMs?: number;

  sdkAppId: number;
  secretKey: string;
  userSigExpireMs?: number;

  // 以下两个字段仅供 getSessionManager / getResManager 使用（腾讯云 API 3.0）。
  // 不调用管理面门面时可不填
  tencentCloudSecretId?: string;
  tencentCloudSecretKey?: string;

  createRetryMaxAttempts?: number;
  createRetryBackoffMs?: number[];

  logger?: Logger;
}
```

`createClient` 的参数。**除 `sdkAppId`、`secretKey` 外，其余字段缺省表示「使用默认值」**；`tencentCloudSecretId` / `tencentCloudSecretKey` 缺省表示「不启用腾讯云 API 3.0 管理面」。

| 字段                       | 类型             | 是否必填 | 说明                                                                                               |
| ------------------------ | -------------- | ---- | ------------------------------------------------------------------------------------------------ |
| `region`                 | `Region`       | 否    | 服务部署区域，见 [Region](#region)。默认 `Region.CN`（国内）；海外须设为 `Region.Overseas`。未知枚举值会令 `createClient` 抛错 |
| `fetchImpl`              | `typeof fetch` | 否    | 覆盖内部 HTTP 实现，用于注入自定义 dispatcher / 代理 / 测试环境域名重写。默认使用 Node 原生 `fetch` 并复用连接                       |
| `requestTimeoutMs`       | `number`       | 否    | 单次 HTTP 请求超时（毫秒）。默认 `10000`（10s）                                                                 |
| `sdkAppId`               | `number`       | 是    | TRTC 应用 ID，取值 `1`–`4294967295`。为 `0` 时 `createClient` 抛错                                         |
| `secretKey`              | `string`       | 是    | 该应用的 SDK 密钥。为空时 `createClient` 抛错                                                                 |
| `userSigExpireMs`        | `number`       | 否    | 签名有效期（毫秒）。默认 `86400000`（24h），上限 `30d`；有效值至少 `1000`（签发以秒为单位），越界抛错                                |
| `tencentCloudSecretId`   | `string`       | 条件必填 | 腾讯云 API 密钥 `SecretId`，用于 `TC3-HMAC-SHA256` 签名的 `Credential`。**使用管理面门面时必填**；`createClient` 不校验      |
| `tencentCloudSecretKey`  | `string`       | 条件必填 | 腾讯云 API 密钥 `SecretKey`，TC3 签名密钥。**与 `secretKey` 不是同一凭证，不能互相替代**；使用管理面门面时必填；`createClient` 不校验   |
| `createRetryMaxAttempts` | `number`       | 否    | `createAvatarSession` HTTP 创建阶段的总尝试次数。缺省、`0` 或 `1` 表示不重试                                          |
| `createRetryBackoffMs`   | `number[]`     | 否    | 每次重试前的等待毫秒数列表；用尽后复用最后一个值；为空表示立即重试                                                                |
| `logger`                 | `Logger`       | 否    | 结构化日志器，见 [Logger](#logger)。默认写 `console`                                                          |

**不要直接打印 `ClientOptions` 对象**：`console.log` / `JSON.stringify` 会原样输出密钥。需要描述配置时使用 `describeClientOptions(opts)`，它恒返回 `'ClientOptions{[redacted]}'`。SDK 内部以不可导出类型承载密钥，日志、指标与错误消息中均不会出现 `secretKey` / `tencentCloudSecretKey` / `UserSig` / `Authorization`。

#### Region

**可选，默认 `Region.CN`（国内）**。`region` 决定 HTTP 请求的域名。

```ts
// 国内：可省略 region
createClient({ /* ... */ });

// 海外：必须显式设置
createClient({ region: Region.Overseas, /* ... */ });
```

> **使用海外服务的后端开发者务必显式设置 `Region.Overseas`**。忘记设置时 SDK 会静默使用国内域名，表现为「能创建但连不上」或鉴权失败，而不会在 `createClient` 报错。

#### sdkAppId

`sdkAppId` 标识应用，同时决定计费归属与密钥归属，因此必须与 `secretKey` 成对配置。

#### secretKey

取自 TRTC 控制台「应用管理 → 应用信息 → 应用概览 → SDK 密钥」。

> 密钥用于签发 `UserSig`（会话控制面 5 个 Action 的请求体都携带 `UserSig` 鉴权）。
>
> 若还使用 `SessionManager` / `ResManager`，需**另行**配置腾讯云 API 密钥 `tencentCloudSecretId` / `tencentCloudSecretKey`，见下。两套凭证互不替代。

#### userSigExpireMs

```ts
createClient({ userSigExpireMs: 2 * 60 * 60 * 1000, /* ... */ });
```

> 本协议下 **每次 HTTP 请求的请求体都要带 `UserSig`**。SDK 只在 `createAvatarSession` 时签发一次，之后 `DescribeAvatarEffect` / `ModifyAvatarEffect` / `KeepAliveAvatarEffect` / `DeleteAvatarEffect` **全部复用同一个签名值**，不重新签发。签名过期不会自动续签，后续请求会因 `UnauthorizedOperation` 失败；在 `State.Live` 阶段，保活连续 3 次非 `ResourceNotFound` 失败后会话会被本地判定为 `State.Failed`。因此请保证 `userSigExpireMs` 不短于预期的会话时长（默认 `24h` 已远大于单次会话时长）。

#### tencentCloudSecretId / tencentCloudSecretKey

**仅在使用 `SessionManager` / `ResManager` 时需要**。这两组接口按腾讯云 API 3.0 调用，`tencentCloudSecretId` / `tencentCloudSecretKey` 是云 API 密钥，用于 `TC3-HMAC-SHA256` 签名。**请求体不需要调用方账号 ID `AppId`**；账号归属由签名凭证与服务端校验，`SdkAppId` 由 `sdkAppId` 自动填充。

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
| `getSessionManager` / `getResManager` 校验 | 两者必须齐全（均为非空字符串），任一缺失抛出 `AvatarKitError{ code: Code.InvalidRequest }`，不发请求 |
| 与 `region` 的关系 | 域名固定 `https://trtc.tencentcloudapi.com/`；`X-TC-Region` 随 `region` 变化：`Region.CN`（默认）使用 `ap-shanghai`，`Region.Overseas` 使用 `ap-singapore` |
| 脱敏 | `tencentCloudSecretKey` 与 `secretKey` 同样脱敏；`tencentCloudSecretId` 不属密钥，但日志中也不主动打印 |

> **服务器时钟**：`X-TC-Timestamp` 与服务端时间偏差超过 5 分钟会返回 `AuthFailure.SignatureExpire`。

#### fetchImpl

可用于注入自定义 dispatcher、代理或测试环境域名重写。**会话控制面与云 API 3.0 管理面共用该 HTTP 实现与 `requestTimeoutMs`**，但请求域名不同；注入的实现需兼容标准 `fetch` 签名并支持 `AbortSignal`。

#### createRetryMaxAttempts / createRetryBackoffMs

配置 `createAvatarSession` 的 HTTP 创建阶段重试。**默认不重试**（创建的是计费任务，盲重试会重复建任务）。重试时复用同一个 `requestId`。

```ts
const client = createClient({
  region: Region.CN,
  sdkAppId: Number(process.env.TRTC_SDK_APP_ID),
  secretKey: process.env.TRTC_SDK_SECRET_KEY!,
  createRetryMaxAttempts: 3,
  createRetryBackoffMs: [0, 500, 1000],
});
```

**仅在以下错误码上重试**：`Code.RequestLimitExceeded`、`Code.InternalError`。其余错误码（`Code.MissingParameter`、`Code.InvalidParameter`、`Code.OperationDenied`、`Code.ResourceNotFound` 等）一律不重试。重试等待期间 `signal` 被取消时抛出 `Code.Timeout`。

#### Logger

```ts
interface Logger {
  debug(msg: string, meta?: Record<string, unknown>): void;
  info(msg: string, meta?: Record<string, unknown>): void;
  warn(msg: string, meta?: Record<string, unknown>): void;
  error(msg: string, meta?: Record<string, unknown>): void;
}
```

缺省时回退到写 `console` 的实现（`debug` 级别静默）。可直接适配 pino / winston 等日志库。SDK 保证日志中不出现密钥、`UserSig`、`Authorization` 等敏感串；`taskId` 不敏感，可以出现在日志里。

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

### getSessionManager

获取**任务信息查询**门面。与 `createAvatarSession` 同级，无状态、可长期复用、可在并发请求间共享，不启动后台定时器。

```ts
class Client {
  getSessionManager(): SessionManager;
}
```

凭证缺失时抛出 `AvatarKitError{ code: Code.InvalidRequest }`（`tencentCloudSecretId` / `tencentCloudSecretKey` 任一缺失），不发请求。详见 [会话管理（SessionManager）](#会话管理sessionmanager)。

### getResManager

获取**资源管理**门面。与 `createAvatarSession`、`getSessionManager` 同级，无状态、可长期复用，不启动后台定时器。

```ts
class Client {
  getResManager(): ResManager;
}
```

凭证缺失时抛出 `AvatarKitError{ code: Code.InvalidRequest }`。详见 [资源管理（ResManager）](#资源管理resmanager)。

```ts
const client = createClient({
  sdkAppId: 1400000000,
  secretKey: process.env.TRTC_SDK_SECRET_KEY!,
  tencentCloudSecretId: process.env.TENCENTCLOUD_SECRET_ID,
  tencentCloudSecretKey: process.env.TENCENTCLOUD_SECRET_KEY,
});
const sessionMgr = client.getSessionManager();
const resMgr = client.getResManager();
```

---

## 创建会话

### createAvatarSession

创建一个实时虚拟人特效任务，返回处于 `State.Connecting` 的 `Session`。业务后端代表 APP 创建任务前，应先认证调用者，再确认其有权使用所请求的用户身份和资源。

建流在服务端后台异步进行；SDK 在返回前已启动内部轮询定时器（supervisor），调用方不需要、也不应该自己写轮询循环。创建即开始。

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

`SessionOptions` 结构：

```ts
interface SessionOptions {
  userId?: string;
  model?: Model;
  avatar: AvatarSpec;
  ttsConfig: TTSConfig;
  mediaConfig?: MediaConfig;
  llmConfig?: LLMConfig;
  vad?: VADConfig;
  recording?: boolean;
  moderation?: Moderation;
  requestId?: string;
}
```

| 字段            | 类型            | 是否必填 | 默认值 / 说明                                                                        |
| ------------- | ------------- | ---- | ------------------------------------------------------------------------------- |
| `userId`      | `string`      | 否    | 业务侧用户标识，用于签发 `UserSig`。缺省时 SDK 自动填充固定占位值 `__avatar_sign_user__`（仅用于签名 identifier，不影响业务） |
| `model`       | `Model`       | 否    | 后端模型。缺省表示服务端默认 `avatar_vu_v1`，见 [Model](#model)                                  |
| `avatar`      | `AvatarSpec`  | 是    | 实时虚拟人形象与人设，见 [AvatarSpec](#avatarspec)                                            |
| `ttsConfig`   | `TTSConfig`   | 是    | 语音模型与音色，见 [TTSConfig](#ttsconfig)                                               |
| `mediaConfig` | `MediaConfig` | 否    | 媒体参数，见 [MediaConfig](#mediaconfig)                                              |
| `llmConfig`   | `LLMConfig`   | 否    | 大模型配置。`undefined` 表示不传该字段，交给服务端默认                                              |
| `vad`         | `VADConfig`   | 否    | 说话结束/轮次判断参数。`undefined` 表示不传该字段，交给服务端默认                                       |
| `recording`   | `boolean`     | 否    | 是否开启录制，默认 `false`                              |
| `moderation`  | `Moderation`  | 否    | 内容审核模式。缺省为服务端默认策略                                                                |
| `requestId`   | `string`      | 否    | 幂等标识。为空时自动生成；创建阶段重试时复用同一个                                                      |

各嵌套结构的本地校验规则：

| 字段                                                    | 必填  | 本地校验                                                                                       |
| ----------------------------------------------------- | --- | ------------------------------------------------------------------------------------------ |
| `avatar.persona`                                      | 是   | 非空，≤5000 个 UTF-8 字符                                                                        |
| `avatar.avatarResourceName` / `avatar.imageUrl`        | 二选一 | 同时提供或都未提供 → `Code.InvalidRequest`，不发请求                                                      |
| `avatar.imageUrl`                                     | —   | 必须以 `http://` 或 `https://` 开头 → 否则 `Code.InvalidRequest`。**推荐优先使用 `avatarResourceName`**   |
| `ttsConfig.model`                                     | 是   | 只能是 `TTSModel.QwenOmni`(0) / `TTSModel.Doubao`(1)                                          |
| `ttsConfig.voiceResourceName` / `ttsConfig.voiceId`    | 二选一 | 同时提供或都未提供 → `Code.InvalidRequest`，不发请求                                                      |
| `ttsConfig.welcomeMessage`                            | 否   | ≤200 个 UTF-8 字符                                                                            |
| `mediaConfig.resolution`                              | 否   | `undefined` / `720p` / `1080p` / `2k`                                                     |
| `mediaConfig.callMode`                                | 否   | `undefined`（=video）/ `video` / `audio`                                                    |
| `llmConfig.temperature`                               | 否   | `[0.0, 2.0)`（仅 `llmConfig !== undefined` 时校验）                                              |
| `llmConfig.maxTokens`                                 | 否   | `[1, 65536]`（仅 `llmConfig !== undefined` 时校验）                                             |
| `vad.mode`                                            | 否   | 只能是 `VADMode.Filter`(0) / `VADMode.Interrupt`(1)（仅 `vad !== undefined` 时校验）                 |
| `vad.threshold`                                       | 否   | `[0, 1.0]`。仅 `Mode=0` 时服务端生效，但 SDK 不因 `Mode=1` 而跳过范围校验                                     |
| `vad.audioFinishDelayMs`                              | 否   | `[200, 6000]`                                                                              |
| `vad.proactiveChatDelayMs`                             | 否   | `0` 或 `[500, 30000]`                                                                      |
| `recording`                                           | 否   | 无额外校验                                                                                    |
| `moderation`                                          | 否   | `undefined` / `strict` / `disabled`                                                        |

#### 返回值

| 类型               | 说明                                                      |
| ---------------- | ------------------------------------------------------- |
| `Promise<Session>` | 状态为 `State.Connecting`：任务已创建，服务端正在异步建流；SDK 内部已启动轮询      |
| reject            | 失败时 reject `AvatarKitError`，`phase` 为 `"create"`           |

#### 失败条件

| 条件                                                                  | 结果                                            |
| ------------------------------------------------------------------- | --------------------------------------------- |
| `avatar.persona` 为空或超过 5000 个 UTF-8 字符                              | `AvatarKitError{ code: Code.InvalidRequest }`，不发请求 |
| `avatar.avatarResourceName` 与 `avatar.imageUrl` 同时提供或都未提供             | `AvatarKitError{ code: Code.InvalidRequest }`，不发请求 |
| `avatar.imageUrl` 不是 `http://` / `https://` 开头                        | `AvatarKitError{ code: Code.InvalidRequest }`，不发请求 |
| `ttsConfig.model` 不是 `0` / `1`                                       | `AvatarKitError{ code: Code.InvalidRequest }`，不发请求 |
| `ttsConfig.voiceResourceName` 与 `ttsConfig.voiceId` 同时提供或都未提供         | `AvatarKitError{ code: Code.InvalidRequest }`，不发请求 |
| `welcomeMessage` / `resolution` / `callMode` / `moderation` 非法         | `AvatarKitError{ code: Code.InvalidRequest }`，不发请求 |
| `llmConfig` / `vad` 中的字段越界                                           | `AvatarKitError{ code: Code.InvalidRequest }`，不发请求 |
| 签名生成失败                                                              | `AvatarKitError{ code: Code.SigGenerateFailed, phase: 'create' }` |
| 网络错误 / 请求超时 / `signal` 取消                                            | `AvatarKitError{ code: Code.Transport 或 Code.Timeout }` |
| 服务端返回业务错误（HTTP 仍为 200）                                              | `AvatarKitError`，`code` 为服务端错误码                    |

```ts
import { asAvatarKitError, Code, Session, TTSModel } from '@tencent-rtc/avatarkit';

let session: Session;
try {
  session = await client.createAvatarSession({
    avatar: { persona: '你是一位实时虚拟人助手', avatarResourceName: 'res_avatar_001' },
    ttsConfig: { model: TTSModel.Doubao, voiceResourceName: 'res_voice_001' },
  });
} catch (err) {
  const e = asAvatarKitError(err);
  if (e?.code === Code.InvalidParameter) {
    // 服务端参数错误
  }
  throw err;
}
```

> **HTTP 恒返回 200**：成败只看响应体里的 `Error` 字段，Promise reject 即失败。SDK 已完成解包，你不需要判断状态码。
>
> `CreateAvatarEffect` 响应**不含任何进房信息**，进房凭证只能通过 `EventType.StateChanged`（首次 `State.Live`）、`session.liveInfo` 或 `session.waitLive()` 获取。

---

### AvatarSpec

实时虚拟人形象与人设。

```ts
interface AvatarSpec {
  persona: string;
  avatarResourceName?: string;
  imageUrl?: string;
}
```

| 字段                   | 类型       | 是否必填 | 说明                                                                                                     |
| -------------------- | -------- | ---- | ------------------------------------------------------------------------------------------------------ |
| `persona`            | `string` | 是    | 人设提示词（角色性格/语气等），非空，≤5000 个 UTF-8 字符                                                                    |
| `avatarResourceName` | `string` | 条件必填 | 资源库中的**实时虚拟人资源名**。与 `imageUrl` **二选一**。**推荐使用**，生效延迟低                                                    |
| `imageUrl`           | `string` | 条件必填 | 自定义形象图片地址，仅支持 `http(s)://`。与 `avatarResourceName` **二选一**。会触发服务端**同步内容审核**，生效延迟更高，审核不可用或不通过可能导致请求/任务失败 |

```ts
// 使用资源库实时虚拟人资源（推荐）
{ persona: '你是一位实时虚拟人助手', avatarResourceName: '<avatar-resource-name>' }

// 使用自定义图片（触发同步审核）
{ persona: '你是一位实时虚拟人助手', imageUrl: 'https://example.com/avatar.png' }
```

---

### Model

后端模型。

```ts
enum Model {
  Default = '',              // 服务端默认
  AvatarVUV1 = 'avatar_vu_v1',
  AvatarVUV2 = 'avatar_vu_v2',
}
```

| 成员                 | 值                | 说明                       |
| ------------------ | ---------------- | ------------------------ |
| `Model.Default`    | `''`             | 不设置，使用服务端默认值  |
| `Model.AvatarVUV1` | `"avatar_vu_v1"` | avatar_vu_v1             |
| `Model.AvatarVUV2` | `"avatar_vu_v2"` | avatar_vu_v2             |

---

### TTSModel

语音模型。**创建后不可修改**（`update` 不支持修改 `model` 与 `welcomeMessage`）。

```ts
enum TTSModel {
  QwenOmni = 0, // qwen_omni
  Doubao = 1,   // doubao
}
```

不同模型对文本类指令的支持不同：

| 指令                                  | `model=0`（qwen_omni） | `model=1`（doubao） |
| ----------------------------------- | :------------------: | :---------------: |
| `ask`（`TextQuery`）                  |          支持          |        不支持        |
| `speak`（`TextControl` + `voice`）    |          不支持         |         支持        |
| `action`（`TextControl` + `act`）     |          支持          |         支持        |

> 协议本身对不支持的组合**不做发送前拦截**（接口仍返回成功，但实际不会生效）。本 SDK 在本地提前拦截 `speak` / `ask` 的不支持组合，抛 `Code.UnsupportedOperation`；详见 [speak](#speak) 与 [ask](#ask)。`action` / `transition` / `update` 不受此模型约束。

---

### TTSConfig

语音模型与音色。

```ts
interface TTSConfig {
  model: TTSModel;
  voiceResourceName?: string;
  voiceId?: string;
  welcomeMessage?: string;
}
```

| 字段                  | 类型         | 是否必填 | 说明                                           |
| ------------------- | ---------- | ---- | -------------------------------------------- |
| `model`             | `TTSModel` | 是    | 语音模型：`0` = qwen_omni / `1` = doubao。创建后不可修改  |
| `voiceResourceName` | `string`   | 条件必填 | 资源库中的**音色资源名**。与 `voiceId` **二选一**，推荐使用   |
| `voiceId`           | `string`   | 条件必填 | **平台公共预设音色**名称。与 `voiceResourceName` **二选一** |
| `welcomeMessage`    | `string`   | 否    | 实时虚拟人开场白指令，≤200 个 UTF-8 字符。创建后不可修改             |

---

### MediaConfig

媒体参数。

```ts
interface MediaConfig {
  resolution?: Resolution;
  callMode?: CallMode;
}
```

#### Resolution

输出分辨率。均为小写。

```ts
enum Resolution {
  Default = '',     // 省略该字段，服务端按 720p 处理
  P720 = '720p',
  P1080 = '1080p',
  K2 = '2k',
}
```

| 成员 | 值 | 说明 |
|---|---|---|
| `Resolution.Default` | `''` | 不设置，使用服务端默认 `720p` |
| `Resolution.P720` | `"720p"` | 720p |
| `Resolution.P1080` | `"1080p"` | 1080p |
| `Resolution.K2` | `"2k"` | 2K |

#### CallMode

会话形态。

```ts
enum CallMode {
  Default = '',      // 服务端按 video 处理
  Video = 'video',   // 实时虚拟人出画面 + 语音
  Audio = 'audio',   // 仅语音、无视频轨
}
```

| 成员 | 值 | 说明 |
|---|---|---|
| `CallMode.Default` | `''` | 不设置，服务端按 `video` 处理 |
| `CallMode.Video` | `"video"` | 实时虚拟人出画面 + 语音，客户端订阅 RTC 音视频流 |
| `CallMode.Audio` | `"audio"` | 仅语音、无视频轨，客户端只订阅音频流 |

---

### LLMConfig

大模型参数。**在 `SessionOptions` 中用可选对象承载**。

```ts
interface LLMConfig {
  temperature?: number;
  maxTokens?: number;
}
```

| 字段 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `temperature` | `number` | 否 | 采样温度 `[0.0, 2.0)`，服务端默认 `0.7` |
| `maxTokens` | `number` | 否 | 单轮回复最大 token 数 `[1, 65536]`，服务端默认 `1024` |

> **为什么用可选对象**：`temperature: 0` 是合法的显式输入（代表完全确定性输出），不能用「未设置」与零值混淆。`undefined` 表示不传该对象、交给服务端默认；提供对象时，只有显式赋值的字段会被发送，SDK 不做零值猜测。传 `{}` 与不传对象在请求体上都等价于「该对象内无字段」。

---

### VADMode

说话结束/打断的判断策略。

```ts
enum VADMode {
  Filter = 0,    // 默认：过滤附和/背景音，不因附和声误打断
  Interrupt = 1, // 用户开口即打断当前响应
}
```

### VADConfig

说话结束与轮次判断参数。**在 `SessionOptions` 中用可选对象承载**。

```ts
interface VADConfig {
  mode?: VADMode;
  threshold?: number;
  audioFinishDelayMs?: number;
  proactiveChatDelayMs?: number;
}
```

| 字段 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `mode` | `VADMode` | 否 | 轮次判断模式，默认 `0`（过滤附和和背景音，不因附和声误打断）；`1` = 用户开口即打断当前响应 |
| `threshold` | `number` | 否 | 拟声词、嘈杂声屏蔽力度 `[0, 1.0]`，服务端默认 `0.5`；**仅 `Mode=0` 时生效** |
| `audioFinishDelayMs` | `number` | 否 | 语音结束后静音多久触发响应，单位毫秒 `[200, 6000]`，服务端默认 `400`；**仅 `Mode=0` 时生效** |
| `proactiveChatDelayMs` | `number` | 否 | 用户静默后多久主动发起对话，单位毫秒；`0` 表示不主动发起（默认，与缺省一致），否则取值 `[500, 30000]` |

---

### Moderation

内容审核模式。

```ts
enum Moderation {
  Default = '',         // 服务端默认策略
  Strict = 'strict',    // 严格审核
  Disabled = 'disabled',// 关闭审核
}
```

| 常量 | 值 | 说明 |
|---|---|---|
| `Moderation.Default` | `''` | 使用服务端默认策略 |
| `Moderation.Strict` | `"strict"` | 严格审核 |
| `Moderation.Disabled` | `"disabled"` | 关闭审核 |

---

## Session 方法

`Session` 代表一次实时虚拟人特效会话（一个服务端任务）。由 `createAvatarSession` 构造（`State.Connecting`），内部 supervisor 自动轮询建流、进入 `State.Live` 后自动保活。**只能通过 `createAvatarSession` 获取，不能自行 `new Session()`**。

控制指令方法（`update` / `transition` / `resetPose` / `interrupt` / `speak` / `action` / `ask`）**仅在 `State.Live` 可用**；其他状态在本地直接 reject，不发请求。

| 方法 | 可用状态 | resolve 的含义 |
| --- | --- | --- |
| `session.state` / `session.liveInfo` / `session.taskId` | 任意 | 只读 getter，本地原子读，不发 HTTP、不阻塞 |
| `waitLive(signal?): Promise<LiveInfo>` | 任意 | 已进入 `State.Live`，返回进房信息 |
| `update(opts, signal?): Promise<void>` | `Live` | 服务端已受理 |
| `transition(opts, signal?): Promise<void>` | `Live` | 服务端已受理 |
| `resetPose(signal?): Promise<void>` | `Live` | 服务端已受理 |
| `interrupt(signal?): Promise<void>` | `Live` | 服务端已受理 |
| `speak(text, signal?): Promise<void>` | `Live`，`TTSModel.Doubao` | 服务端已受理 |
| `action(text, signal?): Promise<void>` | `Live` | 服务端已受理 |
| `ask(text, withAction, signal?): Promise<void>` | `Live`，`TTSModel.QwenOmni` | 服务端已受理 |
| `close(signal?): Promise<void>` | 任意 | 已结束或任务已不存在 |
| `on(event, handler): void` | 任意 | — |

### state / liveInfo / taskId

三个只读 getter，**不发 HTTP 请求、不阻塞**。

```ts
class Session {
  readonly state: State;
  readonly liveInfo: LiveInfo | undefined; // State.Connecting 或终态失败时为 undefined
  readonly taskId: string;                 // 协议 TaskId，不敏感，可以出现在日志里
  // ... 其余方法见下文
}
```

> **事件注册存在竞态**：`createAvatarSession` 返回后 SDK 已立刻开始后台轮询，若轮询很快完成，注册较晚的 `on` 可能错过首次状态迁移。若只需「等到可下发指令」，直接使用 [`waitLive`](#waitlive)，无需自行对齐；需要在进房瞬间响应时，注册 `on` 后读取一次 `session.state` / `session.liveInfo` 对齐当前状态。
>
> SDK **不暴露**主动查询 `DescribeAvatarEffect` 的方法：建流阶段由内部 supervisor 轮询独占，进入 `State.Live` 后改为 `KeepAliveAvatarEffect` 保活兼探活。

### waitLive

等待直到会话进入 `State.Live`，返回进房信息（与 `session.liveInfo` 同一份数据）。**无注册竞态**：会话已 Live 时立即 resolve。

```ts
waitLive(signal?: AbortSignal): Promise<LiveInfo>;
```

| 结果 | 含义 |
| --- | --- |
| resolve `LiveInfo` | 已 Live |
| reject `Code.Timeout` | 调用方 `signal` 先结束（会话不受影响，可继续等待或 `close`） |
| reject `AvatarKitError` | 会话在 Live 前已进入终态（建流失败 / 轮询超时 / 被关闭），为终态原因 |

```ts
const info = await session.waitLive();
deliverToApp(info.rtc);
```

---

### update

热更新会话配置，**或**添加/应用参考图，**或**清除全部参考图。

```ts
update(opts: UpdateOptions, signal?: AbortSignal): Promise<void>;
```

**可用状态**：`State.Live`。

#### 参数

| 字段 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `opts` | `UpdateOptions` | 是 | 更新内容，见下 |
| `signal` | `AbortSignal` | 否 | 控制本次 HTTP 请求 |

```ts
interface UpdateOptions {
  persona?: string;
  voiceResourceName?: string;
  voiceId?: string;
  llmConfig?: LLMConfig;
  referenceImages?: ReferenceImage[];
  clearReferenceImages?: boolean;
}
```

| 字段 | 类型 | 说明 |
|---|---|---|
| `persona` | `string` | 组 A（`UpdateSession`）。可选，`undefined` / `''` = 不更新；非空时 ≤5000 个 UTF-8 字符。**当前播报结束后生效** |
| `voiceResourceName` | `string` | 组 A（`UpdateSession`）。与 `voiceId` 二选一；都为空 = 不更新音色 |
| `voiceId` | `string` | 组 A（`UpdateSession`）。与 `voiceResourceName` 二选一 |
| `llmConfig` | `LLMConfig` | 组 A（`UpdateSession`）。`undefined` = 不更新；下一轮生效 |
| `referenceImages` | `ReferenceImage[]` | 组 B（`ReferenceImageOperation`，`Operation="apply"`）。1~3 张参考图 |
| `clearReferenceImages` | `boolean` | 组 C（`ReferenceImageOperation`，`Operation="clear"`）。`true` 时清除全部参考图 |

#### 三组互斥规则

`UpdateOptions` 的字段分为三组，**有且只能提供一组**，否则本地直接 reject `Code.InvalidRequest`，不发请求：

| 组 | 字段 | 对应协议指令 |
|---|---|---|
| 组 A | `persona` / `voiceResourceName` / `voiceId` / `llmConfig` 中至少一个有值 | `UpdateSession` |
| 组 B | `referenceImages` 非空（1~3 张） | `ReferenceImageOperation{Operation:"apply"}` |
| 组 C | `clearReferenceImages=true` | `ReferenceImageOperation{Operation:"clear", RefImages:[]}` |

- 三组都未提供 → 拦截；
- 同时提供任意两组（例如 `persona` 与 `referenceImages`）→ 拦截；调用方需要拆成两次 `update` 分别下发；
- 组 A 中 `voiceResourceName` 与 `voiceId` 只要有一个非空，就必须恰好一个非空，否则拦截；
- 组 C 为整体清除（协议不支持定点删除）；与 `referenceImages` 同时提供按上条规则拦截。

#### 字段校验

- 组 A：`persona` 非空时 ≤5000 个 UTF-8 字符；`llmConfig` 非 `undefined` 时 `temperature ∈ [0.0, 2.0)`、`maxTokens ∈ [1, 65536]`。
- 组 B：`1 <= referenceImages.length <= 3`；每张参考图见 [ReferenceImage](#referenceimage)；
- 组 C：发出的请求体为 `Operation="clear"` 且 `RefImages=[]`。

#### 返回值

`Promise<void>`：resolve 表示服务端已受理并返回 `Status=on_live`，**不代表更新/参考图渲染已经执行完成**（协议原文：`ReferenceImageOperation` 仅返回受理结果，不同步等待最终渲染结果）；失败时 reject `AvatarKitError`，`phase` 为 `"modify"`。

```ts
// 组 A：热更新人设 / 音色 / 大模型参数
await session.update({
  persona: '回答聚焦实时音视频场景，先给结论再补充要点',
  llmConfig: { temperature: 0.7, maxTokens: 1024 },
});

// 组 B：添加/应用参考图
await session.update({
  referenceImages: [
    { resourceName: '<image-resource-name>', imageId: 'cup-1', sceneType: SceneType.Handheld, description: '让实时虚拟人手持一个钴蓝色陶瓷杯' },
    { imageUrl: 'https://example.com/jacket.png', imageId: 'jacket-1', sceneType: SceneType.Outfit },
  ],
});

// 组 C：清除全部参考图
await session.update({ clearReferenceImages: true });
```

---

### ReferenceImage

参考图条目，由 `UpdateOptions.referenceImages` 使用。

```ts
interface ReferenceImage {
  resourceName?: string;
  imageUrl?: string;
  imageId: string;
  sceneType: SceneType;
  description?: string;
}
```

| 字段 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `resourceName` | `string` | 条件必填 | 资源库中的图片资源名。与 `imageUrl` **二选一**，推荐使用 |
| `imageUrl` | `string` | 条件必填 | 参考图链接，协议要求为可访问的 `http(s)://` URL。与 `resourceName` **二选一**；会触发同步审核 |
| `imageId` | `string` | 是 | 参考图稳定标识，1~64 字符，**单次调用内不可重复** |
| `sceneType` | `SceneType` | 是 | 场景类型，三选一枚举 |
| `description` | `string` | 否 | 对参考图的自然语言描述，可为空，≤1000 个 UTF-8 字符 |

### SceneType

参考图的应用场景。

```ts
enum SceneType {
  Handheld = 'handheld',     // 手持物
  Outfit = 'outfit',         // 换装
  Background = 'background', // 换背景
}
```

| 成员 | 值 | 说明 |
|---|---|---|
| `SceneType.Handheld` | `"handheld"` | 手持物 |
| `SceneType.Outfit` | `"outfit"` | 换装 |
| `SceneType.Background` | `"background"` | 换背景 |

---

### transition

切换实时虚拟人形象，可同时指定转场视频。**仅返回受理结果，不同步等待渲染完成**。

```ts
transition(opts: TransitionOptions, signal?: AbortSignal): Promise<void>;
```

**可用状态**：`State.Live`。

#### 参数

```ts
interface TransitionOptions {
  avatarResourceName?: string;
  imageUrl?: string;
  videoResourceNames?: string[];
}
```

| 字段 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `avatarResourceName` | `string` | 条件必填 | 资源库中的**实时虚拟人资源名**。与 `imageUrl` **二选一**，推荐使用 |
| `imageUrl` | `string` | 条件必填 | 目标实时虚拟人形象图片链接，仅支持 `http(s)://`。与 `avatarResourceName` **二选一**；会触发同步审核 |
| `videoResourceNames` | `string[]` | 否 | 资源库中的**转场视频资源名**数组，0~5 个；超过 5 个本地直接拒绝（`Code.InvalidRequest`） |

#### 返回值

resolve 仅表示服务端已受理，**不代表形象切换或转场视频已播放/渲染完成**；失败时 reject `AvatarKitError`，`phase` 为 `"modify"`。

> **不建议自动重试**：切换形象通常伴随一次性播放的转场视频，重试会让观众看到转场特效重复播放一次。调用方重试前应自行判断。

```ts
await session.transition({
  avatarResourceName: '<another-avatar-resource-name>',
  videoResourceNames: ['<transition-video-resource-name>'],
});
```

---

### resetPose

复位实时虚拟人到闭口静息态。

```ts
resetPose(signal?: AbortSignal): Promise<void>;
```

**可用状态**：`State.Live`。`signal` 可选，用于控制本次请求。

resolve 仅表示服务端已受理，**不代表复位已执行完成**。重复调用无副作用，调用方可安全重试（SDK 不内置自动重试）。

---

### interrupt

打断实时虚拟人当前输出。

```ts
interrupt(signal?: AbortSignal): Promise<void>;
```

**可用状态**：`State.Live`。`signal` 可选，用于控制本次请求。

resolve 仅表示服务端已受理，**不代表输出已停止**。重复调用无副作用，调用方可安全重试（SDK 不内置自动重试）。

```ts
await session.interrupt().catch((err) => console.log('interrupt not accepted:', (err as Error).message));
```

---

### speak

直接播报指定文本，**不经过大模型、不进对话上下文**。

```ts
speak(text: string, signal?: AbortSignal): Promise<void>;
```

**可用状态**：`State.Live`。**仅 `ttsConfig.model === TTSModel.Doubao` 可用**。

#### 参数

| 字段 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `text` | `string` | 是 | 要播报的文本，非空，≤1000 个 UTF-8 字符 |
| `signal` | `AbortSignal` | 否 | 控制本次请求 |

#### 本地校验与失败条件

| 条件 | 结果 |
|---|---|
| `ttsConfig.model !== TTSModel.Doubao` | `AvatarKitError{ code: Code.UnsupportedOperation, phase: 'modify', retry: Disposition.Fatal }`，不发请求 |
| `text` 为空或超过 1000 个 UTF-8 字符 | `AvatarKitError{ code: Code.InvalidRequest }`，不发请求 |
| 当前状态非 `State.Live` | 本地错误 `Code.NotLive`，不发请求 |

> **本地拦截的理由**：协议对不支持的模型组合不拦截，接口仍返回成功但实际不会生效（静默失败）。SDK 在创建时已记录不可变的 `ttsConfig.model`，因此提前快速失败，避免线上出现「实时虚拟人为什么不说话」却无任何错误信号的排查成本。

resolve 仅表示服务端已受理。**禁止自动重试**：重试等于让实时虚拟人把同一句话播两遍。

---

### action

直接触发一个动作的自然语言描述，**不经过大模型**。

```ts
action(text: string, signal?: AbortSignal): Promise<void>;
```

**可用状态**：`State.Live`。两种 `TTSModel` 均支持，不做本地模型拦截。

#### 参数

| 字段 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `text` | `string` | 是 | 动作的自然语言描述，非空，≤1000 个 UTF-8 字符 |
| `signal` | `AbortSignal` | 否 | 控制本次请求 |

`text` 为空或超过 1000 个 UTF-8 字符时本地 reject `Code.InvalidRequest`，不发请求。

resolve 仅表示服务端已受理。**禁止自动重试**：重试等于让实时虚拟人把同一个动作做两次。

```ts
await session.action('挥手').catch((err) => console.log('action not accepted:', (err as Error).message));
```

---

### ask

把用户文本交给大模型作答。回复**必然产出语音**；`withAction` 控制是否同时触发动作。

```ts
ask(text: string, withAction: boolean, signal?: AbortSignal): Promise<void>;
```

**可用状态**：`State.Live`。**仅 `ttsConfig.model === TTSModel.QwenOmni` 可用**。

#### 参数

| 字段 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `text` | `string` | 是 | 用户输入文本，非空，≤1000 个 UTF-8 字符 |
| `withAction` | `boolean` | 是 | `false` → `Outputs=["voice"]`；`true` → `Outputs=["voice","act"]` |
| `signal` | `AbortSignal` | 否 | 控制本次请求 |

#### 本地校验与失败条件

| 条件 | 结果 |
|---|---|
| `ttsConfig.model !== TTSModel.QwenOmni` | `AvatarKitError{ code: Code.UnsupportedOperation, phase: 'modify', retry: Disposition.Fatal }`，不发请求 |
| `text` 为空或超过 1000 个 UTF-8 字符 | `AvatarKitError{ code: Code.InvalidRequest }`，不发请求 |
| 当前状态非 `State.Live` | 本地错误 `Code.NotLive`，不发请求 |

resolve 仅表示服务端已受理。**禁止自动重试**：重试等于让实时虚拟人把同一个问题问模型两次。

```ts
await session.ask('TRTC 支持哪些平台', true);
```

---

### close

结束任务。**唯一的关闭接口**，幂等、可重复调用。

```ts
close(signal?: AbortSignal): Promise<void>;
```

**可用状态**：任意。

#### 行为（按当前状态自动选择路径）

| 当前状态 | 行为 |
|---|---|
| `State.Connecting` / `State.Live` | 停止内部 supervisor → 发送 `DeleteAvatarEffect` → 服务端返回成功或 `ResourceNotFound`（任务已不存在/已回收，属可预期结果）都转 `State.Ended`；其它错误**不改变本地状态**，原样 reject，供调用方重试 |
| 已有关闭调用正在进行 | 等待其完成；若本次 `signal` 先结束，本次调用提前 reject `Code.Timeout`，不中止正在进行的那次调用 |
| `State.Ended` / `State.Failed` | 立即 resolve，不发请求 |

调用 `close` 会停止内部轮询/保活定时器；`DeleteAvatarEffect` 成功后服务端结束会话并释放资源，**立即停止计费**。

> **`close` 失败时任务可能仍在远端运行**：例如纯网络错误导致 `DeleteAvatarEffect` 没有送达，此时 SDK 已停止本地保活，若调用方不重试 `close`，远端会在保活阈值耗尽后由服务端自行回收，但**在被回收之前仍然计费**。遇到非 `ResourceNotFound` 错误时请重试 `close`。

```ts
try {
  await session.close(AbortSignal.timeout(12_000));
} catch (err) {
  console.error('close:', (err as Error).message);
}
```

---

### on

注册事件监听。同一事件可注册多个 handler，按注册顺序**串行**调用。

```ts
on(event: EventType, handler: EventHandler): void;
```

#### 参数

| 字段 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `event` | `EventType` | 是 | 见 [事件类型](#事件类型) |
| `handler` | `EventHandler` | 是 | `(e: Event) => void`，见 [EventHandler](#eventhandler) |

#### 约定

| 项 | 说明 |
|---|---|
| 建议注册时机 | `createAvatarSession` 返回后**立即注册**。SDK 在创建后已开始轮询，首次状态迁移可能在注册前发生；注册后读取 `session.state` / `session.liveInfo` 对齐一次当前状态 |
| 执行方式 | SDK 内部串行事件队列依次调用，多个 handler 之间不并发，不持有任何内部锁；**长时间同步计算会阻塞整个事件循环** |
| 异常隔离 | handler **同步抛出**的异常会被捕获并通过 `logger.error` 记录，不影响其他 handler 与 SDK |
| 异步 handler | handler 的返回值被忽略：`async` handler 返回的 Promise **不会被等待**，其 reject 也**不会被 SDK 捕获**，请自行 `try/catch` |
| 反注册 | 不提供。`Session` 生命周期有界，handler 随 `Session` 一起释放 |
| 终态必达 | `State.Ended` / `State.Failed` 事件**永不丢弃** |
| 告警丢弃 | `EventType.Warning` 在队列拥塞时**可能被丢弃**，不可用于关键逻辑 |

---

## 事件

### 事件类型

```ts
enum EventType {
  StateChanged = 0, // 状态迁移；终态时 event.err 为 AvatarKitError
  Warning = 1,      // 非致命告警：保活/轮询瞬时失败、限频退避等
}
```

| 成员 | 触发时机 | 说明 |
|---|---|---|
| `EventType.StateChanged` | 每次状态迁移 | 终态时 `event.err` 有值；首次 `State.Live` 时 `event.liveInfo` 有值 |
| `EventType.Warning` | 出现非致命问题 | 建流轮询/保活瞬时失败、限频退避等；队列拥塞时**可能被丢弃**，不可用于关键逻辑 |

> 协议里没有「连接」，因此只有这两种事件类型，没有 `Reconnecting` / `Reconnected`。

`eventTypeToString(t)` 返回 `'state_changed'` / `'warning'` / `'unknown'`。

### Event

```ts
interface Event {
  type: EventType;
  state?: State;
  err?: AvatarKitError;
  liveInfo?: LiveInfo;
  taskId: string;
  detail: string;
  at: Date;
}
```

| 字段 | 类型 | 说明 |
|---|---|---|
| `type` | `EventType` | 事件类型 |
| `state` | `State` | 仅 `EventType.StateChanged` 时有值 |
| `err` | `AvatarKitError` | 终态原因或非致命告警，否则 `undefined` |
| `liveInfo` | `LiveInfo` | **仅首次进入 `State.Live` 时有值**；其余状态变化为 `undefined` |
| `taskId` | `string` | 任务 ID |
| `detail` | `string` | 服务端补充信息或结束原因（已脱敏） |
| `at` | `Date` | 事件产生时间 |

### EventHandler

```ts
type EventHandler = (e: Event) => void;
```

handler 在 SDK 事件队列中同步执行，**不要在其中做长时间阻塞操作**。handler 内同步抛出的异常会被捕获，但不应依赖这一行为。

```ts
session.on(EventType.StateChanged, (e) => {
  switch (e.state) {
    case State.Live:
      if (e.liveInfo?.rtc) {
        deliverToApp(e.liveInfo.rtc); // 托管 RTC：下发给 APP 端进房
      }
      break;
    case State.Ended:
    case State.Failed:
      console.log(`session ended: ${e.err?.message} taskId=${e.taskId}`);
      break;
  }
});

session.on(EventType.Warning, (e) => console.log(`warning: ${e.err?.message}`));
```

---

## 状态机

### State

`State` 是 SDK 本地的会话生命周期状态。

```ts
enum State {
  Connecting = 0, // createAvatarSession 成功后的初始状态；轮询中
  Live = 1,       // on_live，可下发指令
  Ended = 2,      // 终态：正常结束（含 close、远端到期/回收）
  Failed = 3,     // 终态：建流失败或保活连续失败
}
```

| 成员 | 说明 | 是否终态 |
|---|---|---|
| `State.Connecting` | `createAvatarSession` 的返回状态；服务端建流中，SDK 每 2s 轮询一次 | 否 |
| `State.Live` | 已开播，可调用 `update` / `transition` / `resetPose` / `interrupt` / `speak` / `action` / `ask`；SDK 每 5s 保活 | 否 |
| `State.Ended` | 会话正常结束：`close` 成功、远端到期/回收（保活命中 `ResourceNotFound`）或建流期间直接 `ended` | 是 |
| `State.Failed` | 会话异常终结：建流失败（`Describe` 返回 `failed`）、建流轮询超时（`Code.PollTimeout`），或 `State.Live` 阶段保活连续 3 次非 `ResourceNotFound` 失败（`Code.KeepAliveFailed`） | 是 |

辅助函数：

| 函数 | 说明 |
|---|---|
| `stateToString(s: State): string` | 返回 `'connecting'` / `'live'` / `'ended'` / `'failed'` / `'unknown'` |
| `isTerminalState(s: State): boolean` | `s` 为 `State.Ended` 或 `State.Failed` 时返回 `true` |

### 状态迁移

```mermaid
stateDiagram-v2
    [*] --> State.Connecting: createAvatarSession 成功
    State.Connecting --> State.Live: Describe 命中 on_live（首次，事件携带 liveInfo）
    State.Connecting --> State.Failed: Describe 命中 failed / 90s 轮询超时
    State.Connecting --> State.Ended: Describe 命中 ended（罕见） / close()
    State.Live --> State.Ended: KeepAlive 命中 ResourceNotFound / close() 成功
    State.Live --> State.Failed: 保活连续 3 次非 ResourceNotFound 失败
    State.Failed --> [*]
    State.Ended --> [*]
```

| 迁移 | 触发条件 |
|---|---|
| `[*] → Connecting` | `createAvatarSession` 成功 |
| `Connecting → Live` | `DescribeAvatarEffect` 返回 `Status=on_live`（首次进入；事件携带 `liveInfo`） |
| `Connecting → Failed` | `DescribeAvatarEffect` 返回 `Status=failed`；或 90s 建流轮询超时（`Code.PollTimeout`） |
| `Connecting → Ended` | `DescribeAvatarEffect` 返回 `Status=ended`（罕见：到期早于建流完成）；或 `close()` 成功 |
| `Live → Ended` | 保活返回 `ResourceNotFound`（任务已不存在：正常结束/到期回收/被其它方式删除）；或 `close()` 成功 |
| `Live → Failed` | 保活连续 3 次非 `ResourceNotFound` 失败（`Code.KeepAliveFailed`） |
| `Ended` / `Failed` | 终态，不再迁移 |

> 协议 `Status=failed` 专指「建流失败」，只在 `State.Connecting` 阶段出现；协议语义下 `State.Live` 之后任务只会以 `ended` 终结。但 SDK 在 `State.Live` 阶段若保活连续 3 次拿不到确定性应答（非 `ResourceNotFound`），也会在本地判定为 `State.Failed`（`Code.KeepAliveFailed`），避免无限期假装会话仍然健康。

### Status、State 与 ResourceStatus 不要混用

| 类型 | 含义 | 取值 |
|---|---|---|
| `Status` | 服务端下发的**任务状态**，由 `SessionManager` 的返回值使用（见 [Status](#status)） | `connecting` / `on_live` / `ended` / `failed` |
| `State` | SDK 本地的**会话生命周期状态** | `State.Connecting` / `State.Live` / `State.Ended` / `State.Failed` |
| `ResourceStatus` | **资源状态**，由 `ResManager` 的返回值使用 | `Processing` / `Ready` / `Fail` / `DELETED` |

三者均区分大小写，值域与用途都不同，刻意不复用。

---

## 结果类型

### LiveInfo

会话进房信息。**首次进入 `State.Live` 时经 `Event.liveInfo` 下发，也可经 `session.liveInfo` / `session.waitLive()` 获取**。

```ts
interface LiveInfo {
  expireTime?: Date;
  rtc: RtcInfo;
}
```

| 字段 | 类型 | 说明 |
|---|---|---|
| `expireTime` | `Date` | 任务到期时间。服务端未返回时为 `undefined` |
| `rtc` | `RtcInfo` | 托管 RTC 进房信息。**本协议恒为托管 RTC，此字段永远有值** |

> 本协议没有自有 RTC 分支，调用方可以认为 `rtc` 永远有值；SDK 的文档与测试断言均保证这一点。

### RtcInfo

APP 使用 `appId`、`roomId`、`userId` 和 `token` 加入托管 RTC 房间。`tokenExpireAt` 只表示过期时间，不是进房参数。

```ts
interface RtcInfo {
  appId: string;
  roomId: string;
  userId: string;
  token: string;
  tokenExpireAt?: Date;
}
```

| 字段 | 类型 | 说明 |
|---|---|---|
| `appId` | `string` | RTC 应用 ID（协议字段 `AppId`） |
| `roomId` | `string` | 房间 ID（协议字段 `ChannelId`） |
| `userId` | `string` | 客户端进房使用的用户 ID，不是实时虚拟人流的用户 ID |
| `token` | `string` | 与 `userId` 匹配的进房凭证 |
| `tokenExpireAt` | `Date` | 凭证过期时刻。协议字段 `TokenExpireAt` 可能为空串；为空时为 `undefined` |

> SDK 将协议 JSON 字段 `ChannelId` 映射到公开字段 `roomId`。**不要记录 RTC Token。**

---

## 会话管理（SessionManager）

`SessionManager` 提供 3 个**任务信息只读查询**方法

| SDK 方法 | 说明 |
|---|---|
| `describeSession` | 按 `taskId` 查询单个任务信息 |
| `describeSessionList` | 按时间范围、录制开关分页查询任务信息列表 |
| `describeVideoRecord` |  按 `taskId` 查询录制文件信息 |

### Status

服务端任务状态原文，**区分大小写**。`State` 是 SDK 本地会话状态机，`ResourceStatus` 是资源状态，三者不混用。

```ts
enum Status {
  Connecting = 'connecting', // 建流中
  OnLive = 'on_live',        // 开播中，PLiveId 已写入
  Ended = 'ended',           // 终态：已结束
  Failed = 'failed',         // 终态：建流失败，从未开播
}
```

| 成员 | 值 | 说明 |
|---|---|---|
| `Status.Connecting` | `"connecting"` | 建流中 |
| `Status.OnLive` | `"on_live"` | 开播中 |
| `Status.Ended` | `"ended"` | 终态（对应 `State.Ended`） |
| `Status.Failed` | `"failed"` | 终态（对应 `State.Failed`） |

`Status.Ended` / `Status.Failed` 为终态，直接用 `===` 与常量比较即可。

### SessionInfo

单条任务信息与 `SessionListResult.list` 的元素。

```ts
interface SessionInfo {
  taskId: string;
  type: string;
  model: Model;
  startTime?: Date;
  status: Status;
  recording: boolean;
}
```

| 字段 | 类型 | 说明 |
|---|---|---|
| `taskId` | `string` | 协议 `TaskId`，不透明标识 |
| `type` | `string` | 任务类型；始终返回，可能为空串（如 `realtime`） |
| `model` | `Model` | 模型名；始终返回，可能为空串 |
| `startTime` | `Date` | 协议 `StartTime`（UNIX 秒）转成的 UTC 时间，精度为秒；服务端未返回时为 `undefined` |
| `status` | `Status` | 任务状态 |
| `recording` | `boolean` | 是否开启录制 |

### describeSession

按 `taskId` 查询单个任务信息，只读、不修改任务。

```ts
describeSession(taskId: string, signal?: AbortSignal): Promise<SessionInfo>;
```

#### 参数

| 字段 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `taskId` | `string` | 是 | 协议 `TaskId`。非空、≤255 字符，只允许 `[0-9A-Za-z\-_+/=.]` |
| `signal` | `AbortSignal` | 否 | 控制本次请求 |

#### 返回值与失败条件

| 条件 | 结果 |
|---|---|
| `taskId` 为空、超长或含非法字符 | `AvatarKitError{ code: Code.InvalidRequest }`，不发请求 |
| `TaskId` 不存在或与当前 `SdkAppId` 不匹配 | `AvatarKitError{ code: Code.ResourceNotFound }`（`task not found`），协议不区分两种情况 |
| 其它服务端错误 | `AvatarKitError`，`phase` 为 `"describeSession"` |

成功 resolve `SessionInfo`。

```ts
import { asAvatarKitError, Code, Status } from '@tencent-rtc/avatarkit';

try {
  const info = await sessionMgr.describeSession(session.taskId);
  if (info.status === Status.Ended || info.status === Status.Failed) {
    // 任务已结束
  }
} catch (err) {
  const e = asAvatarKitError(err);
  if (e?.code === Code.ResourceNotFound) {
    // 任务不存在或不属于当前 sdkAppId
  }
  throw err;
}
```

### describeSessionList

分页查询当前 `SdkAppId` 下的任务信息列表。

```ts
describeSessionList(opts?: SessionListOptions, signal?: AbortSignal): Promise<SessionListResult>;

interface SessionListOptions {
  startTimeFrom?: Date;
  startTimeTo?: Date;
  recording?: boolean;
  offset?: number;
  limit?: number;
}

interface SessionListResult {
  totalCount: number;
  list: SessionInfo[];
}
```

#### 参数

| 字段 | 类型 | 是否必填 | 默认值 / 说明 |
|---|---|---|---|
| `startTimeFrom` | `Date` | 否 | 开始时间下界（含）。`undefined` = 不传该侧 |
| `startTimeTo` | `Date` | 否 | 开始时间上界（含）。`undefined` = 不传该侧 |
| `recording` | `boolean` | 否 | `undefined` = 不过滤；**`false` 也照传** |
| `offset` | `number` | 否 | `0`–`10000`，缺省 = 0 |
| `limit` | `number` | 否 | `0` = 服务端默认 `20`；非零必须在 `1`–`100` |

#### 本地校验

不满足时 reject `AvatarKitError{ code: Code.InvalidRequest }`，不发请求：

- 两侧时间都有值且 `startTimeTo < startTimeFrom`，或跨度超过 14 天；任一有值的时间早于 1970 年（仅传一侧不校验跨度）；
- `offset` / `limit` 超出上表范围。

#### 返回值与响应语义

| 字段 | 说明 |
|---|---|
| `totalCount` | 满足过滤条件的记录总数 |
| `list` | 当前页列表，按 `startTime` 倒序、同一时间按 `taskId` 倒序（服务端排序，SDK 不重排） |

- 两侧时间都不传时服务端默认查询**最近 24 小时**；只查询当前 `SdkAppId` 下的数据；
- 无满足条件的数据时返回成功：`totalCount=0`、`list` 为空数组，**不返回错误**；
- 判断是否还有下一页：`(opts.offset ?? 0) + res.list.length < res.totalCount`；
- 失败时为 `AvatarKitError`，`phase` 为 `"describeSessionList"`。

```ts
const res = await sessionMgr.describeSessionList({
  startTimeFrom: new Date(Date.now() - 24 * 60 * 60 * 1000),
  startTimeTo: new Date(),
  recording: true,
  limit: 20,
});
```

### describeVideoRecord

按 `taskId` 查询任务的录制文件信息。

```ts
describeVideoRecord(taskId: string, signal?: AbortSignal): Promise<VideoRecord>;

interface VideoRecord {
  taskId: string;
  mediaUrl: string;
  detail: string;
}
```

#### 参数与校验

| 字段 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `taskId` | `string` | 是 | 与 `describeSession` 相同：非空、≤255、`[0-9A-Za-z\-_+/=.]` |
| `signal` | `AbortSignal` | 否 | 控制本次请求 |

#### 返回值

| 字段 | 说明 |
|---|---|
| `taskId` | 任务标识 |
| `mediaUrl` | 协议 `MediaUrl`，录制文件地址；无录制文件时为空串 |
| `detail` | 录制文件详情；无录制文件时为说明文本（如 `"record file not generated yet"`） |

**三种情况必须区分**（`phase` 为 `"describeVideoRecord"`）：

| 情况 | 返回 |
|---|---|
| 任务存在但暂无录制文件（未开启或未生成） | **成功**：`mediaUrl=""`、`detail` 为说明文本（如 `"record file not generated yet"`），不视为错误 |
| 任务不存在 / `TaskId` 与当前 `SdkAppId` 不匹配 / `PLiveId` 为空（尚未建流完成） | `AvatarKitError{ code: Code.ResourceNotFound }`，协议不区分原因 |
| 录制文件查询失败（下游异常） | `AvatarKitError{ code: Code.FailedOperation }`，`retry=Disposition.Backoff`，可稍后重试 |

```ts
const rec = await sessionMgr.describeVideoRecord(taskId);
if (rec.mediaUrl !== '') {
  // 录制文件已生成
}
```

> `SessionManager` 不做缓存、不自动轮询、不做结果订阅；需要跟踪本进程会话状态请用 `Session` 的事件与只读属性。

---

## 资源管理（ResManager）

`ResManager` 提供资源库资源的创建、查询与删除。

### 资源枚举与 Resource

```ts
enum ResourceStatus {
  Processing = 'Processing', // 处理中
  Ready = 'Ready',           // 可用
  Fail = 'Fail',             // 处理失败，不可用
  Deleted = 'DELETED',       // 已删除
}

enum ResourceRequestType {
  Voice = 'voice',   // 音色，MediaType 只能是 audio
  Avatar = 'avatar', // 实时虚拟人形象，MediaType 只能是 image
  File = 'file',     // 媒体文件，image/audio/video 均可
}

enum ResourceMediaType {
  Image = 'image',
  Audio = 'audio',
  Video = 'video',
}

interface Resource {
  resourceName: string;
  requestType: ResourceRequestType;
  mediaType: ResourceMediaType;
  status: ResourceStatus;
}
```

| 类型 | 取值 | 说明 |
|---|---|---|
| `ResourceStatus` | `Processing` / `Ready` / `Fail` / `DELETED` | 资源状态原文，**区分大小写**，与 `Status`（任务状态）、`State`（会话状态）不混用 |
| `ResourceRequestType` | `voice` / `avatar` / `file` | 资源类型 |
| `ResourceMediaType` | `image` / `audio` / `video` | 媒体类型 |

### createAvatarResource

创建**实时虚拟人形象**资源，`imageUrl` 为形象图片地址。

```ts
createAvatarResource(resourceName: string, imageUrl: string, signal?: AbortSignal): Promise<ResourceResult>;
```

```ts
const created = await resMgr.createAvatarResource(
  'my-avatar-01', // 传 "" 则由服务端生成
  'https://example.com/avatar.png',
);
console.log(created.status); // Processing
```

### createVoiceResource

创建**音色/声纹**资源。

```ts
createVoiceResource(resourceName: string, audioUrl: string, ttsModel: TTSModel, language: string, signal?: AbortSignal): Promise<ResourceResult>;
```

| 参数 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `ttsModel` | `TTSModel` | 是（可传零值） | `0` = qwen_omni / `1` = doubao，复用 [TTSModel](#ttsmodel) |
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

创建**媒体文件**资源，可用于创建转场视频文件。

```ts
createFileResource(resourceName: string, mediaUrl: string, mediaType: ResourceMediaType, signal?: AbortSignal): Promise<ResourceResult>;
```

| 参数 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `mediaType` | `ResourceMediaType` | 是 | `image` / `audio` / `video` 三选一；非法或零值 → `Code.InvalidRequest`，不发请求 |


```ts
const created = await resMgr.createFileResource(
  'my-transition-01',
  'https://example.com/transition.mp4',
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
      // 可用于 createAvatarSession / transition 等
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

interface ResourceListResult {
  total: number;
  items: Resource[];
}
```

#### 参数与本地校验

| 参数 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `offset` | `number` | 否（可传 0） | `0`–`5000`，`0` 表示第一页 |
| `limit` | `number` | 否（可传 0） | `0` = 服务端默认 `20`；非零必须在 `1`–`100` |
| `signal` | `AbortSignal` | 否 | 控制本次请求 |

越界时 reject `AvatarKitError{ code: Code.InvalidRequest }`，不发请求。**协议不支持**按状态/类型/媒体类型过滤，方法也不提供这些参数。

#### 返回值与响应语义

| 字段 | 说明 |
|---|---|
| `total` | 该 `SdkAppId` 下资源总数；**不含 `DELETED`**，包含 `Processing` / `Ready` / `Fail` |
| `items` | 当前页资源（协议 `AiEffectItems`），按创建时间倒序，数量不超过 `limit` |

- `status=Fail` 的资源**正常返回**且计入 `total`（与 `describeResource` 返回 `ResourceNotFound` 不同）；
- 无资源时返回成功：`total=0`、`items` 为空数组，不返回错误；
- 判断是否还有下一页：`offset + res.items.length < res.total`；
- 需要按 `requestType` 分类查看时，调用方在本地对 `items` 过滤，注意 `total` 是全量总数；
- 失败时为 `AvatarKitError`，`phase` 为 `"describeResourceList"`。

```ts
const list = await resMgr.describeResourceList(0, 20);

// limit 传 0 表示使用服务端默认值 20
const list2 = await resMgr.describeResourceList(0, 0);
```

### deleteResource

按 `ResourceName` 删除资源，**幂等**。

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

删除成功后：单项查询返回 `ResourceNotFound`，列表不返回且不计入 `total`；可重新使用同名创建（删除处理未完成时可能短暂名称冲突，稍后重试即可）。

```ts
const del = await resMgr.deleteResource('my-avatar-01');
console.log(del.status); // DELETED
```

> **资源管理与会话的衔接**：三个 `createXxxResource` 方法创建并查询到 `Ready` 得到的 `resourceName`，可直接传给 `AvatarSpec.avatarResourceName`、`TTSConfig.voiceResourceName`、`TransitionOptions.avatarResourceName` / `videoResourceNames`、`ReferenceImage.resourceName`。创建会话前 SDK 不校验资源是否已 `Ready`。

---

## 错误处理

### AvatarKitError

SDK 的所有失败均以 `AvatarKitError`（继承自 `Error`）同步抛出或作为 Promise 的 reject 原因。唯一例外是 `createClient` 中 `sdkAppId` 缺失与 `region` 非法，抛出普通 `Error`。

```ts
class AvatarKitError extends Error {
  code: Code | string;
  phase: string;
  summary: string;
  detail: string;
  retry: Disposition;
  taskId?: string;
  reqId?: string;
  moderationLabel?: ModerationLabel;
  cause?: unknown;
  readonly message: string;
  readonly temporary: boolean;
}
```

| 字段            | 类型                | 说明                                                                                  |
| ------------- | ----------------- | ----------------------------------------------------------------------------------- |
| `code`        | `Code \| string`  | 协议错误码，或 `sdk*` 前缀的 SDK 自定义码；服务端返回未收录的码时为原始字符串                                        |
| `phase`       | `string`          | 失败阶段，如 `create` / `connecting` / `modify` / `keepalive`；管理面为 `describeSession` / `describeSessionList` / `describeVideoRecord` / `createAvatarResource` / `createVoiceResource` / `createFileResource` / `describeResource` / `describeResourceList` / `deleteResource` |
| `summary`     | `string`          | 错误摘要                                                                                |
| `message`     | `string`          | 完整格式化描述，形如 `avatarkit modify: InvalidParameter: ... task=xxx`                          |
| `detail`      | `string`          | 服务端补充信息（已脱敏）                                                                        |
| `retry`       | `Disposition`     | 处置建议，见 [Disposition](#disposition)                                                 |
| `taskId`      | `string`          | 相关任务 ID                                                                             |
| `reqId`       | `string`          | 相关请求 ID                                                                             |
| `moderationLabel` | `ModerationLabel` | 仅当 `code=InvalidParameter` 且 `message` 命中 `label:N` 模式时有值，见 [ModerationLabel](#moderationlabel) |
| `cause`       | `unknown`         | 底层原因                                                          |
| `temporary`   | `boolean`（getter） | 是否值得重试，即 `retry !== Disposition.Fatal`                                              |

辅助函数：

| 函数 | 说明 |
|---|---|
| `isAvatarKitError(err: unknown): err is AvatarKitError` | 类型守卫，等价于 `err instanceof AvatarKitError` |
| `asAvatarKitError(err: unknown): AvatarKitError \| undefined` | 收窄为 `AvatarKitError`，否则返回 `undefined` |
| `dispositionOf(code: Code \| string): Disposition` | 查询某个错误码的固定处置策略；未收录的码返回 `Fatal` |

```ts
import { asAvatarKitError, Disposition } from '@tencent-rtc/avatarkit';

const e = asAvatarKitError(err);
if (e) {
  console.log(`code=${e.code} phase=${e.phase} taskId=${e.taskId} retry=${e.retry} detail=${e.detail}`);
  switch (e.retry) {
    case Disposition.Fatal:    // 参数、权限或本地校验问题，不要重试
      break;
    case Disposition.Retry:    // 原参数重试
      break;
    case Disposition.Recreate: // 需要重新 createAvatarSession
      break;
    case Disposition.Backoff:  // 退避后重试
      break;
  }
}
```

### Code

```ts
enum Code { /* 见下表，值为字符串 */ }
```

**协议错误码**（服务端返回，`Response.Error.Code`）：

| 枚举成员                          | 值                        | 说明                                                                        |
| ----------------------------- | ------------------------ | ------------------------------------------------------------------------- |
| `Code.MissingParameter`       | `MissingParameter`       | 缺少必填字段（字段没传）                                                              |
| `Code.InvalidParameter`       | `InvalidParameter`       | 参数非法：空串、类型错误、取值越界、枚举未收录、字段冲突、内容未通过安全审核、`Timestamp` 与服务端时间偏差过大等     |
| `Code.InvalidAction`          | `InvalidAction`          | `Action` 字段缺失，或服务端不认识该 Action                                              |
| `Code.UnauthorizedOperation`  | `UnauthorizedOperation`  | `UserSig` 校验失败                                                             |
| `Code.RequestLimitExceeded`   | `RequestLimitExceeded`   | 触发限频（按 `Action` + `SdkAppId`）                                              |
| `Code.ResourceNotFound`       | `ResourceNotFound`       | 任务不存在、已结束/已回收；或任务未开播时调用 `ModifyAvatarEffect` / `KeepAliveAvatarEffect`      |
| `Code.OperationDenied`        | `OperationDenied`        | 资源存在，但不属于当前调用方，或当前身份无权使用该资源                                              |
| `Code.UnsupportedOperation`   | `UnsupportedOperation`   | `Action` 已注册但当前不允许（功能开关关闭，或该操作不被支持）。SDK 本地能力校验（`speak`/`ask`）也会复用此码      |
| `Code.InternalError`          | `InternalError`          | 服务内部错误，可短暂重试并携带 `RequestId`                                                |
| `Code.FailedOperation`        | `FailedOperation`        | 下游依赖拒绝（如渲染未就绪、并发额度超限、进房失败、录制文件查询失败）；**具体原因见 `message`**            |

**云 API 3.0 鉴权错误**（`SessionManager` / `ResManager` 可能返回）：如 `AuthFailure.SignatureFailure`、`AuthFailure.SignatureExpire`、`AuthFailure.SecretIdNotFound`、`AuthFailure.UnauthorizedOperation`。SDK **不改写** `AvatarKitError.code`，原样保留完整字符串，`retry` 统一为 `Disposition.Fatal`。排查方向：检查 `tencentCloudSecretId` / `tencentCloudSecretKey` 是否配对、`X-TC-Version` / `X-TC-Region` 是否正确、服务器时钟偏差是否超过 5 分钟。这些码没有对应的 `Code` 成员，请用 `e.code` 与字符串比较。

**SDK 自定义码**（`sdk` 前缀，本地判定，责任方一眼可辨）：

| 枚举成员                     | 值                      | 说明                                                                                       |
| ------------------------ | ---------------------- | ---------------------------------------------------------------------------------------- |
| `Code.InvalidRequest`    | `sdkInvalidRequest`    | 本地参数校验失败，请求未发出                                                                           |
| `Code.SigGenerateFailed` | `sdkSigGenerateFailed` | 签名生成失败                                                                                   |
| `Code.PollTimeout`       | `sdkPollTimeout`       | 建流轮询超过本地兜底上限（90s），会话转为 `State.Failed`                                                    |
| `Code.KeepAliveFailed`   | `sdkKeepAliveFailed`   | 保活连续失败（3 次非 `ResourceNotFound`），本地判定会话不可用，会话转为 `State.Failed`；`cause` 保留最后一次原始错误（如 `UnauthorizedOperation`）供排查 |
| `Code.NotLive`           | `sdkNotLive`           | 当前状态不是 `State.Live`，控制指令被本地拒绝，未发请求                                                        |

**Node.js 版补充的本地码**（用于表达 `AbortSignal` 取消与 HTTP 传输失败）：

| 枚举成员 | 值 | 说明 |
|---|---|---|
| `Code.Timeout` | `sdkTimeout` | `AbortSignal` 被取消、等待重试/关闭超时 |
| `Code.Transport` | `sdkTransport` | 网络错误、请求超时或响应无法解析 |
| `Code.SigSecretMissing` | `sdkSigSecretMissing` | `createClient` 时未配置 `secretKey` |
| `Code.SigExpireInvalid` | `sdkSigExpireInvalid` | `userSigExpireMs` 越界 |

### Disposition

错误的处置建议。SDK 为每个 `Code` 挂一个固定的处置策略。

```ts
enum Disposition {
  Fatal = 'fatal',       // 不该重试：参数或权限问题
  Retry = 'retry',       // 原参数重试
  Recreate = 'recreate', // 需重新 createAvatarSession
  Backoff = 'backoff',   // 退避后重试
}
```

枚举值为字符串，可直接用于日志与指标标签。协议错误码的处置映射：

| 协议 `Code` | `Disposition` |
|---|---|
| `MissingParameter` / `InvalidParameter` / `InvalidAction` / `UnauthorizedOperation` / `OperationDenied` / `UnsupportedOperation` | `Fatal` |
| `RequestLimitExceeded` / `InternalError` | `Backoff` |
| `FailedOperation` | `Backoff`（具体原因见 `message`，SDK 不做更细的二级分类） |
| `ResourceNotFound` | `Recreate`（`close` 场景除外：内部已特殊处理为成功） |

| 成员 | 建议动作 | 典型 `code` |
|---|---|---|
| `Disposition.Fatal` | 不要重试，修正参数或权限 | `InvalidParameter`、`OperationDenied`、`Code.InvalidRequest`、`Code.UnsupportedOperation` |
| `Disposition.Retry` | 原参数重试 | — |
| `Disposition.Recreate` | 重新 `createAvatarSession` | `ResourceNotFound`、`Code.PollTimeout` |
| `Disposition.Backoff` | 退避后重试 | `RequestLimitExceeded`、`InternalError`、`FailedOperation` |

### ModerationLabel

内容审核 Label 解析（便利方法，非协议新增字段）。协议错误消息格式固定为 `<字段名> contains prohibited content, label:<N>`；SDK 在构造 `AvatarKitError` 时尝试用正则 `label:(\d+)` 从 `message` 里解析出分类编码，写入 `moderationLabel`。

```ts
enum ModerationLabel {
  Normal = 0,
  Ad = 1,
  Abuse = 2,
  Illegal = 3,
  Porn = 4,
  Terror = 5,
  Policy = 6,
  Unknown = 101,
}
```

| 成员 | 值 | 说明 |
|---|---|---|
| `ModerationLabel.Normal` | `0` | 正常 |
| `ModerationLabel.Ad` | `1` | 广告 |
| `ModerationLabel.Abuse` | `2` | 辱骂 |
| `ModerationLabel.Illegal` | `3` | 违法 |
| `ModerationLabel.Porn` | `4` | 色情 |
| `ModerationLabel.Terror` | `5` | 暴恐 |
| `ModerationLabel.Policy` | `6` | 政治 |
| `ModerationLabel.Unknown` | `101` | 未知 |

```ts
const e = asAvatarKitError(err);
if (e?.moderationLabel !== undefined) {
  console.log(`content rejected by moderation, label=${e.moderationLabel}`);
}
```

> **这是解析服务端 `message` 字符串的「尽力而为」功能，不保证稳定**：若协议未来调整错误消息格式，解析失败时 `moderationLabel` 保持 `undefined`，`message` 原文本身不受影响——调用方永远可以回退到读原始 `message`。不要把 `moderationLabel` 当作协议契约强依赖。
>
> 字段冲突类的 `InvalidParameter`（如 `avatarResourceName` 与 `imageUrl` 冲突）不含 `label:N` 模式，正则不会命中；且这类冲突大多数已被 SDK 的本地二选一校验提前拦截、不会发出请求。

---

## 配置参考

### Region

服务部署区域。

```ts
enum Region {
  CN = 0,       // 国内（缺省，默认）
  Overseas = 1, // 海外
}

function regionToString(r: Region): string; // 'cn' / 'overseas' / 'unknown'
```

| 成员 | HTTP 端点 |
|---|---|
| `Region.CN`（默认） | `https://aieffect-cn-api.musiclibservice.com/` |
| `Region.Overseas` | `https://aieffect-trtc-api.musiclibservice.com/` |

`ClientOptions.region` **可选，缺省即 `Region.CN`**：不设置等价于显式设置 `Region.CN`。传入上述两个成员之外的值（如 `9 as Region`）会令 `createClient` 抛错。本协议只有 HTTP 端点。

### 云 API 3.0 固定值（不可配置）

| 项 | 固定值 |
|---|---|
| 请求域名 | `trtc.tencentcloudapi.com` |
| 请求协议 | `https` |
| `X-TC-Version` | `2019-07-22` |
| `X-TC-Region` | `ap-shanghai`（`Region.CN`）/ `ap-singapore`（`Region.Overseas`） |
| 签名算法 | `TC3-HMAC-SHA256` |
| `SignedHeaders` | `content-type;host;x-tc-action` |
| `Service`（签名用） | `trtc` |

### 默认值与固定值

| 项 | 值 | 说明 |
|---|---|---|
| `userSigExpireMs` 默认 | `86400000`（24h） | 上限 `30d` |
| `requestTimeoutMs` 默认 | `10000`（10s） | 单次 HTTP 请求超时；supervisor 的单次调用也复用该值 |
| `userId` 默认占位 | `__avatar_sign_user__` | `SessionOptions.userId` 留空时填充，仅用于签名 identifier |
| 建流轮询间隔 | `2s` | `State.Connecting` 阶段调用 `DescribeAvatarEffect` |
| 保活间隔 | `5s` | `State.Live` 阶段调用 `KeepAliveAvatarEffect` |
| 建流轮询超时上限 | `90s` | `connecting` 超过此时长仍未变化 → 本地判定 `Code.PollTimeout`，终结为 `State.Failed` |
| 保活连续失败升级阈值 | `3` 次 | 非 `ResourceNotFound` 的同类错误连续 3 次 → 本地判定 `Code.KeepAliveFailed`，终结为 `State.Failed` |
| `persona` 上限 | `5000` 个 UTF-8 字符 | 创建与 `update` 通用 |
| `welcomeMessage` 上限 | `200` 个 UTF-8 字符 | 创建时校验 |
| 文本指令上限 | `1000` 个 UTF-8 字符 | `speak` / `action` / `ask` |
| 参考图数量 | `1~3` 张 | `UpdateOptions.referenceImages` |
| `imageId` 长度 | `1~64` 字符 | 单次调用内不可重复 |
| `description` 上限 | `1000` 个 UTF-8 字符 | `ReferenceImage.description` |
| 转场视频资源名数量 | `0~5` 个 | `TransitionOptions.videoResourceNames` |
| `SessionListOptions.limit` 默认 | `20` | 零值不传该字段；非零取值 `1~100` |
| `SessionListOptions.offset` 上限 | `10000` | 缺省即 0 |
| `SessionListOptions` 时间跨度上限 | `14` 天 | 两侧时间都有值时校验 |
| `describeResourceList` 的 `limit` 默认 | `20` | 传 `0` 表示不传该字段；非零取值 `1~100` |
| `describeResourceList` 的 `offset` 上限 | `5000` | `0` 表示第一页 |
| `ResourceName` 规则 | `[A-Za-z0-9_-]{1,64}` | 留空由服务端生成 16 位 base36 随机串 |
| 事件队列深度 | `256` | 终态事件永不丢弃；`EventType.Warning` 拥塞时可丢弃 |

### 不可配置项

以下行为由 SDK 按固定值运行，**不开放配置**——它们是协议建议值或内部容错策略的直接映射，开放配置只会增加误用面：

| 项 | 固定值 | 说明 |
|---|---|---|
| 建流轮询间隔 | 2s | 协议建议值 |
| 保活间隔 | 5s | 协议建议值；仅 `State.Live` 阶段发送 |
| 建流轮询超时上限 | 90s | SDK 侧保护性兜底，避免轮询定时器无限期空转 |
| 保活连续失败升级阈值 | 3 次 | 约为 15 秒的重试窗口；`ResourceNotFound` 不等待，立即终结为 `State.Ended` |

### 重试与幂等策略

十二个 Action（会话控制面 5 个、任务信息查询 3 个、资源管理 4 个）的重试语义不同，不能套用统一规则：

| Action / 方法 | 默认重试 | 理由 |
|---|---|---|
| `CreateAvatarEffect`（`createAvatarSession`） | **不重试**（可通过 `ClientOptions.createRetryMaxAttempts` 显式开启，复用同一 `requestId`） | 创建的是计费任务，盲重试会重复建任务 |
| `DescribeAvatarEffect` | supervisor 内部对网络错误静默重试（下一次 tick 自然重试） | 只读，无副作用 |
| `KeepAliveAvatarEffect` | 同上，失败计入连续失败计数 | 等下一个 5s tick 再打一次，不做同一 tick 内立即重试 |
| `resetPose` / `interrupt` / `update` | 调用方可安全重试（SDK 不内置自动重试） | 幂等：「设置到某个状态」而非「触发一次性动作」 |
| `transition` | **不建议自动重试**，调用方重试前应自行判断 | 转场视频是一次性可见效果，重试会重复播放 |
| `speak` / `action` / `ask` | **禁止自动重试**，调用方重试前必须自行判断 | 重试等于重复播报/重复动作/重复问答 |
| `DeleteAvatarEffect`（`close`） | 调用方可安全重试 | 幂等；`close` 内部已把 `ResourceNotFound` 当作成功 |
| `DescribeAiEffectTaskInfo` / `DescribeAiEffectTaskInfoList` / `DescribeAiEffectTaskRecord` | 只读幂等，SDK 不内置自动重试；调用方可重试 `InternalError` / `FailedOperation` / 网络错误 | 无副作用；列表/查询重试时复用同一分页与过滤参数；`ResourceNotFound` 重试无意义 |
| `CreateAiEffectResource`（`createAvatarResource` / `createVoiceResource` / `createFileResource`） | 不重试 | 有副作用；超时后如需重试，先 `describeResource` / `describeResourceList` 确认，或复用同一 `resourceName`（同名冲突返回 `InvalidParameter`，不会产生重复资源） |
| `DescribeAiEffectResource` / `DescribeAiEffectResourceList` | 只读幂等，SDK 不内置自动重试 | 无副作用；SDK 不提供 `waitReady`，轮询节奏由调用方决定 |
| `DeleteAiEffectResource`（`deleteResource`） | 调用方可安全重试 | 幂等；重复删除仍返回 `DELETED` |

---

## 约束与限制

### 并发与事件循环

| 资源 | 说明 |
|---|---|
| `Client` | 无状态，可在任意多个并发请求间共享 |
| `SessionManager` / `ResManager` | 无自身可变状态，方法可并发调用，无需加锁；不启动后台定时器、不缓存结果 |
| `Session` | `state` / `liveInfo` / `taskId` 只读，不发 HTTP、不阻塞；控制指令方法可并发调用，但同一 `taskId` 的多次调用由服务端按接收顺序串行处理，客户端不应依赖并发请求的执行顺序 |
| `close` | 并发调用时等待正在进行的那次关闭，不重复发送 `DeleteAvatarEffect`；若本次 `signal` 先结束则提前 reject |
| `on` 注册 | 可与事件投递并发；建议在 `createAvatarSession` 返回后立即注册 |
| handler 执行 | 在 SDK 事件队列中**同步串行**执行，多个 handler 之间不并发；长时间同步计算会阻塞整个事件循环，耗时操作请异步化 |
| 进程退出 | SDK 内部定时器均 `unref()`，不会单独阻止进程退出；退出前请 `close()` 停止会话与保活 |

### 定时器与阻塞

| 项 | 说明 |
|---|---|
| 后台定时器 | 每个 `Session` 只有一个长期运行的后台定时器链（supervisor），负责建流轮询与保活；`close` 会停止它。`SessionManager` / `ResManager` 不启动任何定时器 |
| 事件分发 | 独立串行事件队列依次调用 handler；长时间阻塞会延迟后续事件投递 |
| `close` | 会等待 `DeleteAvatarEffect` 完成（受 `signal` 与 `requestTimeoutMs` 约束）；可用 `signal` 缩短等待 |
| 只读属性 | `state` / `liveInfo` / `taskId` 均为本地读取，不发 HTTP、不阻塞 |

### 安全注意

- **密钥与签名**：会话控制面用 `secretKey` 签发 `UserSig`，管理面用 `tencentCloudSecretId` / `tencentCloudSecretKey` 生成 TC3 签名；两个 `SecretKey` 都是需要保管的秘密。**不要直接打印 `ClientOptions`**（用 `describeClientOptions`），`UserSig` / `Authorization` 恒为 `[redacted]` 或不被记录，不会写入日志、指标与错误消息。请不要自行把密钥、`UserSig`、RTC `token` 写入日志。
- **调用方鉴权**：业务后端在调用 `createAvatarSession` 之前必须完成自己的用户鉴权，并确认其有权使用所请求的用户身份和资源；SDK 只负责「用密钥签名」。
- **ImageUrl 与 SSRF**：若 `AvatarSpec.imageUrl` / `TransitionOptions.imageUrl` / `ReferenceImage.imageUrl` 来自用户输入，须校验其来源可信，避免被用于访问内网地址。`ResManager` 的三个创建方法已在本地拒绝私有/回环/保留 IP 的字面量 host，但会话侧 `ImageUrl` 由服务端拉取，仍须调用方自行把关。
- **优先使用 `ResourceName`**：`imageUrl` 会触发服务端**同步内容审核**，延迟明显更大，审核不可用或不通过时可能直接导致请求/任务失败；`ResourceName` 需提前在资源库建好资源（状态 `Ready`），生效延迟更低，是协议推荐的默认路径。SDK 不强制拦截 `imageUrl`，由调用方自行权衡。

---