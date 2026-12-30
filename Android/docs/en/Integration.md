# Real-Time Avatar Android SDK · Integration Guide

> **Last updated**: 2026-12-30　　**SDK version**: 1.6.0　　**Applies to**: Android 5.0 (API 21) or later

This guide is written for integration engineers and explains how to embed the real-time avatar
capability into an Android app. For parameters, return values, states and error codes, see the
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
| **Self-managed** | Leave `videoContainer` unset and build on `getJoinInfo()` | You already have an RTC stack, or need custom layouts or other members in the same room |

> **⚠️ Never mix the two credential sets**: `rtcInfo` is only for task management, `joinInfo` only
> for joining the room. This is the most common integration mistake — see 6.1.

### 1.2 Responsibilities and Hand-off Between the Two Links

| | Task management | Audio/video link |
|---|---|---|
| What it does | Create the task, wait until live, keep-alive, commands, stop billing | Join the room, subscribe to the avatar's video and audio, microphone uplink, rendering, reconnection |
| Credentials | `rtcInfo.userId` / `rtcInfo.userSig` | `getJoinInfo()`'s `userId` / `channelId` / `token` |
| Available | After calling `start()` | After the state becomes `ACTIVE` |
| Owned by | The SDK | SDK-managed: the SDK; self-managed: you |

The two credential sets must never be mixed. `getJoinInfo()` is the only hand-off point between them.

#### Mode 1: SDK-managed

Setting `videoContainer` enables the built-in room layer. After `ACTIVE`, the SDK automatically:

- joins the room with the server-issued join information;
- subscribes to the avatar's video, renders it into `videoContainer`, and plays the avatar's audio;
- starts the microphone uplink so the real-time avatar can hear the user;
- reconnects and re-subscribes after a network drop.

`cameraContainer` sets the optional local camera preview.

#### Mode 2: Self-managed

When `videoContainer` is not set, the SDK only handles task management:

- it does not touch any real-time audio/video library; the host does not need TRTC;
- no room join, subscription, rendering, audio playback, or microphone uplink;
- `setMicrophoneMuted` / `setCameraEnabled` report `INVALID_REQUEST` through `onError`; `isMicrophoneMuted()` is `true` and `isCameraEnabled()` is `false`.

After `ACTIVE`, read `getJoinInfo()` and handle joining, subscription, rendering, microphone uplink, and reconnection yourself.

### 1.3 Choosing a Mode

| Your situation | Recommendation |
|---|---|
| You only display the avatar and can let the SDK manage the room and microphone | **SDK-managed** |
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
| OS | Android 5.0 (API 21) or later |
| Language | Java 8 syntax; callable directly from Kotlin |
| Permissions | Runtime permissions `RECORD_AUDIO` and `CAMERA` are requested by the host (**SDK-managed** only) |
| Network | Public internet access; the appearance image must be reachable by the service |
| Third-party dependencies | **None** for task management (platform JSON and networking only); **SDK-managed** needs TRTC from the host |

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

### 3.1 Adding the aar

Use the aar from the delivery package:

```gradle
dependencies {
    implementation files('libs/tcloud-avatar-android-release.aar')
}
```

### 3.2 Real-time audio/video SDK

The room layer needs TRTC, which the host declares; the SDK does not bundle it (not required when self-managed):

```gradle
dependencies {
    implementation 'com.tencent.liteav:LiteAVSDK_TRTC:<your version>'
}
```

`LiteAVSDK_TRTC` is published on Maven Central, so no extra repository is needed if `mavenCentral()` is already declared. However, Maven Central is often slow or unreachable from mainland China, so adding the Tencent Cloud mirror (which proxies Maven Central) is recommended:

```gradle
repositories {
    maven { url 'https://mirrors.tencent.com/nexus/repository/maven-public' }
}
```

> With AGP 7.0+, declare repositories in `dependencyResolutionManagement` in `settings.gradle`.

### 3.3 ProGuard / R8 configuration

The SDK's AAR ships consumer ProGuard rules (merged automatically by the Android Gradle Plugin). Once your release build enables code shrinking and obfuscation, the SDK's public API is kept automatically — **no manual keep rules are required**.

**Gradle configuration example**

```gradle
android {
    buildTypes {
        release {
            minifyEnabled true
            proguardFiles getDefaultProguardFile('proguard-android-optimize.txt'), 'proguard-rules.pro'
        }
    }
}
```

With `minifyEnabled true` enabled (AGP uses R8 by default; legacy ProGuard is also supported), no changes to `proguard-rules.pro` are needed.

**Notes**

- Do not remove or override the AAR's consumer rules, and do not shrink or rename the public classes and interfaces under `com.tencent.cloudavatar` (such as `TCloudAvatar`, `TCloudAvatarClient`, `TCloudAvatarOptions`, `TCloudAvatarSessionUpdate`, `TCloudAvatarLlmConfig`, `TCloudAvatarIdleMotion`, the enums, and the listener interfaces).
- If you use an unconventional integration flow (for example merging or repackaging the AAR yourself, or obfuscating the SDK separately), make sure those public classes and interfaces are kept. You can use:

  ```proguard
  -keep public class com.tencent.cloudavatar.* { public *; }
  -keep public interface com.tencent.cloudavatar.* { *; }
  ```

- TRTC is a host dependency (not bundled in the AAR and provided by the host). The SDK already declares `-dontwarn com.tencent.trtc.**` and `-dontwarn com.tencent.rtmp.**`; projects that do not include TRTC will not fail to build, and projects that are **SDK-managed** must provide the TRTC dependency themselves.
- If you see `NoSuchMethodError`, `NoSuchFieldError`, or missing `com.tencent.cloudavatar.*` classes after enabling obfuscation, check: whether your custom `proguardFiles` prevents the AAR's consumer rules from taking effect; whether you added `-keep` / `-dontwarn` rules that conflict with the SDK; whether a repackaging tool strips the SDK's public classes.

## 4. Quick Start

> See 1.2 and 1.3 for the responsibilities and how to choose.

### 4.1 SDK-managed

#### 4.1.1 Create and Wait

```java
TCloudAvatarOptions options = new TCloudAvatarOptions()
        .setRtcInfo(new TCloudAvatarRtcInfo()
                .setAppId("1400000000")
                .setUserId("user_001")
                .setUserSig("<task-management userSig>"))
        .setPersona("You are Sweet Tina, warm and concise.")
        .setImageUrl("https://example.com/avatar.png")
        .setWelcomeMessage("Greet the audience warmly")
        .setTtsModel(TCloudAvatarTtsModel.DOUBAO)
        .setVoiceId("Tina")
        .setVideoContainer(remoteContainer)   // ViewGroup: enables the room layer and rendering
        .setCameraContainer(cameraContainer); // optional local camera preview

TCloudAvatarClient client = TCloudAvatar.createAvatarClient(options);

client.setOnStateChangeListener((state, endReason) -> {
    if (state == TCloudAvatarTaskState.ACTIVE) {
        // Live; commands can be sent now
    }
});
client.setOnErrorListener((message, error) -> Log.e("avatar", message + " " + error.getCode()));
client.start();
```

Set listeners and logging before `start()`. `ACTIVE` means "live, ready to use".

> **Overseas services must explicitly set** `.setRegion(TCloudAvatarRegion.GLOBAL)`; otherwise the mainland China backend is used.

#### 4.1.2 Joining, Subscription, and Media

With `videoContainer` set, on `ACTIVE` the SDK joins with the server-issued credentials, subscribes to the remote video, attaches it to the container, and starts the microphone automatically:

```java
client.setOnStateChangeListener((state, endReason) -> {
    if (state == TCloudAvatarTaskState.ACTIVE) {
        // Live; the SDK is joining, microphone/camera control becomes available shortly
        client.setMicrophoneMuted(false, null);
        client.setCameraEnabled(true, null);
    }
});
```

`setMicrophoneMuted` / `setCameraEnabled` queue until the room is ready, then execute. Reconnection and re-subscription are automatic.

#### 4.1.3 Drive the Real-Time Avatar

```java
client.speak("Hello everyone, welcome to the stream");   // doubao (TCloudAvatarTtsModel.DOUBAO)
client.sendText("Tell me about yourself", null);        // qwen_omni (TCloudAvatarTtsModel.QWEN_OMNI)
client.action("Wave at the audience");
client.interrupt();
```

Capability matrix:

| Command | qwen_omni (`TCloudAvatarTtsModel.QWEN_OMNI`) | doubao (`TCloudAvatarTtsModel.DOUBAO`) |
|---|---|---|
| `sendText` | yes | no |
| `speak` | no | yes |
| `action` | yes | yes |
| `interrupt` | yes | yes |

Unsupported combinations return `REJECTED` locally without sending a request.

#### 4.1.4 Stop

```java
client.stop();   // idempotent; observe the ENDED state for completion
```

### 4.2 Self-managed

#### 4.2.1 JoinInfo Hand-off

Leaving `videoContainer` unset selects **self-managed**. After `ACTIVE`, read the join information from `getJoinInfo()`:

```java
TCloudAvatarJoinInfo rtc = client.getJoinInfo();
// Use rtc.getAppId() / getChannelId() / getUserId() / getToken() with your own RTC stack
```

| Field | Description |
|---|---|
| `getAppId()` | Audio/video application ID |
| `getChannelId()` | Room/channel identifier |
| `getUserId()` | Client-side join identity |
| `getToken()` | Join credential |
| `getTokenExpireAt()` | Credential expiry (Unix seconds); 0 means not provided |

The user ID used by the real-time avatar is not part of the public contract; subscribe to the main video
and audio streams that appear in the room.

#### 4.2.2 What You Own When Self-Managed

When **self-managed**, you implement all of the following:

- joining the room with `getJoinInfo()`;
- subscribing to the avatar's video and audio;
- capturing and publishing the microphone (for voice interaction);
- reconnecting and re-subscribing after a network drop;
- releasing the room when the task ends or the page is destroyed.

The SDK still owns task creation, keep-alive, commands, and stopping.

#### 4.2.3 Notes

- `getJoinInfo()` is guaranteed to be available after `ACTIVE`; re-create the task after the join credential expires;
- `JoinInfo` contains a join credential; do not log it or report it to monitoring;
- When self-managed the SDK provides no `setMicrophoneMuted` / `setCameraEnabled` or video rendering.

## 5. Main Interfaces

| Interface | Description |
|---|---|
| `TCloudAvatar.createAvatarClient(options)` | Creates the client; setting `videoContainer` selects **SDK-managed**, leaving it unset selects **self-managed** |
| `client.start()` | Creates the task and waits until live; success is observed as `ACTIVE` |
| `client.sendText(text, action)` | Conversational drive (`qwen_omni` only) |
| `client.speak(text)` | Announcement drive (`doubao` only) |
| `client.action(name)` / `client.interrupt()` | Drive a motion / interrupt the current speech |
| `client.stop()` | Ends the task and stops billing, idempotent; completion is `ENDED` |
| `client.setMicrophoneMuted(muted, callback)` | Microphone toggle (**SDK-managed** only) |
| `client.setCameraEnabled(enabled, callback)` | Local camera toggle (**SDK-managed** only) |

**Read-only methods**

| Method | Description |
|---|---|
| `getTaskId()` | Task identifier |
| `getJoinInfo()` | Join information; available after `ACTIVE`, the single hand-off point when self-managed |
| `getRemainingSeconds()` | Seconds remaining; `0` before the stream is established |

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

- **Going live (`ACTIVE`) starts billing**; `createAvatarClient` only assembles the object.
- **Keep-alive is the lifeline**: the SDK sends one every **5 seconds** after going live; the
  service ends the task and stops billing if it receives none for **30 seconds**.
- `stop()` is the only way to end the task and stop billing; it is idempotent and completes as `ENDED`.
- **Going to the background does not guarantee the stop request is sent**: the keep-alive timeout is
  the backstop. Call `stop()` explicitly if you need to end immediately.
- A single task has a duration cap; the service ends it when `getRemainingSeconds()` reaches zero.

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

```java
client.setOnErrorListener((message, error) -> {
    switch (error.getCode()) {
        case SIGNATURE_INVALID:
        case INVALID_REQUEST:
            // Do not retry automatically; fix the parameters or signature first
            break;
        case RESOURCE_UNAVAILABLE:
        case SERVICE_UNAVAILABLE:
            // Safe to retry later
            break;
        default:
            break;
    }
});
```

`error.getDetail()` is for your own troubleshooting logs only; do not show it to end users.


---

## 8. FAQ

**Q: The task is `ACTIVE`, but the screen shows nothing.**

- **SDK-managed**: make sure the host includes TRTC and the container size is not zero; join failures are reported through `onError` as `SERVICE_UNAVAILABLE`.
- **Self-managed**: this SDK does not render; join and subscribe yourself with `getJoinInfo()`.

**Q: `start()` stays in `INITIALIZING`?**

The SDK attempts to stop the task and reports `RESOURCE_UNAVAILABLE` through `onError` if the task does not go live within 60 seconds. Check the task status on the service and the network.

**Q: A command returns `NOT_READY`?**

The task is not live yet. Send commands after `ACTIVE`; queue and retry `NOT_READY` commands instead of dropping them.

**Q: How do I avoid continuing billing after forgetting `stop()`?**

The service stops billing before reclaiming the task after the heartbeat timeout. Still, call `stop()` when the `Activity` / `Fragment` is destroyed or moves to the background.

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
