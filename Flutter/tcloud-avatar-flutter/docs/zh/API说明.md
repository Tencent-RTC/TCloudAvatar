# 实时虚拟人 Flutter SDK 接口文档

> SDK 版本：1.4.1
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
| `resourceId` | `String?` | 二选一 | 资产库形象 ID |
| `imageUrl` | `String?` | 二选一 | 公网图片地址 |
| `welcomeMessage` | `String?` | 否 | 开场白，最长 200 字符 |
| `ttsModel` | `TCloudAvatarTtsModel` | 是 | `qwenOmni`（`0`）/ `doubao`（`1`） |
| `voiceId` | `String?` | 二选一 | 内置音色 |
| `voiceResourceId` | `String?` | 二选一 | 克隆音色 |
| `llmTemperature` | `double?` | 否 | `[0, 2)` |
| `llmMaxTokens` | `int?` | 否 | `[1, 65536]` |
| `resolution` | `TCloudAvatarResolution?` | 否 | `p720` / `p1080` / `p2k` |
| `moderationLevel` | `TCloudAvatarModerationLevel?` | 否 | `strict` / `off` |
| `region` | `TCloudAvatarRegion` | 否 | 默认 `cn` |
| `enableLog` | `bool` | 否 | 是否输出诊断日志 |

约束：

- `resourceId` 与 `imageUrl` 必须且只能提供一个；
- `voiceId` 与 `voiceResourceId` 至少提供一个；
- 参数不合法时构造函数抛出 `ArgumentError`。

### 3.2 TCloudAvatarRtcInfo

| 字段 | 类型 | 说明 |
|---|---|---|
| `appId` | `String` | 实时音视频 SDKAppID |
| `userId` | `String` | 鉴权身份，1~32 位字母、数字、`_`、`-` |
| `userSig` | `String` | 服务端签发的签名 |

### 3.3 创建任务管理客户端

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
| `updateSession(TCloudAvatarSessionUpdate update)` | 两者 | 合并下发人设 / 音色 / 克隆音色 / 大模型配置 |
| `switchAvatar(String resourceId, List<String> videoUrls)` | 两者 | 切换形象 |
| `resetPose()` | 两者 | 复位姿态 |

`TCloudAvatarSessionUpdate` 至少设置一项，空更新会被本地拒绝（`rejected`）：

| 字段 | 说明 |
|---|---|
| `persona` | 人设描述 |
| `voiceId` | 预设音色名称 |
| `voiceResourceId` | 克隆音色 ID |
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
