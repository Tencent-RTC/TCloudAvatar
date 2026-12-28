# AvatarKit Node.js SDK API Reference

> This document is intended for **backend developers**, and provides a complete list of the exported types, functions, and methods of `@tencent-rtc/avatarkit`.  

## Table of Contents

- [Overview](#overview)
- [Quick Start](#quick-start)
- [Client](#client)
- [Creating a Session](#creating-a-session)
- [Session Methods](#session-methods)
- [Events](#events)
- [State Machine](#state-machine)
- [Result Types](#result-types)
- [Session Management (SessionManager)](#session-management-sessionmanager)
- [Resource Management (ResManager)](#resource-management-resmanager)
- [Error Handling](#error-handling)
- [Configuration Reference](#configuration-reference)
- [Constraints and Limitations](#constraints-and-limitations)

---

## Overview

AvatarKit is a Node.js / TypeScript SDK for backend developers, wrapping the "Real-Time Avatar component" protocol.

Four roles are involved:

| Role | Description |
| --------------------------- | --------------------------------------------------------- |
| **APP client** | The end-user-side application. **Subscribes to and plays** the Real-Time Avatar audio and video stream via RTC |
| **Your backend + AvatarKit SDK** | Your server, with this SDK integrated. Creates tasks, listens for status, sends control/update commands, closes tasks, and hands the room-entry information to the APP client |
| **Real-Time Avatar component backend service** | The rendering service. Receives the SDK's HTTP requests, drives the Real-Time Avatar to generate audio and video, and **pushes the stream to the RTC room** |
| **RTC** | The real-time audio/video channel. Carries the downstream transmission of the Real-Time Avatar picture and voice. **This protocol always uses hosted RTC** |

#### Core Flow

- **Control plane** (your backend ⇄ Real-Time Avatar component backend service): pure HTTP requests, wrapped by the AvatarKit SDK; internally the SDK maintains a separate background timer (supervisor) per session for stream-setup polling and keep-alive heartbeats.
- **Media plane** (Real-Time Avatar component backend service → RTC → APP client): Real-Time Avatar audio and video never passes through your backend; the service pushes it directly to RTC and the APP client subscribes via the RTC SDK.
- **Room-entry information**: delivered by `Event.liveInfo.rtc` on the first transition into `State.Live`; it can also be read from `session.liveInfo` or `await session.waitLive()`. Your backend passes the client join credentials it contains to the APP.
- **Management plane** (your backend ⇄ Tencent Cloud API 3.0): `client.getSessionManager()` returns a `SessionManager` for read-only task information queries; `client.getResManager()` returns a `ResManager` for creating/querying/deleting resource-library resources.
- **Resource references**: `resourceName` / `avatarResourceName` / `voiceResourceName` remain opaque strings in the session methods; they can be created with `ResManager`'s `createAvatarResource` / `createVoiceResource` / `createFileResource` and passed in once a query reports `Ready`.

#### Sequence Diagram

```mermaid
sequenceDiagram
    autonumber
    participant APP as APP Client
    participant BE as Backend (AvatarKit SDK)
    participant AV as Real-Time Avatar Backend Service
    participant RTC as RTC

    BE->>AV: client.createAvatarSession(avatar / ttsConfig / mediaConfig / recording?)
    AV-->>BE: Session (State.Connecting, taskId returned)
    Note over BE,AV: Stream setup runs asynchronously in the background on the server<br/>The SDK polls the status automatically

    BE->>BE: session.on(EventType.StateChanged, handler)
    Note over BE: Read session.state / session.liveInfo to align with the current state<br/>and avoid registering after the first state transition
    AV-->>BE: EventType.StateChanged(State.Live, liveInfo)
    Note over BE: liveInfo.rtc always contains hosted RTC join credentials

    BE->>APP: Send APP join credentials (appId / roomId / userId / token)
    APP->>RTC: Join with the hosted credentials and subscribe to the Real-Time Avatar stream
    AV->>RTC: Push Real-Time Avatar audio/video stream to the room
    RTC-->>APP: Play Real-Time Avatar picture and voice

    loop During the session (State.Live)
        BE->>AV: session.speak / action / ask (text commands, as needed)
        BE->>AV: session.update / transition / interrupt / resetPose (as needed)
        AV-->>BE: Acceptance resolves immediately, without waiting for the execution result
        AV->>RTC: Continuously push the driven audio and video
        RTC-->>APP: Downstream playback
    end

    Note over BE,AV: The SDK sends keep-alives automatically, no backend call needed<br/>Transient keep-alive failures are reported through EventType.Warning

    BE->>AV: await session.close()
    AV-->>BE: EventType.StateChanged(State.Ended)
    Note over BE,AV: close resolving means ended or the task no longer exists. Retry close on failure
```

#### Hosted RTC

This protocol **does not support bring-your-own RTC**: `CreateAvatarEffect` has no RTC input parameter, and the `RTCInfo` returned by `DescribeAvatarEffect` is always the server-assigned hosted RTC. Therefore:

- `liveInfo.rtc` always has a value;
- `SessionOptions` does not provide an `rtc` field;
- `recording` (the recording switch) is always valid in the hosted RTC scenario, with no extra checks needed.

### Installation and Import

**Option 1: Install from a local tgz package ([download](https://mediacloud-76607.gzc.vod.tencent-cloud.com/cloudeffect/download/TCloudAvatar/latest/tencent-rtc-avatarkit-nodejs-latest.tgz))**

```bash
# Install using a local path
npm install /path/to/tencent-rtc-avatarkit-nodejs-<version>.tgz

# Or install using a URL (when the package is hosted on an internal artifact repository / file service)
npm install https://mediacloud-76607.gzc.vod.tencent-cloud.com/cloudeffect/download/TCloudAvatar/latest/tencent-rtc-avatarkit-nodejs-latest.tgz
```

- After installation, `dependencies` in `package.json` records a `file:` path or URL, and the runtime dependency `tls-sig-api-v2` is installed automatically (requires a reachable npm registry).
- To upgrade, run `npm install <new-package-path>` again with the new tgz.
- The same applies to pnpm / yarn: `pnpm add /path/to/xxx.tgz`, `yarn add file:/path/to/xxx.tgz`.

**Option 2 (not supported yet): Install from the npm registry**

```bash
npm install @tencent-rtc/avatarkit
```

The import is exactly the same as for an npm install:

```ts
// TypeScript / ESM style
import { createClient, Region, EventType, State, AvatarKitError, Code } from '@tencent-rtc/avatarkit';

// CommonJS
const { createClient, Region, EventType, State } = require('@tencent-rtc/avatarkit');
```

The build output is CommonJS (`dist/index.js`) with bundled type declarations (`dist/index.d.ts`), so TypeScript projects do not need to install a separate types package.

### Dependencies and Runtime Environment

| Item | Description |
| ------- | ------------------------------------------------------------------------ |
| Node.js | 18.0.0 or later (relies on native `fetch` / `AbortController` / `AbortSignal`) |
| Runtime dependencies | `tls-sig-api-v2` (the official Tencent Cloud UserSig implementation); TC3-HMAC-SHA256 signing uses Node's built-in `crypto` |
| Media plane | Not involved. The SDK only wraps control-plane HTTP and does not handle audio/video |

---

## Quick Start

Set `TRTC_SDK_SECRET_KEY` before running the example. `TENCENTCLOUD_SECRET_ID` / `TENCENTCLOUD_SECRET_KEY` in the example are needed only when you additionally use `SessionManager` / `ResManager`; leaving them unset does not affect this example.

```ts
import { createClient, EventType, Region, State, TTSModel } from '@tencent-rtc/avatarkit';

async function main() {
  // At startup: configure one application (sdkAppId + that application's SDK secret key); configuration errors throw synchronously here
  const client = createClient({
    region: Region.CN, // May be omitted, defaults to mainland China; overseas must explicitly set Region.Overseas
    sdkAppId: 1400000000,
    secretKey: process.env.TRTC_SDK_SECRET_KEY!,

    // The following two fields are obtained from the Tencent Cloud console and are only used by getSessionManager / getResManager (Tencent Cloud API 3.0).
    // Both can be omitted when the management-plane facades are not called
    tencentCloudSecretId: process.env.TENCENTCLOUD_SECRET_ID,
    tencentCloudSecretKey: process.env.TENCENTCLOUD_SECRET_KEY,
  });

  const session = await client.createAvatarSession({
    avatar: {
      persona: 'You are Xiao T, the Tencent Cloud TRTC product assistant',
      avatarResourceName: '<avatar-resource-name>',
    },
    ttsConfig: {
      model: TTSModel.Doubao,
      voiceResourceName: '<voice-resource-name>',
    },
    recording: true, // Whether to enable recording
  });

  try {
    // Option 1: event listener (async callback). Invoked on state changes; hosted RTC join credentials are available after entering State.Live.
    // Option 2 is waitLive below (blocking wait). The two are independent; choose either one as needed.
    session.on(EventType.StateChanged, (e) => {
      if (e.state === State.Live && e.liveInfo?.rtc) {
        // In a real integration, deliver e.liveInfo.rtc only to the authorized APP.
        console.log('hosted RTC join credentials are ready');
      }
    });

    // Option 2: blocking wait for going live (synchronous). No registration race; the timeout is controlled by signal
    // (the SDK also has a 90s stream-setup limit), and a terminal AvatarKitError is rejected on stream-setup failure or close.
    const info = await session.waitLive(AbortSignal.timeout(90_000));
    // In a real integration, deliver info.rtc only to the authorized APP.
    console.log('hosted RTC join credentials are ready');

    // Control commands are available after State.Live.
    // TTSModel.Doubao supports speak; ask requires TTSModel.QwenOmni.
    await session.speak('Welcome to the Real-Time Avatar demo');
    await session.action('wave'); // Action control
    await session.transition({    // Transition
      avatarResourceName: '<another-avatar-resource-name>',
      videoResourceNames: ['<transition-video-resource-name>'],
    });
  } finally {
    try {
      await session.close(AbortSignal.timeout(12_000));
    } catch (err) {
      console.error('close session failed:', (err as Error).message);
    }
  }
}

main().catch((err) => console.error(err));
```

---

## Client

`Client` is an application-level facade: **stateless, shareable across any number of concurrent requests, and reusable over the long term**. One `Client` corresponds to one TRTC application (one `sdkAppId` + one `secretKey`); if you use `SessionManager` / `ResManager`, add one pair of Tencent Cloud API credentials.

### createClient

Creates an SDK client. **This is the only place where a configuration error is thrown synchronously**; missing configuration surfaces at startup. `opts` is normalized immediately, so later modifications to the caller's `ClientOptions` do not affect the already constructed `Client`.

```ts
function createClient(opts: ClientOptions): Client;
// Equivalent to
Client.create(opts: ClientOptions): Client;
```

#### Parameters

| Field | Type | Required | Description |
| ------ | --------------- | ---- | ----------------------------------------------------------------------------------- |
| `opts` | `ClientOptions` | Yes | Client configuration; see [ClientOptions](#clientoptions). `sdkAppId` and `secretKey` are required |

#### Return Value

| Type | Description |
| ------- | ---------- |
| `Client` | A reusable client instance |

#### Failure Conditions

| Condition | Throws |
| ------------------------------------------------- | ------------------------------------- |
| `region` is an unknown enum value (neither `Region.CN` nor `Region.Overseas`) | A plain `Error` |
| `sdkAppId` is missing, `0`, or outside the `uint32` range | A plain `Error` |
| `secretKey` is missing or an empty string | `AvatarKitError{ code: Code.SigSecretMissing }` |
| `userSigExpireMs` is less than `0` or greater than `30d` (`2592000000`) | `AvatarKitError{ code: Code.SigExpireInvalid }` |
| `requestTimeoutMs` is less than `0` | No throw; the default is used and a warning is logged via `logger.warn` |

```ts
// region may be omitted, defaults to Region.CN (mainland China)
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

  // The following two fields are only used by getSessionManager / getResManager (Tencent Cloud API 3.0).
  // They can be omitted when the management-plane facades are not called
  tencentCloudSecretId?: string;
  tencentCloudSecretKey?: string;

  createRetryMaxAttempts?: number;
  createRetryBackoffMs?: number[];

  logger?: Logger;
}
```

The parameter of `createClient`. **Except for `sdkAppId` and `secretKey`, an omitted field means "use the default"**; omitting `tencentCloudSecretId` / `tencentCloudSecretKey` means "the Tencent Cloud API 3.0 management plane is not enabled".

| Field | Type | Required | Description |
| ------------------------ | -------------- | ---- | ------------------------------------------------------------------------------------------------ |
| `region` | `Region` | No | Service deployment region; see [Region](#region). Defaults to `Region.CN` (mainland China); overseas deployments must set `Region.Overseas`. An unknown enum value makes `createClient` throw |
| `fetchImpl` | `typeof fetch` | No | Overrides the internal HTTP implementation, for injecting a custom dispatcher / proxy / test-environment domain rewriting. Defaults to Node's native `fetch` with reused connections |
| `requestTimeoutMs` | `number` | No | Timeout for a single HTTP request, in milliseconds. Defaults to `10000` (10s) |
| `sdkAppId` | `number` | Yes | TRTC application ID, in the range `1`–`4294967295`. `createClient` throws when it is `0` |
| `secretKey` | `string` | Yes | The SDK secret key of that application. `createClient` throws when it is empty |
| `userSigExpireMs` | `number` | No | Signature validity period in milliseconds. Defaults to `86400000` (24h), upper limit `30d`; the valid value must be at least `1000` (signing uses seconds), out-of-range values throw |
| `tencentCloudSecretId` | `string` | Conditionally | Tencent Cloud API key `SecretId`, used as the `Credential` in `TC3-HMAC-SHA256` signing. **Required when using the management-plane facades**; not validated by `createClient` |
| `tencentCloudSecretKey` | `string` | Conditionally | Tencent Cloud API key `SecretKey`, the TC3 signing key. **It is not the same credential as `secretKey` and cannot replace it**; required when using the management-plane facades; not validated by `createClient` |
| `createRetryMaxAttempts` | `number` | No | Total number of attempts in the HTTP creation phase of `createAvatarSession`. Omitted, `0`, or `1` means no retry |
| `createRetryBackoffMs` | `number[]` | No | List of wait durations in milliseconds before each retry; the last value is reused once the list is exhausted; an empty list means immediate retry |
| `logger` | `Logger` | No | Structured logger; see [Logger](#logger). Defaults to writing to `console` |

**Do not print the `ClientOptions` object directly**: `console.log` / `JSON.stringify` output secrets verbatim. To describe the configuration, use `describeClientOptions(opts)`, which always returns `'ClientOptions{[redacted]}'`. Internally the SDK holds secrets in a non-exported type, and `secretKey` / `tencentCloudSecretKey` / `UserSig` / `Authorization` never appear in logs, metrics, or error messages.

#### Region

**Optional, defaults to `Region.CN` (mainland China)**. `region` determines the domain of HTTP requests.

```ts
// Mainland China: region may be omitted
createClient({ /* ... */ });

// Overseas: must be set explicitly
createClient({ region: Region.Overseas, /* ... */ });
```

> **Backend developers using overseas services must set `Region.Overseas` explicitly**. If you forget, the SDK silently uses the mainland China domain; the symptom is "creates but cannot connect" or authentication failure, and `createClient` will not report an error.

#### sdkAppId

`sdkAppId` identifies the application and also determines billing ownership and key ownership, so it must be configured together with `secretKey`.

#### secretKey

Obtained from the TRTC console at "Application Management → Application Information → Application Overview → SDK Secret Key".

> The key is used to sign `UserSig` (the request body of all 5 session control-plane Actions carries `UserSig` for authentication).
>
> If you also use `SessionManager` / `ResManager`, you must **separately** configure the Tencent Cloud API keys `tencentCloudSecretId` / `tencentCloudSecretKey`; see below. The two credential sets cannot replace each other.

#### userSigExpireMs

```ts
createClient({ userSigExpireMs: 2 * 60 * 60 * 1000, /* ... */ });
```

> Under this protocol, **every HTTP request body must carry `UserSig`**. The SDK signs it only once, at `createAvatarSession`; the subsequent `DescribeAvatarEffect` / `ModifyAvatarEffect` / `KeepAliveAvatarEffect` / `DeleteAvatarEffect` calls **all reuse the same signature value** without re-signing. An expired signature is not renewed automatically, so later requests fail with `UnauthorizedOperation`; during `State.Live`, after 3 consecutive keep-alive failures other than `ResourceNotFound`, the session is locally determined to be `State.Failed`. Therefore make sure `userSigExpireMs` is no shorter than the expected session duration (the default `24h` is far longer than a single session).

#### tencentCloudSecretId / tencentCloudSecretKey

**Needed only when using `SessionManager` / `ResManager`**. These two groups of APIs are called via Tencent Cloud API 3.0; `tencentCloudSecretId` / `tencentCloudSecretKey` are the cloud API keys used for `TC3-HMAC-SHA256` signing. **The request body does not need the caller's account ID `AppId`**; account ownership is verified by the signing credential and the server, and `SdkAppId` is filled in automatically from `sdkAppId`.

```ts
const client = createClient({
  sdkAppId: 1400000000,
  secretKey: process.env.TRTC_SDK_SECRET_KEY!,
  tencentCloudSecretId: process.env.TENCENTCLOUD_SECRET_ID,
  tencentCloudSecretKey: process.env.TENCENTCLOUD_SECRET_KEY,
});
```

| Item | Description |
|---|---|
| `createClient` validation | **Does not validate** these two fields; omitting them is legal (no configuration needed when only `createAvatarSession` is used) |
| `getSessionManager` / `getResManager` validation | Both must be present (both non-empty strings); if either is missing, `AvatarKitError{ code: Code.InvalidRequest }` is thrown and no request is sent |
| Relationship with `region` | The domain is fixed at `https://trtc.tencentcloudapi.com/`; `X-TC-Region` varies with `region`: `Region.CN` (default) uses `ap-shanghai`, `Region.Overseas` uses `ap-singapore` |
| Redaction | `tencentCloudSecretKey` is redacted just like `secretKey`; `tencentCloudSecretId` is not a secret but is not actively printed in logs either |

> **Server clock**: a deviation of more than 5 minutes between `X-TC-Timestamp` and the server time results in `AuthFailure.SignatureExpire`.

#### fetchImpl

Can be used to inject a custom dispatcher, a proxy, or test-environment domain rewriting. **The session control plane and the cloud API 3.0 management plane share this HTTP implementation and `requestTimeoutMs`**, but use different request domains; the injected implementation must be compatible with the standard `fetch` signature and support `AbortSignal`.

#### createRetryMaxAttempts / createRetryBackoffMs

Configures retries for the HTTP creation phase of `createAvatarSession`. **No retry by default** (creation starts a billable task, and blind retries create duplicate tasks). Retries reuse the same `requestId`.

```ts
const client = createClient({
  region: Region.CN,
  sdkAppId: Number(process.env.TRTC_SDK_APP_ID),
  secretKey: process.env.TRTC_SDK_SECRET_KEY!,
  createRetryMaxAttempts: 3,
  createRetryBackoffMs: [0, 500, 1000],
});
```

**Retries happen only for the following error codes**: `Code.RequestLimitExceeded`, `Code.InternalError`. No other error codes (`Code.MissingParameter`, `Code.InvalidParameter`, `Code.OperationDenied`, `Code.ResourceNotFound`, etc.) are ever retried. If `signal` is cancelled while waiting to retry, `Code.Timeout` is thrown.

#### Logger

```ts
interface Logger {
  debug(msg: string, meta?: Record<string, unknown>): void;
  info(msg: string, meta?: Record<string, unknown>): void;
  warn(msg: string, meta?: Record<string, unknown>): void;
  error(msg: string, meta?: Record<string, unknown>): void;
}
```

When omitted, it falls back to an implementation that writes to `console` (the `debug` level is silent). It can be adapted directly to logging libraries such as pino / winston. The SDK guarantees that sensitive strings such as secrets, `UserSig`, and `Authorization` never appear in logs; `taskId` is not sensitive and may appear in logs.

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

Obtains the **task information query** facade. At the same level as `createAvatarSession`, stateless, reusable over the long term, shareable across concurrent requests, and does not start background timers.

```ts
class Client {
  getSessionManager(): SessionManager;
}
```

When credentials are missing, `AvatarKitError{ code: Code.InvalidRequest }` is thrown (either `tencentCloudSecretId` or `tencentCloudSecretKey` is missing) and no request is sent. See [Session Management (SessionManager)](#session-management-sessionmanager).

### getResManager

Obtains the **resource management** facade. At the same level as `createAvatarSession` and `getSessionManager`, stateless, reusable over the long term, and does not start background timers.

```ts
class Client {
  getResManager(): ResManager;
}
```

When credentials are missing, `AvatarKitError{ code: Code.InvalidRequest }` is thrown. See [Resource Management (ResManager)](#resource-management-resmanager).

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

## Creating a Session

### createAvatarSession

Creates a Real-Time Avatar component task and returns a `Session` in `State.Connecting`. Before creating a task on behalf of an APP, your backend should authenticate the caller and confirm that they are allowed to use the requested user identity and resources.

Stream setup runs asynchronously in the background on the server; before returning, the SDK has already started its internal polling timer (supervisor), so the caller does not need — and should not attempt — to write its own polling loop. Creation means start.

```ts
class Client {
  createAvatarSession(opts: SessionOptions, signal?: AbortSignal): Promise<Session>;
}
```

#### Parameters

| Field | Type | Required | Description |
| -------- | ---------------- | ---- | ------------------------------------------------ |
| `opts` | `SessionOptions` | Yes | Business parameters; see below |
| `signal` | `AbortSignal` | No | Cancels this HTTP request (including retry waits). A single request is also bounded by `requestTimeoutMs` |

The `SessionOptions` structure:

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

| Field | Type | Required | Default / Description |
| ------------- | ------------- | ---- | ------------------------------------------------------------------------------- |
| `userId` | `string` | No | A business-side user identifier used to sign `UserSig`. When omitted, the SDK automatically fills in the fixed placeholder `__avatar_sign_user__` (used only as the signing identifier; no business impact) |
| `model` | `Model` | No | Backend model. Omitted means the server default `avatar_vu_v1`; see [Model](#model) |
| `avatar` | `AvatarSpec` | Yes | Real-Time Avatar appearance and persona; see [AvatarSpec](#avatarspec) |
| `ttsConfig` | `TTSConfig` | Yes | Speech model and voice; see [TTSConfig](#ttsconfig) |
| `mediaConfig` | `MediaConfig` | No | Media parameters; see [MediaConfig](#mediaconfig) |
| `llmConfig` | `LLMConfig` | No | Large-model configuration. `undefined` means the field is not sent, leaving it to the server default |
| `vad` | `VADConfig` | No | End-of-speech / turn-taking parameters. `undefined` means the field is not sent, leaving it to the server default |
| `recording` | `boolean` | No | Whether to enable recording; defaults to `false` |
| `moderation` | `Moderation` | No | Content moderation mode. Omitted means the server default policy |
| `requestId` | `string` | No | Idempotency identifier. Generated automatically when empty; the same value is reused for retries in the creation phase |

Local validation rules for each nested structure:

| Field | Required | Local Validation |
| ----------------------------------------------------- | --- | ------------------------------------------------------------------------------------------ |
| `avatar.persona` | Yes | Non-empty, ≤ 5000 UTF-8 characters |
| `avatar.avatarResourceName` / `avatar.imageUrl` | Exactly one | Providing both or neither → `Code.InvalidRequest`, no request sent |
| `avatar.imageUrl` | — | Must start with `http://` or `https://`, otherwise `Code.InvalidRequest`. **Prefer `avatarResourceName`** |
| `ttsConfig.model` | Yes | Can only be `TTSModel.QwenOmni`(0) / `TTSModel.Doubao`(1) |
| `ttsConfig.voiceResourceName` / `ttsConfig.voiceId` | Exactly one | Providing both or neither → `Code.InvalidRequest`, no request sent |
| `ttsConfig.welcomeMessage` | No | ≤ 200 UTF-8 characters |
| `mediaConfig.resolution` | No | `undefined` / `720p` / `1080p` / `2k` |
| `mediaConfig.callMode` | No | `undefined` (= video) / `video` / `audio` |
| `llmConfig.temperature` | No | `[0.0, 2.0)` (validated only when `llmConfig !== undefined`) |
| `llmConfig.maxTokens` | No | `[1, 65536]` (validated only when `llmConfig !== undefined`) |
| `vad.mode` | No | Can only be `VADMode.Filter`(0) / `VADMode.Interrupt`(1) (validated only when `vad !== undefined`) |
| `vad.threshold` | No | `[0, 1.0]`. Takes effect on the server only when `Mode=0`, but the SDK does not skip range validation for `Mode=1` |
| `vad.audioFinishDelayMs` | No | `[200, 6000]` |
| `vad.proactiveChatDelayMs` | No | `0` or `[500, 30000]` |
| `recording` | No | No additional validation |
| `moderation` | No | `undefined` / `strict` / `disabled` |

#### Return Value

| Type | Description |
| ---------------- | ------------------------------------------------------- |
| `Promise<Session>` | In `State.Connecting`: the task has been created, the server is setting up the stream asynchronously, and the SDK has started internal polling |
| reject | On failure, rejects with `AvatarKitError` whose `phase` is `"create"` |

#### Failure Conditions

| Condition | Result |
| ------------------------------------------------------------------- | --------------------------------------------- |
| `avatar.persona` is empty or exceeds 5000 UTF-8 characters | `AvatarKitError{ code: Code.InvalidRequest }`, no request sent |
| Both or neither of `avatar.avatarResourceName` and `avatar.imageUrl` are provided | `AvatarKitError{ code: Code.InvalidRequest }`, no request sent |
| `avatar.imageUrl` does not start with `http://` / `https://` | `AvatarKitError{ code: Code.InvalidRequest }`, no request sent |
| `ttsConfig.model` is neither `0` nor `1` | `AvatarKitError{ code: Code.InvalidRequest }`, no request sent |
| Both or neither of `ttsConfig.voiceResourceName` and `ttsConfig.voiceId` are provided | `AvatarKitError{ code: Code.InvalidRequest }`, no request sent |
| `welcomeMessage` / `resolution` / `callMode` / `moderation` are invalid | `AvatarKitError{ code: Code.InvalidRequest }`, no request sent |
| A field in `llmConfig` / `vad` is out of range | `AvatarKitError{ code: Code.InvalidRequest }`, no request sent |
| Signature generation fails | `AvatarKitError{ code: Code.SigGenerateFailed, phase: 'create' }` |
| Network error / request timeout / `signal` cancelled | `AvatarKitError{ code: Code.Transport or Code.Timeout }` |
| The server returns a business error (HTTP is still 200) | `AvatarKitError` whose `code` is the server error code |

```ts
import { asAvatarKitError, Code, Session, TTSModel } from '@tencent-rtc/avatarkit';

let session: Session;
try {
  session = await client.createAvatarSession({
    avatar: { persona: 'You are a Real-Time Avatar assistant', avatarResourceName: 'res_avatar_001' },
    ttsConfig: { model: TTSModel.Doubao, voiceResourceName: 'res_voice_001' },
  });
} catch (err) {
  const e = asAvatarKitError(err);
  if (e?.code === Code.InvalidParameter) {
    // Server-side parameter error
  }
  throw err;
}
```

> **HTTP always returns 200**: success or failure depends only on the `Error` field in the response body; a rejected Promise means failure. The SDK has already unpacked it, so you do not need to check the status code.
>
> The `CreateAvatarEffect` response **contains no room-entry information**; join credentials can only be obtained through `EventType.StateChanged` (first `State.Live`), `session.liveInfo`, or `session.waitLive()`.

---

### AvatarSpec

The Real-Time Avatar appearance and persona.

```ts
interface AvatarSpec {
  persona: string;
  avatarResourceName?: string;
  imageUrl?: string;
}
```

| Field | Type | Required | Description |
| -------------------- | -------- | ---- | ------------------------------------------------------------------------------------------------------ |
| `persona` | `string` | Yes | Persona prompt (character personality/tone, etc.), non-empty, ≤ 5000 UTF-8 characters |
| `avatarResourceName` | `string` | Conditionally | The **Real-Time Avatar resource name** in the resource library. **Exactly one of** `imageUrl` and this field. **Recommended**, with lower activation latency |
| `imageUrl` | `string` | Conditionally | Custom appearance image URL, only `http(s)://` supported. **Exactly one of** `avatarResourceName` and this field. Triggers **synchronous content moderation** on the server, resulting in higher activation latency; moderation being unavailable or failing may cause the request/task to fail |

```ts
// Use a Real-Time Avatar resource from the resource library (recommended)
{ persona: 'You are a Real-Time Avatar assistant', avatarResourceName: '<avatar-resource-name>' }

// Use a custom image (triggers synchronous moderation)
{ persona: 'You are a Real-Time Avatar assistant', imageUrl: 'https://example.com/avatar.png' }
```

---

### Model

Backend model.

```ts
enum Model {
  Default = '',              // Server default
  AvatarVUV1 = 'avatar_vu_v1',
  AvatarVUV2 = 'avatar_vu_v2',
}
```

| Member | Value | Description |
| ------------------ | ---------------- | ------------------------ |
| `Model.Default` | `''` | Unset; uses the server default |
| `Model.AvatarVUV1` | `"avatar_vu_v1"` | avatar_vu_v1 |
| `Model.AvatarVUV2` | `"avatar_vu_v2"` | avatar_vu_v2 |

---

### TTSModel

Speech model. **Cannot be changed after creation** (`update` does not support changing `model` or `welcomeMessage`).

```ts
enum TTSModel {
  QwenOmni = 0, // qwen_omni
  Doubao = 1,   // doubao
}
```

Support for text commands differs by model:

| Command | `model=0` (qwen_omni) | `model=1` (doubao) |
| ----------------------------------- | :------------------: | :---------------: |
| `ask` (`TextQuery`) | Supported | Not supported |
| `speak` (`TextControl` + `voice`) | Not supported | Supported |
| `action` (`TextControl` + `act`) | Supported | Supported |

> The protocol itself **does not block unsupported combinations before sending** (the API still returns success, but nothing actually takes effect). This SDK intercepts unsupported `speak` / `ask` combinations locally and throws `Code.UnsupportedOperation`; see [speak](#speak) and [ask](#ask). `action` / `transition` / `update` are not subject to this model constraint.

---

### TTSConfig

Speech model and voice.

```ts
interface TTSConfig {
  model: TTSModel;
  voiceResourceName?: string;
  voiceId?: string;
  welcomeMessage?: string;
}
```

| Field | Type | Required | Description |
| ------------------- | ---------- | ---- | -------------------------------------------- |
| `model` | `TTSModel` | Yes | Speech model: `0` = qwen_omni / `1` = doubao. Cannot be changed after creation |
| `voiceResourceName` | `string` | Conditionally | The **voice resource name** in the resource library. **Exactly one of** `voiceId` and this field; recommended |
| `voiceId` | `string` | Conditionally | Name of a **platform public preset voice**. **Exactly one of** `voiceResourceName` and this field |
| `welcomeMessage` | `string` | No | Real-Time Avatar opening line command, ≤ 200 UTF-8 characters. Cannot be changed after creation |

---

### MediaConfig

Media parameters.

```ts
interface MediaConfig {
  resolution?: Resolution;
  callMode?: CallMode;
}
```

#### Resolution

Output resolution. All lowercase.

```ts
enum Resolution {
  Default = '',     // Omit the field; the server treats it as 720p
  P720 = '720p',
  P1080 = '1080p',
  K2 = '2k',
}
```

| Member | Value | Description |
|---|---|---|
| `Resolution.Default` | `''` | Unset; uses the server default `720p` |
| `Resolution.P720` | `"720p"` | 720p |
| `Resolution.P1080` | `"1080p"` | 1080p |
| `Resolution.K2` | `"2k"` | 2K |

#### CallMode

Session form.

```ts
enum CallMode {
  Default = '',      // The server treats it as video
  Video = 'video',   // Real-Time Avatar on screen + voice
  Audio = 'audio',   // Voice only, no video track
}
```

| Member | Value | Description |
|---|---|---|
| `CallMode.Default` | `''` | Unset; the server treats it as `video` |
| `CallMode.Video` | `"video"` | Real-Time Avatar on screen + voice; the client subscribes to the RTC audio/video stream |
| `CallMode.Audio` | `"audio"` | Voice only, no video track; the client subscribes to the audio stream only |

---

### LLMConfig

Large-model parameters. **Held as an optional object in `SessionOptions`**.

```ts
interface LLMConfig {
  temperature?: number;
  maxTokens?: number;
}
```

| Field | Type | Required | Description |
|---|---|---|---|
| `temperature` | `number` | No | Sampling temperature `[0.0, 2.0)`, server default `0.7` |
| `maxTokens` | `number` | No | Maximum tokens for a single reply `[1, 65536]`, server default `1024` |

> **Why an optional object**: `temperature: 0` is a valid explicit input (fully deterministic output) and cannot be confused with "unset" via the zero value. `undefined` means the object is not sent and the server default applies; when an object is provided, only explicitly assigned fields are sent and the SDK does not guess at zero values. Passing `{}` and omitting the object are equivalent in the request body ("no fields in this object").

---

### VADMode

The strategy for determining end-of-speech / interruption.

```ts
enum VADMode {
  Filter = 0,    // Default: filters backchanneling/background noise so backchannel sounds do not cause false interruptions
  Interrupt = 1, // The user speaking interrupts the current response
}
```

### VADConfig

End-of-speech and turn-taking parameters. **Held as an optional object in `SessionOptions`**.

```ts
interface VADConfig {
  mode?: VADMode;
  threshold?: number;
  audioFinishDelayMs?: number;
  proactiveChatDelayMs?: number;
}
```

| Field | Type | Required | Description |
|---|---|---|---|
| `mode` | `VADMode` | No | Turn-taking mode, default `0` (filters backchanneling and background noise so backchannel sounds do not cause false interruptions); `1` = the user speaking interrupts the current response |
| `threshold` | `number` | No | Strength of filtering interjections and noise `[0, 1.0]`, server default `0.5`; **effective only when `Mode=0`** |
| `audioFinishDelayMs` | `number` | No | How long silence after speech ends triggers a response, in milliseconds `[200, 6000]`, server default `400`; **effective only when `Mode=0`** |
| `proactiveChatDelayMs` | `number` | No | How long after the user goes silent the avatar proactively starts a conversation, in milliseconds; `0` means no proactive conversation (the default, same as omitted), otherwise `[500, 30000]` |

---

### Moderation

Content moderation mode.

```ts
enum Moderation {
  Default = '',         // Server default policy
  Strict = 'strict',    // Strict moderation
  Disabled = 'disabled',// Moderation disabled
}
```

| Constant | Value | Description |
|---|---|---|
| `Moderation.Default` | `''` | Uses the server default policy |
| `Moderation.Strict` | `"strict"` | Strict moderation |
| `Moderation.Disabled` | `"disabled"` | Moderation disabled |

---

## Session Methods

`Session` represents one Real-Time Avatar component session (one server-side task). It is constructed by `createAvatarSession` (`State.Connecting`), and its internal supervisor automatically polls for stream setup and, after entering `State.Live`, automatically sends keep-alives. **It can only be obtained through `createAvatarSession`; you cannot `new Session()` yourself**.

The control command methods (`update` / `transition` / `resetPose` / `interrupt` / `speak` / `action` / `ask`) are **available only in `State.Live`**; in other states they reject locally without sending a request.

| Method | Available States | Meaning of resolve |
| --- | --- | --- |
| `session.state` / `session.liveInfo` / `session.taskId` | Any | Read-only getters, local atomic reads, no HTTP, non-blocking |
| `waitLive(signal?): Promise<LiveInfo>` | Any | Entered `State.Live`, returns the room-entry information |
| `update(opts, signal?): Promise<void>` | `Live` | Accepted by the server |
| `transition(opts, signal?): Promise<void>` | `Live` | Accepted by the server |
| `resetPose(signal?): Promise<void>` | `Live` | Accepted by the server |
| `interrupt(signal?): Promise<void>` | `Live` | Accepted by the server |
| `speak(text, signal?): Promise<void>` | `Live`, `TTSModel.Doubao` | Accepted by the server |
| `action(text, signal?): Promise<void>` | `Live` | Accepted by the server |
| `ask(text, withAction, signal?): Promise<void>` | `Live`, `TTSModel.QwenOmni` | Accepted by the server |
| `close(signal?): Promise<void>` | Any | Ended or the task no longer exists |
| `on(event, handler): void` | Any | — |

### state / liveInfo / taskId

Three read-only getters that **do not send HTTP requests and do not block**.

```ts
class Session {
  readonly state: State;
  readonly liveInfo: LiveInfo | undefined; // undefined in State.Connecting or on terminal failure
  readonly taskId: string;                 // Protocol TaskId; not sensitive, may appear in logs
  // ... remaining methods below
}
```

> **Event registration has a race**: after `createAvatarSession` returns, the SDK has already started background polling, so if polling finishes quickly, a late `on` registration may miss the first state transition. If you only need to "wait until commands can be sent", use [`waitLive`](#waitlive) directly, with no need to align anything yourself; if you need to respond at the instant of joining the room, read `session.state` / `session.liveInfo` once after registering `on` to align with the current state.
>
> The SDK **does not expose** a method to actively call `DescribeAvatarEffect`: during stream setup, polling is owned exclusively by the internal supervisor; after entering `State.Live`, it switches to `KeepAliveAvatarEffect` for keep-alive and liveness detection.

### waitLive

Waits until the session enters `State.Live`, then returns the room-entry information (the same data as `session.liveInfo`). **No registration race**: if the session is already live, it resolves immediately.

```ts
waitLive(signal?: AbortSignal): Promise<LiveInfo>;
```

| Result | Meaning |
| --- | --- |
| resolve `LiveInfo` | Already live |
| reject `Code.Timeout` | The caller's `signal` ended first (the session is unaffected; you can keep waiting or `close`) |
| reject `AvatarKitError` | The session entered a terminal state before going live (stream setup failed / polling timed out / closed); the terminal reason |

```ts
const info = await session.waitLive();
deliverToApp(info.rtc);
```

---

### update

Hot-updates the session configuration, **or** adds/applies reference images, **or** clears all reference images.

```ts
update(opts: UpdateOptions, signal?: AbortSignal): Promise<void>;
```

**Available states**: `State.Live`.

#### Parameters

| Field | Type | Required | Description |
|---|---|---|---|
| `opts` | `UpdateOptions` | Yes | Update content; see below |
| `signal` | `AbortSignal` | No | Controls this HTTP request |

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

| Field | Type | Description |
|---|---|---|
| `persona` | `string` | Group A (`UpdateSession`). Optional, `undefined` / `''` = no update; when non-empty, ≤ 5000 UTF-8 characters. **Takes effect after the current playback ends** |
| `voiceResourceName` | `string` | Group A (`UpdateSession`). Exactly one of `voiceId` and this field; both empty = do not update the voice |
| `voiceId` | `string` | Group A (`UpdateSession`). Exactly one of `voiceResourceName` and this field |
| `llmConfig` | `LLMConfig` | Group A (`UpdateSession`). `undefined` = no update; takes effect on the next turn |
| `referenceImages` | `ReferenceImage[]` | Group B (`ReferenceImageOperation`, `Operation="apply"`). 1–3 reference images |
| `clearReferenceImages` | `boolean` | Group C (`ReferenceImageOperation`, `Operation="clear"`). `true` clears all reference images |

#### The Three Mutually Exclusive Groups

The fields of `UpdateOptions` are divided into three groups; **exactly one group must be provided**, otherwise `Code.InvalidRequest` is rejected locally and no request is sent:

| Group | Fields | Corresponding protocol command |
|---|---|---|
| Group A | At least one value among `persona` / `voiceResourceName` / `voiceId` / `llmConfig` | `UpdateSession` |
| Group B | `referenceImages` non-empty (1–3 images) | `ReferenceImageOperation{Operation:"apply"}` |
| Group C | `clearReferenceImages=true` | `ReferenceImageOperation{Operation:"clear", RefImages:[]}` |

- None of the three groups provided → blocked;
- Any two groups provided at the same time (e.g. `persona` and `referenceImages`) → blocked; the caller needs to split this into two `update` calls;
- Within Group A, if either `voiceResourceName` or `voiceId` is non-empty, exactly one must be non-empty, otherwise blocked;
- Group C clears everything (the protocol does not support targeted deletion); providing it together with `referenceImages` is blocked by the rule above.

#### Field Validation

- Group A: when `persona` is non-empty, ≤ 5000 UTF-8 characters; when `llmConfig` is not `undefined`, `temperature ∈ [0.0, 2.0)` and `maxTokens ∈ [1, 65536]`.
- Group B: `1 <= referenceImages.length <= 3`; for each reference image see [ReferenceImage](#referenceimage);
- Group C: the request body sent is `Operation="clear"` with `RefImages=[]`.

#### Return Value

`Promise<void>`: resolve means the server accepted the request and returned `Status=on_live`; it **does not mean the update / reference image rendering has finished** (from the protocol: `ReferenceImageOperation` returns only the acceptance result and does not wait synchronously for the final rendering result); on failure it rejects with `AvatarKitError` whose `phase` is `"modify"`.

```ts
// Group A: hot-update persona / voice / large-model parameters
await session.update({
  persona: 'Keep answers focused on real-time audio/video scenarios; give the conclusion first, then the details',
  llmConfig: { temperature: 0.7, maxTokens: 1024 },
});

// Group B: add/apply reference images
await session.update({
  referenceImages: [
    { resourceName: '<image-resource-name>', imageId: 'cup-1', sceneType: SceneType.Handheld, description: 'Have the Real-Time Avatar hold a cobalt-blue ceramic cup' },
    { imageUrl: 'https://example.com/jacket.png', imageId: 'jacket-1', sceneType: SceneType.Outfit },
  ],
});

// Group C: clear all reference images
await session.update({ clearReferenceImages: true });
```

---

### ReferenceImage

A reference image entry, used by `UpdateOptions.referenceImages`.

```ts
interface ReferenceImage {
  resourceName?: string;
  imageUrl?: string;
  imageId: string;
  sceneType: SceneType;
  description?: string;
}
```

| Field | Type | Required | Description |
|---|---|---|---|
| `resourceName` | `string` | Conditionally | The image resource name in the resource library. **Exactly one of** `imageUrl` and this field; recommended |
| `imageUrl` | `string` | Conditionally | Reference image link; the protocol requires an accessible `http(s)://` URL. **Exactly one of** `resourceName` and this field; triggers synchronous moderation |
| `imageId` | `string` | Yes | Stable identifier of the reference image, 1–64 characters, **must be unique within a single call** |
| `sceneType` | `SceneType` | Yes | Scene type, one of three enum values |
| `description` | `string` | No | Natural-language description of the reference image; may be empty, ≤ 1000 UTF-8 characters |

### SceneType

The application scenario of a reference image.

```ts
enum SceneType {
  Handheld = 'handheld',     // Handheld object
  Outfit = 'outfit',         // Outfit change
  Background = 'background', // Background change
}
```

| Member | Value | Description |
|---|---|---|
| `SceneType.Handheld` | `"handheld"` | Handheld object |
| `SceneType.Outfit` | `"outfit"` | Outfit change |
| `SceneType.Background` | `"background"` | Background change |

---

### transition

Switches the Real-Time Avatar appearance, optionally specifying a transition video. **Returns only the acceptance result and does not wait synchronously for rendering to finish**.

```ts
transition(opts: TransitionOptions, signal?: AbortSignal): Promise<void>;
```

**Available states**: `State.Live`.

#### Parameters

```ts
interface TransitionOptions {
  avatarResourceName?: string;
  imageUrl?: string;
  videoResourceNames?: string[];
}
```

| Field | Type | Required | Description |
|---|---|---|---|
| `avatarResourceName` | `string` | Conditionally | The **Real-Time Avatar resource name** in the resource library. **Exactly one of** `imageUrl` and this field; recommended |
| `imageUrl` | `string` | Conditionally | Link to the target Real-Time Avatar appearance image, only `http(s)://` supported. **Exactly one of** `avatarResourceName` and this field; triggers synchronous moderation |
| `videoResourceNames` | `string[]` | No | Array of **transition video resource names** in the resource library, 0–5 items; more than 5 is rejected locally (`Code.InvalidRequest`) |

#### Return Value

Resolve only means the server accepted the request, **not that the appearance switch or transition video has been played/rendered**; on failure it rejects with `AvatarKitError` whose `phase` is `"modify"`.

> **Automatic retry is discouraged**: switching the appearance is usually accompanied by a one-shot transition video, and a retry makes the audience see the transition effect played twice. Callers should judge for themselves before retrying.

```ts
await session.transition({
  avatarResourceName: '<another-avatar-resource-name>',
  videoResourceNames: ['<transition-video-resource-name>'],
});
```

---

### resetPose

Resets the Real-Time Avatar to its closed-mouth resting pose.

```ts
resetPose(signal?: AbortSignal): Promise<void>;
```

**Available states**: `State.Live`. `signal` is optional and controls this request.

Resolve only means the server accepted the request, **not that the reset has been performed**. Repeated calls have no side effects, so the caller may safely retry (the SDK has no built-in automatic retry).

---

### interrupt

Interrupts the Real-Time Avatar's current output.

```ts
interrupt(signal?: AbortSignal): Promise<void>;
```

**Available states**: `State.Live`. `signal` is optional and controls this request.

Resolve only means the server accepted the request, **not that the output has stopped**. Repeated calls have no side effects, so the caller may safely retry (the SDK has no built-in automatic retry).

```ts
await session.interrupt().catch((err) => console.log('interrupt not accepted:', (err as Error).message));
```

---

### speak

Directly speaks the specified text, **without going through the large model or entering the conversation context**.

```ts
speak(text: string, signal?: AbortSignal): Promise<void>;
```

**Available states**: `State.Live`. **Available only when `ttsConfig.model === TTSModel.Doubao`**.

#### Parameters

| Field | Type | Required | Description |
|---|---|---|---|
| `text` | `string` | Yes | Text to speak, non-empty, ≤ 1000 UTF-8 characters |
| `signal` | `AbortSignal` | No | Controls this request |

#### Local Validation and Failure Conditions

| Condition | Result |
|---|---|
| `ttsConfig.model !== TTSModel.Doubao` | `AvatarKitError{ code: Code.UnsupportedOperation, phase: 'modify', retry: Disposition.Fatal }`, no request sent |
| `text` is empty or exceeds 1000 UTF-8 characters | `AvatarKitError{ code: Code.InvalidRequest }`, no request sent |
| Current state is not `State.Live` | Local error `Code.NotLive`, no request sent |

> **Why local interception**: the protocol does not intercept unsupported model combinations; the API still returns success but nothing takes effect (a silent failure). The SDK records the immutable `ttsConfig.model` at creation, so it fails fast here and avoids the cost of debugging "why isn't the Real-Time Avatar speaking" in production with no error signal at all.

Resolve only means the server accepted the request. **Automatic retry is forbidden**: retrying makes the Real-Time Avatar say the same sentence twice.

---

### action

Directly triggers a natural-language description of an action, **without going through the large model**.

```ts
action(text: string, signal?: AbortSignal): Promise<void>;
```

**Available states**: `State.Live`. Both `TTSModel` values are supported; no local model interception is performed.

#### Parameters

| Field | Type | Required | Description |
|---|---|---|---|
| `text` | `string` | Yes | Natural-language description of the action, non-empty, ≤ 1000 UTF-8 characters |
| `signal` | `AbortSignal` | No | Controls this request |

If `text` is empty or exceeds 1000 UTF-8 characters, `Code.InvalidRequest` is rejected locally and no request is sent.

Resolve only means the server accepted the request. **Automatic retry is forbidden**: retrying makes the Real-Time Avatar perform the same action twice.

```ts
await session.action('wave').catch((err) => console.log('action not accepted:', (err as Error).message));
```

---

### ask

Passes the user's text to the large model for an answer. The reply **always produces voice**; `withAction` controls whether an action is triggered at the same time.

```ts
ask(text: string, withAction: boolean, signal?: AbortSignal): Promise<void>;
```

**Available states**: `State.Live`. **Available only when `ttsConfig.model === TTSModel.QwenOmni`**.

#### Parameters

| Field | Type | Required | Description |
|---|---|---|---|
| `text` | `string` | Yes | User input text, non-empty, ≤ 1000 UTF-8 characters |
| `withAction` | `boolean` | Yes | `false` → `Outputs=["voice"]`; `true` → `Outputs=["voice","act"]` |
| `signal` | `AbortSignal` | No | Controls this request |

#### Local Validation and Failure Conditions

| Condition | Result |
|---|---|
| `ttsConfig.model !== TTSModel.QwenOmni` | `AvatarKitError{ code: Code.UnsupportedOperation, phase: 'modify', retry: Disposition.Fatal }`, no request sent |
| `text` is empty or exceeds 1000 UTF-8 characters | `AvatarKitError{ code: Code.InvalidRequest }`, no request sent |
| Current state is not `State.Live` | Local error `Code.NotLive`, no request sent |

Resolve only means the server accepted the request. **Automatic retry is forbidden**: retrying makes the Real-Time Avatar ask the model the same question twice.

```ts
await session.ask('Which platforms does TRTC support', true);
```

---

### close

Ends the task. **The only closing interface**, idempotent and safe to call repeatedly.

```ts
close(signal?: AbortSignal): Promise<void>;
```

**Available states**: any.

#### Behavior (path chosen automatically based on the current state)

| Current state | Behavior |
|---|---|
| `State.Connecting` / `State.Live` | Stop the internal supervisor → send `DeleteAvatarEffect` → if the server returns success or `ResourceNotFound` (task no longer exists / already reclaimed, an expected outcome), transition to `State.Ended`; other errors **do not change the local state** and are rejected as-is for the caller to retry |
| A close call is already in progress | Wait for it to finish; if this call's `signal` ends first, this call rejects `Code.Timeout` early without aborting the in-progress call |
| `State.Ended` / `State.Failed` | Resolve immediately, no request sent |

Calling `close` stops the internal polling/keep-alive timers; after `DeleteAvatarEffect` succeeds, the server ends the session and releases resources, **stopping billing immediately**.

> **When `close` fails the task may still be running remotely**: for example, a pure network error means `DeleteAvatarEffect` was never delivered, and the SDK has already stopped local keep-alives. If the caller does not retry `close`, the server reclaims the task on its own once the keep-alive threshold is exhausted, but **billing continues until it is reclaimed**. Retry `close` on errors other than `ResourceNotFound`.

```ts
try {
  await session.close(AbortSignal.timeout(12_000));
} catch (err) {
  console.error('close:', (err as Error).message);
}
```

---

### on

Registers an event listener. Multiple handlers may be registered for the same event and are invoked **serially** in registration order.

```ts
on(event: EventType, handler: EventHandler): void;
```

#### Parameters

| Field | Type | Required | Description |
|---|---|---|---|
| `event` | `EventType` | Yes | See [Event Types](#event-types) |
| `handler` | `EventHandler` | Yes | `(e: Event) => void`; see [EventHandler](#eventhandler) |

#### Conventions

| Item | Description |
|---|---|
| Recommended registration timing | **Immediately after `createAvatarSession` returns**. The SDK has already started polling after creation, and the first state transition may occur before registration; after registering, read `session.state` / `session.liveInfo` once to align with the current state |
| Execution | Invoked in sequence by the SDK's internal serial event queue; handlers do not run concurrently and hold no internal locks; **long synchronous computation blocks the entire event loop** |
| Exception isolation | Exceptions **thrown synchronously** by a handler are caught and logged via `logger.error`, without affecting other handlers or the SDK |
| Async handlers | The handler's return value is ignored: the Promise returned by an `async` handler **is not awaited** and its rejection **is not caught by the SDK**, so use your own `try/catch` |
| Unregistration | Not provided. A `Session` has a bounded lifecycle and handlers are released together with the `Session` |
| Terminal states guaranteed | `State.Ended` / `State.Failed` events are **never dropped** |
| Warning drops | `EventType.Warning` **may be dropped** when the queue is congested; do not use it for critical logic |

---

## Events

### Event Types

```ts
enum EventType {
  StateChanged = 0, // State transition; event.err is AvatarKitError in terminal states
  Warning = 1,      // Non-fatal warning: transient keep-alive/polling failures, rate-limit backoff, etc.
}
```

| Member | Trigger | Description |
|---|---|---|
| `EventType.StateChanged` | Every state transition | `event.err` has a value in terminal states; `event.liveInfo` has a value on the first `State.Live` |
| `EventType.Warning` | A non-fatal problem occurs | Transient stream-setup polling / keep-alive failures, rate-limit backoff, etc.; **may be dropped** when the queue is congested, so do not use it for critical logic |

> There is no "connection" in the protocol, so these are the only two event types; there is no `Reconnecting` / `Reconnected`.

`eventTypeToString(t)` returns `'state_changed'` / `'warning'` / `'unknown'`.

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

| Field | Type | Description |
|---|---|---|
| `type` | `EventType` | Event type |
| `state` | `State` | Has a value only for `EventType.StateChanged` |
| `err` | `AvatarKitError` | Terminal reason or non-fatal warning, otherwise `undefined` |
| `liveInfo` | `LiveInfo` | **Has a value only on first entering `State.Live`**; `undefined` for other state changes |
| `taskId` | `string` | Task ID |
| `detail` | `string` | Supplementary server information or end reason (redacted) |
| `at` | `Date` | Time the event was produced |

### EventHandler

```ts
type EventHandler = (e: Event) => void;
```

Handlers execute synchronously in the SDK's event queue; **do not perform long blocking operations inside them**. Exceptions thrown synchronously in a handler are caught, but you should not rely on this behavior.

```ts
session.on(EventType.StateChanged, (e) => {
  switch (e.state) {
    case State.Live:
      if (e.liveInfo?.rtc) {
        deliverToApp(e.liveInfo.rtc); // Hosted RTC: deliver to the APP for joining the room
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

## State Machine

### State

`State` is the SDK's local session lifecycle state.

```ts
enum State {
  Connecting = 0, // Initial state after createAvatarSession succeeds; polling
  Live = 1,       // on_live, commands can be sent
  Ended = 2,      // Terminal state: normal end (including close, remote expiry/reclaim)
  Failed = 3,     // Terminal state: stream setup failed or consecutive keep-alive failures
}
```

| Member | Description | Terminal |
|---|---|---|
| `State.Connecting` | State returned by `createAvatarSession`; the server is setting up the stream and the SDK polls every 2s | No |
| `State.Live` | Live; `update` / `transition` / `resetPose` / `interrupt` / `speak` / `action` / `ask` can be called; the SDK sends keep-alives every 5s | No |
| `State.Ended` | Session ended normally: `close` succeeded, remote expiry/reclaim (keep-alive hits `ResourceNotFound`), or a direct `ended` during stream setup | Yes |
| `State.Failed` | Session ended abnormally: stream setup failed (`Describe` returns `failed`), stream-setup polling timed out (`Code.PollTimeout`), or 3 consecutive keep-alive failures other than `ResourceNotFound` in `State.Live` (`Code.KeepAliveFailed`) | Yes |

Helper functions:

| Function | Description |
|---|---|
| `stateToString(s: State): string` | Returns `'connecting'` / `'live'` / `'ended'` / `'failed'` / `'unknown'` |
| `isTerminalState(s: State): boolean` | Returns `true` when `s` is `State.Ended` or `State.Failed` |

### State Transitions

```mermaid
stateDiagram-v2
    [*] --> State.Connecting: createAvatarSession succeeds
    State.Connecting --> State.Live: Describe hits on_live (first time, event carries liveInfo)
    State.Connecting --> State.Failed: Describe hits failed / 90s polling timeout
    State.Connecting --> State.Ended: Describe hits ended (rare) / close()
    State.Live --> State.Ended: KeepAlive hits ResourceNotFound / close() succeeds
    State.Live --> State.Failed: 3 consecutive keep-alive failures other than ResourceNotFound
    State.Failed --> [*]
    State.Ended --> [*]
```

| Transition | Trigger |
|---|---|
| `[*] → Connecting` | `createAvatarSession` succeeds |
| `Connecting → Live` | `DescribeAvatarEffect` returns `Status=on_live` (first entry; the event carries `liveInfo`) |
| `Connecting → Failed` | `DescribeAvatarEffect` returns `Status=failed`; or the 90s stream-setup polling timeout (`Code.PollTimeout`) |
| `Connecting → Ended` | `DescribeAvatarEffect` returns `Status=ended` (rare: expiry before stream setup completes); or `close()` succeeds |
| `Live → Ended` | Keep-alive returns `ResourceNotFound` (task no longer exists: normal end / expiry reclaim / deleted by other means); or `close()` succeeds |
| `Live → Failed` | 3 consecutive keep-alive failures other than `ResourceNotFound` (`Code.KeepAliveFailed`) |
| `Ended` / `Failed` | Terminal; no further transitions |

> The protocol's `Status=failed` refers specifically to "stream setup failed" and only occurs during `State.Connecting`; in protocol semantics, after `State.Live` a task can only end as `ended`. However, if the SDK cannot get a definitive keep-alive response 3 times in a row during `State.Live` (non-`ResourceNotFound`), it also locally determines `State.Failed` (`Code.KeepAliveFailed`) to avoid pretending indefinitely that the session is still healthy.

### Do Not Mix Up Status, State, and ResourceStatus

| Type | Meaning | Values |
|---|---|---|
| `Status` | The **task status** delivered by the server, used by `SessionManager` return values (see [Status](#status)) | `connecting` / `on_live` / `ended` / `failed` |
| `State` | The SDK's local **session lifecycle state** | `State.Connecting` / `State.Live` / `State.Ended` / `State.Failed` |
| `ResourceStatus` | **Resource status**, used by `ResManager` return values | `Processing` / `Ready` / `Fail` / `DELETED` |

All three are case-sensitive, with different value ranges and purposes; they are deliberately not reused.

---

## Result Types

### LiveInfo

Session room-entry information. **Delivered via `Event.liveInfo` on first entering `State.Live`, and also available via `session.liveInfo` / `session.waitLive()`**.

```ts
interface LiveInfo {
  expireTime?: Date;
  rtc: RtcInfo;
}
```

| Field | Type | Description |
|---|---|---|
| `expireTime` | `Date` | Task expiry time. `undefined` when the server does not return it |
| `rtc` | `RtcInfo` | Hosted RTC room-entry information. **This protocol always uses hosted RTC, so this field always has a value** |

> This protocol has no bring-your-own RTC branch, so callers can assume `rtc` always has a value; the SDK's documentation and test assertions both guarantee this.

### RtcInfo

The APP uses `appId`, `roomId`, `userId`, and `token` to join the hosted RTC room. `tokenExpireAt` only indicates the expiry time and is not a join parameter.

```ts
interface RtcInfo {
  appId: string;
  roomId: string;
  userId: string;
  token: string;
  tokenExpireAt?: Date;
}
```

| Field | Type | Description |
|---|---|---|
| `appId` | `string` | RTC application ID (protocol field `AppId`) |
| `roomId` | `string` | Room ID (protocol field `ChannelId`) |
| `userId` | `string` | The user ID the client uses to join the room, not the user ID of the Real-Time Avatar stream |
| `token` | `string` | Join credential matching `userId` |
| `tokenExpireAt` | `Date` | Credential expiry time. The protocol field `TokenExpireAt` may be an empty string; in that case this is `undefined` |

> The SDK maps the protocol JSON field `ChannelId` to the public field `roomId`. **Do not log the RTC Token.**

---

## Session Management (SessionManager)

`SessionManager` provides 3 **read-only task information query** methods

| SDK Method | Description |
|---|---|
| `describeSession` | Query a single task's information by `taskId` |
| `describeSessionList` | Query a paginated list of task information by time range and recording switch |
| `describeVideoRecord` | Query recording file information by `taskId` |

### Status

The server task status verbatim, **case-sensitive**. `State` is the SDK's local session state machine and `ResourceStatus` is the resource status; the three are not mixed.

```ts
enum Status {
  Connecting = 'connecting', // Setting up the stream
  OnLive = 'on_live',        // Live, PLiveId has been written
  Ended = 'ended',           // Terminal: ended
  Failed = 'failed',         // Terminal: stream setup failed, never went live
}
```

| Member | Value | Description |
|---|---|---|
| `Status.Connecting` | `"connecting"` | Setting up the stream |
| `Status.OnLive` | `"on_live"` | Live |
| `Status.Ended` | `"ended"` | Terminal (corresponds to `State.Ended`) |
| `Status.Failed` | `"failed"` | Terminal (corresponds to `State.Failed`) |

`Status.Ended` / `Status.Failed` are terminal states; a direct `===` comparison with the constants is sufficient.

### SessionInfo

A single task's information and an element of `SessionListResult.list`.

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

| Field | Type | Description |
|---|---|---|
| `taskId` | `string` | The protocol's `TaskId`, an opaque identifier |
| `type` | `string` | Task type; always returned, may be an empty string (e.g. `realtime`) |
| `model` | `Model` | Model name; always returned, may be an empty string |
| `startTime` | `Date` | The protocol's `StartTime` (UNIX seconds) converted to UTC time, with second precision; `undefined` when the server does not return it |
| `status` | `Status` | Task status |
| `recording` | `boolean` | Whether recording is enabled |

### describeSession

Queries a single task's information by `taskId`; read-only and does not modify the task.

```ts
describeSession(taskId: string, signal?: AbortSignal): Promise<SessionInfo>;
```

#### Parameters

| Field | Type | Required | Description |
|---|---|---|---|
| `taskId` | `string` | Yes | The protocol's `TaskId`. Non-empty, ≤ 255 characters, only `[0-9A-Za-z\-_+/=.]` allowed |
| `signal` | `AbortSignal` | No | Controls this request |

#### Return Value and Failure Conditions

| Condition | Result |
|---|---|
| `taskId` is empty, too long, or contains illegal characters | `AvatarKitError{ code: Code.InvalidRequest }`, no request sent |
| `TaskId` does not exist or does not match the current `SdkAppId` | `AvatarKitError{ code: Code.ResourceNotFound }` (`task not found`); the protocol does not distinguish the two cases |
| Other server errors | `AvatarKitError` with `phase` set to `"describeSession"` |

On success it resolves `SessionInfo`.

```ts
import { asAvatarKitError, Code, Status } from '@tencent-rtc/avatarkit';

try {
  const info = await sessionMgr.describeSession(session.taskId);
  if (info.status === Status.Ended || info.status === Status.Failed) {
    // Task has ended
  }
} catch (err) {
  const e = asAvatarKitError(err);
  if (e?.code === Code.ResourceNotFound) {
    // Task does not exist or does not belong to the current sdkAppId
  }
  throw err;
}
```

### describeSessionList

Queries a paginated list of task information under the current `SdkAppId`.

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

#### Parameters

| Field | Type | Required | Default / Description |
|---|---|---|---|
| `startTimeFrom` | `Date` | No | Lower bound of start time (inclusive). `undefined` = do not send this side |
| `startTimeTo` | `Date` | No | Upper bound of start time (inclusive). `undefined` = do not send this side |
| `recording` | `boolean` | No | `undefined` = no filter; **`false` is still sent** |
| `offset` | `number` | No | `0`–`10000`, omitted = 0 |
| `limit` | `number` | No | `0` = server default `20`; if non-zero it must be `1`–`100` |

#### Local Validation

Rejects `AvatarKitError{ code: Code.InvalidRequest }` with no request sent when:

- Both times have values and `startTimeTo < startTimeFrom`, or the span exceeds 14 days; either provided time is earlier than 1970 (the span is not validated when only one side is provided);
- `offset` / `limit` are outside the ranges in the table above.

#### Return Value and Response Semantics

| Field | Description |
|---|---|
| `totalCount` | Total number of records satisfying the filter |
| `list` | Current page, sorted by `startTime` descending and then by `taskId` descending (sorted by the server; the SDK does not re-sort) |

- When neither time bound is sent, the server queries the **last 24 hours** by default; only data under the current `SdkAppId` is queried;
- When no data matches, a success is returned: `totalCount=0`, `list` is an empty array, and **no error** is returned;
- To determine whether there is a next page: `(opts.offset ?? 0) + res.list.length < res.totalCount`;
- On failure an `AvatarKitError` with `phase` set to `"describeSessionList"`.

```ts
const res = await sessionMgr.describeSessionList({
  startTimeFrom: new Date(Date.now() - 24 * 60 * 60 * 1000),
  startTimeTo: new Date(),
  recording: true,
  limit: 20,
});
```

### describeVideoRecord

Queries a task's recording file information by `taskId`.

```ts
describeVideoRecord(taskId: string, signal?: AbortSignal): Promise<VideoRecord>;

interface VideoRecord {
  taskId: string;
  mediaUrl: string;
  detail: string;
}
```

#### Parameters and Validation

| Field | Type | Required | Description |
|---|---|---|---|
| `taskId` | `string` | Yes | Same as `describeSession`: non-empty, ≤ 255, `[0-9A-Za-z\-_+/=.]` |
| `signal` | `AbortSignal` | No | Controls this request |

#### Return Value

| Field | Description |
|---|---|
| `taskId` | Task identifier |
| `mediaUrl` | The protocol's `MediaUrl`, the recording file address; an empty string when there is no recording file |
| `detail` | Recording file details; when there is no recording file, an explanatory text (e.g. `"record file not generated yet"`) |

**Three cases must be distinguished** (`phase` is `"describeVideoRecord"`):

| Case | Return |
|---|---|
| The task exists but has no recording file yet (not enabled or not generated) | **Success**: `mediaUrl=""` and `detail` is an explanatory text (e.g. `"record file not generated yet"`); not treated as an error |
| Task does not exist / `TaskId` does not match the current `SdkAppId` / `PLiveId` is empty (stream setup not yet complete) | `AvatarKitError{ code: Code.ResourceNotFound }`; the protocol does not distinguish the reasons |
| Recording file query failed (downstream exception) | `AvatarKitError{ code: Code.FailedOperation }`, `retry=Disposition.Backoff`; can be retried later |

```ts
const rec = await sessionMgr.describeVideoRecord(taskId);
if (rec.mediaUrl !== '') {
  // The recording file has been generated
}
```

> `SessionManager` does no caching, no automatic polling, and no result subscription; to track the state of in-process sessions, use the `Session` events and read-only properties.

---

## Resource Management (ResManager)

`ResManager` provides creation, query, and deletion of resource-library resources.

### Resource Enums and Resource

```ts
enum ResourceStatus {
  Processing = 'Processing', // Processing
  Ready = 'Ready',           // Available
  Fail = 'Fail',             // Processing failed, unavailable
  Deleted = 'DELETED',       // Deleted
}

enum ResourceRequestType {
  Voice = 'voice',   // Voice; MediaType can only be audio
  Avatar = 'avatar', // Real-Time Avatar appearance; MediaType can only be image
  File = 'file',     // Media file; image/audio/video all allowed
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

| Type | Values | Description |
|---|---|---|
| `ResourceStatus` | `Processing` / `Ready` / `Fail` / `DELETED` | Resource status verbatim, **case-sensitive**, not mixed with `Status` (task status) or `State` (session state) |
| `ResourceRequestType` | `voice` / `avatar` / `file` | Resource type |
| `ResourceMediaType` | `image` / `audio` / `video` | Media type |

### createAvatarResource

Creates a **Real-Time Avatar appearance** resource; `imageUrl` is the appearance image URL.

```ts
createAvatarResource(resourceName: string, imageUrl: string, signal?: AbortSignal): Promise<ResourceResult>;
```

```ts
const created = await resMgr.createAvatarResource(
  'my-avatar-01', // Pass "" and the server generates one
  'https://example.com/avatar.png',
);
console.log(created.status); // Processing
```

### createVoiceResource

Creates a **voice / voiceprint** resource.

```ts
createVoiceResource(resourceName: string, audioUrl: string, ttsModel: TTSModel, language: string, signal?: AbortSignal): Promise<ResourceResult>;
```

| Parameter | Type | Required | Description |
|---|---|---|---|
| `ttsModel` | `TTSModel` | Yes (zero value allowed) | `0` = qwen_omni / `1` = doubao, reusing [TTSModel](#ttsmodel) |
| `language` | `string` | Yes (empty string allowed) | Language (e.g. `zh` / `en` / `ja` / `ko`), ≤ 16 characters |

```ts
const created = await resMgr.createVoiceResource(
  'my-voice-01',
  'https://example.com/voice.wav',
  TTSModel.Doubao,
  'zh',
);

// Do not pass AiEffectVoiceParams; the server uses the default configuration
const created2 = await resMgr.createVoiceResource(
  'my-voice-02',
  'https://example.com/voice2.wav',
  TTSModel.QwenOmni,
  '',
);
```

### createFileResource

Creates a **media file** resource, which can be used to create transition video files.

```ts
createFileResource(resourceName: string, mediaUrl: string, mediaType: ResourceMediaType, signal?: AbortSignal): Promise<ResourceResult>;
```

| Parameter | Type | Required | Description |
|---|---|---|---|
| `mediaType` | `ResourceMediaType` | Yes | One of `image` / `audio` / `video`; invalid or zero value → `Code.InvalidRequest`, no request sent |


```ts
const created = await resMgr.createFileResource(
  'my-transition-01',
  'https://example.com/transition.mp4',
  ResourceMediaType.Video,
);
```

### describeResource

Queries a single resource by `ResourceName`.

```ts
describeResource(resourceName: string, signal?: AbortSignal): Promise<Resource>;
```

#### Parameters and Local Validation

| Field | Type | Required | Description |
|---|---|---|---|
| `resourceName` | `string` | Yes | Non-empty and must match `[A-Za-z0-9_-]{1,64}`; otherwise `Code.InvalidRequest`, no request sent |
| `signal` | `AbortSignal` | No | Controls this request |

#### Return Value and Failure Conditions

| Condition | Result |
|---|---|
| Resource is `Processing` / `Ready` | `Resource` |
| Resource does not exist, has been deleted, or is in status `Fail` | `AvatarKitError{ code: Code.ResourceNotFound }`; the protocol does not distinguish; for `Fail`, `message` contains a brief failure reason |
| Other server errors | `AvatarKitError` with `phase` set to `"describeResource"` |

```ts
import { asAvatarKitError, Code, ResourceStatus } from '@tencent-rtc/avatarkit';

try {
  const info = await resMgr.describeResource('my-avatar-01');
  switch (info.status) {
    case ResourceStatus.Ready:
      // Can be used in createAvatarSession / transition, etc.
      break;
    case ResourceStatus.Processing:
      // Query again later
      break;
  }
} catch (err) {
  const e = asAvatarKitError(err);
  if (e?.code === Code.ResourceNotFound) {
    // Resource does not exist / has been deleted / processing failed and is unavailable
  }
  throw err;
}
```

### describeResourceList

Queries a paginated list of resources under the current `SdkAppId`.

```ts
describeResourceList(offset?: number, limit?: number, signal?: AbortSignal): Promise<ResourceListResult>;

interface ResourceListResult {
  total: number;
  items: Resource[];
}
```

#### Parameters and Local Validation

| Parameter | Type | Required | Description |
|---|---|---|---|
| `offset` | `number` | No (0 allowed) | `0`–`5000`, `0` means the first page |
| `limit` | `number` | No (0 allowed) | `0` = server default `20`; if non-zero it must be `1`–`100` |
| `signal` | `AbortSignal` | No | Controls this request |

Out-of-range values reject `AvatarKitError{ code: Code.InvalidRequest }` with no request sent. **The protocol does not support** filtering by status/type/media type, so the method offers no such parameters.

#### Return Value and Response Semantics

| Field | Description |
|---|---|
| `total` | Total number of resources under this `SdkAppId`; **excludes `DELETED`**, includes `Processing` / `Ready` / `Fail` |
| `items` | Resources on the current page (protocol `AiEffectItems`), sorted by creation time descending, with no more than `limit` items |

- Resources with `status=Fail` are **returned normally** and counted in `total` (unlike `describeResource`, which returns `ResourceNotFound`);
- When there are no resources, a success is returned: `total=0`, `items` is an empty array, and no error is returned;
- To determine whether there is a next page: `offset + res.items.length < res.total`;
- To view resources grouped by `requestType`, filter `items` locally and keep in mind that `total` is the overall total;
- On failure an `AvatarKitError` with `phase` set to `"describeResourceList"`.

```ts
const list = await resMgr.describeResourceList(0, 20);

// Passing 0 for limit means using the server default of 20
const list2 = await resMgr.describeResourceList(0, 0);
```

### deleteResource

Deletes a resource by `ResourceName`; **idempotent**.

```ts
deleteResource(resourceName: string, signal?: AbortSignal): Promise<ResourceResult>;
```

#### Parameters and Local Validation

| Field | Type | Required | Description |
|---|---|---|---|
| `resourceName` | `string` | Yes | Non-empty and must match `[A-Za-z0-9_-]{1,64}`; otherwise `Code.InvalidRequest`, no request sent |
| `signal` | `AbortSignal` | No | Controls this request |

#### Return Value and Failure Conditions

| Condition | Result |
|---|---|
| Deletion succeeded, or an already-deleted resource was deleted again | `ResourceResult` with `status` equal to `ResourceStatus.Deleted` |
| The resource was never created under this `SdkAppId` | `AvatarKitError{ code: Code.ResourceNotFound }` |
| Other server errors | `AvatarKitError` with `phase` set to `"deleteResource"` |

After a successful deletion: the single-item query returns `ResourceNotFound`, and the list neither returns it nor counts it in `total`; the same name can be reused for creation (while deletion processing is still in progress there may be a brief name conflict; just retry later).

```ts
const del = await resMgr.deleteResource('my-avatar-01');
console.log(del.status); // DELETED
```

> **Connecting resource management to sessions**: the `resourceName` obtained by creating with the three `createXxxResource` methods and querying until `Ready` can be passed directly to `AvatarSpec.avatarResourceName`, `TTSConfig.voiceResourceName`, `TransitionOptions.avatarResourceName` / `videoResourceNames`, and `ReferenceImage.resourceName`. The SDK does not validate whether a resource is `Ready` before creating a session.

---

## Error Handling

### AvatarKitError

All SDK failures are thrown synchronously as `AvatarKitError` (which extends `Error`) or used as Promise rejection reasons. The only exception is a missing `sdkAppId` and an invalid `region` in `createClient`, which throw a plain `Error`.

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

| Field | Type | Description |
| ------------- | ----------------- | ----------------------------------------------------------------------------------- |
| `code` | `Code \| string` | Protocol error code, or an SDK-defined code with the `sdk*` prefix; when the server returns an unrecognized code, it is the raw string |
| `phase` | `string` | Failure phase, e.g. `create` / `connecting` / `modify` / `keepalive`; on the management plane: `describeSession` / `describeSessionList` / `describeVideoRecord` / `createAvatarResource` / `createVoiceResource` / `createFileResource` / `describeResource` / `describeResourceList` / `deleteResource` |
| `summary` | `string` | Error summary |
| `message` | `string` | Full formatted description, e.g. `avatarkit modify: InvalidParameter: ... task=xxx` |
| `detail` | `string` | Supplementary server information (redacted) |
| `retry` | `Disposition` | Disposition suggestion; see [Disposition](#disposition) |
| `taskId` | `string` | Related task ID |
| `reqId` | `string` | Related request ID |
| `moderationLabel` | `ModerationLabel` | Has a value only when `code=InvalidParameter` and `message` matches the `label:N` pattern; see [ModerationLabel](#moderationlabel) |
| `cause` | `unknown` | Underlying cause |
| `temporary` | `boolean` (getter) | Whether it is worth retrying, i.e. `retry !== Disposition.Fatal` |

Helper functions:

| Function | Description |
|---|---|
| `isAvatarKitError(err: unknown): err is AvatarKitError` | Type guard, equivalent to `err instanceof AvatarKitError` |
| `asAvatarKitError(err: unknown): AvatarKitError \| undefined` | Narrows to `AvatarKitError`, otherwise returns `undefined` |
| `dispositionOf(code: Code \| string): Disposition` | Looks up the fixed disposition policy for a code; unrecognized codes return `Fatal` |

```ts
import { asAvatarKitError, Disposition } from '@tencent-rtc/avatarkit';

const e = asAvatarKitError(err);
if (e) {
  console.log(`code=${e.code} phase=${e.phase} taskId=${e.taskId} retry=${e.retry} detail=${e.detail}`);
  switch (e.retry) {
    case Disposition.Fatal:    // Parameter, permission, or local validation issue; do not retry
      break;
    case Disposition.Retry:    // Retry with the original parameters
      break;
    case Disposition.Recreate: // Need to call createAvatarSession again
      break;
    case Disposition.Backoff:  // Retry after backoff
      break;
  }
}
```

### Code

```ts
enum Code { /* see the table below; values are strings */ }
```

**Protocol error codes** (returned by the server, `Response.Error.Code`):

| Enum Member | Value | Description |
| ----------------------------- | ------------------------ | ------------------------------------------------------------------------- |
| `Code.MissingParameter` | `MissingParameter` | A required field is missing (the field was not sent) |
| `Code.InvalidParameter` | `InvalidParameter` | Illegal parameter: empty string, wrong type, out-of-range value, unknown enum, conflicting fields, content that failed safety moderation, `Timestamp` too far from server time, etc. |
| `Code.InvalidAction` | `InvalidAction` | The `Action` field is missing, or the server does not recognize the Action |
| `Code.UnauthorizedOperation` | `UnauthorizedOperation` | `UserSig` validation failed |
| `Code.RequestLimitExceeded` | `RequestLimitExceeded` | Rate limit triggered (by `Action` + `SdkAppId`) |
| `Code.ResourceNotFound` | `ResourceNotFound` | Task does not exist, has ended / has been reclaimed; or `ModifyAvatarEffect` / `KeepAliveAvatarEffect` called before the task went live |
| `Code.OperationDenied` | `OperationDenied` | The resource exists but does not belong to the current caller, or the current identity is not allowed to use it |
| `Code.UnsupportedOperation` | `UnsupportedOperation` | The `Action` is registered but currently not allowed (feature switch off, or the operation is not supported). The SDK's local capability checks (`speak`/`ask`) reuse this code too |
| `Code.InternalError` | `InternalError` | Internal server error; can be retried briefly, carrying the `RequestId` |
| `Code.FailedOperation` | `FailedOperation` | A downstream dependency rejected it (e.g. rendering not ready, concurrency quota exceeded, room join failed, recording file query failed); **see `message` for the specific reason** |

**Tencent Cloud API 3.0 authentication errors** (which `SessionManager` / `ResManager` may return): e.g. `AuthFailure.SignatureFailure`, `AuthFailure.SignatureExpire`, `AuthFailure.SecretIdNotFound`, `AuthFailure.UnauthorizedOperation`. The SDK **does not rewrite** `AvatarKitError.code` and keeps the complete string as-is, with `retry` uniformly set to `Disposition.Fatal`. Troubleshooting: check whether `tencentCloudSecretId` / `tencentCloudSecretKey` are paired, whether `X-TC-Version` / `X-TC-Region` are correct, and whether the server clock deviation exceeds 5 minutes. These codes have no corresponding `Code` members, so compare `e.code` with strings.

**SDK-defined codes** (with the `sdk` prefix, determined locally so the responsible party is obvious at a glance):

| Enum Member | Value | Description |
| ------------------------ | ---------------------- | ---------------------------------------------------------------------------------------- |
| `Code.InvalidRequest` | `sdkInvalidRequest` | Local parameter validation failed; the request was not sent |
| `Code.SigGenerateFailed` | `sdkSigGenerateFailed` | Signature generation failed |
| `Code.PollTimeout` | `sdkPollTimeout` | Stream-setup polling exceeded the local fallback limit (90s); the session transitions to `State.Failed` |
| `Code.KeepAliveFailed` | `sdkKeepAliveFailed` | Consecutive keep-alive failures (3 non-`ResourceNotFound`); the session is locally determined to be unavailable and transitions to `State.Failed`; `cause` keeps the last original error (e.g. `UnauthorizedOperation`) for troubleshooting |
| `Code.NotLive` | `sdkNotLive` | The current state is not `State.Live`; the control command was rejected locally and no request was sent |

**Additional local codes in the Node.js version** (for expressing `AbortSignal` cancellation and HTTP transport failures):

| Enum Member | Value | Description |
|---|---|---|
| `Code.Timeout` | `sdkTimeout` | `AbortSignal` cancelled, or a retry/close wait timed out |
| `Code.Transport` | `sdkTransport` | Network error, request timeout, or unparseable response |
| `Code.SigSecretMissing` | `sdkSigSecretMissing` | `secretKey` not configured in `createClient` |
| `Code.SigExpireInvalid` | `sdkSigExpireInvalid` | `userSigExpireMs` out of range |

### Disposition

Error disposition suggestions. The SDK attaches a fixed disposition policy to each `Code`.

```ts
enum Disposition {
  Fatal = 'fatal',       // Should not retry: parameter or permission issue
  Retry = 'retry',       // Retry with the original parameters
  Recreate = 'recreate', // Need to call createAvatarSession again
  Backoff = 'backoff',   // Retry after backoff
}
```

The enum values are strings and can be used directly as log and metric labels. Disposition mapping for protocol error codes:

| Protocol `Code` | `Disposition` |
|---|---|
| `MissingParameter` / `InvalidParameter` / `InvalidAction` / `UnauthorizedOperation` / `OperationDenied` / `UnsupportedOperation` | `Fatal` |
| `RequestLimitExceeded` / `InternalError` | `Backoff` |
| `FailedOperation` | `Backoff` (see `message` for the specific reason; the SDK does not perform finer-grained classification) |
| `ResourceNotFound` | `Recreate` (except in the `close` scenario: handled internally as success) |

| Member | Suggested Action | Typical `code` |
|---|---|---|
| `Disposition.Fatal` | Do not retry; fix parameters or permissions | `InvalidParameter`, `OperationDenied`, `Code.InvalidRequest`, `Code.UnsupportedOperation` |
| `Disposition.Retry` | Retry with the original parameters | — |
| `Disposition.Recreate` | Call `createAvatarSession` again | `ResourceNotFound`, `Code.PollTimeout` |
| `Disposition.Backoff` | Retry after backoff | `RequestLimitExceeded`, `InternalError`, `FailedOperation` |

### ModerationLabel

Content moderation Label parsing (a convenience method, not a new protocol field). The protocol error message format is fixed as `<field name> contains prohibited content, label:<N>`; when constructing an `AvatarKitError`, the SDK tries to parse the classification code from `message` with the regex `label:(\d+)` and writes it into `moderationLabel`.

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

| Member | Value | Description |
|---|---|---|
| `ModerationLabel.Normal` | `0` | Normal |
| `ModerationLabel.Ad` | `1` | Advertisement |
| `ModerationLabel.Abuse` | `2` | Abuse |
| `ModerationLabel.Illegal` | `3` | Illegal |
| `ModerationLabel.Porn` | `4` | Pornography |
| `ModerationLabel.Terror` | `5` | Terrorism / violence |
| `ModerationLabel.Policy` | `6` | Political |
| `ModerationLabel.Unknown` | `101` | Unknown |

```ts
const e = asAvatarKitError(err);
if (e?.moderationLabel !== undefined) {
  console.log(`content rejected by moderation, label=${e.moderationLabel}`);
}
```

> **This is a "best-effort" feature that parses the server's `message` string and is not guaranteed to be stable**: if the protocol changes the error message format in the future, `moderationLabel` remains `undefined` when parsing fails and the original `message` text is unaffected — callers can always fall back to reading the raw `message`. Do not treat `moderationLabel` as a strong dependency on a protocol contract.
>
> Field-conflict types of `InvalidParameter` (e.g. `avatarResourceName` conflicting with `imageUrl`) do not contain the `label:N` pattern, so the regex does not match; moreover, most such conflicts are already intercepted by the SDK's local "exactly one" validation and never result in a request.

---

## Configuration Reference

### Region

Service deployment region.

```ts
enum Region {
  CN = 0,       // Mainland China (omitted, default)
  Overseas = 1, // Overseas
}

function regionToString(r: Region): string; // 'cn' / 'overseas' / 'unknown'
```

| Member | HTTP Endpoint |
|---|---|
| `Region.CN` (default) | `https://aieffect-cn-api.musiclibservice.com/` |
| `Region.Overseas` | `https://aieffect-trtc-api.musiclibservice.com/` |

`ClientOptions.region` is **optional, with omission meaning `Region.CN`**: leaving it unset is equivalent to setting `Region.CN` explicitly. Passing any value other than the two members above (e.g. `9 as Region`) makes `createClient` throw. This protocol only has HTTP endpoints.

### Tencent Cloud API 3.0 Fixed Values (Not Configurable)

| Item | Fixed Value |
|---|---|
| Request domain | `trtc.tencentcloudapi.com` |
| Request protocol | `https` |
| `X-TC-Version` | `2019-07-22` |
| `X-TC-Region` | `ap-shanghai` (`Region.CN`) / `ap-singapore` (`Region.Overseas`) |
| Signing algorithm | `TC3-HMAC-SHA256` |
| `SignedHeaders` | `content-type;host;x-tc-action` |
| `Service` (for signing) | `trtc` |

### Default Values and Fixed Values

| Item | Value | Description |
|---|---|---|
| `userSigExpireMs` default | `86400000` (24h) | Upper limit `30d` |
| `requestTimeoutMs` default | `10000` (10s) | Timeout for a single HTTP request; a single supervisor call reuses this value too |
| `userId` default placeholder | `__avatar_sign_user__` | Filled in when `SessionOptions.userId` is left empty; used only as the signing identifier |
| Stream-setup polling interval | `2s` | `DescribeAvatarEffect` is called during `State.Connecting` |
| Keep-alive interval | `5s` | `KeepAliveAvatarEffect` is called during `State.Live` |
| Stream-setup polling timeout limit | `90s` | If `connecting` does not change within this duration → locally determined `Code.PollTimeout`, terminating as `State.Failed` |
| Consecutive keep-alive failure escalation threshold | `3` times | Three consecutive failures of the same kind other than `ResourceNotFound` → locally determined `Code.KeepAliveFailed`, terminating as `State.Failed` |
| `persona` limit | `5000` UTF-8 characters | Shared by creation and `update` |
| `welcomeMessage` limit | `200` UTF-8 characters | Validated at creation |
| Text command limit | `1000` UTF-8 characters | `speak` / `action` / `ask` |
| Number of reference images | `1~3` images | `UpdateOptions.referenceImages` |
| `imageId` length | `1~64` characters | Must be unique within a single call |
| `description` limit | `1000` UTF-8 characters | `ReferenceImage.description` |
| Number of transition video resource names | `0~5` | `TransitionOptions.videoResourceNames` |
| `SessionListOptions.limit` default | `20` | Zero value means the field is not sent; non-zero values must be `1~100` |
| `SessionListOptions.offset` limit | `10000` | Omitted is 0 |
| `SessionListOptions` time span limit | `14` days | Validated when both time bounds have values |
| `describeResourceList` `limit` default | `20` | Passing `0` means the field is not sent; non-zero values must be `1~100` |
| `describeResourceList` `offset` limit | `5000` | `0` means the first page |
| `ResourceName` rule | `[A-Za-z0-9_-]{1,64}` | When left empty, the server generates a 16-character base36 random string |
| Event queue depth | `256` | Terminal state events are never dropped; `EventType.Warning` may be dropped under congestion |

### Non-Configurable Items

The following behaviors run at SDK fixed values and are **not open to configuration** — they are direct mappings of protocol-recommended values or internal fault-tolerance strategies, and exposing them would only increase the surface for misuse:

| Item | Fixed Value | Description |
|---|---|---|
| Stream-setup polling interval | 2s | Protocol-recommended value |
| Keep-alive interval | 5s | Protocol-recommended value; sent only during `State.Live` |
| Stream-setup polling timeout limit | 90s | SDK-side protective fallback to prevent the polling timer from spinning indefinitely |
| Consecutive keep-alive failure escalation threshold | 3 times | A retry window of about 15 seconds; `ResourceNotFound` does not wait and terminates immediately as `State.Ended` |

### Retry and Idempotency Strategy

The twelve Actions (5 for the session control plane, 3 for task information queries, 4 for resource management) have different retry semantics, so a single uniform rule cannot be applied:

| Action / Method | Default Retry | Reason |
|---|---|---|
| `CreateAvatarEffect` (`createAvatarSession`) | **No retry** (can be explicitly enabled via `ClientOptions.createRetryMaxAttempts`, reusing the same `requestId`) | Creation starts a billable task; blind retries create duplicate tasks |
| `DescribeAvatarEffect` | The supervisor silently retries network errors internally (retrying naturally on the next tick) | Read-only, no side effects |
| `KeepAliveAvatarEffect` | Same as above; failures count toward the consecutive failure counter | Wait for the next 5s tick instead of an immediate retry within the same tick |
| `resetPose` / `interrupt` / `update` | The caller may safely retry (the SDK has no built-in automatic retry) | Idempotent: "set to a certain state" rather than "trigger a one-shot action" |
| `transition` | **Automatic retry is discouraged**; callers should judge for themselves before retrying | The transition video is a one-shot visible effect; retries play it repeatedly |
| `speak` / `action` / `ask` | **Automatic retry is forbidden**; callers must judge for themselves before retrying | A retry means repeating the speech / action / Q&A |
| `DeleteAvatarEffect` (`close`) | The caller may safely retry | Idempotent; `close` already treats `ResourceNotFound` as success internally |
| `DescribeAiEffectTaskInfo` / `DescribeAiEffectTaskInfoList` / `DescribeAiEffectTaskRecord` | Read-only and idempotent; the SDK has no built-in automatic retry; callers may retry `InternalError` / `FailedOperation` / network errors | No side effects; list/query retries reuse the same pagination and filter parameters; retrying `ResourceNotFound` is pointless |
| `CreateAiEffectResource` (`createAvatarResource` / `createVoiceResource` / `createFileResource`) | No retry | Has side effects; after a timeout, confirm with `describeResource` / `describeResourceList` before retrying, or reuse the same `resourceName` (a name conflict returns `InvalidParameter` and does not create a duplicate resource) |
| `DescribeAiEffectResource` / `DescribeAiEffectResourceList` | Read-only and idempotent; the SDK has no built-in automatic retry | No side effects; the SDK does not provide `waitReady`, so the polling cadence is up to the caller |
| `DeleteAiEffectResource` (`deleteResource`) | The caller may safely retry | Idempotent; repeated deletion still returns `DELETED` |

---

## Constraints and Limitations

### Concurrency and the Event Loop

| Resource | Description |
|---|---|
| `Client` | Stateless; can be shared across any number of concurrent requests |
| `SessionManager` / `ResManager` | No mutable state of their own; methods can be called concurrently without locking; they start no background timers and cache no results |
| `Session` | `state` / `liveInfo` / `taskId` are read-only, send no HTTP, and do not block; control command methods can be called concurrently, but multiple calls for the same `taskId` are processed serially by the server in receive order, so the client should not rely on the execution order of concurrent requests |
| `close` | Concurrent calls wait for the in-progress close and do not send `DeleteAvatarEffect` twice; if this call's `signal` ends first, it rejects early |
| `on` registration | Can be concurrent with event delivery; recommended immediately after `createAvatarSession` returns |
| Handler execution | Executes **synchronously and serially** in the SDK's event queue; multiple handlers are never concurrent, and long synchronous computation blocks the entire event loop, so make time-consuming operations asynchronous |
| Process exit | All SDK internal timers are `unref()`ed and do not by themselves keep the process alive; call `close()` before exiting to stop sessions and keep-alives |

### Timers and Blocking

| Item | Description |
|---|---|
| Background timers | Each `Session` has only one long-running background timer chain (the supervisor), responsible for stream-setup polling and keep-alive; `close` stops it. `SessionManager` / `ResManager` start no timers |
| Event dispatch | An independent serial event queue invokes handlers in sequence; long blocking delays subsequent event delivery |
| `close` | Waits for `DeleteAvatarEffect` to complete (bounded by `signal` and `requestTimeoutMs`); `signal` can be used to shorten the wait |
| Read-only properties | `state` / `liveInfo` / `taskId` are local reads, send no HTTP, and do not block |

### Security Notes

- **Secrets and signatures**: the session control plane uses `secretKey` to sign `UserSig`, and the management plane uses `tencentCloudSecretId` / `tencentCloudSecretKey` to generate TC3 signatures; both `SecretKey`s are secrets that must be safeguarded. **Do not print `ClientOptions` directly** (use `describeClientOptions`); `UserSig` / `Authorization` always print as `[redacted]` or are not logged, and are never written to logs, metrics, or error messages. Do not write secrets, `UserSig`, or the RTC `token` to logs yourself.
- **Caller authentication**: your backend must complete its own user authentication before calling `createAvatarSession` and confirm that the user is allowed to use the requested identity and resources; the SDK is only responsible for "signing with the key".
- **ImageUrl and SSRF**: if `AvatarSpec.imageUrl` / `TransitionOptions.imageUrl` / `ReferenceImage.imageUrl` come from user input, validate that the source is trustworthy to prevent them from being used to access internal network addresses. The three `ResManager` creation methods already reject literal private/loopback/reserved IP hosts locally, but session-side `ImageUrl` is fetched by the server, so the caller must still check it.
- **Prefer `ResourceName`**: `imageUrl` triggers **synchronous content moderation** on the server, with noticeably higher latency, and moderation being unavailable or failing may directly cause the request/task to fail; `ResourceName` requires creating the resource in the resource library in advance (status `Ready`), has lower activation latency, and is the protocol's recommended default path. The SDK does not forcibly block `imageUrl`; the trade-off is left to the caller.

---
