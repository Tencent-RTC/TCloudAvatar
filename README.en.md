[简体中文](./README.md) | English

# Real-Time Avatar SDK

Umbrella entry point for the multi-platform SDK packages. Each platform lives in its own directory — **open the `README.md` inside the one you need**.

## Platforms

| Directory | Platform | Artifact |
|---|---|---|
| [**Web**](Web/) | Web (browser) | ESM single file + npm package |
| [**Android**](Android/) | Android | aar |
| [**iOS**](iOS/) | iOS | xcframework |
| [**Flutter**](Flutter/tcloud-avatar-flutter/) | Flutter (Android / iOS) | Flutter Plugin |
| [**Server**](Server/) | Server (Go / Node.js) | Go / Node.js source packages |

Each client SDK directory ships its own `README.md`, `README.en.md`, `docs/` (integration guide, API reference, voice list) and `sdk/`; Web / Android / iOS also include a `demo/`. `Server/` is the server SDK (AvatarKit), aimed at backend developers: it creates Real-Time Avatar sessions on the server, sends upstream audio, issues commands, and receives join credentials and other events. It is available in Go and Node.js (TypeScript): sources live in `tcloud-avatarkit-lite-go/` and `tcloud-avatarkit-lite-js/`, with API references under `reference/`.

## Quick navigation

```
TCloudAvatar/
├── Web/             Web SDK: ESM single file + npm package
├── Android/         Android SDK: aar
├── iOS/             iOS SDK: xcframework
├── Flutter/
│   └── tcloud-avatar-flutter/   Flutter Plugin + example
├── Server/          Server SDK: Go / Node.js (sources + API reference)
├── README.md        This page (中文)
├── README.en.md     This page (English)
└── LICENSE.txt
```

## Quick start

| Platform | How to integrate |
|---|---|
| Web | See [`Web/README.md`](Web/README.md): npm install, or reference `Web/sdk/tcloud-avatar-web.js` directly |
| Android | See [`Android/README.md`](Android/README.md): put `Android/sdk/tcloud-avatar-android-release.aar` into `libs/` |
| iOS | See [`iOS/README.md`](iOS/README.md): drag `iOS/sdk/TCloudAvatar.xcframework` into your project |
| Flutter | See [`Flutter SDK README`](Flutter/tcloud-avatar-flutter/README.md): add the plugin to your project |
| Server | See [`Server/README.md`](Server/README.md): download and install the Go / Node.js SDK package locally; see the language's API reference for details |

For client SDKs, detailed steps, parameters, states, and error codes are in the integration guide and API reference under each platform's `docs/`. Valid `voiceId` values are listed in each SDK's `docs/en/VoiceList.md` and are the same across platforms. For the server SDK, see the API references under `Server/reference/`.

## The real-time audio/video SDK is provided by the host

The SDK ships a room layer (joining, subscribing, rendering, microphone/camera, reconnect),
but the **real-time audio/video SDK is not bundled** — the same peer-dependency model as the
Web SDK:

- Web: load it via a CDN `<script>` or npm, then pass it as `trtcSdk`
- Android: `implementation 'com.tencent.liteav:LiteAVSDK_TRTC:<your-version>'`
- iOS: add `pod 'TXLiteAVSDK_TRTC'` to your Podfile (without it, linking fails with
  `Undefined symbols: _OBJC_CLASS_$_TRTCCloud`)

## Before you start

1. Obtain your application's `SDKAppID` and SDK secret key from the TRTC console ("Application Management → Application Info → Application Overview → SDK Secret Key").
2. Prepare a **persona** and an **avatar** (an asset-library avatar ID, or a publicly
   reachable `http(s)` image)
3. The host application already includes the real-time audio/video SDK (see above)

Each platform's integration guide has a full "Prerequisites" section. Please read it first.

## Billing and duration

- The state listener reporting `ACTIVE` means the task is live, and **that is when billing
  starts**
- Call the stop API to stop billing; ending is confirmed by the state listener reporting
  `ENDED`
- The SDK keeps the session alive automatically; the server ends the task and stops billing
  once heartbeats time out

## Getting support

If you run into problems, submit a ticket in the Tencent Cloud console or contact technical
support and provide the following so the issue can be located quickly:

- SDKAppID, room ID, and task ID (`taskId`)
- The time the problem occurred
- What you found after following the troubleshooting steps in the "FAQ" section of the
  integration guide
