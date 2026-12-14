# Real-Time Avatar SDK for Android — Demo

A self-contained Android project that verifies the `sdk/tcloud-avatar-android-release.aar`
from this delivery package: create task → wait until live → join the room and subscribe →
drive with text → stop.

## Requirements

- Android Studio, or JDK 11+ and Android SDK Platform 33
- A physical device with camera, microphone, and network (an emulator only shows the UI)
- Network access to Google Maven and the Tencent mirror repository (for TRTC) during the first build

## Run

From this directory:

```bash
./gradlew :app:assembleDebug
```

The APK is at `app/build/outputs/apk/debug/app-debug.apk`. Install it on a device, then enter
SDKAppID, SecretKey, and the avatar image URL on the page and tap **Start**.

> The demo consumes the SDK from `app/libs/`, exactly the way a customer integrates the
> delivered package. The TRTC coordinate is configured by `TRTC_SDK` in `gradle.properties`;
> the repository is declared in `settings.gradle`.

## Prefilled configuration (optional)

```bash
cp demo.properties.example demo.properties
# edit demo.properties: demo.appId / demo.secretKey / demo.avatarId or demo.imageUri
./gradlew :app:assembleDebug
```

⚠️ For test builds only: the SecretKey is compiled into the APK. In production, have your
server issue the userSig.

## Documentation

- Integration guide: `../docs/en/Integration.md`
- API reference: `../docs/en/API.md`
- Voice list: `../docs/en/VoiceList.md`
