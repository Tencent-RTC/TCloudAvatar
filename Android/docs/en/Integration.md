# Real-Time Avatar Android SDK · Integration Guide


`tcloud-avatar-android` consists of two parts. Decide what each side owns before integrating:

- **Task management**: create the real-time avatar task, wait until live, keep-alive, send commands, stop billing.
- **Audio/video link**: join the RTC room, subscribe to the real-time avatar's video and audio, microphone uplink, rendering.

Task management is always handled by the SDK. The audio/video link has two integration modes:

| Mode | Who owns the audio/video link | When to use |
|---|---|---|
| **Mode A: built-in link integration** | The SDK's built-in room layer | You want an out-of-the-box integration |
| **Mode B: self-built link integration** | Your own stack, using `getJoinInfo()` | You already have an RTC stack |

## 1. Requirements

- Android minSdk 21, Java 8 syntax
- Task management uses platform capabilities (JSON and networking) with no third-party dependencies
- Runtime permissions: `RECORD_AUDIO` and `CAMERA` are requested by the host (Mode A only)

### 1.1 Adding the SDK

Use the aar from the delivery package:

```gradle
dependencies {
    implementation files('libs/tcloud-avatar-android-release.aar')
}
```

### 1.2 Real-time audio/video SDK

The room layer needs TRTC, which the host declares; the SDK does not bundle it (not required in Mode B):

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

### 1.3 ProGuard / R8 configuration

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

- TRTC is a host dependency (not bundled in the AAR and provided by the host). The SDK already declares `-dontwarn com.tencent.trtc.**` and `-dontwarn com.tencent.rtmp.**`; projects that do not include TRTC will not fail to build, and projects using Mode A must provide the TRTC dependency themselves.
- If you see `NoSuchMethodError`, `NoSuchFieldError`, or missing `com.tencent.cloudavatar.*` classes after enabling obfuscation, check: whether your custom `proguardFiles` prevents the AAR's consumer rules from taking effect; whether you added `-keep` / `-dontwarn` rules that conflict with the SDK; whether a repackaging tool strips the SDK's public classes.

## 2. Integration Modes and Responsibilities

### 2.1 Responsibilities

| | Task management | Audio/video link |
|---|---|---|
| What it does | Create the task, wait until live, keep-alive, commands, stop billing | Join the room, subscribe to the avatar's video and audio, microphone uplink, rendering, reconnection |
| Credentials | `rtcInfo.userId` / `rtcInfo.userSig` | `getJoinInfo()`'s `userId` / `channelId` / `token` |
| Available | After calling `start()` | After the state becomes `ACTIVE` |
| Owned by | The SDK | Mode A: the SDK; Mode B: the integrator |

The two credential sets must never be mixed. `getJoinInfo()` is the only hand-off point between them.

### 2.2 Mode A: Built-in Link Integration

Setting `videoContainer` enables the built-in room layer. After `ACTIVE`, the SDK automatically:

- joins the room with the server-issued join information;
- subscribes to the avatar's video, renders it into `videoContainer`, and plays the avatar's audio;
- starts the microphone uplink so the real-time avatar can hear the user;
- reconnects and re-subscribes after a network drop.

`cameraContainer` sets the optional local camera preview.

### 2.3 Mode B: Self-Built Link Integration

When `videoContainer` is not set, the SDK only handles task management:

- it does not touch any real-time audio/video library; the host does not need TRTC;
- no room join, subscription, rendering, audio playback, or microphone uplink;
- `setMicrophoneMuted` / `setCameraEnabled` report `INVALID_REQUEST` through `onError`; `isMicrophoneMuted()` is `true` and `isCameraEnabled()` is `false`.

After `ACTIVE`, read `getJoinInfo()` and handle joining, subscription, rendering, microphone uplink, and reconnection yourself.

### 2.4 Choosing a Mode

| Your situation | Recommendation |
|---|---|
| You only display the avatar and can let the SDK manage the room | Mode A |
| You already have an RTC stack, room lifecycle, or rendering layer | Mode B |
| You need to manage other members or custom layouts in the same room | Mode B |

### 2.5 Integration Sequence

#### 2.5.1 Mode A: Built-in Link Integration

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

#### 2.5.2 Mode B: Self-Built Link Integration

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

## 3. Built-in Link Integration (Mode A)

### 3.1 Create and Wait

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

### 3.2 Joining, Subscription, and Media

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

### 3.3 Drive the Real-Time Avatar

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

### 3.4 Stop

```java
client.stop();   // idempotent; observe the ENDED state for completion
```

## 4. Self-Built Link Integration (Mode B)

### 4.1 JoinInfo Hand-off

Leaving `videoContainer` unset selects Mode B. After `ACTIVE`, read the join information from `getJoinInfo()`:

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

### 4.2 Responsibilities of the Self-Managed Link

In Mode B, the integrator implements all of the following:

- joining the room with `getJoinInfo()`;
- subscribing to the avatar's video and audio;
- capturing and publishing the microphone (for voice interaction);
- reconnecting and re-subscribing after a network drop;
- releasing the room when the task ends or the page is destroyed.

The SDK still owns task creation, keep-alive, commands, and stopping.

### 4.3 Notes

- `getJoinInfo()` is guaranteed to be available after `ACTIVE`; re-create the task after the join credential expires;
- `JoinInfo` contains a join credential; do not log it or report it to monitoring;
- Mode B provides no `setMicrophoneMuted` / `setCameraEnabled` or video rendering.

## 5. Things You Must Know

1. **Keep-alive is vital.** The SDK sends a heartbeat every 5 seconds while live; the service ends the task and stops billing after 30 seconds without one.
2. **Signatures expire.** If the session may outlive your `userSig`, use `setUserSigProvider`: it is called before every request and must return a **cached** current signature (do not perform network I/O in the callback).
3. **Ending is not guaranteed when backgrounded.** The heartbeat timeout is the fallback; call `stop()` when moving to the background if you need an immediate end.
4. **The voice must match the speech model.** On a mismatch, task creation still succeeds and speech fails silently; provide `voiceId` or a cloned `voiceResourceId` — one is required. Choose a voice that matches the model (the demo fills a recommended voice when empty). See [Voice List](VoiceList.md) for all available voice IDs.
5. **Commands have no success receipt.** `ACCEPTED` only means "sent"; failures arrive asynchronously through `onError`.
6. **Join credentials expire.** After `getJoinInfo().getTokenExpireAt()`, re-create the task.

## 6. Errors and Events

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

## 7. FAQ

**Q: The task is `ACTIVE`, but the screen shows nothing.**

- Mode A: make sure the host includes TRTC and the container size is not zero; join failures are reported through `onError` as `SERVICE_UNAVAILABLE`.
- Mode B: this SDK does not render; join and subscribe yourself with `getJoinInfo()`.

**Q: `start()` stays in `INITIALIZING`?**

The SDK attempts to stop the task and reports `RESOURCE_UNAVAILABLE` through `onError` if the task does not go live within 60 seconds. Check the task status on the service and the network.

**Q: A command returns `NOT_READY`?**

The task is not live yet. Send commands after `ACTIVE`; queue and retry `NOT_READY` commands instead of dropping them.

**Q: How do I avoid continuing billing after forgetting `stop()`?**

The service stops billing before reclaiming the task after the heartbeat timeout. Still, call `stop()` when the `Activity` / `Fragment` is destroyed or moves to the background.
