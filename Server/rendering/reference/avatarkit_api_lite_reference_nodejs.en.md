# AvatarKit Node.js SDK API Reference

> This document is intended for **backend developers integrating `@tencent-rtc/avatarkit`**, and provides a complete list of its exported types, functions, and methods.

## Table of Contents

- [Overview](#overview)
- [Quick Start](#quick-start)
- [Client](#client)
- [Creating a Session](#creating-a-session)
- [Session Methods](#session-methods)
- [Events and States](#events-and-states)
- [Result Types](#result-types)
- [Resource Management (ResManager)](#resource-management-resmanager)
- [Error Handling](#error-handling)
- [Other Exports](#other-exports)
- [Constraints and Limitations](#constraints-and-limitations)

---

## Overview

AvatarKit is a Node.js / TypeScript SDK for backend developers, wrapping the "Real-Time Avatar component" protocol. The protocol itself consists of two phases:

1. **HTTP**: create a task and obtain the `taskId` and a WebSocket session ticket;
2. **WebSocket**: establish a long-lived connection to exchange signaling messages and send upstream PCM audio. The avatar's generated audio and video are delivered through RTC.

The SDK provides two explicit calls that correspond to these phases:

| Step | API | What it produces | 
| ------ | ---------------------------------------- | ---------------------------- |
| ① Create a task | `await client.createAvatarSession(opts)` | A **session task** (server-side `connecting`) |
| ② Start the session | `await session.start()` | A **long-lived WebSocket connection** | 

> Note: `start` must be called within 30 seconds after the task is created; otherwise the session is closed automatically.

Four roles are involved:

| Role | Description |
| ------------------- | ----------------------------------------------------------------------------------- |
| **APP client** | The end-user-side application. **Subscribes to and plays** the Real-Time Avatar audio and video stream via RTC |
| **Your backend + AvatarKit SDK** | Your server, with this SDK integrated. Creates tasks, establishes the WebSocket connection, sends upstream audio and control commands, and hands the room-entry information to the APP client |
| **Avatar backend service** | The Real-Time Avatar rendering service. Receives the SDK's HTTP / WebSocket requests, drives the Real-Time Avatar to generate audio and video, and **pushes the stream to the RTC room** |
| **RTC** | The real-time audio/video channel. Carries the downstream transmission of the Real-Time Avatar picture and voice. Split into **hosted RTC** (the room is assigned by the Avatar service) and **bring-your-own RTC** (you supply the room information) |

#### Core Flow

- **Control plane** (your backend ⇄ Avatar backend service): HTTP task creation + long-lived WebSocket connection, wrapped by the AvatarKit SDK.
- **Media plane** (Avatar backend service → RTC → APP client): Real-Time Avatar audio and video never passes through your backend; the Avatar service pushes it directly to RTC and the APP client subscribes via the RTC SDK.
- **RTC join details**: For hosted RTC, your backend passes the client's own join credentials from `liveInfo.rtc`. For bring-your-own RTC, the client joins with its own credentials; `SessionOptions.rtc` configures the avatar publisher, not the client's identity.
- **Management plane** (your backend ⇄ Tencent Cloud API 3.0): `client.getResManager()` returns `ResManager`, which provides creation, query, and deletion of resource-library resources (Real-Time Avatar appearances / voices / media files); see [Resource Management (ResManager)](#resource-management-resmanager). This facade uses different authentication and a different domain from session creation, and requires an extra set of Tencent Cloud API keys.
- **Resource references**: `AvatarSpec.resourceName` is an avatar resource name in the resource library; create it with `ResManager.createAvatarResource`, query it until `Ready`, then pass it in.

#### Sequence Diagram

```mermaid
sequenceDiagram
    autonumber
    participant APP as APP Client
    participant BE as Backend (AvatarKit SDK)
    participant AV as Avatar Backend Service
    participant RTC as RTC

    BE->>AV: HTTP createAvatarSession(avatar / resolution / rtc?)
    AV-->>BE: taskId + WebSocket session ticket (State.Idle)
    Note over BE,AV: start must be called within 30s, otherwise the task closes automatically

    BE->>AV: session.start (WebSocket handshake + initialization)
    AV-->>BE: Initialization ack (State.Live)
    Note over BE: EventType.StateChanged carries liveInfo<br/>Hosted RTC: contains HostedRtcInfo<br/>Bring-your-own RTC: rtc is undefined

    alt Hosted RTC
        BE->>APP: Send client join credentials (appId / roomId / userId / token)
        APP->>RTC: Join with the hosted credentials and subscribe to the avatar stream
    else Bring-your-own RTC
        APP->>RTC: Join with own credentials and subscribe to the avatar stream under rtc.userId
    end
    AV->>RTC: Push Real-Time Avatar audio/video stream to the room
    RTC-->>APP: Play Real-Time Avatar picture and voice

    loop During the session
        BE->>AV: sendAudio (24kHz / mono / s16le PCM)
        BE->>AV: action / interrupt / resetPose (as needed)
        AV->>RTC: Stream the audio and video generated by the avatar
        RTC-->>APP: Downstream playback
    end

    BE->>AV: session.close sends Delete (when connected)
    AV-->>BE: DeleteAck (deletion accepted)
    Note over BE,AV: The SDK waits for WebSocket closure or finishes locally. DeleteAck does not mean the stream has stopped
```

#### Hosted RTC vs. Bring-Your-Own RTC

| Item | Hosted RTC | Bring-your-own RTC |
| ----------- | -------------------------------------- | -------------------------------------------- |
| Who creates the room | Assigned by the Avatar backend service | You specify `roomId` / `userId`, and the Real-Time Avatar joins your room |
| Source of room-entry info | `liveInfo.rtc` in `EventType.StateChanged` | You already hold it; `liveInfo.rtc` is `undefined` |
| How the client app joins | Uses `appId`, `roomId`, `userId`, and `token` from `HostedRtcInfo` | Uses its own RTC credentials and subscribes to the avatar stream published under `rtc.userId` |

### Installation and Import

**Option 1: Install from a local tgz package ([download](https://mediacloud-76607.gzc.vod.tencent-cloud.com/cloudeffect/download/TCloudAvatar/latest/tcloud-avatarkit-lite-nodejs-latest.tgz))**

```bash

# Install using a local path
npm install /path/to/tcloud-avatarkit-lite-nodejs-<version>.tgz

# Or install using a URL (when the package is hosted on an internal artifact repository / file service)
npm install https://mediacloud-76607.gzc.vod.tencent-cloud.com/cloudeffect/download/TCloudAvatar/latest/tcloud-avatarkit-lite-nodejs-latest.tgz
```

- After installation, `package.json`'s `dependencies` records it as a `file:` path or a URL, and the runtime dependencies `ws` and `tls-sig-api-v2` are installed automatically (a working npm registry is required).
- To upgrade, run `npm install <new-package-path>` again with the new version of the tgz.
- The same applies to pnpm / yarn: `pnpm add /path/to/xxx.tgz`, `yarn add file:/path/to/xxx.tgz`.

**Option 2 (not supported yet): Install from the npm registry**

```bash
npm install @tencent-rtc/avatarkit
```

Importing works exactly the same as with an npm installation:

```ts
// TypeScript / ESM style
import {
  createClient, Region, EventType, State, AvatarKitError, Code,
  ResourceStatus, ResourceMediaType, TTSModel,
} from '@tencent-rtc/avatarkit';

// CommonJS
const { createClient, Region, EventType, State } = require('@tencent-rtc/avatarkit');
```

The build output is CommonJS (`dist/index.js`) and ships type declarations (`dist/index.d.ts`), so TypeScript projects do not need an additional type package.

### Dependencies and Runtime Environment

| Item | Description |
| ------- | --------------------------------------------------- |
| Node.js | 18.0.0 or later (requires native `AbortController` / `AbortSignal`) |
| Runtime dependencies | `ws` (WebSocket), `tls-sig-api-v2` (Tencent Cloud's official UserSig signing implementation); `ResManager`'s `TC3-HMAC-SHA256` signing uses only Node's built-in `crypto` / `https`, with no official Tencent Cloud SDK |
| Native modules | Not required |
| Audio encoding | Not provided. The SDK accepts raw PCM bytes (`Uint8Array` / `Buffer`) only |

### General Conventions

| Convention | Description |
| ----- | -------------------------------------------------------------------- |
| Async | Except for `createClient`, `getResManager`, and `on`, all methods return a `Promise` |
| Failures | Uniformly thrown / rejected as `AvatarKitError`; see [Error Handling](#error-handling) |
| Cancellation and timeouts | Methods optionally accept an `AbortSignal` (such as `AbortSignal.timeout(ms)`) to cancel a wait or tighten a timeout; the six `ResManager` methods support it too |
| Duration units | All duration configurations are in **milliseconds** (`userSigExpireMs`, `requestTimeoutMs`, `createRetryBackoffMs`) |
| Time types | Points in time are `Date`; `undefined` when there is no value |

---

## Quick Start

```ts
import { createClient, EventType, Region, State } from '@tencent-rtc/avatarkit';

async function main() {
  // ① Startup: configure one application (sdkAppId + that application's SDK secret key); config errors are thrown synchronously here
  const client = createClient({
    region: Region.CN, // Overseas deployments must explicitly set Region.Overseas
    sdkAppId: 1400000000,
    secretKey: process.env.TRTC_SDK_SECRET_KEY!,

    // The following two fields are obtained from the Tencent Cloud console and are only used by getResManager (Tencent Cloud API 3.0).
    // Both can be omitted when getResManager is not called; this example still works.
    tencentCloudSecretId: process.env.TENCENTCLOUD_SECRET_ID,
    tencentCloudSecretKey: process.env.TENCENTCLOUD_SECRET_KEY,
  });

  // ② Create a task: returns a Session in State.Idle
  const session = await client.createAvatarSession({
    avatar: { persona: 'You are a Real-Time Avatar assistant', imageUrl: 'https://example.com/avatar.png' }, // Choose exactly one of resourceName and imageUrl
  });

  // ③ Register events: must be done before start(), otherwise the first state transition and room-entry info are missed
  session.on(EventType.StateChanged, (e) => {
    if (e.state === State.Live && e.liveInfo?.rtc) {
      deliverToApp(e.liveInfo.rtc); // Hosted RTC: deliver room-entry info to the APP
    }
    if (e.state === State.Ended || e.state === State.Failed) {
      console.log('session ended:', e.err?.message);
    }
  });

  try {
    // ④ Start the session: establish the WebSocket connection and complete initialization
    await session.start();

    // ⑤ Interaction
    await session.sendAudio(pcmChunk); // Upstream raw PCM (24kHz / mono / s16le)
    await session.action('wave');      // Make the Real-Time Avatar perform an action
  } finally {
    // ⑥ End the session (idempotent, safe to call in any state)
    await session.close();
  }
}
```

---

## Client

### createClient

Creates an SDK client. **This is the only place where a configuration error throws an exception**; missing configuration surfaces at startup. `Client` is stateless, can be shared across multiple concurrent requests, and can be reused over the long term; one `Client` corresponds to one TRTC application (one `sdkAppId` + one secret key); if you use `ResManager`, configure a separate set of Tencent Cloud API keys as well.

```ts
function createClient(opts: ClientOptions): Client;
// Equivalent to
Client.create(opts: ClientOptions): Client;
```

#### Failure Conditions

| Condition | Throws |
| ---------------------------------------------------- | ----------------------------------------------- |
| `sdkAppId` missing or `0` | A plain `Error` |
| `secretKey` missing or an empty string | `AvatarKitError{ code: Code.SigSecretMissing }` |
| `userSigExpireMs` less than `0` or greater than 30 days (`2592000000`) | `AvatarKitError{ code: Code.SigExpireInvalid }` |
| `region` is an unknown enum value (neither `Region.CN` nor `Region.Overseas`) | A plain `Error` |
| `requestTimeoutMs` less than `0` | Does not throw; uses the default value and logs via `logger.warn` |

```ts
const client = createClient({
  sdkAppId: Number(process.env.TRTC_SDK_APP_ID),
  secretKey: process.env.TRTC_SDK_SECRET_KEY!,
}); // Omitting region defaults to Region.CN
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

  // The following two fields are only used by getResManager (Tencent Cloud API 3.0).
  // They can be omitted when getResManager is not called.
  tencentCloudSecretId?: string;
  tencentCloudSecretKey?: string;

  createRetryMaxAttempts?: number;
  createRetryBackoffMs?: number[];
  logger?: Logger;
}
```

The parameter of `createClient`. **Except for `sdkAppId` and `secretKey`, an omitted field means "use the default"**; omitting `tencentCloudSecretId` / `tencentCloudSecretKey` means "the Tencent Cloud API 3.0 management plane is not enabled".

| Field | Type | Required | Description |
| ------------------------ | ------------- | ---- | ------------------------------------------------------------------------------ |
| `region` | `Region` | No | Service deployment region, defaults to `Region.CN`; overseas deployments must set `Region.Overseas`; see [Region](#region) |
| `sdkAppId` | `number` | Yes | TRTC application ID |
| `secretKey` | `string` | Yes | The SDK secret key of that application (console: "Application Management → Application Information → Application Overview → SDK Secret Key") |
| `userSigExpireMs` | `number` | No | Signature validity period in milliseconds. Defaults to `86400000` (24h), upper limit 30 days; valid values are at least `1000` (signing uses seconds) |
| `requestTimeoutMs` | `number` | No | Timeout for a single HTTP request in milliseconds. Defaults to `15000`; shared by session creation and `ResManager` |
| `httpAgent` | `https.Agent` | No | Overrides the SDK's keep-alive agent, **used for HTTPS task creation and `ResManager`'s cloud API requests**. WebSocket connections do not use this agent |
| `tencentCloudSecretId` | `string` | Conditionally required | Tencent Cloud API key `SecretId`, used as the `Credential` in `TC3-HMAC-SHA256` signing. **Required when using `ResManager`**; not validated by `createClient` |
| `tencentCloudSecretKey` | `string` | Conditionally required | Tencent Cloud API key `SecretKey`, the TC3 signing key. **It is not the same credential as `secretKey` and cannot replace it**; required when using `ResManager`; not validated by `createClient` |
| `createRetryMaxAttempts` | `number` | No | Total number of attempts for the HTTP creation phase of `createAvatarSession`. Omitted, `0`, or `1` means no retry |
| `createRetryBackoffMs` | `number[]` | No | Wait duration in milliseconds before each retry; the last value is reused once exhausted; empty means immediate retry |
| `logger` | `Logger` | No | Structured logger; see [Logger](#logger). Defaults to `console`, with `debug` level silenced |

#### region

> **Overseas integrators must set `Region.Overseas` explicitly**. If you forget, the SDK silently uses the mainland China domain; the symptom is "starts but cannot connect" or authentication failure, and `createClient` will not report an error.

#### secretKey

> **This is the only secret on the session side that you need to safeguard**. The key is used to sign `UserSig` (HTTP and WebSocket authentication) and the room-entry `Token` in bring-your-own RTC scenarios. The SDK never writes it to logs or error messages.  
> **Do not print the `ClientOptions` object directly** (`console.log` / `JSON.stringify` output the key verbatim). When you need to describe the configuration, use `describeClientOptions(opts)`, which outputs `secretKey` and `tencentCloudSecretKey` as `[redacted]`.
>
> If you also use `ResManager`, you must **separately** configure the Tencent Cloud API keys `tencentCloudSecretId` / `tencentCloudSecretKey`; see below. The two credential sets cannot replace each other.

#### userSigExpireMs

> The longer the signature validity period, the longer the window in which an intercepted signature can be exploited. A short validity period is better practice. Signature expiry **does not affect** already established sessions; reconnection works as usual too.

#### tencentCloudSecretId / tencentCloudSecretKey

**Needed only when using `ResManager`**. `ResManager` calls the Tencent Cloud API 3.0; `tencentCloudSecretId` / `tencentCloudSecretKey` are the cloud API keys used for `TC3-HMAC-SHA256` signing. **The request body does not need the caller's account ID `AppId`**; account ownership is verified by the signing credential and the server, and `SdkAppId` is filled in automatically from `sdkAppId`.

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
| `getResManager` validation | Both must be present (both non-empty strings); if either is missing, `AvatarKitError{ code: Code.InvalidRequest }` is thrown and no request is sent |
| Relationship with `region` | The domain is fixed at `https://trtc.tencentcloudapi.com/`; `X-TC-Region` varies with `region`: `Region.CN` (default) uses `ap-shanghai`, `Region.Overseas` uses `ap-singapore` |
| Redaction | `tencentCloudSecretKey` is redacted just like `secretKey`; `tencentCloudSecretId` is not a secret but is not actively printed in logs either |

> **Server clock**: a deviation of more than 5 minutes between `X-TC-Timestamp` and the server time results in `AuthFailure.SignatureExpire`.

#### httpAgent

Can be used to inject a custom agent, a proxy, or test-environment domain rewriting. **The session control plane and the cloud API 3.0 management plane share this agent and `requestTimeoutMs`**, but use different request domains; WebSocket connections do not use this agent.

#### createRetryMaxAttempts / createRetryBackoffMs

Configures retries for the HTTP creation phase of `createAvatarSession`. **No retry by default**. The six `ResManager` methods are not affected by these two fields; see [Resource Management (ResManager)](#resource-management-resmanager).

```ts
const client = createClient({
  region: Region.CN,
  sdkAppId: Number(process.env.TRTC_SDK_APP_ID),
  secretKey: process.env.TRTC_SDK_SECRET_KEY!,
  createRetryMaxAttempts: 3,
  createRetryBackoffMs: [0, 500, 1000],
});
```

**Retries happen only for the following error codes**: `RequestLimitExceeded`, `InternalError`, and the same `requestId` (idempotency key) is reused throughout. All other error codes are never retried. If `signal` is canceled during a retry wait, `Code.Timeout` is thrown.

#### Logger

```ts
interface Logger {
  debug(msg: string, meta?: Record<string, unknown>): void;
  info(msg: string, meta?: Record<string, unknown>): void;
  warn(msg: string, meta?: Record<string, unknown>): void;
  error(msg: string, meta?: Record<string, unknown>): void;
}
```

Can be adapted directly to logging libraries such as pino / winston. The SDK guarantees that secret keys, `UserSig`, `Authorization`, session tickets, and full connection URLs do not appear in logs.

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

Obtains the **resource management** facade. At the same level as `createAvatarSession`, stateless, reusable over the long term, shareable across concurrent requests; it starts no background timers and caches no results.

```ts
class Client {
  getResManager(): ResManager;
}
```

When credentials are missing, a synchronous `AvatarKitError{ code: Code.InvalidRequest }` is thrown (either `tencentCloudSecretId` or `tencentCloudSecretKey` is missing) and no request is sent. See [Resource Management (ResManager)](#resource-management-resmanager).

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

## Creating a Session

### createAvatarSession

Creates a Real-Time Avatar task (HTTP phase) and returns a `Session` in `State.Idle`. **`start()` must then be called**. Before creating a task on behalf of a client app, authenticate the caller and verify that they are authorized to use the requested identity and resources.

```ts
class Client {
  createAvatarSession(opts: SessionOptions, signal?: AbortSignal): Promise<Session>;
}
```

#### Parameters

| Field | Type | Required | Description |
| -------- | ---------------- | ---- | ---------------------------------------------- |
| `opts` | `SessionOptions` | Yes | Business parameters; see below |
| `signal` | `AbortSignal` | No | Cancels this HTTP request (including retry waits). A single request is also bounded by `requestTimeoutMs` |

#### Return Value

`Promise<Session>`: state is `State.Idle`; the task is created but no WebSocket connection has been established.

#### Failure Conditions

All failures throw `AvatarKitError` with `phase` `"create"`:

| Condition | `code` |
| -------------------------------------------------- | -------------------------------------------- |
| `userId` is empty | `Code.MissingParameter`; no request sent |
| `avatar.persona` is empty | `Code.MissingParameter`; no request sent |
| Both or neither of `avatar.resourceName` and `avatar.imageUrl` are provided | `Code.InvalidRequest`; no request sent |
| `resolution` is not `''` / `'720p'` / `'1080p'` / `'2k'` | `Code.InvalidRequest`; no request sent |
| `moderation` is not `''` / `'strict'` / `'disabled'` | `Code.InvalidRequest`; no request sent |
| `rtc` is set but `roomId` or `userId` is empty | `Code.InvalidRequest`; no request sent |
| Signature generation fails | `Code.SigGenerateFailed` |
| Network error / request timeout / `signal` canceled | `Code.Transport` |
| Server returns a business error (HTTP is still 200) | The server error code (e.g. `InvalidParameter`) |
| Server rejects the signature | `Code.AuthRejected`; not retryable, rebuild `Client` with a new key |
| Server returns task status `failed` | `Code.OperationFailed` |
| Response is non-200 or cannot be parsed | `Code.InternalError` (401/403 classified as `AuthRejected`) |

```ts
import { AvatarKitError, Code, Moderation, Resolution } from '@tencent-rtc/avatarkit';

let session;
try {
  session = await client.createAvatarSession({
    userId: 'user_001',
    avatar: { persona: 'You are a Real-Time Avatar assistant', resourceName: 'my-avatar-01' },
    resolution: Resolution.P720,
    moderation: Moderation.Strict,
  });
} catch (err) {
  if (err instanceof AvatarKitError && err.code === Code.AuthRejected) {
    // Incorrect secret key: rebuild Client with a new key; retrying is pointless
  }
  throw err;
}
```

> **HTTP always returns 200**: success or failure is determined solely by the `Error` field in the response body. The SDK already unwraps it, so a rejected Promise means failure.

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

| Field | Type | Required | Description |
| ------------ | ------------ | ---- | ------------------------------------------------- |
| `userId` | `string` | Yes | Business-side user identifier, non-empty. Used to sign `UserSig`; **do not confuse it with `rtc.userId`** |
| `avatar` | `AvatarSpec` | Yes | Real-Time Avatar appearance and persona; see [AvatarSpec](#avatarspec) |
| `resolution` | `Resolution` | No | Output resolution. When omitted, the server handles it as `720p` |
| `moderation` | `Moderation` | No | Content moderation mode. When omitted, the server default policy applies |
| `rtc` | `RtcInfo` | No | Room-entry information for bring-your-own RTC. Omitted (`undefined`) means hosted RTC |
| `requestId` | `string` | No | Idempotency identifier. Auto-generated when omitted; the same one is reused on retries |

### AvatarSpec

```ts
interface AvatarSpec {
  persona: string;
  resourceName?: string;
  imageUrl?: string;
}
```

| Field | Type | Required | Description |
| ------------ | -------- | ---- | -------------------------------- |
| `persona` | `string` | Yes | Persona prompt, non-empty; a 5000-character limit is recommended |
| `resourceName` | `string` | Conditionally required | Avatar resource name in the resource library; only avatar-type resources are supported. **Choose exactly one** of this and `imageUrl` |
| `imageUrl` | `string` | Conditionally required | Custom appearance image URL. **Choose exactly one** of this and `resourceName` |

```ts
// Use a resource-library appearance
{ persona: 'You are a Real-Time Avatar assistant', resourceName: 'my-avatar-01' }

// Use a custom image
{ persona: 'You are a Real-Time Avatar assistant', imageUrl: 'https://example.com/avatar.png' }
```

> `resourceName` can be created with [ResManager](#resource-management-resmanager)'s `createAvatarResource`; query it until `ResourceStatus.Ready`, then pass its `resourceName` here. The SDK only performs the local "choose exactly one of `imageUrl`" validation and does not validate the resource name format or status; the server passes through the error codes below (`phase` is `"create"`):
>
> | Case | Server `code` |
> | --- | --- |
> | Invalid resource name format or mismatched resource type | `Code.InvalidParameter` |
> | Resource does not exist | `Code.ResourceNotFound` |
> | Resource is not `Ready` | `FailedOperation` (no corresponding `Code` member; compare `e.code` with the string) |
> | Resource ownership mismatch (a private resource does not belong to the current application and user, or a public resource does not belong to the current application) | `Code.OperationDenied` |

### Resolution

Output resolution. All values are lowercase.

```ts
enum Resolution {
  Default = '',  // Omit this field; the server handles it as 720p
  P720 = '720p',
  P1080 = '1080p',
  K2 = '2k',
}
```

### Moderation

Content moderation mode.

```ts
enum Moderation {
  Default = '',          // Server default policy
  Strict = 'strict',     // Strict moderation
  Disabled = 'disabled', // Moderation disabled
}
```

### RtcInfo

Input for bring-your-own RTC: specify the room ID and the avatar's publishing identity.

```ts
interface RtcInfo {
  roomId: string;
  userId: string;
}
```

| Field | Type | Required | Description |
| -------- | -------- | ---- | --------------------------- |
| `roomId` | `string` | Yes | Room ID shared by the avatar publisher and the client app |
| `userId` | `string` | Yes | Publishing identity of the avatar stream that the client app subscribes to |

The SDK takes `AppId` from `ClientOptions.sdkAppId` and signs `Token` for the avatar publisher using `rtc.userId`. This token is not the client app's join credential.

```ts
const session = await client.createAvatarSession({
  userId: 'user_001',
  avatar: { persona: 'You are a Real-Time Avatar assistant', resourceName: 'my-avatar-01' },
  rtc: { roomId: 'room_8888', userId: 'avatar_stream' },
});
```

> **Do not confuse the two `userId`s**: `SessionOptions.userId` is **your backend's identity**, used for HTTP and WebSocket authentication; `rtc.userId` is the **Real-Time Avatar video stream identity**, used for the room-entry Token. The SDK signs each of the two separately.
>
> With bring-your-own RTC, `liveInfo.rtc` is `undefined`. Provide the client app with its own join credentials and use `rtc.userId` only to identify the avatar stream it subscribes to.

---

## Session Methods

`Session` represents one Real-Time Avatar session: the "task" in the protocol plus the state machine of one WebSocket connection. It can only be constructed by `client.createAvatarSession()` (`State.Idle`) and started by `start()` (`State.Live`). There are no read APIs such as `getState()` / `taskId`; state, `taskId`, and `connId` are delivered only through events.

| Method | Available states | Meaning of resolve |
| ----------------------------------------------------------- | ------ | ------------------------------------- |
| `start(signal?: AbortSignal): Promise<void>` | `Idle`, `Live` | Session is live; when already live, no new connection is opened |
| `sendAudio(p: Uint8Array): Promise<void>` | `Live` | All audio has been written to the send queue |
| `action(text: string, signal?: AbortSignal): Promise<void>` | `Live` | Command **accepted**, not necessarily action completed |
| `interrupt(signal?: AbortSignal): Promise<void>` | `Live` | Command **accepted**, not necessarily output stopped |
| `resetPose(signal?: AbortSignal): Promise<void>` | `Live` | Reset **completed** |
| `close(signal?: AbortSignal): Promise<void>` | Any | Local close is complete; if waiting for another close call, `signal` may also make this call return early |
| `on(event: EventType, handler: EventHandler): void` | Any | — |

### start

Starts the session: establishes the WebSocket connection and completes the initialization handshake.

```ts
start(signal?: AbortSignal): Promise<void>;
```

**Available states**: `State.Idle` starts the session; `State.Live` is an idempotent no-op.

#### Parameters

| Field | Type | Required | Description |
| -------- | ------------- | ---- | --------------- |
| `signal` | `AbortSignal` | No | Cancels the wait during connection and handshake |

#### Behavior

1. Establish the WebSocket connection (handshake timeout 5s);
2. Send the initialization request and wait for the ack (wait limit 35s);
3. On success, enter `State.Live`, and **wait for the first `StateChanged(Live)` event handler to finish (up to 5s) before resolving**, so by the time `await start()` returns, `liveInfo` has already been handed to your handler.

#### Failure Conditions

On failure it throws `AvatarKitError` with `phase` `"handshake"` or `"init"`:

| Condition | Result |
| -------------------------------------------------- | ------------------------------------------------------------------------------ |
| Current state is `State.Live` | Idempotently resolves, no duplicate event dispatched |
| Current state is `State.Starting` / `State.Initializing` | Throws `Code.Starting` (`sdkStarting`, `Disposition.Backoff`); no duplicate connection is opened |
| Current state is `State.Ending` / `State.Ended` / `State.Failed` | Throws `Code.NotLive` |
| Handshake returns HTTP 502 / 503 or a recognizable misrouted HTTP 200 response, or the server returns `InitTimeout` | At most two attempts in total: the SDK waits 1s and opens a new connection for its only retry. If that attempt fails, `start()` rejects. |
| The SDK times out waiting for the initialization acknowledgement | Throws `Code.Timeout`; no automatic retry |
| Handshake rejected (400 / 401, etc.) or dialing fails | Throws `Code.Transport`; `httpStatus` is the handshake status code (`0` for dialing failure). HTTP 400 → `Fatal`; HTTP 401 → `Recreate`. |
| Server returns `UpstreamUnavailable` / `ResourceUnavailable` | No automatic retry; throws with `phase: "init"` |
| `signal` is canceled | Startup stops; the error code depends on the cancellation reason and phase |
| `close()` called during startup | Throws `Code.Closed` |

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

> A failed initial startup normally returns the local session to `State.Idle`. This does not guarantee the task or ticket is still valid. Check the error's `retry` disposition before trying again; use `close()` to abandon the local session.

### sendAudio

Upstream audio. The input is **raw PCM**; the SDK does not resample or encode.

```ts
sendAudio(p: Uint8Array): Promise<void>;
```

**Available states**: `State.Live`

#### Parameters

| Field | Type | Required | Description |
| --- | ------------ | ---- | ------------------------------------------------------------------------ |
| `p` | `Uint8Array` | Yes | PCM data at 24 kHz / mono / s16le little-endian; a `Buffer` can be passed directly. The SDK internally splits it into 960-byte (20 ms) frames and adds frame headers |

#### Return Value and Backpressure

| Condition | Result |
| --------------------------------- | ----------------------- |
| Normally accepted | Resolves |
| `p.length === 0` | Resolves immediately, nothing sent |
| A single payload exceeds 1 MiB (after subtracting the 18-byte frame overhead) | Throws `Code.FrameTooLarge` |
| Current state is not `State.Live`, or `close()` has been called | Throws `Code.NotLive` |
| Reconnecting | Throws `Code.Reconnecting` |
| Write queue full, still no slot after waiting 3s | Throws `Code.Backpressure` |

All errors have `phase` `"transport"`.

```ts
for await (const chunk of pcmStream) {
  try {
    await session.sendAudio(chunk);
  } catch (err) {
    if (err instanceof AvatarKitError && err.code === Code.Backpressure) {
      // Sending too fast: control the rate yourself; the SDK never silently drops frames
      continue;
    }
    throw err;
  }
}
```

> **Backpressure means blocking, not dropping frames**. A rejection means this piece of audio was **not** fully sent; you decide whether to retry or discard it. If you need "drop old, keep new", implement it on your streaming side rather than relying on the SDK.
>
> - When you need to observe backpressure, use `await`; if you do not care about the result you can use `void session.sendAudio(chunk)`, but you must handle the rejection yourself to avoid an unhandled rejection.
> - Multiple concurrent calls are serialized in call order, so frame order is guaranteed.
> - If a single call passes more than 960 bytes and backpressure fails mid-way, data before the failed fragment **may already have been queued**; the failed fragment and everything after it were not sent.

### action

Drives the Real-Time Avatar to perform an action. **Only guarantees acceptance, not completion of the action**; the output channel is action (`act`) rather than speech. The ack wait limit is 15s.

```ts
action(text: string, signal?: AbortSignal): Promise<void>;
```

**Available states**: `State.Live`

| Field | Type | Required | Description |
| -------- | ------------- | ---- | ---------------------------- |
| `text` | `string` | Yes | Action description text, non-empty, at most 2000 characters (counted by code points) |
| `signal` | `AbortSignal` | No | Cancels the wait |

```ts
await session.action('wave');
```

> `action` here is a method name and is unrelated to the `Action` in the protocol's common parameters (fixed as `CreateAvatarComponent`).

### interrupt

Interrupts the current output. **Only guarantees acceptance, not that output has stopped**. The ack wait limit is 15s.

```ts
interrupt(signal?: AbortSignal): Promise<void>;
```

**Available states**: `State.Live`

| Field | Type | Required | Description |
| -------- | ------------- | ---- | --------------- |
| `signal` | `AbortSignal` | No | Cancels the wait |

```ts
await session.interrupt().catch((err) => console.log('interrupt not accepted:', err.message));
```

### resetPose

Resets the Real-Time Avatar pose and **waits for the final execution result** (protocol limit 10s, with an extra 2s of headroom in the SDK).

```ts
resetPose(signal?: AbortSignal): Promise<void>;
```

**Available states**: `State.Live`

| Field | Type | Required | Description |
| -------- | ------------- | ---- | --------------- |
| `signal` | `AbortSignal` | No | Can be used to tighten the wait limit |

Resolving means the reset **has completed**, unlike the "acceptance only" semantics of `interrupt` / `action`.

#### Failure Conditions for action / interrupt / resetPose

All errors have `phase` `"modify"`:

| Condition | `code` |
| --------------------------------- | ----------------------------------------- |
| `action`'s `text` is empty or exceeds 2000 characters | `Code.InvalidCommand`; no request sent |
| Current state is not `State.Live`, or `close()` has been called | `Code.NotLive` |
| Reconnecting | `Code.Reconnecting` |
| Write queue full | `Code.Backpressure` |
| Ack wait times out, or `signal` is canceled | `Code.Timeout` |
| Session closes / disconnects while waiting | `Code.Closed` or a transport-layer error (commands unacknowledged before the disconnect are **not replayed automatically**) |
| Server returns a business error | The server error code |

### close

Closes the session. **The only close API**, idempotent.

```ts
close(signal?: AbortSignal): Promise<void>;
```

**Available states**: any

#### Behavior (path chosen automatically based on the current state)

| Current state | Behavior |
| --- | --- |
| `State.Live` with an available connection | Sends `Delete` and waits up to 10s for `DeleteAck`. If the server accepts the request, waits up to another 10s for the server to close the WebSocket or the local session to reach a terminal state. If that wait expires or `signal` aborts it, the SDK closes locally. |
| Close already in progress, including `State.Ending` | Waits for the local terminal state. If this call's `signal` aborts first, it resolves early without stopping the close already in progress. |
| `State.Ended` / `State.Failed` | Resolves immediately. |
| `State.Idle` / `State.Starting` / `State.Initializing`, or no available connection | Closes locally without sending `Delete`. |

#### Return Value

The call that performs the close finishes local cleanup before it settles. If the server rejects `Delete` or the acknowledgement times out, the SDK closes locally and rejects with the error; the terminal-state event also carries the error. If the connection is already unavailable or the server returns `ResourceNotFound` / `ResourceUnavailable`, local cleanup can resolve without a successful `DeleteAck`.

```ts
try {
  await session.close(AbortSignal.timeout(12_000));
} catch (err) {
  console.error('close:', (err as Error).message);
}
```

> `signal` can shorten the waits; there is no single 10-second limit for the whole call. A successful `DeleteAck` confirms only that the server accepted deletion. Neither a resolved `close()` nor a local terminal state proves that the remote task has stopped.

### on

Registers an event listener. Multiple handlers can be registered for the same event and are called **serially** in registration order.

```ts
on(event: EventType, handler: EventHandler): void;
```

| Field | Type | Required | Description |
| --------- | -------------- | ---- | -------------------------------- |
| `event` | `EventType` | Yes | See [EventType](#eventtype) |
| `handler` | `EventHandler` | Yes | `(e: Event) => void`; see [EventHandler](#eventhandler) |

#### Conventions

| Item | Description |
| ---------- | ------------------------------------------------------------------------------------- |
| Recommended registration time | After `createAvatarSession` and before `start()`, to avoid missing the first state transition and room-entry info |
| Execution | Called one by one in the SDK's internal serial event queue; multiple handlers do not run concurrently |
| Exception isolation | Exceptions **thrown synchronously** by a handler are caught and logged via `logger.error`, without affecting other handlers or the SDK |
| Async handlers | A handler's return value is ignored: the Promise returned by an `async` handler **is not awaited** and its rejection **is not caught** by the SDK; use your own `try/catch` |
| Deregistration | Not provided. Handlers are released together with `Session` |
| Terminal state delivery | `State.Ended` / `State.Failed` events are **never dropped** |

> **`on` is the only way to obtain `taskId` and `connId`**. `connId` changes on every reconnect, so do not use it as a stable identifier.

---

## Events and States

### EventType

```ts
enum EventType {
  StateChanged = 0, // State transition; event.err is AvatarKitError in terminal states
  Reconnecting = 1, // Reconnection after disconnect begins
  Reconnected = 2,  // Reconnection succeeded, back to State.Live
  Warning = 3,      // Non-fatal warning (backpressure, keepalive injection failure, etc.)
}
```

| Member | Trigger | Description |
| ------------------------ | ----------- | ------------------------------------------------------------- |
| `EventType.StateChanged` | Every state transition | `err` is set in terminal states; `liveInfo` is set on the first `State.Live` |
| `EventType.Reconnecting` | A disconnect is detected and deemed reconnectable | Appears in pairs with `Reconnected`; `err` is the disconnect reason |
| `EventType.Reconnected` | Reconnection succeeded | `liveInfo` is `undefined` at this point (the room has not changed) |
| `EventType.Warning` | A non-fatal problem occurs | **May be dropped** when the queue is congested; do not use for critical logic |

`eventTypeToString(t)` returns `'state_changed'` / `'reconnecting'` / `'reconnected'` / `'warning'`.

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

| Field | Type | Description |
| ---------- | ---------------- | ------------------------------------------------------------ |
| `type` | `EventType` | Event type |
| `state` | `State` | Set only for `EventType.StateChanged` |
| `err` | `AvatarKitError` | Terminal-state reason, reconnect reason (`Reconnecting`), or non-fatal warning (`Warning`); otherwise `undefined` |
| `liveInfo` | `LiveInfo` | **Set only on the first entry into `State.Live`**; `undefined` after a successful reconnect |
| `taskId` | `string` | Task ID |
| `connId` | `number` | Current connection sequence number; increments on every reconnect |
| `detail` | `string` | Server supplementary information or termination reason (redacted) |
| `at` | `Date` | Time the event was produced |

### EventHandler

```ts
type EventHandler = (e: Event) => void;
```

Handlers execute synchronously in the SDK's event queue; **do not perform long blocking operations inside them**.

```ts
session.on(EventType.StateChanged, (e) => {
  switch (e.state) {
    case State.Live:
      if (e.liveInfo?.rtc) {
        deliverToApp(e.liveInfo.rtc); // Hosted RTC: deliver room-entry info to the APP
      }
      // liveInfo === undefined means a successful reconnect; the room is unchanged, no need to re-deliver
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

`State` is the SDK's local **connection lifecycle state**. It appears only as the `event.state` payload; the SDK provides no query method.

```ts
enum State {
  Idle = 0,         // Task created (HTTP succeeded), WebSocket not yet connected
  Starting = 1,     // WebSocket connection in progress (including reconnection)
  Initializing = 2, // Initialization request sent, waiting for ack
  Live = 3,         // Session ready; commands and audio can be sent
  Ending = 4,       // Termination request accepted
  Ended = 5,        // Terminal state: ended normally
  Failed = 6,       // Terminal state: session ended abnormally
}
```

| Member | Description | Terminal? |
| -------------------- | --------------------------------------------------------------- | ---- |
| `State.Idle` | The state returned by `createAvatarSession`. Task created, not yet started | No |
| `State.Starting` | WebSocket connection in progress (including reconnection) | No |
| `State.Initializing` | Initialization request sent, waiting for ack | No |
| `State.Live` | Session ready; `sendAudio` / `action` / `interrupt` / `resetPose` can be called | No |
| `State.Ending` | Deletion accepted; the SDK is waiting for the server to close the WebSocket or for a local terminal state | No |
| `State.Ended` | Session ended without entering the failed state; may result from local cleanup | Yes |
| `State.Failed` | The session ended abnormally, for example after a server-reported failure or exhausted reconnection attempts | Yes |

Helper functions:

| Function | Description |
| ------------------------------------ | ----------------------------------------------- |
| `stateToString(s: State): string` | Returns `'idle'` / `'starting'` / … / `'failed'` |
| `isTerminalState(s: State): boolean` | Returns `true` when `s` is `State.Ended` or `State.Failed` |

### State Transitions

```text
[*] ──createAvatarSession──▶ Idle
                              │
               start() ───────┼──────────────────▶ Starting
                              │                       │
                              │          handshake succeeds
                              │                       ▼
                              │                  Initializing
                              │                       │
                              │           init ack on_live
                              │                       ▼
                              │                     Live ◀──┐
                              │                       │      │ reconnect succeeded
                              │              disconnect │     │
                              │                       ▼      │
                              │                   Starting ──┘
                              │                       │
                              │      reconnect exhausted ▼
                              └──close()──▶ [*]    Failed
```

| Transition | Trigger |
| -------------------------------- | -------------------------------------------------- |
| `[*] → Idle` | `createAvatarSession` succeeds |
| `Idle → Starting` | `start()` is called |
| `Starting → Initializing` | WebSocket handshake succeeds (101) |
| `Initializing → Live` | Init ack is `on_live`, `start()` resolves, event carries `liveInfo` |
| `Initializing → Starting` | Initialization fails; the SDK discards the connection. A retry, if eligible, opens a new connection. |
| `Starting / Initializing → Idle` | Initial startup fails and no further attempt will be made; `start()` rejects |
| `Live → Ending` | A successful `DeleteAck` confirms that the server accepted deletion |
| `Live → Ended` | The server ends the task normally, or `close()` falls back to local cleanup |
| `Live → Starting` | Reconnection after disconnect (within the window) |
| `Live → Failed` | The server reports task failure |
| `Starting / Initializing → Failed` | Reconnection attempts or the 25s window are exhausted |
| `Ending → Ended` | The server closes the WebSocket, or `close()` stops waiting and finishes locally |
| `Idle → Ended` | `close()` closes the session locally |

> Returning to `Idle` after initial startup fails does not guarantee that the remote task or ticket is still valid.

### Do Not Confuse Status with State

| Type | Meaning | Values |
| -------- | ----------------- | ------------------------------------------------------- |
| `Status` | **Task status** delivered by the protocol | `on_live` / `ending` / `ended` / `failed` / `connecting` |
| `State` | SDK-local **connection lifecycle state** | `State.Idle` / `State.Live` / `State.Ended` … |

---

## Result Types

### LiveInfo

The session initialization result, **delivered only via `event.liveInfo`; it is not the return value of any method**.

```ts
interface LiveInfo {
  expireTime?: Date;
  rtc?: HostedRtcInfo;
}
```

| Field | Type | Description |
| ------------ | --------------- | -------------------------------------------- |
| `expireTime` | `Date` | Task expiry time. `undefined` means no duration limit |
| `rtc` | `HostedRtcInfo` | **Hosted RTC only**; `undefined` for bring-your-own RTC (when `rtc` was passed) |

> `liveInfo` is set only on the **first** `State.Live` event. The room is assigned by the server at first initialization and does not change on reconnect, so **do not re-deliver room-entry information**.

### HostedRtcInfo

The client app uses `appId`, `roomId`, `userId`, and `token` to join a hosted RTC room. `tokenExpireAt` is optional metadata, not a join parameter.

```ts
interface HostedRtcInfo {
  appId: string;
  roomId: string;
  userId: string;
  token: string;
  tokenExpireAt?: Date;
}
```

| Field | Type | Description |
| --------------- | -------- | ------------------------------ |
| `appId` | `string` | RTC application ID |
| `roomId` | `string` | Room ID |
| `userId` | `string` | The client app's own identity for joining the room; not the avatar's stream ID |
| `token` | `string` | Token for the client app's `userId` |
| `tokenExpireAt` | `Date` | Optional token expiry time; `undefined` if not provided by the server |

`HostedRtcInfo` contains credentials for the client app. By contrast, bring-your-own `RtcInfo` identifies the room and the avatar's publishing identity. The client app joins that room with its own credentials and subscribes to the avatar stream under `rtc.userId`. **Do not log RTC tokens.**

---

## Resource Management (ResManager)

`ResManager` provides creation, query, and deletion of resources in the resource library. Creation is handled asynchronously; poll `describeResource` until the status becomes `Ready`.

### Resource Enums and Resource

```ts
enum ResourceStatus {
  Processing = 'Processing', // Processing
  Ready = 'Ready',           // Available
  Fail = 'Fail',             // Processing failed, unavailable
  Deleted = 'DELETED',       // Deleted
}

enum ResourceRequestType {
  Voice = 'voice',   // Voice; mediaType can only be audio
  Avatar = 'avatar', // Real-Time Avatar appearance; mediaType can only be image
  File = 'file',     // Media file; image/audio/video all allowed
}

enum ResourceMediaType {
  Image = 'image',
  Audio = 'audio',
  Video = 'video',
}

// Only used by createVoiceResource to indicate the training model of a voice resource;
// the rendering edition's createAvatarSession does not expose voice model configuration,
// but the model must still be specified when creating a resource.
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
  resourceName: string; // Resource name returned by the server (passed in or generated)
  status: ResourceStatus; // Always Processing on creation; always DELETED on deletion
}

interface ResourceListResult {
  total: number;
  items: Resource[];
}
```

| Type | Values | Description |
|---|---|---|
| `ResourceStatus` | `Processing` / `Ready` / `Fail` / `DELETED` | Resource status verbatim, **case-sensitive**, not mixed with `Status` (task status) or `State` (connection lifecycle state) |
| `ResourceRequestType` | `voice` / `avatar` / `file` | Resource type |
| `ResourceMediaType` | `image` / `audio` / `video` | Media type |
| `TTSModel` | `QwenOmni` = `0` / `Doubao` = `1` | Voice model of a voice resource |

A normal `describeResource` response is only `Processing` or `Ready`, never `Fail` / `DELETED`.

### createAvatarResource

Creates a **Real-Time Avatar appearance** resource; `imageUrl` is the appearance image URL.

```ts
createAvatarResource(resourceName: string, imageUrl: string, signal?: AbortSignal): Promise<ResourceResult>;
```

The following example omits `import` (it needs `createClient` and `ResourceStatus`); `client` / `resMgr` in the following sections reuse the initialization here.

```ts
const signal = AbortSignal.timeout(5 * 60 * 1000); // 5-minute total timeout

const client = createClient({
  sdkAppId: 1400000000,
  secretKey: process.env.TRTC_SDK_SECRET_KEY!,

  // Only needed by getResManager (Tencent Cloud API 3.0); not the same credential as secretKey.
  tencentCloudSecretId: process.env.TENCENTCLOUD_SECRET_ID,
  tencentCloudSecretKey: process.env.TENCENTCLOUD_SECRET_KEY,
});
const resMgr = client.getResManager(); // Throws Code.InvalidRequest synchronously when cloud API keys are missing; no request sent

const created = await resMgr.createAvatarResource(
  'my-avatar-01', // Pass '' and the server generates it; use created.resourceName to retrieve it
  'https://example.com/avatar.png',
  signal,
);
console.log(created.status); // Always Processing: asynchronous acceptance, not yet usable

// Creation completes asynchronously: poll until Ready before using it for avatar.resourceName.
// describeResource throws Code.ResourceNotFound when processing fails or the resource does not exist.
for (;;) {
  const info = await resMgr.describeResource(created.resourceName, signal);
  if (info.status === ResourceStatus.Ready) {
    // Creation succeeded
    break;
  }
  await new Promise((resolve) => setTimeout(resolve, 2000));
}
```

#### Local Validation

| Parameter | Type | Required | Description |
|---|---|---|---|
| `resourceName` | `string` | Yes (empty string allowed) | `''` is allowed: the server generates a 16-character base36 random string; a non-empty value must match `[A-Za-z0-9_-]{1,64}` |
| `imageUrl` | `string` | Yes | Must be `http(s)://`, ≤ 2048 characters, port 80/443, and must not be a private/loopback/reserved IP literal (SSRF protection; domain resolution and public reachability are validated by the server) |
| `signal` | `AbortSignal` | No | Controls this request |

### createVoiceResource

Creates a **voice / voiceprint** resource.

```ts
createVoiceResource(resourceName: string, audioUrl: string, ttsModel: TTSModel, language: string, signal?: AbortSignal): Promise<ResourceResult>;
```

| Parameter | Type | Required | Description |
|---|---|---|---|
| `ttsModel` | `TTSModel` | Yes (zero value allowed) | `TTSModel.QwenOmni` / `TTSModel.Doubao`; other values → `Code.InvalidRequest`, no request sent |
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

Creates a **media file** resource.

```ts
createFileResource(resourceName: string, mediaUrl: string, mediaType: ResourceMediaType, signal?: AbortSignal): Promise<ResourceResult>;
```

| Parameter | Type | Required | Description |
|---|---|---|---|
| `mediaType` | `ResourceMediaType` | Yes | One of `image` / `audio` / `video`; invalid or zero value → `Code.InvalidRequest`, no request sent |

```ts
const created = await resMgr.createFileResource(
  'my-file-01',
  'https://example.com/file.mp4',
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
      // Can be used in createAvatarSession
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
```

#### Parameters and Local Validation

| Parameter | Type | Required | Description |
|---|---|---|---|
| `offset` | `number` | No (0 allowed) | Non-negative integer, `0`–`5000`; `0` means the first page |
| `limit` | `number` | No (0 allowed) | Non-negative integer; `0` = server default `20`; if non-zero it must be `1`–`100` |
| `signal` | `AbortSignal` | No | Controls this request |

#### Return Value and Response Semantics

| Field | Description |
|---|---|
| `total` | Total number of resources under this `SdkAppId`; **excludes `DELETED`**, includes `Processing` / `Ready` / `Fail` |
| `items` | Resources on the current page (protocol `AiEffectItems`), sorted by creation time descending, with no more than `limit` items |

```ts
const list = await resMgr.describeResourceList(0, 20);

// Passing 0 for limit means using the server default of 20
const list2 = await resMgr.describeResourceList(0, 0);
```

### deleteResource

Deletes a resource by `ResourceName`; **idempotent** (maps to `DeleteAiEffectResource`).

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

```ts
const del = await resMgr.deleteResource('my-avatar-01');
console.log(del.status); // DELETED
```

---

## Error Handling

### AvatarKitError

All SDK failures are thrown as `AvatarKitError` (extends `Error`) or used as the rejection reason of a Promise. The only exceptions are a missing `sdkAppId` and an invalid `region` in `createClient`, which throw a plain `Error`.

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

| Field | Type | Description |
| ------------- | ----------------- | --------------------------------------------------------------------------------- |
| `code` | `Code \| string` | Protocol error code, or an SDK-defined code with the `sdk*` prefix; unknown server codes are returned as the raw string |
| `phase` | `string` | Failure phase: `create` / `handshake` / `init` / `modify` / `delete` / `transport` / `keepalive`; for `ResManager`: `createAvatarResource` / `createVoiceResource` / `createFileResource` / `describeResource` / `describeResourceList` / `deleteResource` |
| `summary` | `string` | Error summary |
| `message` | `string` | Full formatted description (computed from current fields on each read), e.g. `avatarkit init: InitTimeout: ... task=xxx` |
| `detail` | `string` | Server supplementary information (redacted) |
| `retry` | `Disposition` | Suggested handling; see [Disposition](#disposition) |
| `httpStatus` | `number` | Set only for HTTP creation / handshake / cloud API 3.0 request errors |
| `closeCode` | `number` | Set only for connection errors |
| `closeReason` | `string` | Set only for connection errors |
| `taskId` | `string` | Related task ID |
| `connId` | `number` | Related connection sequence number |
| `reqId` | `string` | Related request ID |
| `cause` | `unknown` | Underlying cause |
| `temporary` | `boolean` (getter) | Whether a retry is worthwhile, i.e. `retry !== Disposition.Fatal` |

Helper functions:

| Function | Description |
| ------------------------------------------------------------- | ----------------------------------------- |
| `isAvatarKitError(err: unknown): err is AvatarKitError` | Type guard, equivalent to `err instanceof AvatarKitError` |
| `asAvatarKitError(err: unknown): AvatarKitError \| undefined` | Narrows to `AvatarKitError`, otherwise returns `undefined` |
| `dispositionOf(code: Code \| string): Disposition` | Queries the fixed disposition policy of an error code; unknown codes return `Fatal` |

```ts
import { asAvatarKitError, Disposition } from '@tencent-rtc/avatarkit';

const e = asAvatarKitError(err);
if (e) {
  console.log(`code=${e.code} phase=${e.phase} taskId=${e.taskId} retry=${e.retry} detail=${e.detail}`);
  switch (e.retry) {
    case Disposition.Fatal:    // Parameter or permission problem, do not retry
      break;
    case Disposition.Retry:    // Retry on the same connection
      break;
    case Disposition.Recreate: // Need to call createAvatarSession again
      break;
    case Disposition.Backoff:  // Back off and retry
      break;
  }
}
```

### Code

**Protocol error codes** (returned by the server):

| Enum member | Value | Description |
| --------------------------- | ---------------------- | -------------------- |
| `Code.MissingParameter` | `MissingParameter` | A required parameter is missing |
| `Code.InvalidParameter` | `InvalidParameter` | Invalid parameter |
| `Code.OperationDenied` | `OperationDenied` | Operation denied (commonly authentication failure) |
| `Code.ResourceNotFound` | `ResourceNotFound` | Resource does not exist |
| `Code.ResourceUnavailable` | `ResourceUnavailable` | Resource unavailable |
| `Code.UnsupportedOperation` | `UnsupportedOperation` | Unsupported operation |
| `Code.OperationFailed` | `OperationFailed` | Operation failed |
| `Code.OperationTimeout` | `OperationTimeout` | Operation timed out |
| `Code.RequestLimitExceeded` | `RequestLimitExceeded` | Request rate limit exceeded |
| `Code.InternalError` | `InternalError` | Internal server error |
| `Code.InitTimeout` | `InitTimeout` | Initialization timed out (init ack only) |
| `Code.UpstreamUnavailable` | `UpstreamUnavailable` | Upstream unavailable (init ack only) |
| `Code.Superseded` | `Superseded` | Superseded by a new connection (currently not sent by the server; retained) |
| `Code.InvalidRequest` | `sdkInvalidRequest` | Local parameter validation failed, no request sent |

> In the `ResManager` scenario, `Code.ResourceNotFound` likewise means "the resource does not exist, has been deleted, or processing failed and it is unusable"; the protocol does not distinguish the three.

**Tencent Cloud API 3.0 authentication errors** (which `ResManager` may return): e.g. `AuthFailure.SignatureFailure`, `AuthFailure.SignatureExpire`, `AuthFailure.SecretIdNotFound`, `AuthFailure.UnauthorizedOperation`. The SDK **does not rewrite** `AvatarKitError.code`; the full string is preserved and `retry` is always `Disposition.Fatal`. Troubleshooting: check whether `tencentCloudSecretId` / `tencentCloudSecretKey` are paired, whether `X-TC-Version` / `X-TC-Region` are correct, and whether the server clock deviation exceeds 5 minutes. These codes have no corresponding `Code` member; compare `e.code` with the string.

**SDK-defined codes** (`sdk` prefix, determined locally):

| Enum member | Value | Description |
| ------------------------ | ---------------------- | ------------------------------------------------------ |
| `Code.NotLive` | `sdkNotLive` | The current state does not allow this operation |
| `Code.Starting` | `sdkStarting` | A startup or reconnection is already in progress (`Disposition.Backoff`) |
| `Code.Backpressure` | `sdkBackpressure` | Write queue full; this audio / command was not sent |
| `Code.Reconnecting` | `sdkReconnecting` | Reconnecting |
| `Code.ConnIdStale` | `sdkConnIdStale` | Connection has been superseded by a new one |
| `Code.PongTimeout` | `sdkPongTimeout` | Heartbeat timed out; connection is invalid |
| `Code.FrameTooLarge` | `sdkFrameTooLarge` | A single frame exceeds 1 MiB |
| `Code.MalformedEnvelope` | `sdkMalformedEnvelope` | An unparseable signaling message was received |
| `Code.InvalidCommand` | `sdkInvalidCommand` | Invalid control command construction (e.g. empty or overlong `action` text) |
| `Code.Timeout` | `sdkTimeout` | Timed out waiting for an ack, or `AbortSignal` was canceled |
| `Code.Closed` | `sdkClosed` | Session already closed |
| `Code.Transport` | `sdkTransport` | HTTP request failure, WebSocket handshake rejected (with `httpStatus`), or dialing / transport failure, reconnection exhausted |
| `Code.SigSecretMissing` | `sdkSigSecretMissing` | SDK secret key not configured |
| `Code.SigGenerateFailed` | `sdkSigGenerateFailed` | Signature generation failed |
| `Code.SigExpireInvalid` | `sdkSigExpireInvalid` | Signature validity out of range (over 30 days) |
| `Code.AuthRejected` | `sdkAuthRejected` | Server rejected the signature; retrying is pointless, rebuild `Client` |

### Disposition

Suggested handling for errors. The SDK attaches a fixed disposition policy to every `Code`.

```ts
enum Disposition {
  Fatal = 'fatal',       // Should not retry: parameter or permission problem
  Retry = 'retry',       // Retry on the same connection
  Recreate = 'recreate', // Need to call createAvatarSession again
  Backoff = 'backoff',   // Back off and retry
}
```

The enum values are strings and can be used directly in logs and metric labels.

| Member | Suggested action | Typical `code` |
| ---------------------- | ----------------------- | -------------------------------------------------------------- |
| `Disposition.Fatal` | Do not retry; fix the parameters or key | `InvalidParameter`, `OperationDenied`, `AuthRejected`, handshake 400 |
| `Disposition.Retry` | Retry on the same connection | `InitTimeout`, `Timeout`, `PongTimeout` |
| `Disposition.Recreate` | Call `createAvatarSession` again | `UpstreamUnavailable`, `ResourceNotFound`, handshake 401, reconnection exhausted |
| `Disposition.Backoff` | Back off and retry | `RequestLimitExceeded`, `InternalError`, `Backpressure`, `Transport` |

> **`Code.AuthRejected` has no local self-healing path**: every creation signs freshly with the current `Client`'s key, so retrying with the same `Client` only produces the same invalid signature. The correct action is to **rebuild `Client` with a new key**.

---

## Other Exports

### Region

Service deployment region; determines the domains of HTTP and WebSocket (both derived from the same value).

```ts
enum Region {
  CN = 0,       // Mainland China (default)
  Overseas = 1, // Overseas
}

function regionToString(r: Region): string; // 'cn' / 'overseas' / 'unknown'
```

| Member | `regionToString()` | HTTP endpoint | WebSocket endpoint |
| ----------------- | ------------------ | ------------------------------------------------ | ------------------------------------------------------ |
| `Region.CN` (default) | `'cn'` | `https://aieffect-cn-api.musiclibservice.com/` | `wss://aieffect-cn-api.musiclibservice.com/ws-conn/` |
| `Region.Overseas` | `'overseas'` | `https://aieffect-trtc-api.musiclibservice.com/` | `wss://aieffect-trtc-api.musiclibservice.com/ws-conn/` |

### Status

**Task status** delivered by the protocol, exported as a string literal type and constants:

```ts
type Status = 'connecting' | 'on_live' | 'ending' | 'ended' | 'failed';

const StatusConnecting: Status; // 'connecting'
const StatusOnLive: Status;     // 'on_live'
const StatusEnding: Status;     // 'ending'
const StatusEnded: Status;      // 'ended'
const StatusFailed: Status;     // 'failed'
```

### describeClientOptions

Describes `ClientOptions` in redacted form, for log output.

```ts
function describeClientOptions(o: ClientOptions): string;
```

Returns a string such as `ClientOptions{region=cn sdkAppId=1400000000 secretKey=[redacted] ...}`: `secretKey` and `tencentCloudSecretKey` are replaced entirely with `[redacted]`, while the other fields are printed in plain text to help diagnose configuration problems. `tencentCloudSecretId` is not a secret, but it appears only as `set` / `unset`, without its value.

### Export List

| Category | Exports |
| -- | -------------------------------------------------------------------------------------------------------------------------------------- |
| Classes | `Client`, `Session`, `ResManager`, `AvatarKitError` |
| Functions | `createClient`, `describeClientOptions`, `regionToString`, `stateToString`, `isTerminalState`, `eventTypeToString`, `isAvatarKitError`, `asAvatarKitError`, `dispositionOf` |
| Enums | `Region`, `Resolution`, `Moderation`, `State`, `EventType`, `Code`, `Disposition`, `ResourceStatus`, `ResourceRequestType`, `ResourceMediaType`, `TTSModel` |
| Constants | `StatusConnecting`, `StatusOnLive`, `StatusEnding`, `StatusEnded`, `StatusFailed` |
| Types | `ClientOptions`, `Logger`, `SessionOptions`, `AvatarSpec`, `RtcInfo`, `Event`, `EventHandler`, `LiveInfo`, `HostedRtcInfo`, `Status`, `Resource`, `ResourceResult`, `ResourceListResult` |

---

## Constraints and Limitations

### Constants

| Item | Value |
| ---------------- | ------------------------------------------- |
| Audio sample format | 24 kHz / mono / s16le |
| Audio frame size | 960 bytes (20 ms), single-frame limit 1 MiB |
| WebSocket handshake timeout | 5s |
| Initialization wait limit | 35s |
| Control command wait limit | 15s (`action` / `interrupt`) |
| `resetPose` wait limit | 10s (SDK adds an extra 2s of headroom) |
| `close()` wait limits | 10s for `DeleteAck`, then up to another 10s for WebSocket closure or a local terminal state |
| Single-message write timeout | 3s |
| `ResourceName` rule | `[A-Za-z0-9_-]{1,64}`; when left empty by the three creation methods, the server generates a 16-character base36 random string; queries / deletions require a non-empty value |
| Resource media URL length limit | 2048 characters; the URL parameter of the three creation methods; only `http(s)://` with port 80/443 is allowed, and private/loopback/reserved IP literals are rejected (SSRF protection) |
| Voice language length limit | 16 characters (by code point); `createVoiceResource`'s `language` |
| `describeResourceList` `limit` default | 20; passing `0` means the field is not sent; non-zero values must be `1`–`100` |
| `describeResourceList` `offset` limit | 5000; `0` means the first page |

### Non-Configurable Items

The following behaviors run at fixed values chosen by the SDK and **cannot be configured**:

| Item | Fixed value | Description |
| ------ | --------------------------------------- | ------------------------ |
| Business-frame keepalive | Inject a silence frame after 20s with no upstream traffic | Protocol limit is 30s, leaving headroom; silence is the only side-effect-free business frame |
| Heartbeat | Send ping every 10s; connection deemed invalid after 20s with no inbound data | — |
| Reconnection | 3 attempts / 25s window / `[0, 500ms, 2s]` backoff | Always on, cannot be disabled |
| Initial startup retry | At most 2 attempts total, with a 1s wait before the retry | Only for handshake HTTP 502/503, a recognizable misrouted HTTP 200, or server `InitTimeout` |
| Backpressure policy | Block until write timeout | No frame-dropping mode provided |
| Media mode | Fixed to `video` | The protocol has no second legal value |

### Concurrency and the Event Loop

| Item | Description |
| --------- | ------------------------------------------------------------------------ |
| `Client` | Stateless; can be shared across any number of concurrent requests |
| `ResManager` | No mutable state of its own; methods can be called concurrently without locking; it starts no background timers and caches no results |
| `Session` | Methods can be called concurrently (multiple Promises in flight); `sendAudio` locks internally and serializes to guarantee frame order |
| handler | Executes synchronously and serially in the SDK's event queue; **long synchronous computation blocks the entire event loop**, so make time-consuming operations asynchronous |
| Process exit | All SDK internal timers are `unref()`ed and will not by themselves keep the process alive; however, an active WebSocket connection does keep the process alive, so call `close()` before exiting. `ResManager` starts no timers |

### Security Notes

- **Secrets and signatures**: the session control plane uses `secretKey` to sign `UserSig`, and the management plane uses `tencentCloudSecretId` / `tencentCloudSecretKey` to generate TC3 signatures; both `SecretKey`s must be safeguarded. Do not print `ClientOptions` directly (use `describeClientOptions`); `UserSig` / `Authorization` are never written to logs, metrics, or error messages.
- **Caller authentication**: your backend must complete its own user authentication before calling `createAvatarSession` and verify that the caller is authorized to use the requested identity and resources; the SDK is only responsible for "signing with the key".
- **Media URLs and SSRF**: the three `ResManager` creation methods locally reject literal private/loopback/reserved IP hosts, but addresses after domain resolution are fetched by the server, so the caller must still check that the source is trustworthy; the same applies to `AvatarSpec.imageUrl`.


