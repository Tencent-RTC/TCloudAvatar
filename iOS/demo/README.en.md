# Real-Time Avatar SDK for iOS — Demo

A self-contained iOS project that verifies the `sdk/TCloudAvatar.xcframework` from this
delivery package: create task → wait until live → join the room and subscribe → drive with
text → stop.

## Requirements

- Xcode 14+, iOS 12+
- CocoaPods
- A physical device with camera, microphone, and network (the simulator has no camera and only shows the UI)

## Run

From this directory:

```bash
pod install
open Demo.xcworkspace
```

⚠️ Open **`Demo.xcworkspace`**, not `Demo.xcodeproj`. Run the `Demo` target on a device, then
enter SDKAppID, SecretKey, and the avatar image URL on the page and tap **Start**.

The SDK is linked from `../sdk/TCloudAvatar.xcframework`; the project is already configured.

## Prefilled configuration (optional)

```bash
cp Demo/DemoConfig.local.h.example Demo/DemoConfig.local.h
# edit DemoConfig.local.h: DEMO_APP_ID / DEMO_SECRET_KEY / DEMO_AVATAR_ID or DEMO_IMAGE_URI
```

Rebuild to apply. ⚠️ For test builds only: the SecretKey is compiled into the binary. In
production, have your server issue the userSig.

## Documentation

- Integration guide: `../docs/en/Integration.md`
- API reference: `../docs/en/API.md`
- Voice list: `../docs/en/VoiceList.md`
