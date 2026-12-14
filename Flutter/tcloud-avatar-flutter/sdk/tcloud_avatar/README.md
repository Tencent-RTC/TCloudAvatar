# tcloud_avatar

Tencent Cloud Real-Time Avatar (实时虚拟人) SDK for Flutter — Android and iOS.

- Task lifecycle: create, wait, state, join information, commands, stop.
- Realtime call client: room join, subscription, rendering, microphone.
- Render widget: `TCloudAvatarRealtimeView`.
- The bundled example app includes a complete 1:1 call page.

## Install

```yaml
dependencies:
  tcloud_avatar: ^1.4.1
```

## Quick start

```dart
import 'package:tcloud_avatar/tcloud_avatar.dart';

final options = TCloudAvatarOptions(
  rtcInfo: TCloudAvatarRtcInfo(
    appId: '1400xxxxxx',
    userId: 'user_001',
    userSig: '<signed by your server>',
  ),
  persona: 'You are Tina, warm and friendly.',
  imageUrl: 'https://example.com/avatar.png',
  ttsModel: TCloudAvatarTtsModel.qwenOmni,
  voiceId: 'Tina',
);

final client = TCloudAvatarRealtime.createRealtimeClient(options);
await client.start();

// In your widget tree:
TCloudAvatarRealtimeView(client: client);

// When the call ends:
await client.hangup();
await client.dispose();
```

## Requirements

- Flutter 3.22+, Dart 3.4+
- Android minSdk 21 / compileSdk 35 / JDK 17
- iOS 15.0+

## Documentation

See the delivered documentation set:

- 中文：`../../docs/zh/集成文档.md`、`../../docs/zh/API说明.md`
- English: `../../docs/en/Integration.md`、`../../docs/en/API.md`

## Support

Tencent Cloud console ticket.
