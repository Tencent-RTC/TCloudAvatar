# Real-Time Avatar SDK for Android · Delivery package



> Read this page first.
> For the integration flow see `docs/en/Integration.md`; for parameters, states and error codes
> see `docs/en/API.md`.
> Chinese version: [`README.md`](./README.md)

## What is inside

| Path | Description |
|---|---|
| `docs/en/Integration.md` | Integration guide (English) |
| `docs/en/API.md` | API reference (English) |
| `docs/en/VoiceList.md` | Voice list: `voiceId` values for task creation, shared by all platforms |
| `docs/zh/集成文档.md` | Integration guide (Chinese) |
| `docs/zh/API说明.md` | API reference (Chinese) |
| `demo/` | Buildable demo project and run instructions |
| `sdk/tcloud-avatar-android-release.aar` | Ready-to-use aar |

## Install

```groovy
dependencies {
    implementation files('libs/tcloud-avatar-android-release.aar')
}
```

## Add TRTC (host dependency)

The SDK contains the room layer (join, subscribe, render, microphone/camera, reconnect),
but **TRTC is provided by the host** and is not bundled:

```groovy
repositories {
    // TRTC is on Maven Central; this Tencent mirror proxies it for faster access from China
    maven { url 'https://mirrors.tencent.com/nexus/repository/maven-public' }
}
dependencies {
    implementation 'com.tencent.liteav:LiteAVSDK_TRTC:<your-version>'
}
```

> TRTC must be declared separately by the host.

## In one call

```java
TCloudAvatarOptions options = new TCloudAvatarOptions()
        .setRtcInfo(rtcInfo)
        .setPersona(persona)
        .setImageUri(imageUri)
        .setTtsProvider(TCloudAvatarTtsProvider.DOUBAO)
        .setVideoContainer(remoteContainer)   // ViewGroup: enables join + rendering
        .setCameraContainer(cameraContainer); // optional local preview

TCloudAvatarClient client = TCloudAvatar.createAvatarClient(options);
client.setOnStateChangeListener((state, endReason) -> {
    if (state == TCloudAvatarTaskState.ACTIVE) {
        client.setMicrophoneMuted(false, null);
        client.setCameraEnabled(true, null);
    }
});
client.setOnErrorListener((message, error) -> { /* handle error */ });
client.start();
```

Without `videoContainer` the SDK only handles task management and exposes
`getJoinInfo()` for your own RTC stack.

## Requirements

- Android 5.0 (API 21) or later
- `INTERNET`, `ACCESS_NETWORK_STATE`, `RECORD_AUDIO`, `CAMERA`
- The host still requests `RECORD_AUDIO` / `CAMERA` at runtime (the SDK never shows permission dialogs)
- One active room at a time (the TRTC engine is a process-wide singleton)
