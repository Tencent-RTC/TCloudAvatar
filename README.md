简体中文 | [English](./README.en.md)

# 实时虚拟人 SDK

多端 SDK 交付包的总入口。各端 SDK 独立成目录 —— **进你需要的那个目录，读它的 `README.md`**。

## 平台导航

| 目录 | 平台 | 产物 |
|---|---|---|
| [**Web**](Web/) | Web（浏览器） | ESM 单文件 + npm 包 |
| [**Android**](Android/) | Android | aar |
| [**iOS**](iOS/) | iOS | xcframework |
| [**Flutter**](Flutter/tcloud-avatar-flutter/) | Flutter（Android / iOS） | Flutter Plugin |
| [**Server**](Server/) | 服务端（Go / Node.js） | Go / Node.js 源码包 |

客户端每个 SDK 目录自带 `README.md`、`README.en.md`、`docs/`（集成文档、接口说明、音色列表）与 `sdk/`；Web / Android / iOS 还各带一个 `demo/`。`Server/` 是服务端 SDK（AvatarKit），面向后端开发者，用于在服务端创建实时虚拟人会话、上行音频、下发指令并接收进房信息；提供 Go 与 Node.js（TypeScript）两个版本，源码分别在 `tcloud-avatarkit-lite-go/` 与 `tcloud-avatarkit-lite-js/`，API 参考在 `reference/`。

## 快速导航

```
TCloudAvatar/
├── Web/             Web SDK：ESM 单文件 + npm 包
├── Android/         Android SDK：aar
├── iOS/             iOS SDK：xcframework
├── Flutter/
│   └── tcloud-avatar-flutter/   Flutter Plugin + example
├── Server/          Server SDK：Go / Node.js（源码 + API 参考）
├── README.md        本页（中文）
├── README.en.md     本页（English）
└── LICENSE.txt
```

## 快速开始

| 平台 | 接入方式 |
|---|---|
| Web | 见 [`Web/README.md`](Web/README.md)：`npm i` 安装，或直接引用 `Web/sdk/tcloud-avatar-web.js` |
| Android | 见 [`Android/README.md`](Android/README.md)：把 `Android/sdk/tcloud-avatar-android-release.aar` 放入 `libs/` |
| iOS | 见 [`iOS/README.md`](iOS/README.md)：把 `iOS/sdk/TCloudAvatar.xcframework` 拖入工程 |
| Flutter | 见 [`Flutter SDK README`](Flutter/tcloud-avatar-flutter/README.md)：以 Plugin 方式依赖 |
| Server | 见 [`Server/README.md`](Server/README.md)：下载 Go / Node.js SDK 包本地引入，详见对应语言的 API 参考 |

客户端详细的接入步骤、接口参数、状态与错误码，在各端 `docs/` 下的**集成文档**与**接口说明**里。
`voiceId` 的取值见各端 `docs/zh/音色列表.md`，三端通用；服务端见 `Server/reference/` 下的 API 参考。

## 实时音视频 SDK 由宿主提供

SDK 内置了房间层（进房、订阅、渲染、麦克风/摄像头、断线重连），但**实时音视频 SDK 不随本包
分发** —— 与 Web SDK 的 peer dependency 相同：

- Web：通过 CDN `<script>` 或 npm 安装后，作为 `trtcSdk` 传入
- Android：`implementation 'com.tencent.liteav:LiteAVSDK_TRTC:<你们的版本>'`
- iOS：在 Podfile 中加入 `pod 'TXLiteAVSDK_TRTC'`（不引入时链接会报 `Undefined symbols: _OBJC_CLASS_$_TRTCCloud`）

## 接入前准备

1. 在 TRTC 控制台获取应用的 `SDKAppID` 与 `SDK 密钥`（控制台「应用管理 → 应用信息 → 应用概览 → SDK 密钥」）。
2. 准备好**人设**与**形象**（资产库形象 ID，或一张公网可访问的 `http(s)` 图片）
3. 宿主已接入实时音视频 SDK（见上一节）

各端 `docs/` 下的集成文档里有完整的「前提条件」与注意事项，接入前请先阅读。

## 计费与时长

- 状态监听收到 `ACTIVE` 即开播，**同时是计费起点**
- 调用结束接口停止计费；结束以状态监听收到 `ENDED` 为准
- SDK 自动保活；服务端在心跳超时后会结束任务并停止计费

## 获取支持

如接入过程中遇到问题，请通过腾讯云控制台提交工单或联系技术支持，并提供以下信息以便定位：

- SDKAppID、房间号、任务号（`taskId`）
- 出现问题的时间点
- 各端集成文档「常见问题」中对应现象的排查结果
