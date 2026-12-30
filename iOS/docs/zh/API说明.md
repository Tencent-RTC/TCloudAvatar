# 实时虚拟人 iOS SDK 接口文档


> SDK 版本：1.6.0
> 适用平台：iOS（Objective-C / Swift 可调用）

## 1. 概述

实时虚拟人 iOS SDK 封装实时虚拟人任务的完整流程：创建任务、等待开播、自动进房、订阅渲染、麦克风/摄像头控制、断线重连、指令下发与结束任务。

设置 `videoContainer` 后房间层自动工作（TRTC 由宿主提供）；不设置时退化为仅任务管理，衔接点是
`TCloudAvatarClient.joinInfo` 返回的进房信息。接入流程与注意事项请参见《集成文档》。

## 2. 接口概览

| 接口 / 对象 | 说明 |
|---|---|
| `TCloudAvatar.createAvatarClient:` | 创建客户端 |
| `client.start` | 启动任务 |
| `client.onStateChangeListener` | 状态监听 |
| `client.onErrorListener` | 错误监听 |
| `client.logger` | 诊断日志 |
| `updateSession:` / `updatePersona:` / `updateVoice:` / `updateVoiceResourceName:` | 更新会话配置（人设、音色、大模型参数） |
| `switchAvatarWithOptions:` / `switchAvatar:videos:` / `resetPose` | 切换形象与复位 |
| `applyReferenceImages:` / `clearReferenceImages` | 应用或清除参考图（手持物 / 换装 / 换背景） |
| `sendText:action:` / `speak:` / `action:` / `interrupt` | 驱动实时虚拟人 |
| `client.joinInfo` | 获取进房信息 |
| `client.isMicrophoneMuted` / `setMicrophoneMuted:completion:` | 麦克风静音状态与控制（需启用房间层） |
| `client.isCameraEnabled` / `setCameraEnabled:completion:` | 摄像头状态与控制（需启用房间层） |
| `client.stop` | 结束任务并停止计费 |

### 2.1 导出项

| 导出项 | 类型 | 说明 |
|---|---|---|
| `TCloudAvatar` | class | 入口类 |
| `TCloudAvatarOptions` | class | 创建参数 |
| `TCloudAvatarRtcInfo` | class | 任务管理鉴权信息 |
| `TCloudAvatarClient` | class | 客户端 |
| `TCloudAvatarJoinInfo` | class | 服务端下发的进房信息 |
| `TCloudAvatarTaskState` | enum | 任务状态 |
| `TCloudAvatarUpdateResult` | enum | 指令受理结果 |
| `TCloudAvatarErrorCode` | enum | 错误码 |
| `TCloudAvatarError` | NSError | 错误对象 |
| `TCloudAvatarModerationLevel` | enum | 内容审核策略 |
| `TCloudAvatarVideoFit` | enum | 画面填充方式 |
| `TCloudAvatarActionResultCompletion` | block | 麦克风 / 摄像头操作的结果回调 |
| `TCloudAvatarSessionUpdate` | class | 会话配置更新 |
| `TCloudAvatarLlmConfig` | class | 大模型配置 |
| `TCloudAvatarIdleMotion` / `TCloudAvatarMotion` / `TCloudAvatarMotionScheduling` | class | 待机动作配置 |
| `TCloudAvatarVadConfig` | class | 语音活动检测（VAD）配置 |
| `TCloudAvatarReferenceImage` | class | 单张参考图配置 |
| `TCloudAvatarSwitchAvatarOptions` | class | 切换形象参数 |

## 3. 初始化

### 3.1 引入

把 `TCloudAvatar.xcframework` 加入工程，按框架方式引入：

```objc
#import <TCloudAvatar/TCloudAvatar.h>
```

### 3.2 TCloudAvatar.createAvatarClient:

创建实时虚拟人客户端。该接口**同步返回** `TCloudAvatarClient`（状态为 `Idle`），只完成参数校验与对象装配，不发起网络请求；调用 `start` 后才开始创建任务。

参数不合法时返回 `nil`（同步校验，不触发监听器）。

#### 3.2.1 TCloudAvatarOptions

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `rtcInfo` | `TCloudAvatarRtcInfo` | 是 | 任务管理鉴权信息 |
| `persona` | NSString | 是 | 人设描述，最长 5,000 个 UTF-8 字符 |
| `avatarResourceName` | NSString | 三选一 | 资源库中的实时虚拟人形象资源名（推荐） |
| `resourceId` | NSString | 三选一 | 已生成实时虚拟人资产 ID（已废弃，仍兼容），填写「创建实时虚拟人资产」接口返回的 `ResourceId` |
| `imageUrl` | NSString | 三选一 | 形象图地址，公网 `http(s)` |
| `welcomeMessage` | NSString | 否 | 开场白指令，最长 200 个 UTF-8 字符 |
| `idleMotion` | `TCloudAvatarIdleMotion *` | 否 | 待机动作配置，见 3.2.2；`nil` 表示不配置，仅创建时生效，运行中不可修改 |
| `ttsModel` | `TCloudAvatarTtsModel` | 是 | 语音模型，`TCloudAvatarTtsModelQwenOmni`（`0`）/ `TCloudAvatarTtsModelDoubao`（`1`），创建后不可修改 |
| `voiceResourceName` | NSString | 否 | 资源库中的音色资源名（推荐）；与 `voiceId`、`voiceResourceId` 互斥 |
| `voiceId` | NSString | 否 | 预设音色名称（平台内置音色库）；与 `voiceResourceName` 互斥（创建时需提供 `voiceResourceName` / `voiceId` / `voiceResourceId` 之一） |
| `voiceResourceId` | NSString | 否 | 克隆音色 ID（已废弃，仍兼容），填写「创建克隆音色」接口返回的 `ResourceId`；与 `voiceResourceName` 互斥 |
| `vad` | `TCloudAvatarVadConfig *` | 否 | 语音活动检测（VAD）配置，见 3.2.3；仅创建时生效，运行中不可修改 |
| `recording` | NSNumber | 否 | 是否开启会话录制（BOOL），默认 `NO`；仅托管 RTC（内置房间层）可开启 |
| `llmTemperature` | NSNumber | 否 | 采样温度 `[0, 2)` |
| `llmMaxTokens` | NSNumber | 否 | 单轮最大 token `[1, 65536]` |
| `model` | NSString | 否 | 后端模型：`TCloudAvatarModelAvatarVuV1`（`avatar_vu_v1`）/ `TCloudAvatarModelAvatarVuV2`（`avatar_vu_v2`，默认）；不设置时默认使用 `TCloudAvatarModelAvatarVuV2`，创建后不可修改 |
| `resolution` | NSString | 否 | 分辨率：`TCloudAvatarResolution720p`（默认）/ `1080p` / `2K` |
| `moderationLevel` | `TCloudAvatarModerationLevel` | 否 | 内容审核策略，默认 `Strict` |
| `region` | `TCloudAvatarRegion` | 否 | 服务区域，默认 `TCloudAvatarRegionCN` |
| `videoContainer` | `UIView` | 否 | 远端画面容器；设置后启用内置房间层 |
| `cameraContainer` | `UIView` | 否 | 本地摄像头预览容器；可为空 |
| `videoFit` | `TCloudAvatarVideoFit` | 否 | 画面填充方式，默认 `Fit` |
| `callbackQueue` | dispatch_queue_t | 否 | 回调队列，默认主队列 |

`avatarResourceName`、`resourceId` 与 `imageUrl` 必须且只能填写一个；`voiceResourceName` 与 `voiceId`、`voiceResourceId` 互斥。

**`region` 取值**

| 枚举成员 | 数值 | 说明 |
|---|---|---|
| `TCloudAvatarRegionCN` | `0` | 中国大陆（默认） |
| `TCloudAvatarRegionGlobal` | `1` | 全球 |

海外业务**必须显式设置** `TCloudAvatarRegionGlobal`；不设置会走中国大陆后端。

#### 3.2.2 TCloudAvatarIdleMotion

待机动作配置。**仅在创建任务时生效，任务运行中不可修改**；`options.idleMotion` 为 `nil` 时不配置待机动作。

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `enabled` | `NSNumber *` | 否 | 是否启用待机动作；`nil` 视为开启，显式设为 `@NO` 时关闭待机动作 |
| `recommend` | `NSString *` | 否 | 推荐方式：`@"random"`（加权随机）/ `@"intelligent"`（按人设与对话智能推荐） |
| `motions` | `NSArray<TCloudAvatarMotion *> *` | 否 | 自定义动作列表，最多 50 条（超范围由服务端拒绝） |
| `motions[].name` | `NSString *` | 否 | 动作名称，最长 200 字符 |
| `motions[].content` | `NSString *` | 否 | 动作内容描述，1~200 字符 |
| `motions[].weight` | `NSNumber *` | 否 | 抽取权重，取值范围 `[0.1, 10]`，默认 `1`（超范围由服务端拒绝） |
| `motions[].motionDescription` | `NSString *` | 否 | 适用场景说明，用于 `intelligent` 推荐时选择动作，最长 100 字符 |
| `scheduling` | `TCloudAvatarMotionScheduling *` | 否 | 动作节奏配置 |
| `scheduling.motionInterval` | `NSNumber *` | 否 | 两次动作间隔（秒），取值范围 `[5, 60]`，默认 `10`（超范围由服务端拒绝） |
| `scheduling.restAfterMotion` | `NSNumber *` | 否 | 动作后静止时长（秒），取值范围 `[1, 60]`，默认 `5`（超范围由服务端拒绝） |

```objc
TCloudAvatarMotion *nod = [[TCloudAvatarMotion alloc] init];
nod.name = @"点头";
nod.content = @"轻轻点头";
nod.weight = @2;
nod.motionDescription = @"赞同或确认时";

TCloudAvatarMotionScheduling *scheduling = [[TCloudAvatarMotionScheduling alloc] init];
scheduling.motionInterval = @12;
scheduling.restAfterMotion = @4;

TCloudAvatarIdleMotion *idleMotion = [[TCloudAvatarIdleMotion alloc] init];
idleMotion.enabled = @YES;
idleMotion.recommend = @"random";
idleMotion.motions = @[nod];
idleMotion.scheduling = scheduling;

options.idleMotion = idleMotion;
```

#### 3.2.3 TCloudAvatarVadConfig

语音活动检测（VAD）配置。**仅在创建任务时生效，任务运行中不可修改**。

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `mode` | `NSNumber *` | 否 | 轮次判断模式：`@0` = 过滤背景声/附和（默认）；`@1` = 打断模式（barge-in） |
| `threshold` | `NSNumber *` | 否 | 降噪抑制强度，取值范围 `[0, 1]`；仅 `mode == 0` 时生效 |
| `audioFinishDelayMs` | `NSNumber *` | 否 | 说话结束静音判定时长（毫秒），取值范围 `[200, 6000]`；仅 `mode == 0` 时生效 |
| `proactiveChatDelayMs` | `NSNumber *` | 否 | 静音后主动搭话延迟（毫秒）；`@0` 表示关闭（默认），开启时取值范围 `[500, 30000]` |

```objc
TCloudAvatarVadConfig *vad = [[TCloudAvatarVadConfig alloc] init];
vad.mode = @0;
vad.threshold = @0.5;
vad.audioFinishDelayMs = @800;
vad.proactiveChatDelayMs = @0;

options.vad = vad;
options.recording = @NO;
```

#### 3.2.4 TCloudAvatarRtcInfo

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `appId` | NSString | 是 | 音视频应用的 SDKAppID |
| `userId` | NSString | 是 | 任务管理鉴权身份，1~32 个字符，仅字母、数字、下划线、连字符 |
| `userSig` | NSString | 条件必填 | 任务管理鉴权签名；未提供 `userSigProvider` 时必填 |
| `userSigProvider` | block | 条件必填 | 签名获取 block，每个请求前调用 |

#### 3.2.5 返回参数

| 类型 | 说明 |
|---|---|
| `TCloudAvatarClient` | 实时虚拟人客户端；参数不合法时返回 `nil` |

#### 3.2.6 示例

```objc
TCloudAvatarRtcInfo *rtc = [[TCloudAvatarRtcInfo alloc] initWithAppId:@"1400000000"
                                                               userId:@"user_001"
                                                              userSig:userSig];
TCloudAvatarOptions *options = [[TCloudAvatarOptions alloc] initWithRtcInfo:rtc
                                                                    persona:@"你是甜甜 Tina，声音温暖亲切。"
                                                                   ttsModel:TCloudAvatarTtsModelDoubao];
options.avatarResourceName = @"<avatar-resource-name>"; // 或使用 options.imageUrl = @"https://example.com/avatar.png";
options.welcomeMessage = @"热情打招呼";
options.voiceResourceName = @"<voice-resource-name>";   // 或使用预设音色 options.voiceId = @"Tina";

TCloudAvatarClient *client = [TCloudAvatar createAvatarClient:options];
```

## 4. 客户端

### 4.1 监听与启动

```objc
client.onStateChangeListener = ^(TCloudAvatarTaskState state, NSString *endReason) {
    if (state == TCloudAvatarTaskStateActive) {
        // 已开播，可以下发指令
        TCloudAvatarJoinInfo *rtc = client.joinInfo;
    }
};
client.onErrorListener = ^(NSString *message, TCloudAvatarError *error) {
    NSLog(@"%@ %@", message, TCloudAvatarErrorCodeName(error.code));
};
client.logger = ^(NSString *message) { NSLog(@"[avatar] %@", message); };
[client start];
```

先注册监听与日志，再调用 `start`。收到 `Active` 即「已开播、可以下发指令」；错误只从 `onErrorListener` 出来。

> 日志是一行纯文本。任务身份只出现在 `Task created: taskId=…` 那一行，其余日志不加前缀。

### 4.2 标识与状态

| 属性 / 方法 | 说明 |
|---|---|
| `taskId` | 任务 ID，不透明字符串，只透传 |
| `remainingSeconds` | 剩余秒数；建流完成前为 0 |
| `joinInfo` | 进房信息，`Active` 后一定可用 |
| `state` | 当前状态 |
| `endReason` | 结束原因；未结束时为空串 |

### 4.3 会话配置

`updateSession:` 可合并更新人设（`persona`）、音色（`voiceResourceName` / `voiceId` / `voiceResourceId`，其中 `voiceResourceName` 与后两者互斥，`voiceResourceId` 已废弃仍兼容）与大模型配置（`llmConfig`：`temperature` / `maxTokens`）；也可分别调用快捷方法：

- `updatePersona:`：更新人设；
- `updateVoice:`：切换预设音色；
- `updateVoiceResourceName:`：切换资源库中的音色资源名（推荐）；
- `updateVoiceResourceId:`：切换克隆音色 ID（已废弃，仍兼容）。

### 4.4 切换形象

推荐使用 `switchAvatarWithOptions:`（传入 `TCloudAvatarSwitchAvatarOptions`）：

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `avatarResourceName` | NSString | 三选一 | 目标形象的资源库资源名（推荐） |
| `imageUrl` | NSString | 三选一 | 目标形象图地址，公网 `http(s)` |
| `videoResourceNames` | `NSArray<NSString *> *` | 否 | 过渡视频资源名列表（0~5 个非空字符串） |
| `resourceId` | NSString | 三选一 | 旧版实时虚拟人资产 ID（已废弃，仍兼容），搭配 `videos` 使用 |
| `videos` | `NSArray<NSString *> *` | 否 | 旧版过渡视频地址列表（1~10 个公网 `http(s)` 地址） |

```objc
TCloudAvatarSwitchAvatarOptions *opt = [[TCloudAvatarSwitchAvatarOptions alloc] init];
opt.avatarResourceName = @"<avatar-resource-name>";
opt.videoResourceNames = @[@"<video-resource-1>"];
[client switchAvatarWithOptions:opt];

// 或通过公网形象图 URL 切换
TCloudAvatarSwitchAvatarOptions *byUrl = [[TCloudAvatarSwitchAvatarOptions alloc] init];
byUrl.imageUrl = @"https://example.com/avatar.png";
[client switchAvatarWithOptions:byUrl];
```

旧接口 `switchAvatar:videos:` 仍保持兼容：

```objc
[client switchAvatar:@"hy75HErx..." videos:@[@"https://example.com/avatar.mp4"]];
```

目标形象在 `avatarResourceName`、`imageUrl` 与旧 `resourceId` 中三选一；**新字段（`avatarResourceName` / `imageUrl`）与旧字段（`resourceId` / `videos`）不可混用**。

### 4.4.1 参考图

支持在任务运行中动态应用或清除参考图（均返回 `TCloudAvatarUpdateResult`，仅表示本地已下发，不同步返回渲染结果）：

- `applyReferenceImages:(NSArray<TCloudAvatarReferenceImage *> *)images`：添加/应用 **1~3 张**参考图；
- `clearReferenceImages`：清除全部参考图。

`TCloudAvatarReferenceImage` 字段：

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `resourceName` | NSString | 二选一 | 资源库中的图片资源名，与 `imageUrl` 互斥 |
| `imageUrl` | NSString | 二选一 | 公网 `http(s)` 图片地址，与 `resourceName` 互斥 |
| `imageId` | NSString | 是 | 稳定标识，1~64 字符，单次请求内唯一 |
| `sceneType` | NSString | 是 | 场景类型：`TCloudAvatarRefImageSceneTypeHandheld`（`@"handheld"` 手持物）/ `TCloudAvatarRefImageSceneTypeOutfit`（`@"outfit"` 换装）/ `TCloudAvatarRefImageSceneTypeBackground`（`@"background"` 换背景） |
| `imageDescription` | NSString | 否 | 自然语言描述，最长 1000 字符 |

```objc
TCloudAvatarReferenceImage *ref = [[TCloudAvatarReferenceImage alloc] init];
ref.resourceName = @"<image-resource-name>"; // 或 ref.imageUrl = @"https://example.com/item.png";
ref.imageId = @"ref_1";
ref.sceneType = TCloudAvatarRefImageSceneTypeOutfit;
ref.imageDescription = @"换上参考图中的外套";

[client applyReferenceImages:@[ref]];
// 清除全部参考图
[client clearReferenceImages];
```

### 4.5 复位

`resetPose` 让实时虚拟人回到默认姿态。

### 4.6 文本驱动

| 方法 | qwen_omni（`TCloudAvatarTtsModelQwenOmni`） | doubao（`TCloudAvatarTtsModelDoubao`） |
|---|---|---|
| `sendText:action:` | 支持 | 不支持 |
| `speak:` | 不支持 | 支持 |
| `action:` | 支持 | 支持 |
| `interrupt` | 支持 | 支持 |

不支持的组合在本地直接返回 `Rejected`，不会发出请求。

### 4.7 结束

`stop` 发出结束请求并停止计费，幂等。结束以状态监听收到 `Ended` 为准；`stop` 没有完成回调。

### 4.8 本地麦克风

设置 `videoContainer` 后，SDK 在进房完成时自动开启麦克风上行（需要宿主在 Info.plist 配置 `NSMicrophoneUsageDescription`）。自动开麦失败不会结束任务，错误通过 `onErrorListener` 上报。只能在任务 `Active` 后控制；房间层尚未就绪时调用会排队，就绪后执行。

| 方法 | 说明 |
|---|---|
| `setMicrophoneMuted:completion:` | 静音/恢复上行；只停上行，不释放采集设备。未启用房间层或任务未 `Active` 时通过 `onErrorListener` 返回 `InvalidRequest` |
| `isMicrophoneMuted` | 当前是否静音；未启用房间层或尚未开麦时为 `YES` |

`completion` 的类型为 `TCloudAvatarActionResultCompletion`：`(TCloudAvatarError * _Nullable error)`，`error` 为 `nil` 表示成功；传 `nil` 时不回调，错误统一走 `onErrorListener`。

### 4.9 本地摄像头

摄像头默认关闭。开启后会发布到房间，用于和实时虚拟人做视频交互；第一次开启会请求摄像头权限。本地预览渲染到 `cameraContainer`；未提供容器时只发布、不显示本地小窗。

| 方法 | 说明 |
|---|---|
| `setCameraEnabled:completion:` | 开启/关闭摄像头。只能在任务 `Active` 后调用；房间层未就绪时排队。未启用房间层或权限被拒时通过 `onErrorListener` 返回 `InvalidRequest` / `ServiceUnavailable` |
| `isCameraEnabled` | 摄像头是否已开启（采集 + 发布）；未启用房间层时为 `NO` |


## 5. 枚举与错误

### 5.1 任务状态

| 值 | 数值 | 说明 |
|---|---|---|
| `Idle` | 0 | 未开始 |
| `Creating` | 1 | 正在创建 |
| `Initializing` | 2 | 任务已创建，等待开播 |
| `Active` | 3 | 已开播，**正在计费** |
| `Ending` | 4 | 正在结束 |
| `Ended` | 5 | 已结束 |
| `Failed` | 6 | 失败 |

### 5.2 指令结果

| 值 | 数值 | 说明 |
|---|---|---|
| `Accepted` | 0 | 已下发；**不代表服务端已生效** |
| `NotReady` | 1 | 未开播，应排队重试 |
| `Rejected` | 2 | 本地校验失败 |
| `Released` | 3 | 任务已结束 |

### 5.3 错误码

| 值 | 数值 | 可重试 |
|---|---|---|
| `ServiceUnavailable` | 0 | 是 |
| `SignatureInvalid` | 1 | 否 |
| `InvalidRequest` | 2 | 否 |
| `ConcurrencyLimit` | 3 | 否 |
| `ResourceUnavailable` | 4 | 是 |
| `SessionNotFound` | 5 | 否 |

`TCloudAvatarError.detail` 只用于排障日志，不要展示给终端用户。

### 5.4 内容审核

`Strict`（默认）/ `Off`。`Off` 也可能被服务端策略抬高为 `Strict`。

### 5.5 语音模型、后端模型、分辨率与参考图场景取值

`TCloudAvatarTtsModelQwenOmni`（`0`）、`TCloudAvatarTtsModelDoubao`（`1`）为语音模型取值；`TCloudAvatarModelAvatarVuV1`（`@"avatar_vu_v1"`）、`TCloudAvatarModelAvatarVuV2`（`@"avatar_vu_v2"`）为后端模型取值；`TCloudAvatarResolution720p`、`TCloudAvatarResolution1080p`、`TCloudAvatarResolution2K` 为分辨率取值；`TCloudAvatarRefImageSceneTypeHandheld`（`@"handheld"`）、`TCloudAvatarRefImageSceneTypeOutfit`（`@"outfit"`）、`TCloudAvatarRefImageSceneTypeBackground`（`@"background"`）为参考图场景取值。

## 6. 进房信息

`TCloudAvatarJoinInfo` 由服务端在任务开播后下发，与任务管理凭证是两把钥匙：

| 字段 | 说明 |
|---|---|
| `appId` | 音视频应用 ID（TRTC 为 SDKAppID，接入时转数值） |
| `channelId` | 房间/频道标识（TRTC 按**字符串房间号**进房） |
| `userId` | **客户端**进房身份 |
| `token` | 进房凭证 |
| `tokenExpireAt` | 凭证过期时间（Unix 秒）；0 表示未给出 |

实时虚拟人使用的用户 ID 不作为对外约定；订阅房间中出现的主视频与音频即可。

## 7. 线程与生命周期

- 回调默认投递到**主队列**，可用 `callbackQueue` 指定其他队列。
- SDK 内部使用独立串行队列做网络与定时，不阻塞调用方。
- SDK 不监听前后台：退后台或进程被杀时，由服务端在心跳超时后结束任务并停止计费；需要主动结束请在退后台时调用 `stop`。

## 8. 更新日志

| 版本 | 发布日期 | 更新说明 |
|---|---|---|
| 1.6.0 | 2026-12-30 | **资源库形象与音色参数**：新增 `avatarResourceName` / `voiceResourceName`（`TCloudAvatarOptions`、`TCloudAvatarSessionUpdate`）；旧参数 `resourceId` / `voiceResourceId` 标记废弃但保持兼容。<br>**VAD 与录制**：新增创建参数 `vad`（`TCloudAvatarVadConfig`：`mode` / `threshold` / `audioFinishDelayMs` / `proactiveChatDelayMs`）与 `recording`（默认 `NO`，仅托管 RTC 可开启）。<br>**参考图与运行中换音色**：新增参考图操作 `applyReferenceImages:`（`TCloudAvatarReferenceImage`，1~3 张）/ `clearReferenceImages`，以及运行中更换音色 `updateVoiceResourceName:`。<br>**切换形象增强**：新增 `switchAvatarWithOptions:`（`TCloudAvatarSwitchAvatarOptions`），支持 `avatarResourceName` / `imageUrl` / `videoResourceNames`（0~5 个），旧的 `switchAvatar:videos:` 及 `resourceId` + `videos` 仍保持兼容。 |
| 1.5.0 | 2026-12-22 | **待机动作配置**：新增 `idleMotion` 参数（`TCloudAvatarIdleMotion` / `TCloudAvatarMotion` / `TCloudAvatarMotionScheduling`），支持开启/关闭、随机或智能推荐、自定义动作列表（名称、内容、权重、适用场景）以及动作间隔与静止时长配置；仅创建任务时生效，运行中不可修改。<br>**后端模型切换**：新增 `model` 参数（`TCloudAvatarModelAvatarVuV1` / `TCloudAvatarModelAvatarVuV2`，对应 `avatar_vu_v1` / `avatar_vu_v2`），iOS 默认使用 `avatar_vu_v2`，可显式切回旧版模型。 |
