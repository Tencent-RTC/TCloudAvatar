# Real-Time Avatar Web SDK · Integration Guide

> **Last updated**: 2026-12-30　　**SDK version**: 1.6.0　　**Applies to**: Web (modern browsers)

This guide is written for integration engineers and explains how to embed the real-time avatar
capability into a web page. For parameters, return values, states and error codes, see the
**API reference** (`API.md`).

---

## 1. Overview

The real-time avatar SDK produces a conversational digital human in the cloud and publishes its
video and audio into an RTC room; the user's microphone goes upstream to the avatar, forming a
**two-way conversation**.

**Three things you need to provide**

| Element | How to specify it | Notes |
|---|---|---|
| **Appearance** | `avatarResourceName` (resource library) / `imageUrl` (public image) | Pick one of the two |
| **Voice** | `voiceResourceName` (resource library) / `voiceId` (built-in) | Pick one of the two; **must match the TTS model** |
| **Persona** | `persona` | Shapes how the avatar speaks, up to 5,000 characters |

**Two TTS models decide which drive commands are available**

The model is set through `ttsModel` and **cannot be changed after creation**:

| Command | `qwen_omni` | `doubao` | Meaning |
|---|---|---|---|
| `sendText` | Yes | — | Send text, the avatar composes its own reply (conversational) |
| `speak` | — | Yes | Say exactly what you send (announcement) |
| `action` | Yes | Yes | Drive a motion |
| `interrupt` | Yes | Yes | Interrupt the current speech |

Unsupported combinations return `Rejected` locally and no request is sent.

### 1.1 The Full Real-Time Avatar Call Flow

The SDK splits into two links, each with **its own credentials**, handed over through `joinInfo`:

- **Task management**: create the real-time avatar task, wait until live, keep-alive, send commands, stop billing.
- **Audio/video link**: join the RTC room, subscribe to the real-time avatar's video and audio, microphone uplink, rendering.

![Two links and two credential sets](./assets/avatar-flow.svg)

**Task management is always handled by the SDK.** The **audio/video link** has two integration modes,
and the only difference is this: **do you want the SDK to join the room and render for you?**

| Integration mode | How to enable it | When to use |
|---|---|---|
| **SDK-managed** | Set `videoContainer` | You just want the avatar on screen, without touching the room or the microphone |
| **Self-managed** | Leave `videoContainer` unset and build on `client.joinInfo` | You already have an RTC stack, or need custom layouts or other members in the same room |

> **⚠️ Never mix the two credential sets**: `rtcInfo` is only for task management, `joinInfo` only
> for joining the room. This is the most common integration mistake — see 6.1.

### 1.2 Responsibilities and Hand-off Between the Two Links

| | Task management | Audio/video link |
|---|---|---|
| What it does | Create the task, wait until live, keep-alive, commands, stop billing | Join the room, subscribe to the avatar's video and audio, microphone uplink, rendering, reconnection |
| Credentials | `rtcInfo.userId` / `rtcInfo.userSig` | `client.joinInfo`'s `userId` / `channelId` / `token` |
| Available | After calling `start()` | After the state becomes `ACTIVE` |
| Owned by | The SDK | SDK-managed: the SDK; self-managed: you |

The two credential sets must never be mixed. `client.joinInfo` is the only hand-off point between them.

#### Mode 1: SDK-managed

Setting `videoContainer` enables the built-in room layer. After going live, the SDK automatically:

- joins the room with the issued join information;
- subscribes to the avatar's video, renders it into `videoContainer`, and plays the avatar's audio;
- starts the microphone uplink so the real-time avatar can hear the user;
- reconnects and re-subscribes after a network drop.

`videoContainer` sets the remote view container; `cameraContainer` sets the optional local camera preview.

#### Mode 2: Self-managed

When `videoContainer` is not set, the SDK only handles task management:

- `trtcSdk` is not required;
- no room join, subscription, rendering, audio playback, or microphone uplink;
- `cameraContainer` and `videoFit` have no effect;
- `setMicrophoneMuted` / `setCameraEnabled` reject with `INVALID_REQUEST`; `isMicrophoneMuted()` is `true` and `isCameraEnabled()` is `false`.

After `ACTIVE`, read `client.joinInfo` and handle joining, subscription, rendering, microphone uplink, and reconnection yourself.

### 1.3 Choosing a Mode

| Your situation | Recommendation |
|---|---|
| The page needs to display the avatar and can let the SDK manage the room and microphone | **SDK-managed** |
| You already have an RTC stack, room lifecycle, or rendering layer | **Self-managed** |
| You need to manage other members or custom layouts in the same room | **Self-managed** |

### 1.4 Integration Sequence

#### 1.4.1 SDK-managed

```mermaid
sequenceDiagram
    autonumber
    participant App as Integrator app
    participant Server as Business server
    participant SDK as Real-Time Avatar SDK

    App->>Server: Request task-management userSig
    Server-->>App: userSig
    App->>SDK: createAvatarClient({ rtcInfo, ..., videoContainer })
    App->>SDK: Register state/error listeners, call start()

    SDK-->>App: onStateChange(ACTIVE) (live, billing starts)
    SDK-->>App: Real-Time Avatar video and audio (rendered into videoContainer)

    App->>SDK: speak / sendText / action / interrupt
    App->>SDK: stop()
    SDK-->>App: onStateChange(ENDED) (billing stops)
```

#### 1.4.2 Self-managed

```mermaid
sequenceDiagram
    autonumber
    participant App as Integrator app
    participant Server as Business server
    participant SDK as Real-Time Avatar SDK
    participant TRTC as TRTC SDK

    App->>Server: Request task-management userSig
    Server-->>App: userSig
    App->>SDK: createAvatarClient({ rtcInfo, ... }) without videoContainer
    App->>SDK: Register listeners, call start()

    SDK-->>App: onStateChange(ACTIVE) (live, billing starts)
    App->>SDK: client.joinInfo
    SDK-->>App: appId / channelId / userId / token / tokenExpireAt

    App->>TRTC: Join with joinInfo
    App->>TRTC: Subscribe to the avatar's video and audio
    App->>TRTC: Capture and publish the microphone (for voice interaction)
    App->>TRTC: Render

    App->>SDK: speak / sendText / action / interrupt
    App->>SDK: stop()
    SDK-->>App: onStateChange(ENDED) (billing stops)
    App->>TRTC: Release the room
```

### 1.5 Requirements

| Item | Requirement |
|---|---|
| Browser | A modern browser with ES2020, ES modules and `fetch` |
| Origin | The page must be served over HTTPS or from `localhost` (browsers grant camera and microphone access only in a secure context) |
| Network | Public internet access; the appearance image must be reachable by the service |
| Third-party dependencies | **None** for task management; **SDK-managed** needs `trtc-sdk-v5` (>= 5.19) from the host |

---

## 2. Prerequisites

| Item | Description |
|---|---|
| Service activation | No separate activation is required. A single task has a duration cap and is ended by the service when it expires; contact Tencent Cloud to enable a longer limit before you go live |
| RTC application | You have created an application and obtained its **SDKAppID** and secret key, used to join the room and subscribe to the avatar.<br />**Important:** the application must be added to the Linux allowlist first; otherwise the avatar cannot join. Submit a ticket in the Tencent Cloud console or contact technical support to enable it |
| Key safety | **The SecretKey is only for issuing `userSig` on your server — never ship it in the client** |
| Appearance | `avatarResourceName` (resource library) / `imageUrl` (a **publicly reachable** `http(s)` image) — pick one of the two |
| Voice | `voiceResourceName` / `voiceId` — pick one of the two, and it must match `ttsModel`. See the [voice list](VoiceList.md) |

---

## 3. Adding the SDK

**SDK-managed** needs the real-time audio/video SDK `trtc-sdk-v5` (>= 5.19); **self-managed** does
not. Include it in one of two ways:

```html
<!-- Option 1: CDN (recommended, zero config) -->
<script src="https://unpkg.com/trtc-sdk-v5/trtc.js"></script>
```

```js
// Option 2: npm — import it and pass it to the SDK
import TRTC from 'trtc-sdk-v5'
import { TCloudAvatar, TCloudAvatarOptions, TCloudAvatarRtcInfo } from 'tcloud-avatar-web'
```

---

## 4. Quick Start

> See 1.2 and 1.3 for the responsibilities and how to choose.

### 4.1 SDK-managed

#### 4.1.1 Import

```js
import {
  TCloudAvatar,
  TCloudAvatarIdleMotion,
  TCloudAvatarMotion,
  TCloudAvatarMotionScheduling,
  TCloudAvatarOptions,
  TCloudAvatarRtcInfo,
  TCloudAvatarTaskState,
  TCloudAvatarTtsModel,
} from 'tcloud-avatar-web'
```

#### 4.1.2 Create and Wait

```js
const options = new TCloudAvatarOptions({
  rtcInfo: new TCloudAvatarRtcInfo({
    appId: '1400000000',
    userId: 'user_001',
    userSig: '<task-management userSig>',
  }),
  persona: 'You are Sweet Tina, warm and concise.',
  imageUrl: 'https://example.com/avatar.png',
  welcomeMessage: 'Greet the audience warmly',
  ttsModel: TCloudAvatarTtsModel.DOUBAO,
  // The voice must match ttsModel; provide either voiceResourceName or voiceId
  voiceId: '',
  trtcSdk: window.TRTC,             // required when SDK-managed
  videoContainer: document.querySelector('#stage'),
})

const client = TCloudAvatar.createAvatarClient(options)

// Register listeners first, then start — every event happens after registration
client.setOnStateChangeListener((state) => {
  if (state === TCloudAvatarTaskState.ACTIVE) {
    // live; commands can be sent now (joining completes asynchronously)
  }
})
client.setOnErrorListener((message, error) => console.error(message, error.code))
client.start()
```

> **Overseas services must explicitly set** `region: TCloudAvatarRegion.GLOBAL`; otherwise the mainland China backend is used.

`TCloudAvatar.createAvatarClient()` returns the client **synchronously**
(the state is `TCloudAvatarTaskState.IDLE`; creation only validates parameters and initializes the object).
Calling `start()` moves it to `CREATING`; observe the creation phase via `setOnStateChangeListener` —
`TCloudAvatarTaskState.ACTIVE` means "live, ready to use"; joining and the microphone start asynchronously afterwards.

**Idle motions (optional)**

`idleMotion` takes effect only at creation time and cannot be hot-updated while the task is running; omit it to leave idle motions unconfigured. Construct the object and the SDK serializes it:

```js
const options = new TCloudAvatarOptions({
  // ...required fields above
  idleMotion: new TCloudAvatarIdleMotion({
    enabled: true,
    recommend: 'random',
    motions: [
      new TCloudAvatarMotion({
        name: 'Nod',
        content: 'nod gently',
        weight: 2,
        motionDescription: 'when agreeing or confirming',
      }),
    ],
    scheduling: new TCloudAvatarMotionScheduling({
      motionInterval: 12,
      restAfterMotion: 4,
    }),
  }),
})
```

#### 4.1.3 Joining, Subscription, and Media

When **SDK-managed**, after `ACTIVE` the SDK joins the room, subscribes to the remote video, renders it into
`videoContainer`, and starts the microphone uplink:

- `client.setMicrophoneMuted(true/false)` mutes/resumes; `client.isMicrophoneMuted()` reads the state;
- `client.setCameraEnabled(true/false)` toggles the camera; `client.isCameraEnabled()` reads the state;
- when the browser blocks remote audio autoplay, `setOnAutoplayBlockedListener` fires.

Both the microphone and camera require the join credential to allow publishing. A permission denial
does not end the task; the error is reported through `onError`.

#### 4.1.4 Drive the Real-Time Avatar

The avatar stays silent until driven (unless `welcomeMessage` is configured):

```js
client.speak('Hello everyone, welcome to the stream')  // explicit speech (ttsModel = DOUBAO)
client.sendText('Tell me about yourself')              // dialogue + reply (ttsModel = QWEN_OMNI)
client.action('Wave at the audience')                  // trigger an action
client.interrupt()                                     // interrupt current output
```

Command availability depends on the voice model chosen at creation:

| Command | qwen_omni (`TCloudAvatarTtsModel.QWEN_OMNI`) | doubao (`TCloudAvatarTtsModel.DOUBAO`) |
|---|---|---|
| `sendText` (dialogue) | yes | no |
| `speak` (explicit speech) | no | yes |
| `action` | yes | yes |
| `interrupt` | yes | yes |

Unsupported combinations return `REJECTED` locally without sending a request.

#### 4.1.5 Stop

```js
client.stop()   // sends the stop request (idempotent); observe TCloudAvatarTaskState.ENDED for completion
```

### 4.2 Self-managed

#### 4.2.1 JoinInfo Hand-off

`client.joinInfo` is guaranteed to be available after the state becomes `ACTIVE`:

| Field | Description |
|---|---|
| `appId` | Audio/video application ID |
| `channelId` | Room/channel identifier |
| `userId` | Client-side join identity |
| `token` | Join credential |
| `tokenExpireAt` | Credential expiry (Unix seconds); 0 means not provided |

The user ID used by the real-time avatar is not part of the public contract; subscribe to the main video
and audio streams that appear in the room.

```js
client.setOnStateChangeListener((state) => {
  if (state !== TCloudAvatarTaskState.ACTIVE) return
  const rtc = client.joinInfo   // read-only copy
  // Use rtc.appId / rtc.channelId / rtc.userId / rtc.token with your own RTC stack
})
```

#### 4.2.2 What You Own When Self-Managed

When **self-managed**, you implement all of the following:

- joining the room with `client.joinInfo`;
- subscribing to the avatar's video and audio, including autoplay handling;
- capturing and publishing the microphone (for voice interaction);
- reconnecting and re-subscribing after a network drop;
- releasing the room when the page closes or the task ends.

The SDK still owns task creation, keep-alive, commands, and stopping.

#### 4.2.3 Notes

- Re-create the task after the join credential expires;
- `joinInfo` contains a join credential; do not log it or report it to monitoring;
- When self-managed the SDK provides no `videoContainer` / `cameraContainer` rendering;
- Do not join again with `joinInfo` when `videoContainer` is set — the SDK already joined with the same identity.

## 5. Main Interfaces

| Interface | Description |
|---|---|
| `TCloudAvatar.createAvatarClient(options)` | Creates the client; setting `videoContainer` selects **SDK-managed**, leaving it unset selects **self-managed** |
| `client.start()` | Creates the task and waits until live; success is observed as `active` |
| `client.sendText(text, action)` | Conversational drive (`qwen_omni` only) |
| `client.speak(text)` | Announcement drive (`doubao` only) |
| `client.action(name)` / `client.interrupt()` | Drive a motion / interrupt the current speech |
| `client.stop()` | Ends the task and stops billing, idempotent; completion is `ended` |
| `client.setMicrophoneMuted(muted)` | Microphone toggle (**SDK-managed** only) |
| `client.setCameraEnabled(enabled)` | Local camera toggle (**SDK-managed** only) |

**Read-only properties**

| Property | Description |
|---|---|
| `taskId` | Task identifier |
| `joinInfo` | Join information; available after `active`, the single hand-off point when self-managed |
| `remainingSeconds` | Seconds remaining; `0` before the stream is established |

State and errors are delivered only through callbacks: `setOnStateChangeListener` and `setOnErrorListener`.

---

## 6. Best Practices

### 6.1 The Two Credential Sets and Their Lifetimes

Each link uses its own credentials and they **must never be mixed**:

| Credentials | Used for | When they expire |
|---|---|---|
| `rtcInfo` `userId` + `userSig` | **Task management**: create, keep-alive, commands, stop | Keep-alive fails; the service ends the task and stops billing |
| `joinInfo` `channelId` / `userId` / `token` | **Joining**: subscribe to the avatar, microphone uplink | After `tokenExpireAt` you must **create a new task** |

When the session may outlive the `userSig`, switch to `userSigProvider`: the SDK calls it before
every request — return the **cached** latest signature and **never start a network request inside
the callback**.

> **To keep your account secure, set the UserSig lifetime according to what your business needs.**
> `joinInfo` carries a join credential — never log it or report it to monitoring.

### 6.2 Matching Appearance and Voice

**The voice must match the TTS model (`ttsModel`).** A mismatch does not fail task creation — the
speech simply **fails silently**.

- Provide either `voiceResourceName` or `voiceId` — the two are mutually exclusive;
- When unsure, pick a voice that matches the model; see the [voice list](VoiceList.md);
- An appearance passed through `imageUrl` must be a **publicly reachable** `http(s)` address.

### 6.3 Billing and Ending

- **Going live (`active`) starts billing**; `createAvatarClient` only assembles the object.
- **Keep-alive is the lifeline**: the SDK sends one every **5 seconds** after going live; the
  service ends the task and stops billing if it receives none for **30 seconds**.
- `stop()` is the only way to end the task and stop billing; it is idempotent and completes as `ended`.
- **Closing or reloading the page does not guarantee the stop request is sent**: the keep-alive
  timeout is the backstop. Call `stop()` explicitly if you need to end immediately.
- A single task has a duration cap; the service ends it when `remainingSeconds` reaches zero.

### 6.4 Commands and Receipts

`Accepted` only means the command was **dispatched**, not that it took effect; failures arrive
asynchronously through `setOnErrorListener`. Do not resend just because no receipt arrived.

---

## 7. Error Codes

| Code | Value | Retryable | Suggested action |
|---|---|---|---|
| `ServiceUnavailable` | 0 | Yes | The service is temporarily unavailable; retry later |
| `SignatureInvalid` | 1 | No | Authentication failed: check the `userSig` validity, expiry and the device clock |
| `InvalidRequest` | 2 | No | Invalid parameters: check the appearance URL and whether the voice matches the model |
| `ConcurrencyLimit` | 3 | No | Too many concurrent tasks; end some and retry |
| `ResourceUnavailable` | 4 | Yes | The resource is temporarily unavailable; retry later |
| `SessionNotFound` | 5 | No | The task does not exist; it may have ended or been reclaimed — create a new one |

```js
let lastError = null

const client = TCloudAvatar.createAvatarClient(options)

// Set listeners/logging first, then start — every event happens after registration
client.setOnErrorListener((message, error) => {
  lastError = error
  console.error('[avatar]', message, error.code, error.detail)
})

client.setOnStateChangeListener((state, info) => {
  switch (state) {
    case TCloudAvatarTaskState.CREATING:
    case TCloudAvatarTaskState.INITIALIZING:
      setStatus('Connecting…')
      break
    case TCloudAvatarTaskState.ACTIVE:
      // Live and joined; billing starts here
      setStatus('Ready')
      enableCommands(true)
      break
    case TCloudAvatarTaskState.ENDING:
      setStatus('Ending…')
      break
    case TCloudAvatarTaskState.ENDED:
      enableCommands(false)
      setStatus(`Ended: ${info.endReason || 'unknown'}`)
      break
    case TCloudAvatarTaskState.FAILED:
      enableCommands(false)
      setStatus(`Failed: ${lastError?.message || 'unknown error'}`)
      break
  }
})

client.setOnAutoplayBlockedListener(({ resume }) => {
  // The browser blocked autoplay: call resume() inside a user gesture.
  document.querySelector('#unmute').onclick = () => resume()
})
client.setLogger((msg) => console.log('[sdk]', msg))
client.start()
```

Key points:

- **Set listeners before `start()`**; each setter keeps one listener, and a later call replaces the earlier one.
- `setOnStateChangeListener` reports only the new state. **`ACTIVE` is the only success signal** (and the billing start).
- Read the end reason from `info.endReason` when `ENDED`. Handle both `ENDED` and `FAILED` — **a failure does not trigger `ENDED`**.
- Error details for `FAILED` come from `setOnErrorListener` (the `error` argument); keep `lastError` in `onError` for the state handler to display.
- `onError` can also fire while the task is still `ACTIVE` (for example, an asynchronous command failure); do not treat every error as terminal.
- State and errors have no snapshot API; keep the latest value in the callback if you need to display it.

- Runtime errors are reported through `setOnErrorListener`; `error.code` is stable (see the API reference).
- The service does **not** return an end reason in this version: `endReason` is `user_end`
  only when the caller invokes `stop()`; other endings (expiry, disconnect, etc.) are empty.
- `onAutoplayBlocked` means remote audio was blocked by the browser's autoplay policy
  and needs a user gesture to resume.

### 7.1 Logging and Troubleshooting

Call `client.setLogger(fn)` to get process logs suitable for troubleshooting (**no userSig, RTC token,
or persona content is logged**):

```
→ CreateAvatarEffect requestId=req-a1b2c3
← CreateAvatarEffect requestId=srv-789 ok
Task created: taskId=T-1 status=connecting
RTC info: room=room_123 user=audience_001 expireAt=1793003600
State: creating → initializing
Query: status=on_live expire=1793007200
State: initializing → active
Joined the TRTC room (room=room_123 user=audience_001)
Microphone uplink started
Task is live (billing started, expires 1793007200)
Action sent: ModifyAvatarEffect (textControl)
← ModifyAvatarEffect requestId=req-d4e5f6 ok
KeepAlive: ok (status=on_live)
```

When self-managed the SDK does not emit `Joined the TRTC room` or `Microphone uplink started`; audio/video-link logs belong to your own implementation.

Failure lines carry the error code and RequestId:

```
Create failed (code=InvalidParameter requestId=srv-790): bad persona
```

Give the `RequestId` to support to pinpoint that exact request.


---

## 8. FAQ

**No picture?** When **SDK-managed**, make sure `videoContainer` is provided (an element or an element id) and not covered;
the avatar must also be driven before it speaks. When **self-managed**, check your own subscription and rendering.

**Signature errors?** Check that `userSig` is current and `appId` matches; use
`userSigProvider` for long sessions.

**CORS failures?** Direct browser access requires the endpoint to allow cross-origin
requests. If it does not, proxy the endpoint from your own server (the demo ships
an `/api/avatar` proxy).

**Can I pass an existing TRTC engine instance as `trtcSdk`?**
No. `trtcSdk` takes the TRTC **SDK module** (the default export of `import TRTC from 'trtc-sdk-v5'`,
or `window.TRTC`), not the engine instance returned by `TRTC.create()`; the SDK creates and manages
its own engine.

**How do I mute the microphone?**
When **SDK-managed**, the SDK starts the microphone uplink automatically after joining. Call
`client.setMicrophoneMuted(true)` to mute and `false` to resume. The first start triggers the
browser permission prompt; if it fails, the task still works but the real-time avatar cannot hear
the user. When **self-managed**, the microphone is controlled by your own implementation.

**Audio only?** Not supported in this version; the avatar always provides video + audio.

---

## 9. Changelog

> The entries below were compiled from the commit history as an upgrade reference; for an exact
> interface diff, refer to the delivery package of each version.

| Date | Version | Notes |
|---|---|---|
| 2026-12-30 | 1.6.0 | Added the resource-library parameters `avatarResourceName` / `voiceResourceName`; added the creation parameters `vad` (voice activity detection) and `recording`; added the reference-image operations `applyReferenceImages` / `clearReferenceImages` and `updateVoiceResourceName` for changing the voice at runtime; `switchAvatar` supports the new fields `avatarResourceName` / `imageUrl` / `videoResourceNames`. |
| 2026-12-16 | 1.5.0 | Create tasks support the `model` parameter (backend models `AVATAR_VU_V1` / `AVATAR_VU_V2`, default `AVATAR_VU_V2`); added idle-motion configuration `idleMotion` (`TCloudAvatarIdleMotion` / `TCloudAvatarMotion` / `TCloudAvatarMotionScheduling`). |
| 2026-11-26 | 1.4.1 | Unified behaviour across platforms: the built-in room layer is enabled only when `videoContainer` is set — otherwise the SDK never joins the room, plays audio or opens the microphone; added `joinInfo` as the single hand-off point when self-managed. |
| 2026-11-25 | 1.4.0 | General availability: the global region moved to a dedicated backend; diagnostic logs carry a TaskId prefix plus the error code and RequestId. |
