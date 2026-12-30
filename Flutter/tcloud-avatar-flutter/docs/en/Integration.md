# Real-Time Avatar Flutter SDK · Integration Guide

> **Last updated**: 2026-12-30　　**SDK version**: 1.6.0　　**Applies to**: Flutter (Android / iOS)

For parameters, return values, states and error codes, see the **API reference** (`API.md`).

## 1. Overview

The Real-Time Avatar Flutter SDK provides an end-to-end path from creating a real-time avatar task to a real-time audio/video call:

- Create a real-time avatar task and wait until it goes live
- Join the avatar room, subscribe to and render the avatar
- Publish the local microphone and talk to the avatar
- Drive the avatar with text: speak, chat, action, interrupt
- End the task and stop billing

The SDK provides task management, the realtime call client and the avatar
render widget. The call UI is implemented by the host app. The bundled
example app contains a complete 1:1 call page for reference.

The SDK splits into two links, each with **its own credentials**, handed over through `joinInfo`:

![Two links and two credential sets](./assets/avatar-flow.svg)

> **⚠️ Never mix the two credential sets**: `rtcInfo` is only for task management, `joinInfo` only
> for joining the room. This is the most common integration mistake — see 4.1.

## 2. Prerequisites

| Item | Description |
|---|---|
| Tencent Cloud account | Real-time avatar service activated |
| SDKAppID | Real-time audio/video application ID |
| SecretKey | Used **only on your server** to sign userSig; never ship it in the client |
| Real-Time Avatar | Either the resource-library avatar name (`avatarResourceName`) or a public image URL (`imageUrl`) |
| Voice | Either the resource-library voice name (`voiceResourceName`) or a built-in voice ID (`voiceId`) |
| Flutter | 3.22 or later |
| Dart | 3.4 or later |

## 3. Requirements

### 3.1 Android

| Item | Requirement |
|---|---|
| minSdk | 21 or later |
| compileSdk | 35 |
| JDK | 17 |
| Network | Access to Tencent Cloud services |

Permissions:

```xml
<uses-permission android:name="android.permission.INTERNET" />
<uses-permission android:name="android.permission.ACCESS_NETWORK_STATE" />
<uses-permission android:name="android.permission.RECORD_AUDIO" />
```

`RECORD_AUDIO` must be requested at runtime. Camera permission is only needed for local video.

### 3.2 iOS

| Item | Requirement |
|---|---|
| Minimum iOS version | iOS 15.0 |
| Xcode | 15 or later |
| CocoaPods | Installed |

Add the microphone usage description to `Info.plist`:

```xml
<key>NSMicrophoneUsageDescription</key>
<string>Microphone is required for voice calls with the avatar</string>
```

Add `NSCameraUsageDescription` only if local camera video is used.

## 4. Integration Approaches: Responsibilities

### 4.1 Responsibilities

| | Task management | Audio/video link |
|---|---|---|
| What it does | Create the task, wait until live, keep-alive, commands, stop billing | Join the room, subscribe to the avatar, publish the microphone, render, reconnect |
| Credential | `rtcInfo.userId` / `rtcInfo.userSig` | `userId` / `channelId` / `token` from `joinInfo` |
| Available | After `start()` | After the task state becomes `active` |
| Owner | SDK | SDK-managed: the SDK; self-managed: your app |

The two credentials are not interchangeable. `joinInfo` is the only hand-off point between them.

### 4.2 SDK-managed

Use `TCloudAvatarRealtimeClient`. When `start()` completes, the SDK has already:

- joined the room with the credentials issued by the service;
- subscribed to the avatar's video and audio and rendered them through `TCloudAvatarRealtimeView`;
- captured and published the local microphone so the avatar can hear the user;
- configured automatic reconnection and re-subscription when the room drops.

Your app only prepares the options, places the render widget, and handles UI state.

### 4.3 Self-managed

Use `TCloudAvatarClient` without the render widget:

- the SDK only creates the task, waits until live, sends commands, and ends billing;
- it does not join the room, subscribe, render, or turn the microphone on;
- once the task is `active`, read `joinInfo` and use your own real-time media stack to join, subscribe, render, and publish the microphone.

### 4.4 How to choose

| Your situation | Recommendation |
|---|---|
| You only need to display the avatar and are happy to let the SDK manage the room and microphone | **SDK-managed** |
| You already have your own real-time media stack, room lifecycle, or rendering layer | **Self-managed** |
| You need other members in the same room or a custom layout | **Self-managed** |

### 4.5 Integration sequence

#### 4.5.1 SDK-managed

```mermaid
sequenceDiagram
    autonumber
    participant App as Host app
    participant Server as Business server
    participant SDK as Real-Time Avatar SDK

    App->>Server: Request the task-management userSig
    Server-->>App: userSig
    App->>SDK: TCloudAvatarRealtime.createRealtimeClient(options)
    App->>SDK: Listen to states, call start()

    SDK-->>App: taskState = active (live, billing starts)
    SDK-->>App: Room joined, avatar video and audio
    SDK-->>App: roomState = connected

    App->>SDK: speak / sendText / action / interrupt
    App->>SDK: hangup()
    SDK-->>App: taskState = ended (billing stops)
```

#### 4.5.2 Self-managed

```mermaid
sequenceDiagram
    autonumber
    participant App as Host app
    participant Server as Business server
    participant SDK as Real-Time Avatar SDK
    participant RTC as Real-time media SDK

    App->>Server: Request the task-management userSig
    Server-->>App: userSig
    App->>SDK: TCloudAvatarClient.createAvatarClient(options)
    App->>SDK: Listen to states / errors, call start()

    SDK-->>App: state = active (live, billing starts)
    App->>SDK: await client.joinInfo
    SDK-->>App: appId / channelId / userId / token / tokenExpireAt

    App->>RTC: Join the room with joinInfo
    App->>RTC: Subscribe to avatar video and audio
    App->>RTC: Capture and publish the microphone (for voice interaction)
    App->>RTC: Render

    App->>SDK: speak / sendText / action / interrupt
    App->>SDK: stop()
    SDK-->>App: state = ended (billing stops)
    App->>RTC: Release the room
```

## 5. Adding the SDK

### 5.1 Dependency

```yaml
dependencies:
  tcloud_avatar: ^1.6.0
```

For private repositories or delivered packages, follow the delivery instructions for the dependency source.

### 5.2 Android

Declare the permissions from section 4.1 in `android/app/src/main/AndroidManifest.xml`.
The SDK does not request permissions itself; the host app must request
microphone permission before starting a call.

### 5.3 iOS

Set iOS 15 and add the real-time audio/video dependency in the `Podfile`:

```ruby
platform :ios, '15.0'

target 'Runner' do
  use_frameworks!

  pod 'TXLiteAVSDK_Professional',
      :podspec => 'https://liteav.sdk.qcloud.com/pod/liteavsdkspec/TXLiteAVSDK_Professional.podspec'

  flutter_install_all_ios_pods File.dirname(File.realpath(__FILE__))
end

post_install do |installer|
  installer.pods_project.targets.each do |target|
    flutter_additional_ios_build_settings(target)
    target.build_configurations.each do |config|
      config.build_settings['GCC_PREPROCESSOR_DEFINITIONS'] ||= ['$(inherited)']
      config.build_settings['GCC_PREPROCESSOR_DEFINITIONS'] << 'PERMISSION_MICROPHONE=1'
      config.build_settings['GCC_PREPROCESSOR_DEFINITIONS'] << 'PERMISSION_CAMERA=1'
    end
  end
end
```

Then run:

```bash
cd ios
pod install
```

The permission macros are only needed when `permission_handler` is used;
remove them if you use a different permission approach.

## 6. Authentication and userSig

Task creation, keep-alive, and task termination are authenticated with the `userSig` in `rtcInfo`.

- `userSig` must be signed by **your business server** with the SDKAppID and SecretKey;
- Never embed the SecretKey in the client or commit it to source control;
- For long sessions, renew `userSig` before it expires;
- The room-join credential returned by the service is a different value from `userSig`.

## 7. Call Options

### 7.1 Creation options

```dart
import 'package:tcloud_avatar/tcloud_avatar.dart';

final options = TCloudAvatarOptions(
  rtcInfo: TCloudAvatarRtcInfo(
    appId: '1400xxxxxx',
    userId: 'user_001',
    userSig: '<userSig signed by your server>',
  ),
  persona: 'You are Tina, warm and friendly. Keep answers concise.',
  imageUrl: 'https://example.com/avatar.png',
  ttsModel: TCloudAvatarTtsModel.qwenOmni,
  voiceId: 'Tina',
  welcomeMessage: 'Say hello warmly.',
);
```

| Parameter | Required | Description |
|---|---|---|
| `rtcInfo.appId` | Yes | Real-time audio/video SDKAppID |
| `rtcInfo.userId` | Yes | Auth identity, 1–32 letters, digits, `_`, `-` |
| `rtcInfo.userSig` | Yes | userSig signed by your server |
| `persona` | Yes | Persona description, up to 5,000 characters |
| `avatarResourceName` / `imageUrl` | One of the two | Resource-library name or public image URL |
| `ttsModel` | Yes | `qwenOmni` (chat) or `doubao` (speak) |
| `voiceResourceName` / `voiceId` | One of the two | Voice; must match `ttsModel` |
| `welcomeMessage` | No | Opening instruction, up to 200 characters |
| `idleMotion` | No | Idle-motion configuration (`TCloudAvatarIdleMotion`); creation time only |
| `llmTemperature` | No | `[0, 2)` |
| `llmMaxTokens` | No | `[1, 65536]` |
| `model` | No | Backend model: `avatarVuV1` (default) / `avatarVuV2`; cannot be changed after creation |
| `resolution` | No | `p720` / `p1080` / `p2k` |
| `moderationLevel` | No | `strict` (default) or `off` |
| `region` | No | `cn` (default); use `global` for overseas business |

Recommended voice IDs:

- `qwenOmni` → `Tina`
- `doubao` → `zh_female_vv_uranus_bigtts`

See the [Voice List](VoiceList.md) for all available voices.

**Idle motions (optional)**

`idleMotion` takes effect only at creation time and cannot be hot-updated while the task is running; omit it to leave idle motions unconfigured:

```dart
final options = TCloudAvatarOptions(
  // ...remaining required parameters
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

## 8. Starting the Call

This section covers the **SDK-managed** approach.

### 8.1 Request permission

Request microphone permission before starting the call:

```dart
final status = await Permission.microphone.request();
if (!status.isGranted) {
  // Ask the user to grant permission
  return;
}
```

Alternatively, use the host app's existing permission handling.

### 8.2 Create and start

```dart
final client = TCloudAvatarRealtime.createRealtimeClient(options);
client.states.listen((state) {
  // state.taskState / roomState / avatarUserId / hasVideo ...
});

await client.start();
```

When `start()` completes, the task is live, the room is joined, and the local microphone is publishing.

### 8.3 Render the avatar

```dart
TCloudAvatarRealtimeView(
  client: client,
  placeholder: const MyCoverWidget(),
)
```

The remote avatar user is discovered automatically; no fixed user ID is required.
`placeholder` is shown until the video is available.

### 8.4 Controls

```dart
await client.muteLocalAudio(true);      // mute
await client.setSpeakerphone(false);    // switch to earpiece
await client.interrupt();               // interrupt the avatar
```

### 8.5 End the call

```dart
await client.hangup();   // leave the room and end the task
await client.dispose();  // release resources
```

Always call these on page disposal, back navigation, or error exit to avoid continued billing.

### 8.6 Example app

The bundled example app demonstrates two integration styles:

- **Realtime example**: a complete 1:1 call page with permission handling, state display, mute, speaker, interrupt, and hang-up.
- **Self-managed example**: uses only `TCloudAvatarClient` to create and manage the task, then automatically joins and renders the room with TRTC using `JoinInfo`. Ending the task leaves the room and stops billing. This is intended for customers who already have their own real-time media stack.

## 9. Advanced: Task Management

This section covers the **self-managed** approach. To integrate your own real-time media stack, use the task-management API to obtain the join information:

```dart
final client = TCloudAvatarClient.createAvatarClient(options);
await client.start();

final join = await client.joinInfo;
// join.appId / join.channelId / join.userId / join.token

await client.sendText('Introduce yourself');
await client.stop();
await client.dispose();
```

Notes:

- `join.channelId` is a **string** room ID;
- `join.token` is the room-join credential, not `userSig`;
- The avatar's own user ID is not part of the public contract; subscribe to the main video and audio in the room;
- When `join.tokenExpireAt` passes, create a new task.

## 10. Permissions and Privacy

- Microphone: used for voice conversation
- Camera: requested only when local camera video is used
- Network: used for task creation, keep-alive, and real-time media
- The SDK does not prompt for permissions itself; the host app is responsible

## 11. Billing and Lifecycle

- Billing starts when the task state becomes `ACTIVE`;
- Billing stops after `stop()`, confirmed by the `ENDED` state;
- Hang-up, exiting the call page, and page disposal end the task automatically;
- A task is one-shot: it cannot be restarted after `ENDED`;
- For long calls, watch the expiry of the join credential and `userSig`.

## 12. Error Codes

| Code | Description | Retryable |
|---|---|---|
| `serviceUnavailable` | Service temporarily unavailable | Yes |
| `signatureInvalid` | Authentication failed | No |
| `invalidRequest` | Invalid parameters | No |
| `concurrencyLimit` | Concurrency limit exceeded | No |
| `resourceUnavailable` | Resource temporarily unavailable | Yes |
| `sessionNotFound` | Task missing or already ended | No |

## 13. FAQ

**The call page stays on "Preparing avatar…".**

The task is not live yet; it will time out and show a failure. Retry first. If it keeps failing, check that the avatar image URL is publicly reachable, that the voice matches the model, and that the service is activated.

**No video.**

Check the network. For a custom UI, ensure `start()` has completed and the avatar is rendered with `TCloudAvatarRealtimeView`.

**No sound.**

Check microphone permission, mute state, audio route, and device volume; confirm the voice matches `ttsModel`.

**Signature error.**

Check that `appId`, `userId`, and `userSig` match, and that the device clock is accurate.

**Billing continues after the call.**

A custom UI must call `hangup()` or `stop()` on exit. The example app includes the full handling.

**iOS build fails.**

Confirm `platform :ios, '15.0'`, run `pod install`, and configure the real-time dependency and permission macros as described above.

## 14. Version and Support

- Current version: 1.6.0
- Platforms: Android, iOS
- Support: Tencent Cloud console ticket

---

## 15. Changelog

> The entries below were compiled from the commit history as an upgrade reference; for an exact
> interface diff, refer to the delivery package of each version.

| Date | Version | Notes |
|---|---|---|
| 2026-12-30 | 1.6.0 | Added the resource-library parameters `avatarResourceName` / `voiceResourceName`; added the creation parameters `vad` (voice activity detection) and `recording`; added the reference-image operations `applyReferenceImages` / `clearReferenceImages` and `updateVoiceResourceName` for changing the voice at runtime; `switchAvatar` supports the new fields `avatarResourceName` / `imageUrl` / `videoResourceNames`. |
| 2026-12-16 | 1.5.0 | Create tasks support the `model` parameter (backend models `AVATAR_VU_V1` / `AVATAR_VU_V2`, default `AVATAR_VU_V2`); added idle-motion configuration `idleMotion` (`TCloudAvatarIdleMotion` / `TCloudAvatarMotion` / `TCloudAvatarMotionScheduling`). |
| 2026-11-26 | 1.4.1 | Unified behaviour across platforms: the built-in room layer is enabled only when the render widget is used — otherwise the SDK never joins the room, plays audio or opens the microphone; added `joinInfo` as the single hand-off point when self-managed. |
| 2026-11-25 | 1.4.0 | General availability: the global region moved to a dedicated backend; diagnostic logs carry a TaskId prefix plus the error code and RequestId. |

