[简体中文](./README.md) | English

# AvatarKit Server SDK (End-to-End)

AvatarKit is a Real-Time Avatar SDK for **backend developers**. The end-to-end version wraps the "Real-Time Avatar component" protocol and is available for Go and Node.js (TypeScript). The LLM conversation, speech synthesis, and avatar rendering are handled by the service; backend developers use the SDK to create Real-Time Avatar sessions, send text and control commands, and receive events such as hosted RTC join credentials and state changes. Audio and video are pushed by the service directly to RTC and never pass through your backend.

## Table of Contents

- [SDK Versions and Integration Guide](#sdk-versions-and-integration-guide)
- [Before You Start](#before-you-start)
- [Quick Start](#quick-start)
- [Core Concepts](#core-concepts)
- [Notes and Caveats](#notes-and-caveats)

---

## SDK Versions and Integration Guide

| Language | Package | Runtime | Download | API Reference and Integration Guide |
| --- | --- | --- | --- | --- |
| Go | `github.com/Tencent-RTC/tcloud-avatarkit-go` | Go 1.23+ | [tcloud-avatarkit-go-latest.zip](https://mediacloud-76607.gzc.vod.tencent-cloud.com/cloudeffect/download/TCloudAvatar/latest/tcloud-avatarkit-go-latest.zip) | [avatarkit_api_reference_go.en.md](./reference/avatarkit_api_reference_go.en.md) |
| Node.js | `@tencent-rtc/avatarkit` | Node.js 18+ | [tencent-rtc-avatarkit-nodejs-latest.tgz](https://mediacloud-76607.gzc.vod.tencent-cloud.com/cloudeffect/download/TCloudAvatar/latest/tencent-rtc-avatarkit-nodejs-latest.tgz) | [avatarkit_api_reference_nodejs.en.md](./reference/avatarkit_api_reference_nodejs.en.md) |

> Currently only local installation from a downloaded package is supported; installing from a remote repository with `go get` / `npm install` is not supported yet. For detailed steps, see the "Importing the Package" / "Installation and Import" section in each language's API reference.

```text
end-to-end/
├── README.en.md
└── reference/
    ├── avatarkit_api_reference_go.en.md        # Go SDK API reference
    └── avatarkit_api_reference_nodejs.en.md    # Node.js SDK API reference
```

---

## Before You Start

1. Obtain your application's `SDKAppID` and SDK secret key from the TRTC console ("RTC Engine → Overview → Basic Info → SDKAppID & SDKSecretKey").
2. Confirm the deployment region: mainland China uses the default `RegionCN` / `Region.CN`; **overseas deployments must explicitly set** `RegionOverseas` / `Region.Overseas`.
3. Prepare the avatar and persona: use either `AvatarResourceName` / `avatarResourceName` (a resource-library resource that must be created in advance and reach `Ready`; recommended) or `ImageUrl` / `imageUrl` (a custom image that triggers synchronous content moderation) — **choose exactly one**. `Persona` / `persona` is required (≤5000 UTF-8 characters).
4. Prepare the speech model and voice: `TTSConfig.Model` / `ttsConfig.model` is required, and `VoiceResourceName` / `VoiceId` (`voiceResourceName` / `voiceId`) is **either-or**. `TTSModelDoubao` / `TTSModel.Doubao` supports `Speak` / `speak`, while `TTSModelQwenOmni` / `TTSModel.QwenOmni` supports `Ask` / `ask`.
5. If you need task information queries or resource management (`SessionManager` / `ResManager`), also prepare `TencentCloudSecretID` / `TencentCloudSecretKey` (`tencentCloudSecretId` / `tencentCloudSecretKey`) for Tencent Cloud API 3.0. These are **not the same credentials** as the SDK secret key, and are not needed when you only create sessions.
6. Inject the keys through environment variables or a secret management service; do not hardcode them. The SDK only wraps control-plane HTTP and does not handle audio/video, so no PCM or codec preparation is needed.

---

## Quick Start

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
		Persona:            "You are a Real-Time Avatar assistant",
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

// The SDK has already started background polling after creation; register events immediately,
// then call State() / LiveInfo() to align with the current state
session.On(avatarkit.EventStateChanged, func(e avatarkit.Event) {
	if e.State == avatarkit.StateLive && e.LiveInfo != nil && e.LiveInfo.RTC != nil {
		deliverToApp(e.LiveInfo.RTC) // Deliver the hosted RTC join credentials to the APP
	}
})

waitCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
defer cancel()
if _, err := session.WaitLive(waitCtx); err != nil { // Blocking wait for going live, no registration race
	log.Fatal(err)
}

_ = session.Speak(ctx, "Welcome to the Real-Time Avatar demo") // Speak text (TTSModelDoubao)
_ = session.Action(ctx, "wave")                                 // Make the Real-Time Avatar perform an action
```

For full details, see the [Go SDK API Reference](./reference/avatarkit_api_reference_go.en.md).

### Node.js

```ts
import { createClient, EventType, Region, State, TTSModel } from '@tencent-rtc/avatarkit';

const client = createClient({
  region: Region.CN,
  sdkAppId: 1400000000,
  secretKey: process.env.TRTC_SDK_SECRET_KEY!,
});

const session = await client.createAvatarSession({
  avatar: { persona: 'You are a Real-Time Avatar assistant', avatarResourceName: 'res_avatar_001' },
  ttsConfig: { model: TTSModel.Doubao, voiceResourceName: 'res_voice_001' },
});

// The SDK has already started background polling after creation; register events immediately,
// then read session.state / session.liveInfo to align with the current state
session.on(EventType.StateChanged, (e) => {
  if (e.state === State.Live && e.liveInfo?.rtc) {
    deliverToApp(e.liveInfo.rtc); // Deliver the hosted RTC join credentials to the APP
  }
});

try {
  await session.waitLive(AbortSignal.timeout(90_000)); // Wait for going live, no registration race
  await session.speak('Welcome to the Real-Time Avatar demo'); // Speak text (TTSModel.Doubao)
  await session.action('wave');                               // Make the Real-Time Avatar perform an action
} finally {
  await session.close(AbortSignal.timeout(12_000));
}
```

For full details, see the [Node.js SDK API Reference](./reference/avatarkit_api_reference_nodejs.en.md).

---

## Core Concepts

### Session Methods

When `CreateAvatarSession` / `createAvatarSession` returns, the task has been created and stream setup runs asynchronously on the server. Control commands are available only in `StateLive` / `State.Live`; in other states they fail locally without sending a request. `nil` / resolve means only that the server accepted the command, not that it finished executing.

| Capability | Go | Node.js | Semantics |
| --- | --- | --- | --- |
| Wait for going live / read join information | `WaitLive(ctx)`, `State()`, `LiveInfo()`, `TaskID()` | `waitLive(signal?)`, `state`, `liveInfo`, `taskId` | Local reads or a blocking wait; no active server query. `WaitLive` has no event-registration race |
| Speak text | `Speak(ctx, text)` | `speak(text)` | Bypasses the LLM; `TTSModelDoubao` only; automatic retry is forbidden |
| LLM Q&A | `Ask(ctx, text, withAction)` | `ask(text, withAction)` | `TTSModelQwenOmni` only; the reply always produces voice; automatic retry is forbidden |
| Action | `Action(ctx, text)` | `action(text)` | Natural-language description of an action, bypassing the LLM; supported by both models; automatic retry is forbidden |
| Interrupt | `Interrupt(ctx)` | `interrupt()` | Guarantees only that the command was accepted, not that output has stopped |
| Reset pose | `ResetPose(ctx)` | `resetPose()` | Guarantees only that the command was accepted |
| Hot update / reference images | `Update(ctx, opts)` | `update(opts)` | Three mutually exclusive groups: persona/voice/LLM parameters, apply reference images, clear reference images; send them separately |
| Transition | `Transition(ctx, opts)` | `transition(opts)` | One-shot visible effect; automatic retry is discouraged |
| Close session | `Close(ctx)` | `close(signal?)` | Idempotent; stops internal polling/keep-alive; retry on failure |
| Register events | `On(event, handler)` | `on(event, handler)` | Recommended immediately after creating the session |

### Session States

`Connecting → Live → Ended`; `Failed` is the abnormal terminal state (Go: `StateConnecting` / `StateLive` / `StateEnded` / `StateFailed`; Node.js: `State.Connecting` / `State.Live` / `State.Ended` / `State.Failed`).

- `Connecting` is the initial state after creation; the SDK polls for stream setup every 2s, and join information is delivered on the first transition into `Live`.
- Stream-setup failure or the 90s polling timeout leads to `Failed`; during `Live`, 3 consecutive keep-alive failures other than `ResourceNotFound` also lead to `Failed`.
- `Ended` / `Failed` are terminal with no further transitions. Do not mix them up with the server-side task `Status` or resource `ResourceStatus`.
- State, task ID, and join information are delivered through events, and can also be read locally via `State()` / `LiveInfo()` / `TaskID()` (`state` / `liveInfo` / `taskId`). The session side does not expose a method to actively call `DescribeAvatarEffect`; read-only task information queries are provided by `SessionManager` (which requires Tencent Cloud API keys).

### Events

| Event | Description |
| --- | --- |
| State transition `EventStateChanged` / `EventType.StateChanged` | Carries `LiveInfo` (hosted RTC join credentials) on the first `Live` transition; carries the error reason in terminal states, and terminal events are never dropped |
| Warning `EventWarning` / `EventType.Warning` | Non-fatal issues such as transient stream-setup polling / keep-alive failures or rate-limit backoff; may be dropped when the queue is congested, so do not use it for critical logic |

> There is no "connection" in the protocol, so there are no reconnecting events. Handlers execute serially; do not perform long blocking operations inside them.

### RTC Modes

This protocol **always uses hosted RTC and does not support bring-your-own RTC**: `LiveInfo.RTC` / `liveInfo.rtc` is always present, `SessionOptions` provides no `Rtc` / `rtc` field, and `Recording` / `recording` is always valid.

| Item | Description |
| --- | --- |
| Join credentials | Assigned by the server, delivered via the event on the first `Live` transition, and also readable from `LiveInfo()` / `liveInfo`; your backend forwards them to the APP |
| APP join parameters | `AppId` / `RoomId` / `UserId` / `Token` (`appId` / `roomId` / `userId` / `token`); `TokenExpireAt` is only an expiration time |
| Media plane | The Real-Time Avatar audio/video is pushed by the service directly to the RTC room and subscribed to by the APP; it never passes through your backend |

> `SessionOptions.UserID` / `userId` is **your business-side user identifier** (used to sign `UserSig`); do not confuse it with the RTC `UserId` (the APP's join identity).

### Error Handling

All errors use the SDK's own error types (Go: `*avatarkit.Error`, usable with `errors.As`; Node.js: `AvatarKitError`), carrying fields such as `Code` / `Phase` / `TaskID` / `Retry` (`code` / `phase` / `taskId` / `retry`). `Retry` is a `Disposition` suggestion. SDK-locally determined errors use custom codes with the `sdk*` prefix, such as `CodePollTimeout` / `Code.PollTimeout` and `CodeKeepAliveFailed` / `Code.KeepAliveFailed`.

| Disposition | Meaning |
| --- | --- |
| `Fatal` | Parameter, permission, or local validation problem; do not retry |
| `Retry` | Retry with the original parameters |
| `Recreate` | Create a new session |
| `Backoff` | Back off and retry |

> HTTP always returns 200; success or failure depends only on the `Error` field in the response body, which the SDK has already unwrapped. If the server rejects the signature (`UnauthorizedOperation`), the disposition is `Fatal`; rebuild `Client` with a new key.

### Built-in Behaviors (Not Configurable)

| Item | Behavior |
| --- | --- |
| Stream-setup polling | Every 2s during `Connecting`, performed automatically by the SDK's internal supervisor |
| Keep-alive | Every 5s during `Live`; your backend neither needs nor is able to trigger it manually |
| Stream-setup polling timeout limit | No live state within 90s → `CodePollTimeout` / `Code.PollTimeout`, terminating as `Failed` |
| Consecutive keep-alive failure escalation threshold | 3 failures other than `ResourceNotFound` → `CodeKeepAliveFailed` / `Code.KeepAliveFailed`, terminating as `Failed` |

> Session creation is not retried by default (it starts a billable task). If needed, enable it with `CreateRetryMaxAttempts` / `createRetryMaxAttempts`; retries reuse the same `RequestID` / `requestId`.

---

## Notes and Caveats

- **Authentication and authorization are the backend developers' responsibility**: the SDK only signs requests with your key. Authenticate the caller and confirm they are allowed to use the requested identity and resources before creating a session; do not expose signing capability to unauthenticated callers.
- **Key security**: `SecretKey` and `TencentCloudSecretKey` are two distinct secrets. The keys, `UserSig`, TC3 `Authorization`, RTC join `Token`, and any full connection URL containing them must never be written to logs, error messages, metrics, or traces. `ClientOptions` always prints as `[redacted]` (in Node.js, use `describeClientOptions`).
- **Overseas region**: if `Overseas` is not set, the SDK silently uses the mainland China domain. The symptom is "creation succeeds but cannot connect" or authentication failure, and creating the client does not report an error.
- **Event registration timing**: the SDK starts background polling as soon as creation returns, so a late `On` / `on` registration may miss the first state transition. Use `WaitLive` / `waitLive` to wait without a race, or call `State()` / `LiveInfo()` (`state` / `liveInfo`) after registering to align with the current state.
- **Do not block event callbacks**: Go invokes handlers serially on an independent dispatcher goroutine, and Node.js executes them synchronously in its event queue; long blocking delays subsequent event delivery.
- **Command retry semantics**: automatic retry is **forbidden** for `Speak` / `Action` / `Ask` (it repeats the speech, action, or Q&A) and discouraged for `Transition`; `ResetPose` / `Interrupt` / `Update` / `Close` are idempotent and safe to retry.
- **Session teardown**: call the close method before exiting, and pass a `ctx` / `AbortSignal` with a timeout (for example, 12s). If `Close` fails, the remote task may still be running and billing; retry `Close` on errors other than `ResourceNotFound`.
- **Prefer resource-library resources**: `ImageUrl` triggers synchronous content moderation on the server, with noticeably higher latency, and moderation being unavailable or failing may cause the request/task to fail. `ResourceName` must be created in advance and reach `Ready`, and has lower activation latency. If `ImageUrl` comes from user input, validate that its source is trustworthy to prevent access to internal network addresses.
