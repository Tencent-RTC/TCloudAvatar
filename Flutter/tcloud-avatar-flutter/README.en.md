# TCloud Avatar · Flutter SDK

[简体中文](README.md) | **English**

Tencent Cloud Real-Time Avatar Flutter SDK for Android and iOS, covering the full flow from creating a real-time avatar task to real-time audio/video conversation.

## Features

- Create an avatar task and wait until it goes live
- Join the avatar room, subscribe to and render video and audio
- Local microphone uplink for voice conversation with the avatar
- Text-driven control: speech, conversation, actions, interruption
- Realtime call client plus avatar rendering widget, fully customizable UI
- Demo app with a complete 1:1 call page (permissions, state, mute, hang up)
- Stop the task and billing

## Documentation

| English | 中文 |
|---|---|
| [Integration Guide](docs/en/Integration.md) | [集成文档](docs/zh/集成文档.md) |
| [API Reference](docs/en/API.md) | [API 说明](docs/zh/API说明.md) |
| [Voice List](docs/en/VoiceList.md) | [音色列表](docs/zh/音色列表.md) |

## Requirements

| Item | Requirement |
|---|---|
| Flutter | 3.22 or later |
| Dart | 3.4 or later |
| Android | minSdk 21, compileSdk 35, JDK 17 |
| iOS | 15.0 or later |

## Quick Start

```yaml
dependencies:
  tcloud_avatar: ^1.4.1
```

```dart
import 'package:tcloud_avatar/tcloud_avatar.dart';

final options = TCloudAvatarOptions(
  rtcInfo: TCloudAvatarRtcInfo(
    appId: '1400xxxxxx',
    userId: 'user_001',
    userSig: '<userSig issued by your server>',
  ),
  persona: 'You are Tina, warm and friendly',
  imageUrl: 'https://example.com/avatar.png',
  ttsModel: TCloudAvatarTtsModel.qwenOmni,
  voiceId: 'Tina',
  welcomeMessage: 'Greet the user warmly',
);

final client = TCloudAvatarRealtime.createRealtimeClient(options);
await client.start();

// Render the avatar inside your page:
TCloudAvatarRealtimeView(client: client);

// When the call ends:
await client.hangup();
await client.dispose();
```

See `example/` for the complete call page (permissions, state display, mute, speaker, interruption, hang up).

## Support

- Current version: 1.4.1
- Platforms: Android, iOS
- Technical support: Tencent Cloud console ticket
