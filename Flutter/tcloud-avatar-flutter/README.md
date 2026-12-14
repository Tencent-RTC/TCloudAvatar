# TCloud Avatar · Flutter SDK

**简体中文** | [English](README.en.md)

实时虚拟人 Flutter SDK，支持 Android 与 iOS，提供从创建实时虚拟人任务到实时音视频通话的完整能力。

## 功能

- 创建实时虚拟人任务并等待开播
- 加入实时虚拟人房间，订阅并渲染画面与声音
- 本地麦克风上行，与实时虚拟人语音对话
- 文本驱动：播报、对话、动作、打断
- 实时通话客户端与实时虚拟人渲染组件，界面完全可自定义
- 示例工程包含完整的 1V1 通话页（权限、状态、静音、挂断）
- 结束任务并停止计费

## 文档

| 中文 | English |
|---|---|
| [集成文档](docs/zh/集成文档.md) | [Integration Guide](docs/en/Integration.md) |
| [API 说明](docs/zh/API说明.md) | [API Reference](docs/en/API.md) |
| [音色列表](docs/zh/音色列表.md) | [Voice List](docs/en/VoiceList.md) |

## 环境要求

| 项 | 要求 |
|---|---|
| Flutter | 3.22 及以上 |
| Dart | 3.4 及以上 |
| Android | minSdk 21，compileSdk 35，JDK 17 |
| iOS | 15.0 及以上 |

## 快速开始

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
    userSig: '<服务端签发的 userSig>',
  ),
  persona: '你是甜甜 Tina，声音温暖亲切',
  imageUrl: 'https://example.com/avatar.png',
  ttsModel: TCloudAvatarTtsModel.qwenOmni,
  voiceId: 'Tina',
  welcomeMessage: '热情打招呼',
);

final client = TCloudAvatarRealtime.createRealtimeClient(options);
await client.start();

// 在页面中渲染实时虚拟人：
TCloudAvatarRealtimeView(client: client);

// 通话结束时：
await client.hangup();
await client.dispose();
```

完整通话页（权限申请、状态展示、静音、扬声器、打断、挂断）见 `example/`。

## 支持

- 当前版本：1.4.1
- 平台：Android、iOS
- 技术支持：腾讯云控制台工单
