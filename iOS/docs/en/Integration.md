# Real-Time Avatar iOS SDK · Integration Guide


`TCloudAvatar` consists of two parts. Decide what each side owns before integrating:

- **Task management**: create the real-time avatar task, wait until live, keep-alive, send commands, stop billing.
- **Audio/video link**: join the RTC room, subscribe to the real-time avatar's video and audio, microphone uplink, rendering.

Task management is always handled by the SDK. The audio/video link has two integration modes:

| Mode | Who owns the audio/video link | When to use |
|---|---|---|
| **Mode A: built-in link integration** | The SDK's built-in room layer | You want an out-of-the-box integration |
| **Mode B: self-built link integration** | Your own stack, using `joinInfo` | You already have an RTC stack |

## 1. Requirements

- iOS 12 or later
- An Objective-C project; Swift projects can call it directly (`TCloudAvatarError` bridges to `NSError`)
- Task management depends only on Foundation + NSURLSession
- The host Info.plist needs `NSMicrophoneUsageDescription` and `NSCameraUsageDescription` (Mode A only)

### 1.1 Adding the SDK

Add `TCloudAvatar.xcframework` to the project and the target's **Frameworks, Libraries, and Embedded Content**, then import it as a framework:

```objc
#import <TCloudAvatar/TCloudAvatar.h>
```

### 1.2 Real-time audio/video SDK

The room layer needs TRTC, declared by the host in the Podfile; the SDK does not bundle it (not required in Mode B):

```ruby
# Podfile
pod 'TXLiteAVSDK_TRTC', :podspec => 'https://liteav.sdk.qcloud.com/pod/liteavsdkspec/TXLiteAVSDK_TRTC.podspec'
```

## 2. Integration Modes and Responsibilities

### 2.1 Responsibilities

| | Task management | Audio/video link |
|---|---|---|
| What it does | Create the task, wait until live, keep-alive, commands, stop billing | Join the room, subscribe to the avatar's video and audio, microphone uplink, rendering, reconnection |
| Credentials | `rtcInfo.userId` / `rtcInfo.userSig` | `joinInfo`'s `userId` / `channelId` / `token` |
| Available | After calling `start` | After the state becomes `Active` |
| Owned by | The SDK | Mode A: the SDK; Mode B: the integrator |

The two credential sets must never be mixed. `joinInfo` is the only hand-off point between them.

### 2.2 Mode A: Built-in Link Integration

Setting `videoContainer` enables the built-in room layer. After `Active`, the SDK automatically:

- joins the room with the server-issued join information;
- subscribes to the avatar's video, renders it into `videoContainer`, and plays the avatar's audio;
- starts the microphone uplink so the real-time avatar can hear the user;
- reconnects and re-subscribes after a network drop.

`cameraContainer` sets the optional local camera preview.

### 2.3 Mode B: Self-Built Link Integration

When `videoContainer` is not set, the SDK only handles task management:

- it does not touch any real-time audio/video library; the host does not need TRTC;
- no room join, subscription, rendering, audio playback, or microphone uplink;
- `setMicrophoneMuted` / `setCameraEnabled` report `InvalidRequest` through `onErrorListener`; `isMicrophoneMuted` is `YES` and `isCameraEnabled` is `NO`.

After `Active`, read `joinInfo` and handle joining, subscription, rendering, microphone uplink, and reconnection yourself.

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
    App->>SDK: Register state/error listeners, call start

    SDK-->>App: onStateChange(ACTIVE) (live, billing starts)
    SDK-->>App: Real-Time Avatar video and audio (rendered into videoContainer)

    App->>SDK: speak / sendText / action / interrupt
    App->>SDK: stop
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
    App->>SDK: Register listeners, call start

    SDK-->>App: onStateChange(ACTIVE) (live, billing starts)
    App->>SDK: client.joinInfo
    SDK-->>App: appId / channelId / userId / token / tokenExpireAt

    App->>TRTC: Join with joinInfo
    App->>TRTC: Subscribe to the avatar's video and audio
    App->>TRTC: Capture and publish the microphone (for voice interaction)
    App->>TRTC: Render

    App->>SDK: speak / sendText / action / interrupt
    App->>SDK: stop
    SDK-->>App: onStateChange(ENDED) (billing stops)
    App->>TRTC: Release the room
```

## 3. Built-in Link Integration (Mode A)

### 3.1 Create and Wait

```objc
TCloudAvatarRtcInfo *rtc = [[TCloudAvatarRtcInfo alloc] initWithAppId:@"1400000000"
                                                               userId:@"user_001"
                                                              userSig:userSig];
TCloudAvatarOptions *options = [[TCloudAvatarOptions alloc] initWithRtcInfo:rtc
                                                                    persona:@"You are Sweet Tina, warm and concise."
                                                                   ttsModel:TCloudAvatarTtsModelDoubao];
options.imageUrl = @"https://example.com/avatar.png";
options.welcomeMessage = @"Greet the audience warmly";
options.voiceId = @"Tina";
options.videoContainer = self.remoteView;   // UIView: enables the room layer and rendering
options.cameraContainer = self.cameraView;  // optional local preview

TCloudAvatarClient *client = [TCloudAvatar createAvatarClient:options];

client.onStateChangeListener = ^(TCloudAvatarTaskState state, NSString *endReason) {
    if (state == TCloudAvatarTaskStateActive) {
        // Live; commands can be sent now
    }
};
client.onErrorListener = ^(NSString *message, TCloudAvatarError *error) {
    NSLog(@"%@ %@", message, TCloudAvatarErrorCodeName(error.code));
};
[client start];
```

Set listeners and logging before `start`. `Active` means "live, ready to use".

> **Overseas services must explicitly set** `options.region = TCloudAvatarRegionGlobal`; otherwise the mainland China backend is used.

> **New creation-time options in 1.5.0** (cannot be changed while running):
> - `options.model`: Backend model — `TCloudAvatarModelAvatarVuV2` (default, `avatar_vu_v2`) / `TCloudAvatarModelAvatarVuV1` (`avatar_vu_v1`).
> - `options.idleMotion`: Idle motion configuration (`TCloudAvatarIdleMotion`), supporting enable/disable (`enabled`), recommendation mode (`random` / `intelligent`), custom motions (`motions`), and scheduling (`scheduling`); see API Reference §3.2.2 for field constraints.
>
> **New creation-time options in 1.6.0**:
> - `options.avatarResourceName` / `options.voiceResourceName`: Avatar and voice resource names from the resource library (recommended); legacy `resourceId` / `voiceResourceId` remain supported.
> - `options.vad`: Voice activity detection (VAD) configuration (`TCloudAvatarVadConfig`: `mode` / `threshold` / `audioFinishDelayMs` / `proactiveChatDelayMs`); creation time only, see API Reference §3.2.3.
> - `options.recording`: Whether to record the session; defaults to `NO`; hosted RTC (built-in room layer) only.

### 3.2 Joining, Subscription, and Media

With `videoContainer` set, on `Active` the SDK joins with the server-issued credentials, subscribes to the remote video, attaches it to the container, and starts the microphone automatically:

```objc
client.onStateChangeListener = ^(TCloudAvatarTaskState state, NSString *endReason) {
    if (state == TCloudAvatarTaskStateActive) {
        // Live; the SDK is joining, microphone/camera control becomes available shortly
        [client setMicrophoneMuted:NO completion:nil];
        [client setCameraEnabled:YES completion:nil];
    }
};
```

These operations queue until the room is ready. Reconnection and re-subscription are automatic.

### 3.3 Drive the Real-Time Avatar

```objc
[client speak:@"Hello everyone, welcome to the stream"];        // doubao (TCloudAvatarTtsModelDoubao)
[client sendText:@"Tell me about yourself" action:nil];        // qwen_omni (TCloudAvatarTtsModelQwenOmni)
[client action:@"Wave at the audience"];
[client interrupt];
```

Capability matrix:

| Command | qwen_omni (`TCloudAvatarTtsModelQwenOmni`) | doubao (`TCloudAvatarTtsModelDoubao`) |
|---|---|---|
| `sendText` | yes | no |
| `speak` | no | yes |
| `action` | yes | yes |
| `interrupt` | yes | yes |

Unsupported combinations return `Rejected` locally without sending a request.

You can also switch voice, switch avatar, and apply/clear reference images while running (see API Reference §4.3 / §4.4 / §4.4.1):

```objc
// Switch to a resource-library voice
[client updateVoiceResourceName:@"<voice-resource-name>"];

// Switch avatar (supports avatarResourceName / imageUrl / videoResourceNames)
TCloudAvatarSwitchAvatarOptions *sw = [[TCloudAvatarSwitchAvatarOptions alloc] init];
sw.avatarResourceName = @"<avatar-resource-name>";
sw.videoResourceNames = @[@"<video-resource-1>"];
[client switchAvatarWithOptions:sw];

// Apply / clear reference images (1~3: handheld / outfit / background)
TCloudAvatarReferenceImage *ref = [[TCloudAvatarReferenceImage alloc] init];
ref.resourceName = @"<image-resource-name>";
ref.imageId = @"ref_1";
ref.sceneType = TCloudAvatarRefImageSceneTypeOutfit;
[client applyReferenceImages:@[ref]];
[client clearReferenceImages];
```

### 3.4 Stop

```objc
[client stop];   // idempotent; observe the Ended state for completion
```

## 4. Self-Built Link Integration (Mode B)

### 4.1 JoinInfo Hand-off

Leaving `videoContainer` unset selects Mode B. After `Active`, read the join information from `joinInfo`:

```objc
TCloudAvatarJoinInfo *rtc = client.joinInfo;
// Use rtc.appId / rtc.channelId / rtc.userId / rtc.token with your own RTC stack
```

| Field | Description |
|---|---|
| `appId` | Audio/video application ID |
| `channelId` | Room/channel identifier |
| `userId` | Client-side join identity |
| `token` | Join credential |
| `tokenExpireAt` | Credential expiry (Unix seconds); 0 means not provided |

The user ID used by the real-time avatar is not part of the public contract; subscribe to the main video
and audio streams that appear in the room.

### 4.2 Responsibilities of the Self-Managed Link

In Mode B, the integrator implements all of the following:

- joining the room with `joinInfo`;
- subscribing to the avatar's video and audio;
- capturing and publishing the microphone (for voice interaction);
- reconnecting and re-subscribing after a network drop;
- releasing the room when the task ends or the view is dismissed.

The SDK still owns task creation, keep-alive, commands, and stopping.

### 4.3 Notes

- `joinInfo` is guaranteed to be available after `Active`; re-create the task after the join credential expires;
- `JoinInfo` contains a join credential; do not log it or report it to monitoring;
- Mode B provides no `setMicrophoneMuted` / `setCameraEnabled` or video rendering.

## 5. Things You Must Know

1. **Keep-alive is vital.** The SDK sends a heartbeat every 5 seconds while live; the service ends the task and stops billing after 30 seconds without one.
2. **Signatures expire.** If the session may outlive your `userSig`, use `userSigProvider`: it is called before every request and must return a **cached** current signature (do not perform network I/O in the callback).
3. **Ending is not guaranteed when backgrounded.** The heartbeat timeout is the fallback; call `stop` when moving to the background if you need an immediate end.
4. **The voice must match the speech model.** On a mismatch, task creation still succeeds and speech fails silently; provide one of `voiceResourceName`, `voiceId`, or legacy `voiceResourceId` (`voiceResourceName` is mutually exclusive with the other two; `voiceResourceId` is deprecated but still accepted). Choose a voice that matches the model (the demo fills a recommended voice when empty). See [Voice List](VoiceList.md) for all preset voice IDs.
5. **Commands have no success receipt.** `Accepted` only means "sent"; failures arrive asynchronously through `onErrorListener`.
6. **Join credentials expire.** After `joinInfo.tokenExpireAt`, re-create the task.

## 6. Errors and Events

```objc
client.onErrorListener = ^(NSString *message, TCloudAvatarError *error) {
    switch (error.code) {
        case TCloudAvatarErrorCodeSignatureInvalid:
        case TCloudAvatarErrorCodeInvalidRequest:
            // Do not retry automatically; fix the parameters or signature first
            break;
        case TCloudAvatarErrorCodeResourceUnavailable:
        case TCloudAvatarErrorCodeServiceUnavailable:
            // Safe to retry later
            break;
        default:
            break;
    }
};
```

`error.detail` is for your own troubleshooting logs only; do not show it to end users.

## 7. FAQ

**Q: The task is `Active`, but the screen shows nothing.**

- Mode A: make sure the host includes TRTC and the container size is not zero; join failures are reported through `onErrorListener` as `ServiceUnavailable`.
- Mode B: this SDK does not render; join and subscribe yourself with `joinInfo`.

**Q: `start` stays in `Initializing`?**

The SDK attempts to stop the task and reports `ResourceUnavailable` through `onErrorListener` if the task does not go live within 60 seconds. Check the task status on the service and the network.

**Q: A command returns `NotReady`?**

The task is not live yet. Send commands after `Active`; queue and retry `NotReady` commands instead of dropping them.

**Q: How do I avoid continuing billing after forgetting `stop`?**

The service stops billing before reclaiming the task after the heartbeat timeout. Still, call `stop` in `viewWillDisappear:` or `applicationDidEnterBackground:`.
