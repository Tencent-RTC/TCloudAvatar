# 实时虚拟人 Flutter SDK 接口文档

> SDK 版本：1.6.0
> 适用平台：Flutter（Android / iOS）

## 1. 概述

SDK 提供两层能力：

- **任务管理**：创建实时虚拟人任务、监听状态、获取进房信息、下发指令、结束任务。
- **实时通话**：在任务管理之上完成进房、订阅、渲染、麦克风上行和通话页交互。

## 2. 接口概览

| 接口 / 对象 | 说明 |
|---|---|
| `TCloudAvatarOptions` | 创建任务参数 |
| `TCloudAvatarRtcInfo` | 鉴权信息 |
| `TCloudAvatarIdleMotion` / `TCloudAvatarMotion` / `TCloudAvatarMotionScheduling` | 待机动作配置 |
| `TCloudAvatarClient` | 任务管理客户端 |
| `TCloudAvatarJoinInfo` | 进房信息 |
| `TCloudAvatarRealtime` | 实时通话入口 |
| `TCloudAvatarRealtimeClient` | 实时通话客户端 |
| `TCloudAvatarRealtimeState` | 通话状态快照 |
| `TCloudAvatarRealtimeView` | 实时虚拟人渲染组件 |

## 3. 初始化

### 3.1 TCloudAvatarOptions

```dart
TCloudAvatarOptions(
  rtcInfo: TCloudAvatarRtcInfo(
    appId: '1400xxxxxx',
    userId: 'user_001',
    userSig: '<服务端签发>',
  ),
  persona: '你是甜甜 Tina…',
  imageUrl: 'https://example.com/avatar.png',
  ttsModel: TCloudAvatarTtsModel.qwenOmni,
  voiceId: 'Tina',
  welcomeMessage: '热情打招呼',
)
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `rtcInfo` | `TCloudAvatarRtcInfo` | 是 | 鉴权信息 |
| `persona` | `String` | 是 | 人设，最长 5000 字符 |
| `avatarResourceName` | `String?` | 三选一 | 资源库形象资源名（推荐） |
| `resourceId` | `String?` | 三选一 | 资产库形象 ID（已废弃，仍兼容） |
| `imageUrl` | `String?` | 三选一 | 公网图片地址 |
| `welcomeMessage` | `String?` | 否 | 开场白，最长 200 字符 |
| `idleMotion` | `TCloudAvatarIdleMotion?` | 否 | 待机动作配置，见 3.3；不传则不配置，创建后不可修改 |
| `ttsModel` | `TCloudAvatarTtsModel` | 是 | `qwenOmni`（`0`）/ `doubao`（`1`） |
| `voiceResourceName` | `String?` | 否 | 资源库声纹/音色资源名（与 `voiceId` / `voiceResourceId` 互斥） |
| `voiceId` | `String?` | 否 | 内置音色 |
| `voiceResourceId` | `String?` | 否 | 克隆音色（已废弃，仍兼容） |
| `vad` | `TCloudAvatarVadConfig?` | 否 | 说话结束与轮次判断参数 |
| `recording` | `bool?` | 否 | 是否开启录制，默认 `false`；仅托管 RTC 可开启 |
| `llmTemperature` | `double?` | 否 | `[0, 2)` |
| `llmMaxTokens` | `int?` | 否 | `[1, 65536]` |
| `model` | `TCloudAvatarModel?` | 否 | 后端模型：`avatarVuV1`（默认）/ `avatarVuV2`；不传由服务端默认，创建后不可修改 |
| `resolution` | `TCloudAvatarResolution?` | 否 | `p720` / `p1080` / `p2k` |
| `moderationLevel` | `TCloudAvatarModerationLevel?` | 否 | `strict` / `off` |
| `region` | `TCloudAvatarRegion` | 否 | 默认 `cn` |
| `enableLog` | `bool` | 否 | 是否输出诊断日志 |

约束：

- `avatarResourceName`、`resourceId` 与 `imageUrl` 必须且只能提供一个；
- `voiceResourceName` 与 `voiceId`、`voiceResourceId` 互斥；三者至少提供一个；
- 参数不合法时构造函数抛出 `ArgumentError`。

### 3.2 TCloudAvatarRtcInfo

| 字段 | 类型 | 说明 |
|---|---|---|
| `appId` | `String` | 实时音视频 SDKAppID |
| `userId` | `String` | 鉴权身份，1~32 位字母、数字、`_`、`-` |
| `userSig` | `String` | 服务端签发的签名 |

### 3.3 TCloudAvatarIdleMotion

待机动作配置。**仅在创建时生效，任务运行中不可热更新**；不设置 `options.idleMotion` 时不配置待机动作。

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `enabled` | `bool?` | 否 | 是否启用待机动作，默认 `true`；显式设为 `false` 时关闭待机动作 |
| `recommend` | `String?` | 否 | 推荐方式：`random`（加权随机，默认）/ `intelligent`（按人设与对话推荐） |
| `motions` | `List<TCloudAvatarMotion>?` | 否 | 自定义动作列表，最多 50 条 |
| `motions[].name` | `String?` | 是 | 动作展示名，最长 200 字符 |
| `motions[].content` | `String?` | 是 | 动作执行文本，1~200 字符 |
| `motions[].weight` | `double?` | 否 | 抽取权重，取值范围 `[0.1, 10]`，默认 `1`；需为有限数值 |
| `motions[].motionDescription` | `String?` | 否 | 该待机动作的适用场景说明，用于 `intelligent` 推荐时选择动作；最长 100 字符 |
| `scheduling` | `TCloudAvatarMotionScheduling?` | 否 | 动作节奏配置 |
| `scheduling.motionInterval` | `int?` | 否 | 两次动作间隔，取值范围 `[5, 60]` 秒，默认 `10` |
| `scheduling.restAfterMotion` | `int?` | 否 | 动作后静止时长，取值范围 `[1, 60]` 秒，默认 `5` |

约束与说明：

- `motionDescription` 用于说明该动作「何时适合使用」，动作具体做什么由 `content` 描述；
- 启用待机动作时，SDK 会自动使用自定义动作来源，无需额外配置；
- **校验分工**：上述数量上限（`motions` ≤ 50）、取值范围（`weight` `[0.1, 10]`、`motionInterval` `[5, 60]`、`restAfterMotion` `[1, 60]`）及必填组合**不由 SDK 本地拦截，超范围由服务端拒绝**；
- **Flutter 侧失败形态**：
  - `weight` 为非有限数值（`NaN` / `Infinity`）时，构造 `TCloudAvatarOptions` 会同步抛出 `ArgumentError`；
  - 序列化后的待机动作配置超过 8192 UTF-8 字节（或原生参数结构非法）时，会在调用 `client.start()` 时被原生层拒绝，抛出 `PlatformException`（错误码 `INVALID_OPTIONS`），并同时在 `errors` 流与 `joinInfo` 中上报 `TCloudAvatarError`（`TCloudAvatarErrorCode.invalidRequest`）。

```dart
final options = TCloudAvatarOptions(
  rtcInfo: TCloudAvatarRtcInfo(
    appId: '1400xxxxxx',
    userId: 'user_001',
    userSig: '<服务端签发>',
  ),
  persona: '你是甜甜 Tina…',
  imageUrl: 'https://example.com/avatar.png',
  ttsModel: TCloudAvatarTtsModel.qwenOmni,
  voiceId: 'Tina',
  idleMotion: const TCloudAvatarIdleMotion(
    enabled: true,
    recommend: 'random',
    motions: [
      TCloudAvatarMotion(
        name: '点头',
        content: '轻轻点头',
        weight: 2,
        motionDescription: '赞同或确认时',
      ),
    ],
    scheduling: TCloudAvatarMotionScheduling(
      motionInterval: 10,
      restAfterMotion: 5,
    ),
  ),
);
```

### 3.4 创建任务管理客户端

```dart
final client = TCloudAvatarClient.createAvatarClient(options);
```

同步返回客户端，不发起网络请求。同一时间只允许一个活动客户端；重复创建会抛出
`StateError`，需要先对旧客户端调用 `dispose()`。

## 4. 任务管理客户端

### 4.1 状态与事件

| 成员 | 类型 | 说明 |
|---|---|---|
| `states` | `Stream<TCloudAvatarTaskState>` | 任务状态变化 |
| `errors` | `Stream<TCloudAvatarError>` | 异步错误 |
| `logs` | `Stream<String>` | 诊断日志（需 `enableLog: true`） |

### 4.2 启动与进房信息

| 方法 / 属性 | 返回 | 说明 |
|---|---|---|
| `start()` | `Future<void>` | 发起任务创建，完成表示请求已发出 |
| `joinInfo` | `Future<TCloudAvatarJoinInfo>` | 任务开播后完成；失败时以错误完成 |
| `state` | `TCloudAvatarTaskState` | 当前状态 |
| `currentJoinInfo` | `TCloudAvatarJoinInfo?` | 当前进房信息 |
| `lastError` | `TCloudAvatarError?` | 最近一次错误 |
| `endReason` | `String?` | 结束原因 |

### 4.3 指令

| 方法 | 模型支持 | 说明 |
|---|---|---|
| `speak(String text)` | `doubao` | 播报文本 |
| `sendText(String text, {bool? action})` | `qwenOmni` | 对话文本；`action` 控制是否允许同时触发动效，`null` 表示不指定 |
| `action(String prompt)` | 两者 | 触发动效 |
| `interrupt()` | 两者 | 打断当前输出 |
| `updatePersona(String persona)` | 两者 | 更新人设 |
| `updateVoice(String voiceId)` | 两者 | 切换同模型音色 |
| `updateVoiceResourceName(String resourceName)` | 两者 | 切换同模型音色资源名 |
| `updateSession(TCloudAvatarSessionUpdate update)` | 两者 | 合并下发人设 / 音色 / 大模型配置 |
| `switchAvatar(String resourceId, List<String> videoUrls)` | 两者 | 切换形象（旧字段） |
| `switchAvatarWithOptions(TCloudAvatarSwitchAvatarOptions options)` | 两者 | 切换形象（`avatarResourceName` / `imageUrl` / `videoResourceNames`） |
| `applyReferenceImages(List<TCloudAvatarReferenceImage> images)` | 两者 | 添加/应用参考图（1~3 张，`sceneType` 取 `TCloudAvatarRefImageSceneType.handheld` / `outfit` / `background`） |
| `clearReferenceImages()` | 两者 | 清除全部参考图 |
| `resetPose()` | 两者 | 复位姿态 |

`TCloudAvatarSessionUpdate` 至少设置一项，空更新会被本地拒绝（`rejected`）：

| 字段 | 说明 |
|---|---|
| `persona` | 人设描述 |
| `voiceId` | 预设音色名称 |
| `voiceResourceId` | 克隆音色 ID（已废弃，仍兼容） |
| `voiceResourceName` | 声纹/音色资源名（与 `voiceId` / `voiceResourceId` 互斥） |
| `llmConfig` | `TCloudAvatarLlmConfig`：`temperature` 取值 `[0, 2)`，`maxTokens` 取值 `[1, 65536]` |

返回值 `TCloudAvatarUpdateResult`：

| 值 | 说明 |
|---|---|
| `accepted` | 已下发，不代表服务端已生效 |
| `notReady` | 任务尚未开播，应排队重试 |
| `rejected` | 本地校验失败 |
| `released` | 任务已结束 |

### 4.4 任务信息与结束

| 方法 | 返回 | 说明 |
|---|---|---|
| `getTaskId()` | `Future<String?>` | 任务 ID |
| `getRemainingSeconds()` | `Future<int>` | 剩余时长（秒） |
| `stop()` | `Future<void>` | 结束任务并停止计费，幂等 |
| `waitForEnded({Duration timeout})` | `Future<void>` | 等待 `ENDED` |
| `dispose()` | `Future<void>` | 结束任务（如未结束）并释放资源 |

## 5. 实时通话

### 5.1 入口

```dart
final client = TCloudAvatarRealtime.createRealtimeClient(
  options,
  trtc: null,                       // 可选；默认使用当前 TRTC 引擎
  autoStartLocalAudio: true,
  audioQuality: TRTCAudioQuality.speech,
);
```

返回 `TCloudAvatarRealtimeClient`。

### 5.2 TCloudAvatarRealtimeClient

| 成员 | 类型 | 说明 |
|---|---|---|
| `states` | `Stream<TCloudAvatarRealtimeState>` | 状态快照流 |
| `currentState` | `TCloudAvatarRealtimeState` | 当前快照 |
| `avatarClient` | `TCloudAvatarClient` | 底层任务客户端 |
| `joinInfo` | `TCloudAvatarJoinInfo?` | 进房信息 |
| `start()` | `Future<TCloudAvatarJoinInfo>` | 创建任务、进房并开始麦克风上行 |
| `hangup()` | `Future<void>` | 退出房间并结束任务 |
| `dispose()` | `Future<void>` | 释放资源 |
| `muteLocalAudio(bool mute)` | `Future<void>` | 静音/恢复上行 |
| `setSpeakerphone(bool on)` | `Future<void>` | 扬声器/听筒切换 |
| `interrupt()` | `Future<TCloudAvatarUpdateResult>` | 打断 |
| `speak(text)` / `sendText(text)` / `action(prompt)` | `Future<TCloudAvatarUpdateResult>` | 透传任务指令 |
| `bindVideoView(int viewId)` | `void` | 绑定渲染视图（组件内部使用） |
| `unbindVideoView()` | `void` | 解绑渲染视图 |

### 5.3 TCloudAvatarRealtimeState

| 字段 | 类型 | 说明 |
|---|---|---|
| `taskState` | `TCloudAvatarTaskState` | 任务状态 |
| `roomState` | `TCloudAvatarRoomState` | 房间状态 |
| `avatarUserId` | `String?` | 实时虚拟人远端用户 |
| `joinInfo` | `TCloudAvatarJoinInfo?` | 进房信息 |
| `hasVideo` | `bool` | 是否已发现实时虚拟人视频 |
| `lastError` | `TCloudAvatarError?` | 最近一次任务错误 |
| `lastTrtcError` | `String?` | 最近一次实时音视频错误 |
| `rtt` | `int?` | 往返延迟（毫秒） |
| `downLoss` | `int?` | 下行丢包率 |
| `connectedAt` | `DateTime?` | 进房成功时间 |
| `isMuted` | `bool` | 本地是否静音 |
| `isSpeakerphone` | `bool` | 是否扬声器 |

`TCloudAvatarRoomState`：`idle`、`connecting`、`connected`、`reconnecting`、
`disconnected`、`failed`。

### 5.4 TCloudAvatarRealtimeView

```dart
TCloudAvatarRealtimeView(
  client: client,
  placeholder: const MyPlaceholder(),
)
```

自动发现并渲染实时虚拟人远端视频；视频出现前显示 `placeholder`。

## 6. 枚举与错误

### 6.1 任务状态

| 值 | 说明 |
|---|---|
| `idle` | 未开始 |
| `creating` | 创建中 |
| `initializing` | 任务已创建，等待开播 |
| `active` | 已开播，计费中 |
| `ending` | 结束中 |
| `ended` | 已结束 |
| `failed` | 失败 |

### 6.2 错误码

| 值 | 说明 | 可重试 |
|---|---|---|
| `serviceUnavailable` | 服务暂不可用 | 是 |
| `signatureInvalid` | 鉴权失败 | 否 |
| `invalidRequest` | 参数错误 | 否 |
| `concurrencyLimit` | 并发超限 | 否 |
| `resourceUnavailable` | 资源暂不可用 | 是 |
| `sessionNotFound` | 任务不存在或已结束 | 否 |

`TCloudAvatarError` 字段：`code`、`message`、`detail`、`retryable`。

> `detail` 仅用于排障日志，不要展示给终端用户。

### 6.3 其他枚举

| 枚举 | 值 |
|---|---|
| `TCloudAvatarTtsModel` | `qwenOmni`（`0`）、`doubao`（`1`） |
| `TCloudAvatarModel` | `avatarVuV1`、`avatarVuV2` |
| `TCloudAvatarRegion` | `cn`、`global` |
| `TCloudAvatarResolution` | `p720`、`p1080`、`p2k` |
| `TCloudAvatarModerationLevel` | `strict`、`off` |
| `TCloudAvatarUpdateResult` | `accepted`、`notReady`、`rejected`、`released` |

## 7. 进房信息

`TCloudAvatarJoinInfo`：

| 字段 | 说明 |
|---|---|
| `appId` | 实时音视频应用 ID |
| `channelId` | 房间号（字符串） |
| `userId` | 客户端进房身份 |
| `token` | 进房凭证 |
| `tokenExpireAt` | 过期时间（Unix 秒，0 表示未知） |

注意事项：

- `channelId` 必须作为字符串房间号使用；
- `token` 与 `userSig` 是不同凭证；
- 实时虚拟人的用户 ID 不对外约定，加入房间后订阅主视频与音频即可。

## 8. 线程与生命周期

- 所有回调和状态流都在 Flutter 主 isolate 上；
- 同一时间只允许一个活动任务客户端、一个实时通话；
- 任务为一次性对象，结束后不能重新启动；
- 状态变为 `ACTIVE` 即开始计费，结束以 `ENDED` 为准；
- `dispose()` 是幂等的，页面销毁时务必调用。
