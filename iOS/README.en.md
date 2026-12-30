[简体中文](./README.md) | English

# Real-Time Avatar SDK for iOS · Delivery package


　Version: **1.6.0**

> Read this page first.
> For the integration flow see `docs/en/Integration.md`; for parameters, states and error codes
> see `docs/en/API.md`.

## What is inside

| Path | Description |
|---|---|
| `docs/en/Integration.md` | Integration guide (English) |
| `docs/en/API.md` | API reference (English) |
| `docs/en/VoiceList.md` | Voice list: `voiceId` values for task creation, shared by all platforms |
| `docs/zh/集成文档.md` | Integration guide (Chinese) |
| `docs/zh/API说明.md` | API reference (Chinese) |
| `demo/` | Buildable demo project and run instructions |
| `sdk/TCloudAvatar.xcframework` | Ready-to-use xcframework |

## Install

Add `TCloudAvatar.xcframework` to your project and the target's
**Frameworks, Libraries, and Embedded Content**:

```objc
#import <TCloudAvatar/TCloudAvatar.h>
```

## Add TRTC (host dependency)

The SDK contains the room layer (join, subscribe, render, microphone/camera, reconnect),
but **TRTC is provided by the host** and is not bundled — TRTC symbols in the xcframework
stay undefined and are resolved by your Pod:

```ruby
# Podfile
pod 'TXLiteAVSDK_TRTC', :podspec => 'https://liteav.sdk.qcloud.com/pod/liteavsdkspec/TXLiteAVSDK_TRTC.podspec'
```

> Without TRTC the link fails with `Undefined symbols: _OBJC_CLASS_$_TRTCCloud`.

## In one call

```objc
TCloudAvatarOptions *options = [[TCloudAvatarOptions alloc]
    initWithRtcInfo:rtc persona:persona ttsModel:TCloudAvatarTtsModelDoubao];
options.avatarResourceName = avatarResourceName; // or options.imageUrl = imageUrl;
options.voiceResourceName = voiceResourceName;   // or options.voiceId = voiceId;
options.videoContainer = remoteView;             // UIView: enables join + rendering
options.cameraContainer = cameraView;            // optional local preview

TCloudAvatarClient *client = [TCloudAvatar createAvatarClient:options];
client.onStateChangeListener = ^(TCloudAvatarTaskState state, NSString *endReason) {
    if (state == TCloudAvatarTaskStateActive) {
        [client setMicrophoneMuted:NO completion:nil];
        [client setCameraEnabled:YES completion:nil];
    }
};
client.onErrorListener = ^(NSString *message, TCloudAvatarError *error) { /* handle error */ };
[client start];
```

Without `videoContainer` the SDK only handles task management and exposes
`joinInfo` for your own RTC stack.

## Requirements

- iOS 12 or later
- The host Info.plist must contain `NSMicrophoneUsageDescription` and `NSCameraUsageDescription`
- Microphone/camera authorization uses the system prompts; the SDK only checks and returns
  retryable errors
- One active room at a time (the TRTC engine is a process-wide singleton)
