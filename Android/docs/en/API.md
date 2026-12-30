# Real-Time Avatar Android SDK API Reference


> SDK version: 1.6.0
> Platform: Android (Java 8 / minSdk 21)

## 1. Overview

The Real-Time Avatar Android SDK covers the complete real-time avatar flow: creating the task, waiting until it goes live, joining the room, subscribing and rendering, microphone/camera control, reconnection, sending commands and ending it.

With `videoContainer` set the built-in room layer runs automatically (TRTC is provided by the host). Without it the SDK falls back to self-built link integration; the hand-off point is the join information returned by `TCloudAvatarClient.getJoinInfo()`. See the Integration Guide for the flow and caveats.

## 2. API summary

| API / object | Description |
|---|---|
| `TCloudAvatar.createAvatarClient(options)` | Creates a client |
| `client.start()` | Starts the task |
| `client.setOnStateChangeListener(listener)` | State listener |
| `client.setOnErrorListener(listener)` | Error listener |
| `client.setLogger(logger)` | Diagnostic log |
| `client.updateSession()` / `updatePersona()` / `updateVoice()` | Session configuration |
| `client.switchAvatar()` / `resetPose()` | Switch avatar and reset the pose |
| `client.sendText()` / `speak()` / `action()` / `interrupt()` | Drive the avatar |
| `client.getJoinInfo()` | Join information |
| `client.setMicrophoneMuted(boolean[, listener])` | Mutes/unmutes the microphone (room layer required) |
| `client.isMicrophoneMuted()` | Whether the microphone is muted |
| `client.setCameraEnabled(boolean[, listener])` | Starts/stops the camera (room layer required) |
| `client.isCameraEnabled()` | Whether the camera is publishing |
| `client.stop()` | Ends the task and stops billing |

### 2.1 Exports

| Export | Type | Description |
|---|---|---|
| `TCloudAvatar` | class | Entry point |
| `TCloudAvatarOptions` | class | Creation parameters |
| `TCloudAvatarRtcInfo` | class | Task-management authentication |
| `TCloudAvatarClient` | class | Client |
| `TCloudAvatarJoinInfo` | class | Join information issued by the server once live |
| `TCloudAvatarTaskState` | enum | Task state |
| `TCloudAvatarUpdateResult` | enum | Command acceptance result |
| `TCloudAvatarErrorCode` | enum | Error codes |
| `TCloudAvatarError` | exception | Error object |
| `TCloudAvatarModerationLevel` | enum | Moderation level |
| `TCloudAvatarTtsModel` | enum | Speech model |
| `TCloudAvatarModel` | enum | Backend model |
| `TCloudAvatarResolution` | enum | Resolution |
| `TCloudAvatarVideoFit` | enum | Video fill mode |
| `TCloudAvatarActionResultListener` | interface | Async result callback for microphone / camera operations |
| `TCloudAvatarSessionUpdate` | class | Session update |
| `TCloudAvatarLlmConfig` | class | LLM configuration |

## 3. Initialization

### 3.1 Import

Put `tcloud-avatar-android-release.aar` under the module's `libs/` and add it in `build.gradle`:

```gradle
dependencies {
    implementation files('libs/tcloud-avatar-android-release.aar')
}
```

### 3.2 TCloudAvatar.createAvatarClient(options)

Creates an avatar client. It **returns synchronously** with a `TCloudAvatarClient` in state `IDLE`; only validation and assembly happen here — no network request. The task is created after `client.start()`.

Invalid parameters return `null` (synchronous validation; no listener fires).

#### 3.2.1 TCloudAvatarOptions

| Field | Type | Required | Description |
|---|---|---|---|
| `rtcInfo` | `TCloudAvatarRtcInfo` | Yes | Task-management authentication |
| `persona` | String | Yes | Persona description, up to 5,000 UTF-8 characters |
| `avatarResourceName` | String | One of three | Avatar resource name from the resource library (recommended) |
| `resourceId` | String | One of three | Generated avatar asset ID (deprecated, still accepted) |
| `imageUrl` | String | One of three | Real-Time Avatar image URL, public `http(s)` |
| `welcomeMessage` | String | No | Opening-line instruction, up to 200 UTF-8 characters |
| `ttsModel` | `TCloudAvatarTtsModel` | Yes | Speech model: `TCloudAvatarTtsModel.QWEN_OMNI` (`0`) / `TCloudAvatarTtsModel.DOUBAO` (`1`); cannot change after creation |
| `voiceResourceName` | String | No | Voice resource name from the resource library (recommended); mutually exclusive with `voiceId` / `voiceResourceId` |
| `voiceId` | String | No | Preset voice name (from the platform voice library); mutually exclusive with `voiceResourceName` |
| `voiceResourceId` | String | No | Cloned voice ID (deprecated, still accepted); mutually exclusive with `voiceResourceName` |
| `vad` | `TCloudAvatarVadConfig` | No | VAD parameters (`mode` / `threshold` / `audioFinishDelayMs` / `proactiveChatDelayMs`) |
| `recording` | Boolean | No | Whether to record, defaults to `false`; only available with hosted RTC |
| `llmTemperature` | Double | No | Sampling temperature `[0, 2)` |
| `llmMaxTokens` | Integer | No | Max tokens per turn `[1, 65536]` |
| `model` | `TCloudAvatarModel` | No | Backend model: `TCloudAvatarModel.AVATAR_VU_V1` / `TCloudAvatarModel.AVATAR_VU_V2` (default); when omitted, defaults to `AVATAR_VU_V2`; cannot change after creation |
| `resolution` | `TCloudAvatarResolution` | No | Resolution |
| `moderationLevel` | `TCloudAvatarModerationLevel` | No | Moderation level, defaults to `STRICT` |
| `region` | `TCloudAvatarRegion` | No | Service region, defaults to `CN` |
| `videoContainer` | `ViewGroup` | No | Remote video container; setting it enables the built-in room layer |
| `cameraContainer` | `ViewGroup` | No | Local camera preview container; may be null (publish without preview) |
| `videoFit` | `TCloudAvatarVideoFit` | No | Filling mode, defaults to `FIT` |

Exactly one of `avatarResourceName`, `resourceId`, and `imageUrl` must be set; `voiceResourceName` is mutually exclusive with `voiceId` / `voiceResourceId`. Every field has a same-named setter returning the options object for chaining.

**`region` values**

| Enum | Value | Description |
|---|---|---|
| `TCloudAvatarRegion.CN` | `0` | Mainland China (default) |
| `TCloudAvatarRegion.GLOBAL` | `1` | Global |

Overseas services **must explicitly set** `TCloudAvatarRegion.GLOBAL`; otherwise the mainland China backend is used.

#### 3.2.2 TCloudAvatarRtcInfo

| Field | Type | Required | Description |
|---|---|---|---|
| `appId` | String | Yes | SDKAppID of the audio/video application |
| `userId` | String | Yes | Task-management identity, 1–32 chars, letters / digits / `_` / `-` |
| `userSig` | String | Conditional | Task-management signature; required unless `userSigProvider` is set |
| `userSigProvider` | `TCloudAvatarUserSigProvider` | Conditional | Signature provider, called before every request |

#### 3.2.3 Return value

| Type | Description |
|---|---|
| `TCloudAvatarClient` | The client; `null` when parameters are invalid |

#### 3.2.4 Example

```java
TCloudAvatarOptions options = new TCloudAvatarOptions()
        .setRtcInfo(new TCloudAvatarRtcInfo()
                .setAppId("1400000000")
                .setUserId("user_001")
                .setUserSig("<task-management signature>"))
        .setPersona("You are Tina, warm and concise.")
        .setImageUrl("https://example.com/avatar.png")
        .setWelcomeMessage("Greet the user warmly")
        .setTtsModel(TCloudAvatarTtsModel.DOUBAO)
        .setVoiceId("Tina");

TCloudAvatarClient client = TCloudAvatar.createAvatarClient(options);
```

## 4. Client

### 4.1 Listeners and start

```java
client.setOnStateChangeListener((state, endReason) -> {
    if (state == TCloudAvatarTaskState.ACTIVE) {
        // Live; commands can be sent now
        TCloudAvatarJoinInfo rtc = client.getJoinInfo();
    }
});
client.setOnErrorListener((message, error) -> Log.e("avatar", message + " " + error.getCode()));
client.setLogger(msg -> Log.d("avatar", msg));
client.start();
```

Register listeners and the logger first, then call `start()`. Receiving `ACTIVE` means live; errors arrive only through `onError` — there is no separate ready/failure callback.

> Each log entry is a single line of text; the task id appears only on the `Task created: taskId=…` line, and other lines carry no prefix.

### 4.2 Identity and state

| Method | Description |
|---|---|
| `getTaskId()` | Task id, opaque; pass it through |
| `getRemainingSeconds()` | Seconds remaining; 0 before creation completes |
| `getJoinInfo()` | Join information; guaranteed after `ACTIVE` |
| `getState()` | Current state |
| `getEndReason()` | End reason; empty while not ended |

### 4.3 Session configuration

`updateSession(TCloudAvatarSessionUpdate)` may combine persona (`persona`), voice (`voiceResourceName` / `voiceId` / `voiceResourceId`) and LLM (`llmConfig`: `temperature` / `maxTokens`) updates; `updatePersona(String)`, `updateVoice(String)`, and `updateVoiceResourceName(String)` are shortcuts.

### 4.4 Switch avatar

```java
client.switchAvatar("hy75HErx...", Arrays.asList("https://example.com/avatar.mp4"));
```

The new protocol fields are also supported:

```java
client.switchAvatar(new TCloudAvatarSwitchAvatarOptions()
        .setAvatarResourceName("<avatar-resource-name>")
        .setVideoResourceNames(Arrays.asList("<video-resource-1>")));
client.switchAvatar(new TCloudAvatarSwitchAvatarOptions()
        .setImageUrl("https://example.com/avatar.png"));
```

Provide exactly one of `avatarResourceName` (recommended), `imageUrl`, and legacy `resourceId`; do not mix the new fields with legacy `resourceId` / `videos`.

### 4.4.1 Reference images

- `applyReferenceImages(List<TCloudAvatarReferenceImage>)`: applies 1–3 reference images. Each item needs exactly one of `resourceName` / `imageUrl`, `imageId` (1–64 chars, unique in one request), `sceneType` (`TCloudAvatarRefImageSceneType`: `HANDHELD` / `OUTFIT` / `BACKGROUND`), and optional `description` (≤1000 chars).
- `clearReferenceImages()`: clears all reference images.

Both return `TCloudAvatarUpdateResult`, confirming local dispatch only; the rendering result is not returned synchronously.

### 4.5 Reset pose

`resetPose()` returns the avatar to its default posture.

### 4.6 Text-driven commands

| Method | qwen_omni (`TCloudAvatarTtsModel.QWEN_OMNI`) | doubao (`TCloudAvatarTtsModel.DOUBAO`) |
|---|---|---|
| `sendText(text, action)` | Supported | Not supported |
| `speak(text)` | Not supported | Supported |
| `action(prompt)` | Supported | Supported |
| `interrupt()` | Supported | Supported |

Unsupported combinations return `REJECTED` locally and never hit the network.

### 4.7 Stop

`stop()` sends the stop request and stops billing; it is idempotent. Ending is observed as `ENDED` on the state listener; `stop()` has no completion callback.

### 4.8 Local microphone

With `videoContainer` set, the SDK starts the microphone uplink automatically after joining (the host must have granted `RECORD_AUDIO`). A failure does not end the task; it is reported through `onError`. Control is available only while the task is `ACTIVE`; calls made before the room layer is ready are queued.

| Method | Description |
|---|---|
| `setMicrophoneMuted(boolean muted)` | Mutes or resumes the uplink; it stops the uplink only and does not release the capture device. Without the room layer, or before `ACTIVE`, the error is reported through `onError` as `INVALID_REQUEST` |
| `setMicrophoneMuted(boolean muted, TCloudAvatarActionResultListener listener)` | Same, with the result delivered to `listener`: `onSuccess()`, or `onError(message, error)`. Without a listener, errors go to `onError` |
| `isMicrophoneMuted()` | Whether the microphone is muted; returns `true` when the room layer is disabled or the microphone has not started |

### 4.9 Local camera

The camera is off by default. When enabled it is published to the room for video interaction; the first enable requests camera permission. The local preview renders into `cameraContainer`; without the container it publishes without a local preview.

| Method | Description |
|---|---|
| `setCameraEnabled(boolean enabled)` | Starts or stops the camera. Only available while the task is `ACTIVE`; calls are queued until the room layer is ready. Without the room layer, or when permission is denied, `onError` reports `INVALID_REQUEST` / `SERVICE_UNAVAILABLE` |
| `setCameraEnabled(boolean enabled, TCloudAvatarActionResultListener listener)` | Same, with the result delivered to `listener` |
| `isCameraEnabled()` | Whether the camera is capturing and publishing; returns `false` when the room layer is disabled |


## 5. Enums and errors

### 5.1 Task state

| Value | Code | Description |
|---|---|---|
| `IDLE` | 0 | Not started |
| `CREATING` | 1 | Creating |
| `INITIALIZING` | 2 | Created, waiting to go live |
| `ACTIVE` | 3 | Live and **being billed** |
| `ENDING` | 4 | Ending |
| `ENDED` | 5 | Ended |
| `FAILED` | 6 | Failed |

### 5.2 Update result

| Value | Code | Description |
|---|---|---|
| `ACCEPTED` | 0 | Sent; **not proof the server applied it** |
| `NOT_READY` | 1 | Not live yet; queue and retry |
| `REJECTED` | 2 | Local validation failed |
| `RELEASED` | 3 | Task already ended |

### 5.3 Error codes

| Value | Code | Retryable |
|---|---|---|
| `SERVICE_UNAVAILABLE` | 0 | Yes |
| `SIGNATURE_INVALID` | 1 | No |
| `INVALID_REQUEST` | 2 | No |
| `CONCURRENCY_LIMIT` | 3 | No |
| `RESOURCE_UNAVAILABLE` | 4 | Yes |
| `SESSION_NOT_FOUND` | 5 | No |

`TCloudAvatarError.getDetail()` is for troubleshooting logs only; never show it to end users.

### 5.4 Moderation

`STRICT` (default) / `OFF`. `OFF` may still be raised to `STRICT` by the server policy.

### 5.5 Enum values

The members of `TCloudAvatarTtsModel` (`QWEN_OMNI` is `0`, `DOUBAO` is `1`), `TCloudAvatarModel` (`AVATAR_VU_V1` / `AVATAR_VU_V2`), and `TCloudAvatarResolution` are the protocol values themselves; read them with `getCode()` / `getValue()`.

## 6. Join information

`TCloudAvatarJoinInfo` is issued by the server once the task is live and is a different credential from the task-management one:

| Field | Description |
|---|---|
| `getAppId()` | Application id (TRTC SDKAppID; convert to a number when joining) |
| `getChannelId()` | Room/channel id (TRTC joins by **string room id**) |
| `getUserId()` | The **client's** join identity |
| `getToken()` | Join token |
| `getTokenExpireAt()` | Expiry as a Unix timestamp; 0 when unknown |

The avatar's user ID is not part of the public contract; subscribe to the main video and audio that appear in the room.

## 7. Threading and lifecycle

- Callbacks are delivered on the **main thread** by default.
- The SDK uses its own daemon thread for network and timers; it never blocks the caller.
- The SDK does not observe foreground/background. If the app is suspended or killed, the server ends the task and stops billing after the heartbeat timeout; call `stop()` when the user leaves if you want it ended immediately.
