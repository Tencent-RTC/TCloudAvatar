简体中文 | [English](./README.en.md)

# 实时虚拟人 iOS SDK · 交付包


　版本：**1.6.0**

> 先读这一页。
> 接入流程见 `docs/zh/集成文档.md`；接口参数、状态与错误码见 `docs/zh/API说明.md`。

## 包里有什么

| 路径 | 说明 |
|---|---|
| `docs/zh/集成文档.md` | 集成文档：接入顺序、进房衔接、注意事项 |
| `docs/zh/API说明.md` | 接口说明：参数、返回值、状态、错误码 |
| `docs/zh/音色列表.md` | 音色列表：创建任务时填入的 `voiceId`，三端通用 |
| `docs/en/Integration.md` | 集成文档 · 英文版 |
| `docs/en/API.md` | 接口说明 · 英文版 |
| `demo/` | 可独立构建的 Demo 工程与运行说明 |
| `sdk/TCloudAvatar.xcframework` | 可直接引入的 xcframework |

## 引入

把 `TCloudAvatar.xcframework` 加入工程与 target 的 **Frameworks, Libraries, and Embedded Content**：

```objc
#import <TCloudAvatar/TCloudAvatar.h>
```

## 必须再加 TRTC（宿主依赖）

SDK 内置了房间层（进房、订阅、渲染、麦克风/摄像头、断线重连），但 **TRTC SDK 由宿主提供**，
不随本包分发 —— xcframework 里的 TRTC 符号保持未定义，由宿主的 Pod 解析：

```ruby
# Podfile
pod 'TXLiteAVSDK_TRTC', :podspec => 'https://liteav.sdk.qcloud.com/pod/liteavsdkspec/TXLiteAVSDK_TRTC.podspec'
```

> 不引入 TRTC 时链接会报 `Undefined symbols: _OBJC_CLASS_$_TRTCCloud`。

## 一句话跑起来

```objc
TCloudAvatarOptions *options = [[TCloudAvatarOptions alloc]
    initWithRtcInfo:rtc persona:persona ttsModel:TCloudAvatarTtsModelDoubao];
options.avatarResourceName = avatarResourceName; // 或 options.imageUrl = imageUrl;
options.voiceResourceName = voiceResourceName;   // 或 options.voiceId = voiceId;
options.videoContainer = remoteView;             // UIView：设置后自动进房并渲染
options.cameraContainer = cameraView;            // 可选：本地预览

TCloudAvatarClient *client = [TCloudAvatar createAvatarClient:options];
client.onStateChangeListener = ^(TCloudAvatarTaskState state, NSString *endReason) {
    if (state == TCloudAvatarTaskStateActive) {
        [client setMicrophoneMuted:NO completion:nil];
        [client setCameraEnabled:YES completion:nil];
    }
};
client.onErrorListener = ^(NSString *message, TCloudAvatarError *error) { /* 错误处理 */ };
[client start];
```

不设置 `videoContainer` 时即自建链路接入：SDK 只负责任务管理，用 `joinInfo` 自行接入音视频栈。

## 要求

- iOS 12 及以上
- 宿主 Info.plist 必须有 `NSMicrophoneUsageDescription` 与 `NSCameraUsageDescription`
- 麦克风/摄像头权限由系统弹窗授权；SDK 只检查并返回可重试的错误
- 同一时刻只支持一个活动房间（TRTC 引擎是进程级单例）
