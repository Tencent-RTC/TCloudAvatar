# 实时虚拟人 Android SDK · 交付包



> 先读这一页。
> 接入流程见 `docs/zh/集成文档.md`；接口参数、状态与错误码见 `docs/zh/API说明.md`。
> 英文版：[`README.en.md`](./README.en.md)

## 包里有什么

| 路径 | 说明 |
|---|---|
| `docs/zh/集成文档.md` | 集成文档：接入顺序、进房衔接、注意事项 |
| `docs/zh/API说明.md` | 接口说明：参数、返回值、状态、错误码 |
| `docs/zh/音色列表.md` | 音色列表：创建任务时填入的 `voiceId`，三端通用 |
| `docs/en/Integration.md` | 集成文档 · 英文版 |
| `docs/en/API.md` | 接口说明 · 英文版 |
| `demo/` | 可独立构建的 Demo 工程与运行说明 |
| `sdk/tcloud-avatar-android-release.aar` | 可直接引入的 aar |

## 引入

```groovy
dependencies {
    implementation files('libs/tcloud-avatar-android-release.aar')
}
```

## 必须再加 TRTC（宿主依赖）

SDK 内置了房间层（进房、订阅、渲染、麦克风/摄像头、断线重连），但 **TRTC SDK 由宿主提供**，
不随本包分发：

```groovy
repositories {
    // TRTC 在 Maven Central 上；国内网络慢时加腾讯云镜像加速（该镜像代理 Maven Central）
    maven { url 'https://mirrors.tencent.com/nexus/repository/maven-public' }
}
dependencies {
    implementation 'com.tencent.liteav:LiteAVSDK_TRTC:<你们的版本>'
}
```

> TRTC 需宿主单独声明。

## 一句话跑起来

```java
TCloudAvatarOptions options = new TCloudAvatarOptions()
        .setRtcInfo(rtcInfo)
        .setPersona(persona)
        .setImageUri(imageUri)
        .setTtsProvider(TCloudAvatarTtsProvider.DOUBAO)
        .setVideoContainer(remoteContainer)   // ViewGroup：设置后自动进房并渲染
        .setCameraContainer(cameraContainer); // 可选：本地预览

TCloudAvatarClient client = TCloudAvatar.createAvatarClient(options);
client.setOnStateChangeListener((state, endReason) -> {
    if (state == TCloudAvatarTaskState.ACTIVE) {
        // 已开播；SDK 正在进房，稍后可控制麦克风/摄像头
        client.setMicrophoneMuted(false, null);
        client.setCameraEnabled(true, null);
    }
});
client.setOnErrorListener((message, error) -> { /* 错误处理 */ });
client.start();
```

不设置 `videoContainer` 时即自建链路接入：SDK 只负责任务管理，用 `getJoinInfo()` 自行接入音视频栈。

## 要求

- Android 5.0（API 21）及以上
- `INTERNET`、`ACCESS_NETWORK_STATE`、`RECORD_AUDIO`、`CAMERA`
- 运行时仍需宿主申请 `RECORD_AUDIO` / `CAMERA`（SDK 不主动弹权限框）
- 同一时刻只支持一个活动房间（TRTC 引擎是进程级单例）
