[简体中文](./README.md) | English

# AvatarKit Server SDK

AvatarKit is a Real-Time Avatar SDK for **backend developers**, wrapping the "Real-Time Avatar component" protocol. It is available for Go and Node.js (TypeScript). Backend developers use the SDK to create Real-Time Avatar sessions, send upstream audio, issue actions and control commands, and receive events such as join credentials and state changes.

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
| Go | `github.com/Tencent-RTC/tcloud-avatarkit-lite-go` | Go 1.23+ | [tcloud-avatarkit-lite-go-latest.zip](https://mediacloud-76607.gzc.vod.tencent-cloud.com/cloudeffect/download/TCloudAvatar/latest/tcloud-avatarkit-lite-go-latest.zip) | [avatarkit_api_reference_go.en.md](./reference/avatarkit_api_reference_go.en.md) |
| Node.js | `@tencent-rtc/avatarkit` | Node.js 18+ | [tencent-rtc-avatarkit-nodejs-lastest.tgz](https://mediacloud-76607.gzc.vod.tencent-cloud.com/cloudeffect/download/TCloudAvatar/latest/tencent-rtc-avatarkit-nodejs-lastest.tgz) | [avatarkit_api_reference_nodejs.en.md](./reference/avatarkit_api_reference_nodejs.en.md) |

> Currently only local installation from a downloaded package is supported; installing from a remote repository with `go get` / `npm install` is not supported yet. For detailed steps, see the "Importing the Package" / "Installation and Import" section in each language's API reference.

```text
Server/
├── README.en.md
├── tcloud-avatarkit-lite-go/                  # Go SDK source
├── tcloud-avatarkit-lite-js/                  # Node.js SDK source
└── reference/
    ├── avatarkit_api_reference_go.en.md       # Go SDK API reference
    └── avatarkit_api_reference_nodejs.en.md   # Node.js SDK API reference
```

---

## Before You Start

1. Obtain your application's `SDKAppID` and SDK secret key from the TRTC console ("Application Management → Application Info → Application Overview → SDK Secret Key").
2. Confirm the deployment region: mainland China uses the default `RegionCN` / `Region.CN`; **overseas deployments must explicitly set** `RegionOverseas` / `Region.Overseas`.
3. Prepare the Real-Time Avatar appearance: use either a public avatar resource ID (`ResourceId` / `resourceId`) or a custom image URL (`ImageUrl` / `imageUrl`) — **choose exactly one**.
4. Prepare audio: the SDK accepts raw PCM only, at **24 kHz / mono / s16le**; no resampling or encoding is provided.
5. Inject the key through environment variables or a secret management service; do not hardcode it.

---

## Quick Start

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
	Avatar: avatarkit.AvatarSpec{Persona: "You are a Real-Time Avatar assistant", ResourceId: "res_001"},
})
if err != nil {
	log.Fatal(err)
}

// Events must be registered before Start
session.On(avatarkit.EventStateChanged, func(e avatarkit.Event) {
	if e.State == avatarkit.StateLive && e.LiveInfo != nil && e.LiveInfo.RTC != nil {
		deliverToApp(e.LiveInfo.RTC) // Deliver the client join credentials to the APP
	}
})

if err := session.Start(ctx); err != nil {
	log.Fatal(err)
}
defer session.Close(ctx)

_ = session.SendAudio(pcmChunk)  // Upstream raw PCM
_ = session.Action(ctx, "wave")   // Make the Real-Time Avatar perform an action
```

For full details, see the [Go SDK API Reference](./reference/avatarkit_api_reference_go.en.md).

### Node.js

```ts
import { createClient, EventType, Region, State } from '@tencent-rtc/avatarkit';

const client = createClient({
  region: Region.CN,
  sdkAppId: 1400000000,
  secretKey: process.env.TRTC_SDK_SECRET_KEY!,
});

const session = await client.createAvatarSession({
  avatar: { persona: 'You are a Real-Time Avatar assistant', resourceId: 'res_001' },
});

// Events must be registered before start()
session.on(EventType.StateChanged, (e) => {
  if (e.state === State.Live && e.liveInfo?.rtc) {
    deliverToApp(e.liveInfo.rtc); // Deliver the client join credentials to the APP
  }
});

try {
  await session.start();
  await session.sendAudio(pcmChunk); // Upstream raw PCM
  await session.action('wave');       // Make the Real-Time Avatar perform an action
} finally {
  await session.close();
}
```

For full details, see the [Node.js SDK API Reference](./reference/avatarkit_api_reference_nodejs.en.md).

---

## Core Concepts

### Session Methods

| Capability | Go | Node.js | Semantics |
| --- | --- | --- | --- |
| Send upstream audio | `SendAudio(p)` | `sendAudio(p)` | Raw PCM; blocks under backpressure until the write timeout (3s) and then returns an error; frames are never silently dropped |
| Action | `Action(ctx, text)` | `action(text)` | Guarantees only that the command was accepted, not that the action completed |
| Interrupt | `Interrupt(ctx)` | `interrupt()` | Guarantees only that the command was accepted, not that output has stopped |
| Reset pose | `ResetPose(ctx)` | `resetPose()` | Waits for completion (up to 10s) |
| Close session | `Close(ctx)` | `close()` | Idempotent; chooses graceful termination or local cleanup based on the current state |
| Register events | `On(event, handler)` | `on(event, handler)` | Recommended before starting the session |

### Session States

`Idle → Starting → Initializing → Live → Ending → Ended`; `Failed` is the abnormal terminal state.

- A failed initial startup normally returns the local session to `Idle`. This does not guarantee that the remote task or ticket is still valid; check the error's disposition before retrying, or close the session to abandon it locally.
- `Failed` is reached only when the session ends abnormally, for example after a server-reported task failure or exhausted reconnection attempts.
- State, task ID, and connection ID are delivered through events only; the SDK provides no query methods.

### Events

| Event | Description |
| --- | --- |
| State transition | Carries `LiveInfo` on the first `Live` transition (join credentials for hosted RTC); carries the error reason in terminal states |
| Reconnecting / Reconnected | Appear in pairs; `LiveInfo` is empty on reconnection, the room does not change, and join credentials must not be re-delivered |
| Warning | Non-fatal issue; may be dropped, do not use for critical logic |

### RTC Modes

| Mode | How to enable | Join credentials |
| --- | --- | --- |
| Hosted RTC | Omit the RTC options | Assigned by the server and delivered via `LiveInfo.RTC` in events; your backend forwards them to the client app |
| Bring-your-own RTC | Pass `RtcInfo` (`RoomId` + `UserId`) | The client app joins with its own credentials; the SDK fills in `AppId` and signs the `Token` for the avatar publisher |

> The user ID in `SessionOptions` is **your backend's identity** (used for authentication signatures); do not confuse it with the RTC `UserId` (the publishing identity of the avatar stream).

### Error Handling

All errors use the SDK's own error types (Go: `*avatarkit.Error`; Node.js: `AvatarKitError`), carrying fields such as `Code`, `Phase`, `TaskID`, and `Retry` / `retry` (the suggested disposition).

| Disposition | Meaning |
| --- | --- |
| `Fatal` | Parameter or permission problem; do not retry |
| `Retry` | Retry on the same connection |
| `Recreate` | Create a new session |
| `Backoff` | Back off and retry |

> If the server rejects the signature (`AuthRejected`), retrying is pointless; rebuild `Client` with a new key.

### Built-in Behaviors (Not Configurable)

| Item | Behavior |
| --- | --- |
| Business-frame keepalive | Injects a silence frame after 20s with no upstream traffic |
| Reconnection | 3 attempts / 25s window / `[0, 500ms, 2s]` backoff; always on |
| Initial startup retry | At most 2 attempts total, with a 1s wait before the retry; only for handshake HTTP 502/503, a recognizable misrouted HTTP 200, or server `InitTimeout` |
| Audio splitting | Split into 960-byte (20 ms) frames; the single-write limit is 1 MiB |

---

## Notes and Caveats

- **Authentication and authorization are the backend developers' responsibility**: the SDK only signs requests with your key. Authenticate the caller and verify their authorization before creating a session; do not expose signing capability to unauthenticated callers.
- **Key security**: `SecretKey` is the only secret you need to protect. The key, `UserSig`, session ticket, RTC join `Token`, and any full connection URL containing them must never be written to logs, error messages, metrics, or traces.
- **Overseas region**: if `Overseas` is not set, the SDK silently uses the mainland China domain. The symptom is "starts but cannot connect" or authentication failure, and creating the client does not report an error.
- **Event registration timing**: always register events before starting the session, otherwise the first state transition and join credentials are missed.
- **Do not block event callbacks**: handlers run on the SDK's internal dispatch channel; long blocking delays subsequent event delivery.
- **Session teardown**: call the close method before exiting, and pass a `ctx` / `AbortSignal` with a timeout (for example, 12s). The return of close does not mean the server-side task has stopped; the terminal state event is authoritative.
