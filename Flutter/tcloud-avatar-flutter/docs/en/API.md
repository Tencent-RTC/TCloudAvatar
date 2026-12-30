# Real-Time Avatar Flutter SDK · API Reference

> SDK version: 1.6.0
> Platforms: Flutter (Android / iOS)

## 1. Overview

The SDK exposes two layers:

- **Task management**: create a real-time avatar task, observe state, obtain join information, send commands, and stop the task.
- **Realtime call**: on top of task management, join the room, subscribe and render the avatar, and publish the microphone.

## 2. API Summary

| API / Object | Description |
|---|---|
| `TCloudAvatarOptions` | Task creation options |
| `TCloudAvatarRtcInfo` | Authentication information |
| `TCloudAvatarIdleMotion` / `TCloudAvatarMotion` / `TCloudAvatarMotionScheduling` | Idle-motion configuration |
| `TCloudAvatarClient` | Task management client |
| `TCloudAvatarJoinInfo` | Room join information |
| `TCloudAvatarRealtime` | Realtime call entry point |
| `TCloudAvatarRealtimeClient` | Realtime call client |
| `TCloudAvatarRealtimeState` | Realtime state snapshot |
| `TCloudAvatarRealtimeView` | Real-Time Avatar render widget |

## 3. Initialization

### 3.1 TCloudAvatarOptions

```dart
TCloudAvatarOptions(
  rtcInfo: TCloudAvatarRtcInfo(
    appId: '1400xxxxxx',
    userId: 'user_001',
    userSig: '<signed by your server>',
  ),
  persona: 'You are Tina…',
  imageUrl: 'https://example.com/avatar.png',
  ttsModel: TCloudAvatarTtsModel.qwenOmni,
  voiceId: 'Tina',
  welcomeMessage: 'Say hello warmly.',
)
```

| Field | Type | Required | Description |
|---|---|---|---|
| `rtcInfo` | `TCloudAvatarRtcInfo` | Yes | Authentication |
| `persona` | `String` | Yes | Persona, up to 5,000 characters |
| `avatarResourceName` | `String?` | One of | Resource-library avatar resource name (recommended) |
| `resourceId` | `String?` | One of | Asset-library avatar ID (deprecated, still accepted) |
| `imageUrl` | `String?` | One of | Public image URL |
| `welcomeMessage` | `String?` | No | Opening instruction, up to 200 characters |
| `idleMotion` | `TCloudAvatarIdleMotion?` | No | Idle-motion configuration; see 3.3. Omit to leave unconfigured; cannot be changed after creation |
| `ttsModel` | `TCloudAvatarTtsModel` | Yes | `qwenOmni` (`0`) / `doubao` (`1`) |
| `voiceResourceName` | `String?` | No | Resource-library voice resource name (mutually exclusive with `voiceId` / `voiceResourceId`) |
| `voiceId` | `String?` | No | Built-in voice |
| `voiceResourceId` | `String?` | No | Cloned voice (deprecated, still accepted) |
| `vad` | `TCloudAvatarVadConfig?` | No | VAD (voice activity / turn detection) configuration |
| `recording` | `bool?` | No | Whether to record, defaults to `false`; only available with hosted RTC |
| `llmTemperature` | `double?` | No | `[0, 2)` |
| `llmMaxTokens` | `int?` | No | `[1, 65536]` |
| `model` | `TCloudAvatarModel?` | No | Backend model: `avatarVuV1` (default) / `avatarVuV2`; omit to use server default, cannot be changed after creation |
| `resolution` | `TCloudAvatarResolution?` | No | `p720` / `p1080` / `p2k` |
| `moderationLevel` | `TCloudAvatarModerationLevel?` | No | `strict` / `off` |
| `region` | `TCloudAvatarRegion` | No | Defaults to `cn` |
| `enableLog` | `bool` | No | Enable diagnostic logs |

Constraints:

- Exactly one of `avatarResourceName` / `resourceId` / `imageUrl` must be provided;
- `voiceResourceName` is mutually exclusive with `voiceId` / `voiceResourceId`; at least one of the three must be provided;
- Invalid options throw `ArgumentError`.

### 3.2 TCloudAvatarRtcInfo

| Field | Type | Description |
|---|---|---|
| `appId` | `String` | Real-time audio/video SDKAppID |
| `userId` | `String` | Auth identity, 1–32 letters, digits, `_`, `-` |
| `userSig` | `String` | Signature issued by your server |

### 3.3 TCloudAvatarIdleMotion

Idle-motion configuration. **It takes effect only at creation time and cannot be hot-updated while the task is running.** Omit `options.idleMotion` to leave idle motions unconfigured.

| Field | Type | Required | Description |
|---|---|---|---|
| `enabled` | `bool?` | No | Whether to enable idle motions; defaults to `true`. Set to `false` to explicitly disable idle motions |
| `recommend` | `String?` | No | Recommendation mode: `random` (weighted random, default) / `intelligent` (based on persona and dialogue) |
| `motions` | `List<TCloudAvatarMotion>?` | No | Custom motions, up to 50 entries |
| `motions[].name` | `String?` | Yes | Display name, up to 200 characters |
| `motions[].content` | `String?` | Yes | Motion text, 1–200 characters |
| `motions[].weight` | `double?` | No | Selection weight in `[0.1, 10]`, default `1`; must be a finite number |
| `motions[].motionDescription` | `String?` | No | Scenario description for this idle motion, used when `recommend` is `intelligent`; up to 100 characters |
| `scheduling` | `TCloudAvatarMotionScheduling?` | No | Motion pacing configuration |
| `scheduling.motionInterval` | `int?` | No | Interval between motions in `[5, 60]` seconds, default `10` |
| `scheduling.restAfterMotion` | `int?` | No | Rest duration after a motion in `[1, 60]` seconds, default `5` |

Constraints and notes:

- `motionDescription` describes when a motion is appropriate, while `content` describes what the motion performs;
- When idle motions are enabled, the SDK automatically uses the custom motion source; no extra configuration is needed;
- **Validation split**: count limits (`motions` ≤ 50), value ranges (`weight` `[0.1, 10]`, `motionInterval` `[5, 60]`, `restAfterMotion` `[1, 60]`), and required combinations are **not validated locally by the SDK — out-of-range values are rejected by the server**;
- **Flutter-side failure modes**:
  - Non-finite `weight` values (`NaN` / `Infinity`) throw `ArgumentError` synchronously in the `TCloudAvatarOptions` constructor;
  - If the serialized idle-motion configuration exceeds 8,192 UTF-8 bytes (or the native payload is structurally invalid), `client.start()` rejects with a `PlatformException` (`INVALID_OPTIONS`) and emits a `TCloudAvatarError` (`TCloudAvatarErrorCode.invalidRequest`) on `errors` and `joinInfo`.

```dart
final options = TCloudAvatarOptions(
  rtcInfo: TCloudAvatarRtcInfo(
    appId: '1400xxxxxx',
    userId: 'user_001',
    userSig: '<signed by your server>',
  ),
  persona: 'You are Tina…',
  imageUrl: 'https://example.com/avatar.png',
  ttsModel: TCloudAvatarTtsModel.qwenOmni,
  voiceId: 'Tina',
  idleMotion: const TCloudAvatarIdleMotion(
    enabled: true,
    recommend: 'random',
    motions: [
      TCloudAvatarMotion(
        name: 'Nod',
        content: 'nod gently',
        weight: 2,
        motionDescription: 'when agreeing or confirming',
      ),
    ],
    scheduling: TCloudAvatarMotionScheduling(
      motionInterval: 10,
      restAfterMotion: 5,
    ),
  ),
);
```

### 3.4 Create a task client

```dart
final client = TCloudAvatarClient.createAvatarClient(options);
```

Returns synchronously without a network request. Only one active client is allowed at a time; creating another throws `StateError` until the previous client is disposed.

## 4. Task Management Client

### 4.1 State and events

| Member | Type | Description |
|---|---|---|
| `states` | `Stream<TCloudAvatarTaskState>` | Task state changes |
| `errors` | `Stream<TCloudAvatarError>` | Asynchronous errors |
| `logs` | `Stream<String>` | Diagnostic logs (requires `enableLog: true`) |

### 4.2 Start and join information

| Method / Property | Returns | Description |
|---|---|---|
| `start()` | `Future<void>` | Starts task creation; completion means the request was sent |
| `joinInfo` | `Future<TCloudAvatarJoinInfo>` | Completes when the task is live; completes with an error on failure |
| `state` | `TCloudAvatarTaskState` | Current state |
| `currentJoinInfo` | `TCloudAvatarJoinInfo?` | Current join information |
| `lastError` | `TCloudAvatarError?` | Most recent error |
| `endReason` | `String?` | End reason |

### 4.3 Commands

| Method | Model | Description |
|---|---|---|
| `speak(String text)` | `doubao` | Speak text |
| `sendText(String text, {bool? action})` | `qwenOmni` | Send dialogue text; `action` allows a motion at the same time, `null` leaves it unspecified |
| `action(String prompt)` | Both | Trigger a motion |
| `interrupt()` | Both | Interrupt current output |
| `updatePersona(String persona)` | Both | Update the persona |
| `updateVoice(String voiceId)` | Both | Switch to another voice of the same model |
| `updateVoiceResourceName(String resourceName)` | Both | Switch to a voice resource name of the same model |
| `updateSession(TCloudAvatarSessionUpdate update)` | Both | Update persona / voice / LLM config in one request |
| `switchAvatar(String resourceId, List<String> videoUrls)` | Both | Switch avatar (legacy fields) |
| `switchAvatarWithOptions(TCloudAvatarSwitchAvatarOptions options)` | Both | Switch avatar (`avatarResourceName` / `imageUrl` / `videoResourceNames`) |
| `applyReferenceImages(List<TCloudAvatarReferenceImage> images)` | Both | Apply 1–3 reference images (`sceneType` is `TCloudAvatarRefImageSceneType.handheld` / `outfit` / `background`) |
| `clearReferenceImages()` | Both | Clear all reference images |
| `resetPose()` | Both | Reset pose |

`TCloudAvatarSessionUpdate` requires at least one field; an empty update is rejected locally (`rejected`):

| Field | Description |
|---|---|
| `persona` | Persona description |
| `voiceId` | Preset voice name |
| `voiceResourceId` | Cloned-voice resource ID (deprecated, still accepted) |
| `voiceResourceName` | Voice resource name (mutually exclusive with `voiceId` / `voiceResourceId`) |
| `llmConfig` | `TCloudAvatarLlmConfig`: `temperature` in `[0, 2)`, `maxTokens` in `[1, 65536]` |

Return value `TCloudAvatarUpdateResult`:

| Value | Description |
|---|---|
| `accepted` | Sent; the server has not necessarily applied it |
| `notReady` | Task not live; queue and retry |
| `rejected` | Local validation failed |
| `released` | Task already ended |

### 4.4 Task information and stop

| Method | Returns | Description |
|---|---|---|
| `getTaskId()` | `Future<String?>` | Task ID |
| `getRemainingSeconds()` | `Future<int>` | Remaining seconds |
| `stop()` | `Future<void>` | End the task and stop billing; idempotent |
| `waitForEnded({Duration timeout})` | `Future<void>` | Wait for `ENDED` |
| `dispose()` | `Future<void>` | Stop if needed and release resources |

## 5. Realtime Call

### 5.1 Entry point

```dart
final client = TCloudAvatarRealtime.createRealtimeClient(
  options,
  trtc: null,                       // Optional; uses the current TRTC engine
  autoStartLocalAudio: true,
  audioQuality: TRTCAudioQuality.speech,
);
```

Returns a `TCloudAvatarRealtimeClient`.

### 5.2 TCloudAvatarRealtimeClient

| Member | Type | Description |
|---|---|---|
| `states` | `Stream<TCloudAvatarRealtimeState>` | State snapshots |
| `currentState` | `TCloudAvatarRealtimeState` | Current snapshot |
| `avatarClient` | `TCloudAvatarClient` | Underlying task client |
| `joinInfo` | `TCloudAvatarJoinInfo?` | Join information |
| `start()` | `Future<TCloudAvatarJoinInfo>` | Create the task, join the room, start the microphone |
| `hangup()` | `Future<void>` | Leave the room and end the task |
| `dispose()` | `Future<void>` | Release resources |
| `muteLocalAudio(bool mute)` | `Future<void>` | Mute or unmute the microphone |
| `setSpeakerphone(bool on)` | `Future<void>` | Speaker / earpiece |
| `interrupt()` | `Future<TCloudAvatarUpdateResult>` | Interrupt |
| `speak(text)` / `sendText(text)` / `action(prompt)` | `Future<TCloudAvatarUpdateResult>` | Forward task commands |
| `bindVideoView(int viewId)` | `void` | Bind a render view (used internally by the widget) |
| `unbindVideoView()` | `void` | Unbind the render view |

### 5.3 TCloudAvatarRealtimeState

| Field | Type | Description |
|---|---|---|
| `taskState` | `TCloudAvatarTaskState` | Task state |
| `roomState` | `TCloudAvatarRoomState` | Room state |
| `avatarUserId` | `String?` | Remote avatar user |
| `joinInfo` | `TCloudAvatarJoinInfo?` | Join information |
| `hasVideo` | `bool` | Whether avatar video is available |
| `lastError` | `TCloudAvatarError?` | Most recent task error |
| `lastTrtcError` | `String?` | Most recent real-time error |
| `rtt` | `int?` | Round-trip time (ms) |
| `downLoss` | `int?` | Downlink packet loss (%) |
| `connectedAt` | `DateTime?` | Room-connected time |
| `isMuted` | `bool` | Local mute state |
| `isSpeakerphone` | `bool` | Speaker state |

`TCloudAvatarRoomState`: `idle`, `connecting`, `connected`, `reconnecting`, `disconnected`, `failed`.

### 5.4 TCloudAvatarRealtimeView

```dart
TCloudAvatarRealtimeView(
  client: client,
  placeholder: const MyPlaceholder(),
)
```

Automatically discovers and renders the avatar's remote video. Shows `placeholder` until video is available.

## 6. Enums and Errors

### 6.1 Task state

| Value | Description |
|---|---|
| `idle` | Not started |
| `creating` | Creating |
| `initializing` | Task created, waiting to go live |
| `active` | Live; billing in progress |
| `ending` | Ending |
| `ended` | Ended |
| `failed` | Failed |

### 6.2 Error codes

| Value | Description | Retryable |
|---|---|---|
| `serviceUnavailable` | Service temporarily unavailable | Yes |
| `signatureInvalid` | Authentication failed | No |
| `invalidRequest` | Invalid parameters | No |
| `concurrencyLimit` | Concurrency limit exceeded | No |
| `resourceUnavailable` | Resource temporarily unavailable | Yes |
| `sessionNotFound` | Task missing or already ended | No |

`TCloudAvatarError` fields: `code`, `message`, `detail`, `retryable`.

> `detail` is for diagnostics only; never show it to end users.

### 6.3 Other enums

| Enum | Values |
|---|---|
| `TCloudAvatarTtsModel` | `qwenOmni` (`0`), `doubao` (`1`) |
| `TCloudAvatarModel` | `avatarVuV1`, `avatarVuV2` |
| `TCloudAvatarRegion` | `cn`, `global` |
| `TCloudAvatarResolution` | `p720`, `p1080`, `p2k` |
| `TCloudAvatarModerationLevel` | `strict`, `off` |
| `TCloudAvatarUpdateResult` | `accepted`, `notReady`, `rejected`, `released` |

## 7. Join Information

`TCloudAvatarJoinInfo`:

| Field | Description |
|---|---|
| `appId` | Real-time audio/video application ID |
| `channelId` | Room ID (string) |
| `userId` | Client identity for joining |
| `token` | Room-join credential |
| `tokenExpireAt` | Expiry time (Unix seconds; 0 means unknown) |

Notes:

- `channelId` must be used as a **string** room ID;
- `token` and `userSig` are different credentials;
- The avatar's own user ID is not part of the public contract; subscribe to the main video and audio in the room.

## 8. Threading and Lifecycle

- All callbacks and state streams are delivered on the Flutter main isolate;
- Only one active task client and one active realtime call are allowed at a time;
- A task is one-shot and cannot be restarted after it ends;
- Billing starts at `ACTIVE` and stops at `ENDED`;
- `dispose()` is idempotent; always call it when the page is disposed.
