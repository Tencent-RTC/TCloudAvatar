# Real-Time Avatar iOS SDK API Reference


> SDK version: 1.5.0
> Platform: iOS (Objective-C; callable from Swift)

## 1. Overview

The Real-Time Avatar iOS SDK covers the complete real-time avatar flow: creating the task, waiting until it goes live, joining the room, subscribing and rendering, microphone/camera control, reconnection, sending commands and ending it.

With `videoContainer` set the built-in room layer runs automatically (TRTC is provided by the host). Without it the SDK falls back to self-built link integration; the hand-off point is the join information returned by `TCloudAvatarClient.joinInfo`. See the Integration Guide for the flow and caveats.

## 2. API summary

| API / object | Description |
|---|---|
| `TCloudAvatar.createAvatarClient:` | Creates a client |
| `client.start` | Starts the task |
| `client.onStateChangeListener` | State listener |
| `client.onErrorListener` | Error listener |
| `client.logger` | Diagnostic log |
| `updateSession:` / `updatePersona:` / `updateVoice:` | Session configuration |
| `switchAvatar:videos:` / `resetPose` | Switch avatar and reset the pose |
| `sendText:action:` / `speak:` / `action:` / `interrupt` | Drive the avatar |
| `client.joinInfo` | Join information |
| `client.isMicrophoneMuted` / `setMicrophoneMuted:completion:` | Microphone mute state and control (room layer required) |
| `client.isCameraEnabled` / `setCameraEnabled:completion:` | Camera state and control (room layer required) |
| `client.stop` | Ends the task and stops billing |

### 2.1 Exports

| Export | Type | Description |
|---|---|---|
| `TCloudAvatar` | class | Entry point |
| `TCloudAvatarOptions` | class | Creation parameters |
| `TCloudAvatarRtcInfo` | class | Task-management authentication |
| `TCloudAvatarClient` | class | Client |
| `TCloudAvatarJoinInfo` | class | Join information issued by the server |
| `TCloudAvatarTaskState` | enum | Task state |
| `TCloudAvatarUpdateResult` | enum | Command acceptance result |
| `TCloudAvatarErrorCode` | enum | Error codes |
| `TCloudAvatarError` | NSError | Error object |
| `TCloudAvatarModerationLevel` | enum | Moderation level |
| `TCloudAvatarVideoFit` | enum | Video fill mode |
| `TCloudAvatarActionResultCompletion` | block | Result callback for microphone / camera operations |
| `TCloudAvatarSessionUpdate` | class | Session update |
| `TCloudAvatarLlmConfig` | class | LLM configuration |
| `TCloudAvatarIdleMotion` / `TCloudAvatarMotion` / `TCloudAvatarMotionScheduling` | class | Idle motion configuration |

## 3. Initialization

### 3.1 Import

Add `TCloudAvatar.xcframework` to your project and import it as a framework:

```objc
#import <TCloudAvatar/TCloudAvatar.h>
```

### 3.2 TCloudAvatar.createAvatarClient:

Creates an avatar client. It **returns synchronously** with a `TCloudAvatarClient` in state `Idle`; only validation and assembly happen here — no network request. The task is created after `start`.

Invalid parameters return `nil` (synchronous validation; no listener fires).

#### 3.2.1 TCloudAvatarOptions

| Field | Type | Required | Description |
|---|---|---|---|
| `rtcInfo` | `TCloudAvatarRtcInfo` | Yes | Task-management authentication |
| `persona` | NSString | Yes | Persona description, up to 5,000 UTF-8 characters |
| `resourceId` | NSString | One of two | Generated avatar asset ID, from the "create avatar asset" interface's `ResourceId` |
| `imageUrl` | NSString | One of two | Real-Time Avatar image URL, public `http(s)` |
| `welcomeMessage` | NSString | No | Opening-line instruction, up to 200 UTF-8 characters |
| `idleMotion` | `TCloudAvatarIdleMotion *` | No | Idle motion configuration, see 3.2.2; `nil` omits it; applies only at creation time and cannot be changed while running |
| `ttsModel` | `TCloudAvatarTtsModel` | Yes | Speech model: `TCloudAvatarTtsModelQwenOmni` (`0`) / `TCloudAvatarTtsModelDoubao` (`1`); cannot change after creation |
| `voiceId` | NSString | No | Preset voice name (from the platform voice library); one of voiceId / cloned voice is required at creation (the demo fills a recommended voice when empty) |
| `voiceResourceId` | NSString | No | Cloned voice ID, from the "create cloned voice" interface's `ResourceId`; mutually exclusive with `voiceId` |
| `llmTemperature` | NSNumber | No | Sampling temperature `[0, 2)` |
| `llmMaxTokens` | NSNumber | No | Max tokens per turn `[1, 65536]` |
| `model` | NSString | No | Backend model: `TCloudAvatarModelAvatarVuV1` (`avatar_vu_v1`) / `TCloudAvatarModelAvatarVuV2` (`avatar_vu_v2`, default); defaults to `TCloudAvatarModelAvatarVuV2` when omitted; cannot change after creation |
| `resolution` | NSString | No | Resolution: `TCloudAvatarResolution720p` (default) / `1080p` / `2K` |
| `moderationLevel` | `TCloudAvatarModerationLevel` | No | Moderation level, defaults to `Strict` |
| `region` | `TCloudAvatarRegion` | No | Service region, defaults to `TCloudAvatarRegionCN` |
| `videoContainer` | `UIView` | No | Remote video container; setting it enables the built-in room layer |
| `cameraContainer` | `UIView` | No | Local camera preview container; may be nil |
| `videoFit` | `TCloudAvatarVideoFit` | No | Filling mode, defaults to `Fit` |
| `callbackQueue` | dispatch_queue_t | No | Callback queue, defaults to main |

Exactly one of `resourceId` and `imageUrl` must be set.

**`region` values**

| Enum | Value | Description |
|---|---|---|
| `TCloudAvatarRegionCN` | `0` | Mainland China (default) |
| `TCloudAvatarRegionGlobal` | `1` | Global |

Overseas services **must explicitly set** `TCloudAvatarRegionGlobal`; otherwise the mainland China backend is used.

#### 3.2.2 TCloudAvatarIdleMotion

Idle motion configuration. **Applies only at task creation and cannot be changed while running**; leaving `options.idleMotion` as `nil` does not configure idle motions.

| Field | Type | Required | Description |
|---|---|---|---|
| `enabled` | `NSNumber *` | No | Whether idle motions are enabled; `nil` is treated as enabled, `@NO` explicitly disables them |
| `recommend` | `NSString *` | No | Recommendation mode: `@"random"` (weighted random) / `@"intelligent"` (persona- and conversation-aware) |
| `motions` | `NSArray<TCloudAvatarMotion *> *` | No | Custom motion list, up to 50 entries (out-of-range values are rejected by the server) |
| `motions[].name` | `NSString *` | No | Motion display name, up to 200 characters |
| `motions[].content` | `NSString *` | No | Motion content description, 1–200 characters |
| `motions[].weight` | `NSNumber *` | No | Selection weight in `[0.1, 10]`, defaults to `1` (out-of-range values are rejected by the server) |
| `motions[].motionDescription` | `NSString *` | No | Scenario description used by `intelligent` recommendation, up to 100 characters |
| `scheduling` | `TCloudAvatarMotionScheduling *` | No | Scheduling parameters |
| `scheduling.motionInterval` | `NSNumber *` | No | Interval between two motions (seconds) in `[5, 60]`, defaults to `10` (out-of-range values are rejected by the server) |
| `scheduling.restAfterMotion` | `NSNumber *` | No | Rest duration after a motion (seconds) in `[1, 60]`, defaults to `5` (out-of-range values are rejected by the server) |

```objc
TCloudAvatarMotion *nod = [[TCloudAvatarMotion alloc] init];
nod.name = @"Nod";
nod.content = @"Nod gently";
nod.weight = @2;
nod.motionDescription = @"When agreeing or confirming";

TCloudAvatarMotionScheduling *scheduling = [[TCloudAvatarMotionScheduling alloc] init];
scheduling.motionInterval = @12;
scheduling.restAfterMotion = @4;

TCloudAvatarIdleMotion *idleMotion = [[TCloudAvatarIdleMotion alloc] init];
idleMotion.enabled = @YES;
idleMotion.recommend = @"random";
idleMotion.motions = @[nod];
idleMotion.scheduling = scheduling;

options.idleMotion = idleMotion;
```

#### 3.2.3 TCloudAvatarRtcInfo

| Field | Type | Required | Description |
|---|---|---|---|
| `appId` | NSString | Yes | SDKAppID of the audio/video application |
| `userId` | NSString | Yes | Task-management identity, 1–32 chars, letters / digits / `_` / `-` |
| `userSig` | NSString | Conditional | Task-management signature; required unless `userSigProvider` is set |
| `userSigProvider` | block | Conditional | Signature provider, called before every request |

#### 3.2.4 Return value

| Type | Description |
|---|---|
| `TCloudAvatarClient` | The client; `nil` when parameters are invalid |

#### 3.2.5 Example

```objc
TCloudAvatarRtcInfo *rtc = [[TCloudAvatarRtcInfo alloc] initWithAppId:@"1400000000"
                                                               userId:@"user_001"
                                                              userSig:userSig];
TCloudAvatarOptions *options = [[TCloudAvatarOptions alloc] initWithRtcInfo:rtc
                                                                    persona:@"You are Tina, warm and concise."
                                                                   ttsModel:TCloudAvatarTtsModelDoubao];
options.imageUrl = @"https://example.com/avatar.png";
options.welcomeMessage = @"Greet the user warmly";
options.voiceId = @"Tina";

TCloudAvatarClient *client = [TCloudAvatar createAvatarClient:options];
```

## 4. Client

### 4.1 Listeners and start

```objc
client.onStateChangeListener = ^(TCloudAvatarTaskState state, NSString *endReason) {
    if (state == TCloudAvatarTaskStateActive) {
        // Live; commands can be sent now
        TCloudAvatarJoinInfo *rtc = client.joinInfo;
    }
};
client.onErrorListener = ^(NSString *message, TCloudAvatarError *error) {
    NSLog(@"%@ %@", message, TCloudAvatarErrorCodeName(error.code));
};
client.logger = ^(NSString *message) { NSLog(@"[avatar] %@", message); };
[client start];
```

Register listeners and the logger first, then call `start`. Receiving `Active` means live; errors arrive only through `onErrorListener`.

> Each log entry is a single line of text; the task id appears only on the `Task created: taskId=…` line, and other lines carry no prefix.

### 4.2 Identity and state

| Property / method | Description |
|---|---|
| `taskId` | Task id, opaque; pass it through |
| `remainingSeconds` | Seconds remaining; 0 before creation completes |
| `joinInfo` | Join information; guaranteed after `Active` |
| `state` | Current state |
| `endReason` | End reason; empty while not ended |

### 4.3 Session configuration

`updateSession:` may combine persona (`persona`), voice (`voiceId` / `voiceResourceId`) and LLM (`llmConfig`: `temperature` / `maxTokens`) updates; `updatePersona:` and `updateVoice:` are shortcuts.

### 4.4 Switch avatar

```objc
[client switchAvatar:@"hy75HErx..." videos:@[@"https://example.com/avatar.mp4"]];
```

`resourceId` is the avatar asset ID; at least one switch video is required and each must be a public `http(s)` URL.

### 4.5 Reset pose

`resetPose` returns the avatar to its default posture.

### 4.6 Text-driven commands

| Method | qwen_omni (`TCloudAvatarTtsModelQwenOmni`) | doubao (`TCloudAvatarTtsModelDoubao`) |
|---|---|---|
| `sendText:action:` | Supported | Not supported |
| `speak:` | Not supported | Supported |
| `action:` | Supported | Supported |
| `interrupt` | Supported | Supported |

Unsupported combinations return `Rejected` locally and never hit the network.

### 4.7 Stop

`stop` sends the stop request and stops billing; it is idempotent. Ending is observed as `Ended` on the state listener; `stop` has no completion callback.

### 4.8 Local microphone

With `videoContainer` set, the SDK starts the microphone uplink automatically after joining (the host must provide `NSMicrophoneUsageDescription`). A failure does not end the task; it is reported through `onErrorListener`. Control is available only while the task is `Active`; calls made before the room layer is ready are queued.

| Method | Description |
|---|---|
| `setMicrophoneMuted:completion:` | Mutes or resumes the uplink; it stops the uplink only and does not release the capture device. Without the room layer, or before `Active`, the error is reported through `onErrorListener` as `InvalidRequest` |
| `isMicrophoneMuted` | Whether the microphone is muted; `YES` when the room layer is disabled or the microphone has not started |

`completion` has type `TCloudAvatarActionResultCompletion`: `(TCloudAvatarError * _Nullable error)`. A `nil` `error` means success; pass `nil` for no completion, in which case errors go to `onErrorListener`.

### 4.9 Local camera

The camera is off by default. When enabled it is published to the room for video interaction; the first enable requests camera permission. The local preview renders into `cameraContainer`; without the container it publishes without a local preview.

| Method | Description |
|---|---|
| `setCameraEnabled:completion:` | Starts or stops the camera. Only available while the task is `Active`; calls are queued until the room layer is ready. Without the room layer, or when permission is denied, `onErrorListener` reports `InvalidRequest` / `ServiceUnavailable` |
| `isCameraEnabled` | Whether the camera is capturing and publishing; `NO` when the room layer is disabled |


## 5. Enums and errors

### 5.1 Task state

| Value | Code | Description |
|---|---|---|
| `Idle` | 0 | Not started |
| `Creating` | 1 | Creating |
| `Initializing` | 2 | Created, waiting to go live |
| `Active` | 3 | Live and **being billed** |
| `Ending` | 4 | Ending |
| `Ended` | 5 | Ended |
| `Failed` | 6 | Failed |

### 5.2 Update result

| Value | Code | Description |
|---|---|---|
| `Accepted` | 0 | Sent; **not proof the server applied it** |
| `NotReady` | 1 | Not live yet; queue and retry |
| `Rejected` | 2 | Local validation failed |
| `Released` | 3 | Task already ended |

### 5.3 Error codes

| Value | Code | Retryable |
|---|---|---|
| `ServiceUnavailable` | 0 | Yes |
| `SignatureInvalid` | 1 | No |
| `InvalidRequest` | 2 | No |
| `ConcurrencyLimit` | 3 | No |
| `ResourceUnavailable` | 4 | Yes |
| `SessionNotFound` | 5 | No |

`TCloudAvatarError.detail` is for troubleshooting logs only; never show it to end users.

### 5.4 Moderation

`Strict` (default) / `Off`. `Off` may still be raised to `Strict` by the server policy.

### 5.5 Speech model, backend model, and resolution values

`TCloudAvatarTtsModelQwenOmni` (`0`) and `TCloudAvatarTtsModelDoubao` (`1`) are the speech model values; `TCloudAvatarModelAvatarVuV1` (`@"avatar_vu_v1"`) and `TCloudAvatarModelAvatarVuV2` (`@"avatar_vu_v2"`) are the backend model values; `TCloudAvatarResolution720p`, `TCloudAvatarResolution1080p` and `TCloudAvatarResolution2K` are the resolution values.

## 6. Join information

`TCloudAvatarJoinInfo` is issued by the server once the task is live and is a different credential from the task-management one:

| Field | Description |
|---|---|
| `appId` | Application id (TRTC SDKAppID; convert to a number when joining) |
| `channelId` | Room/channel id (TRTC joins by **string room id**) |
| `userId` | The **client's** join identity |
| `token` | Join token |
| `tokenExpireAt` | Expiry as a Unix timestamp; 0 when unknown |

The avatar's user ID is not part of the public contract; subscribe to the main video and audio that appear in the room.

## 7. Threading and lifecycle

- Callbacks are delivered on the **main queue** by default; `callbackQueue` can override it.
- The SDK uses its own serial queue for network and timers; it never blocks the caller.
- The SDK does not observe foreground/background. If the app is suspended or killed, the server ends the task and stops billing after the heartbeat timeout; call `stop` when the user leaves if you want it ended immediately.

## 8. Changelog

| Version | Release date | Changes |
|---|---|---|
| 1.5.0 | 2026-12-22 | **Idle motion configuration**: Added `idleMotion` (`TCloudAvatarIdleMotion` / `TCloudAvatarMotion` / `TCloudAvatarMotionScheduling`) with enable/disable toggle, random or intelligent recommendation, custom motion list (name, content, weight, scenario description), and interval/rest scheduling; applies only at task creation and cannot be changed while running.<br>**Backend model switching**: Added `model` (`TCloudAvatarModelAvatarVuV1` / `TCloudAvatarModelAvatarVuV2`, wire values `avatar_vu_v1` / `avatar_vu_v2`); iOS defaults to `avatar_vu_v2` and can explicitly switch back to the legacy model. |
