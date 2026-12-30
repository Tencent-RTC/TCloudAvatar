# 实时虚拟人 Android SDK 接口文档


> SDK 版本：1.6.0
> 适用平台：Android（Java 8 / minSdk 21）

## 1. 概述

实时虚拟人 Android SDK 封装实时虚拟人任务的完整流程：创建任务、等待开播、自动进房、订阅渲染、麦克风/摄像头控制、断线重连、指令下发与结束任务。

设置 `videoContainer` 后房间层自动工作（TRTC 由宿主提供）；不设置时退化为仅任务管理，衔接点是
`TCloudAvatarClient.getJoinInfo()` 返回的进房信息。接入流程与注意事项请参见《集成文档》。

## 2. 接口概览

| 接口 / 对象 | 说明 |
|---|---|
| `TCloudAvatar.createAvatarClient(options)` | 创建客户端 |
| `client.start()` | 启动任务 |
| `client.setOnStateChangeListener(listener)` | 设置状态监听 |
| `client.setOnErrorListener(listener)` | 设置错误监听 |
| `client.setLogger(logger)` | 设置诊断日志 |
| `client.updateSession()` / `updatePersona()` / `updateVoice()` | 更新会话配置 |
| `client.switchAvatar()` / `resetPose()` | 切换形象与复位 |
| `client.sendText()` / `speak()` / `action()` / `interrupt()` | 驱动实时虚拟人 |
| `client.getJoinInfo()` | 获取进房信息 |
| `client.setMicrophoneMuted(boolean[, listener])` | 静音/恢复麦克风（需启用房间层） |
| `client.isMicrophoneMuted()` | 麦克风是否静音 |
| `client.setCameraEnabled(boolean[, listener])` | 开关摄像头（需启用房间层） |
| `client.isCameraEnabled()` | 摄像头是否开启 |
| `client.stop()` | 结束任务并停止计费 |

### 2.1 导出项

| 导出项 | 类型 | 说明 |
|---|---|---|
| `TCloudAvatar` | class | 入口类 |
| `TCloudAvatarOptions` | class | 创建参数 |
| `TCloudAvatarRtcInfo` | class | 任务管理鉴权信息 |
| `TCloudAvatarClient` | class | 客户端 |
| `TCloudAvatarJoinInfo` | class | 服务端开播后下发的进房信息 |
| `TCloudAvatarTaskState` | enum | 任务状态 |
| `TCloudAvatarUpdateResult` | enum | 指令受理结果 |
| `TCloudAvatarErrorCode` | enum | 错误码 |
| `TCloudAvatarError` | exception | 错误对象 |
| `TCloudAvatarModerationLevel` | enum | 内容审核策略 |
| `TCloudAvatarTtsModel` | enum | 语音模型 |
| `TCloudAvatarModel` | enum | 后端模型 |
| `TCloudAvatarResolution` | enum | 分辨率 |
| `TCloudAvatarVideoFit` | enum | 画面填充方式 |
| `TCloudAvatarActionResultListener` | interface | 麦克风 / 摄像头操作的异步结果回调 |
| `TCloudAvatarSessionUpdate` | class | 会话配置更新 |
| `TCloudAvatarLlmConfig` | class | 大模型配置 |

## 3. 初始化

### 3.1 引入

将 `tcloud-avatar-android-release.aar` 放到工程的 `libs/`，并在模块的 `build.gradle` 中加入：

```gradle
dependencies {
    implementation files('libs/tcloud-avatar-android-release.aar')
}
```

### 3.2 TCloudAvatar.createAvatarClient(options)

创建实时虚拟人客户端。该接口**同步返回** `TCloudAvatarClient`（状态为 `IDLE`），只完成参数校验与对象装配，不发起网络请求；调用 `client.start()` 后才开始创建任务。

参数不合法时返回 `null`（同步校验，不触发监听器）。

#### 3.2.1 TCloudAvatarOptions

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `rtcInfo` | `TCloudAvatarRtcInfo` | 是 | 任务管理鉴权信息 |
| `persona` | String | 是 | 人设描述，最长 5,000 个 UTF-8 字符 |
| `avatarResourceName` | String | 三选一 | 资源库中的实时虚拟人资源名（推荐） |
| `resourceId` | String | 三选一 | 已生成实时虚拟人资产 ID（已废弃，仍兼容） |
| `imageUrl` | String | 三选一 | 形象图地址，公网 `http(s)` |
| `welcomeMessage` | String | 否 | 开场白指令，最长 200 个 UTF-8 字符 |
| `ttsModel` | `TCloudAvatarTtsModel` | 是 | 语音模型，`TCloudAvatarTtsModel.QWEN_OMNI`（`0`）/ `TCloudAvatarTtsModel.DOUBAO`（`1`），创建后不可修改 |
| `voiceResourceName` | String | 否 | 资源库中的声纹/音色资源名（推荐）；与 `voiceId`、`voiceResourceId` 互斥 |
| `voiceId` | String | 否 | 预设音色名称（平台内置音色库）；与 `voiceResourceName` 互斥 |
| `voiceResourceId` | String | 否 | 克隆音色 ID（已废弃，仍兼容）；与 `voiceResourceName` 互斥 |
| `vad` | `TCloudAvatarVadConfig` | 否 | 说话结束与轮次判断参数（`mode` / `threshold` / `audioFinishDelayMs` / `proactiveChatDelayMs`） |
| `recording` | Boolean | 否 | 是否开启录制，默认 `false`；仅托管 RTC 可开启 |
| `llmTemperature` | Double | 否 | 采样温度 `[0, 2)` |
| `llmMaxTokens` | Integer | 否 | 单轮最大 token `[1, 65536]` |
| `model` | `TCloudAvatarModel` | 否 | 后端模型，`TCloudAvatarModel.AVATAR_VU_V1` / `TCloudAvatarModel.AVATAR_VU_V2`（默认）；不设置时默认使用 `AVATAR_VU_V2`，创建后不可修改 |
| `resolution` | `TCloudAvatarResolution` | 否 | 分辨率 |
| `moderationLevel` | `TCloudAvatarModerationLevel` | 否 | 内容审核策略，默认 `STRICT` |
| `region` | `TCloudAvatarRegion` | 否 | 服务区域，默认 `CN` |
| `videoContainer` | `ViewGroup` | 否 | 远端画面容器；设置后启用内置房间层 |
| `cameraContainer` | `ViewGroup` | 否 | 本地摄像头预览容器；可为空（只发布不预览） |
| `videoFit` | `TCloudAvatarVideoFit` | 否 | 画面填充方式，默认 `FIT` |

`avatarResourceName`、`resourceId` 与 `imageUrl` 必须且只能填写一个；`voiceResourceName` 与 `voiceId`、`voiceResourceId` 互斥。所有字段均可用同名 setter 设置，setter 返回 options 本身，支持链式调用。

**`region` 取值**

| 枚举成员 | 数值 | 说明 |
|---|---|---|
| `TCloudAvatarRegion.CN` | `0` | 中国大陆（默认） |
| `TCloudAvatarRegion.GLOBAL` | `1` | 全球 |

海外业务**必须显式设置** `TCloudAvatarRegion.GLOBAL`；不设置会走中国大陆后端。

#### 3.2.2 TCloudAvatarRtcInfo

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `appId` | String | 是 | 音视频应用的 SDKAppID |
| `userId` | String | 是 | 任务管理鉴权身份，1~32 个字符，仅字母、数字、下划线、连字符 |
| `userSig` | String | 条件必填 | 任务管理鉴权签名；未提供 `userSigProvider` 时必填 |
| `userSigProvider` | `TCloudAvatarUserSigProvider` | 条件必填 | 签名获取函数，每个请求前调用 |

#### 3.2.3 返回参数

| 类型 | 说明 |
|---|---|
| `TCloudAvatarClient` | 实时虚拟人客户端；参数不合法时返回 `null` |

#### 3.2.4 示例

```java
TCloudAvatarOptions options = new TCloudAvatarOptions()
        .setRtcInfo(new TCloudAvatarRtcInfo()
                .setAppId("1400000000")
                .setUserId("user_001")
                .setUserSig("<任务管理鉴权签名>"))
        .setPersona("你是甜甜 Tina，声音温暖亲切，回答问题简洁有条理。")
        .setImageUrl("https://example.com/avatar.png")
        .setWelcomeMessage("热情打招呼")
        .setTtsModel(TCloudAvatarTtsModel.DOUBAO)
        .setVoiceId("Tina");

TCloudAvatarClient client = TCloudAvatar.createAvatarClient(options);
```

## 4. 客户端

### 4.1 监听与启动

```java
client.setOnStateChangeListener((state, endReason) -> {
    if (state == TCloudAvatarTaskState.ACTIVE) {
        // 已开播，可以下发指令
        TCloudAvatarJoinInfo rtc = client.getJoinInfo();
    }
});
client.setOnErrorListener((message, error) -> Log.e("avatar", message + " " + error.getCode()));
client.setLogger(msg -> Log.d("avatar", msg));
client.start();
```

先注册监听与日志，再调用 `start()`。收到 `ACTIVE` 即「已开播、可以下发指令」；错误只从 `onError` 出来，没有单独的 ready / failure 回调。

> 日志是一行纯文本。任务身份只出现在 `Task created: taskId=…` 那一行，其余日志不加前缀。

### 4.2 标识与状态

| 方法 | 说明 |
|---|---|
| `getTaskId()` | 任务 ID，不透明字符串，只透传 |
| `getRemainingSeconds()` | 剩余秒数；建流完成前为 0 |
| `getJoinInfo()` | 进房信息，`ACTIVE` 后一定可用 |
| `getState()` | 当前状态 |
| `getEndReason()` | 结束原因；未结束时为空串 |

### 4.3 会话配置

`updateSession(TCloudAvatarSessionUpdate)` 可合并更新人设（`persona`）、音色（`voiceResourceName` / `voiceId` / `voiceResourceId`）与大模型配置（`llmConfig`：`temperature` / `maxTokens`）；也可分别调用 `updatePersona(String)`、`updateVoice(String)`、`updateVoiceResourceName(String)`。

### 4.4 切换形象

```java
client.switchAvatar("hy75HErx...", Arrays.asList("https://example.com/avatar.mp4"));
```

也支持新协议字段：

```java
client.switchAvatar(new TCloudAvatarSwitchAvatarOptions()
        .setAvatarResourceName("<avatar-resource-name>")
        .setVideoResourceNames(Arrays.asList("<video-resource-1>")));
client.switchAvatar(new TCloudAvatarSwitchAvatarOptions()
        .setImageUrl("https://example.com/avatar.png"));
```

目标形象在 `avatarResourceName`（推荐）/ `imageUrl` / 旧 `resourceId` 中三选一；新字段与旧版 `resourceId` / `videos` 不可混用。

### 4.4.1 参考图

- `applyReferenceImages(List<TCloudAvatarReferenceImage>)`：添加/应用参考图（1~3 张），每项需提供 `resourceName` 或 `imageUrl`（二选一）、`imageId`（1~64 字符、单次请求内唯一）、`sceneType`（`TCloudAvatarRefImageSceneType`：`HANDHELD` 手持物 / `OUTFIT` 换装 / `BACKGROUND` 换背景），可选 `description`（≤1000 字符）。
- `clearReferenceImages()`：清除全部参考图。

两者均返回 `TCloudAvatarUpdateResult`，只表示本地已下发，不同步返回渲染结果。

### 4.5 复位

`resetPose()` 让实时虚拟人回到默认姿态。

### 4.6 文本驱动

| 方法 | qwen_omni（`TCloudAvatarTtsModel.QWEN_OMNI`） | doubao（`TCloudAvatarTtsModel.DOUBAO`） |
|---|---|---|
| `sendText(text, action)` | 支持 | 不支持 |
| `speak(text)` | 不支持 | 支持 |
| `action(prompt)` | 支持 | 支持 |
| `interrupt()` | 支持 | 支持 |

不支持的组合在本地直接返回 `REJECTED`，不会发出请求。

### 4.7 结束

`stop()` 发出结束请求并停止计费，幂等。结束以状态监听收到 `ENDED` 为准；`stop()` 没有完成回调。

### 4.8 本地麦克风

设置 `videoContainer` 后，SDK 在进房完成时自动开启麦克风上行（需要宿主已授予 `RECORD_AUDIO`）。自动开麦失败不会结束任务，错误通过 `onError` 上报。只能在任务 `ACTIVE` 后控制；房间层尚未就绪时调用会排队，就绪后执行。

| 方法 | 说明 |
|---|---|
| `setMicrophoneMuted(boolean muted)` | 静音/恢复上行；只停上行，不释放采集设备。未启用房间层或任务未 `ACTIVE` 时通过 `onError` 返回 `INVALID_REQUEST` |
| `setMicrophoneMuted(boolean muted, TCloudAvatarActionResultListener listener)` | 同上，结果回给 `listener`：成功调用 `onSuccess()`，失败调用 `onError(message, error)`；未传 `listener` 时统一走 `onError` |
| `isMicrophoneMuted()` | 当前是否静音；未启用房间层或尚未开麦时返回 `true` |

### 4.9 本地摄像头

摄像头默认关闭。开启后会发布到房间，用于和实时虚拟人做视频交互；第一次开启会请求摄像头权限。本地预览渲染到 `cameraContainer`；未提供容器时只发布、不显示本地小窗。

| 方法 | 说明 |
|---|---|
| `setCameraEnabled(boolean enabled)` | 开启/关闭摄像头。只能在任务 `ACTIVE` 后调用；房间层未就绪时排队。未启用房间层或权限被拒时通过 `onError` 返回 `INVALID_REQUEST` / `SERVICE_UNAVAILABLE` |
| `setCameraEnabled(boolean enabled, TCloudAvatarActionResultListener listener)` | 同上，结果回给 `listener` |
| `isCameraEnabled()` | 摄像头是否已开启（采集 + 发布）；未启用房间层时返回 `false` |


## 5. 枚举与错误

### 5.1 任务状态

| 值 | 数值 | 说明 |
|---|---|---|
| `IDLE` | 0 | 未开始 |
| `CREATING` | 1 | 正在创建 |
| `INITIALIZING` | 2 | 任务已创建，等待开播 |
| `ACTIVE` | 3 | 已开播，**正在计费** |
| `ENDING` | 4 | 正在结束 |
| `ENDED` | 5 | 已结束 |
| `FAILED` | 6 | 失败 |

### 5.2 指令结果

| 值 | 数值 | 说明 |
|---|---|---|
| `ACCEPTED` | 0 | 已下发；**不代表服务端已生效** |
| `NOT_READY` | 1 | 未开播，应排队重试 |
| `REJECTED` | 2 | 本地校验失败 |
| `RELEASED` | 3 | 任务已结束 |

### 5.3 错误码

| 值 | 数值 | 可重试 |
|---|---|---|
| `SERVICE_UNAVAILABLE` | 0 | 是 |
| `SIGNATURE_INVALID` | 1 | 否 |
| `INVALID_REQUEST` | 2 | 否 |
| `CONCURRENCY_LIMIT` | 3 | 否 |
| `RESOURCE_UNAVAILABLE` | 4 | 是 |
| `SESSION_NOT_FOUND` | 5 | 否 |

`TCloudAvatarError.getDetail()` 只用于排障日志，不要展示给终端用户。

### 5.4 内容审核

`STRICT`（默认）/ `OFF`。`OFF` 也可能被服务端策略抬高为 `STRICT`。

### 5.5 枚举取值

`TCloudAvatarTtsModel`（`QWEN_OMNI` 为 `0`、`DOUBAO` 为 `1`）、`TCloudAvatarModel`（`AVATAR_VU_V1` / `AVATAR_VU_V2`）与 `TCloudAvatarResolution` 的成员值就是接口取值，可用 `getCode()` / `getValue()` 读取。

## 6. 进房信息

`TCloudAvatarJoinInfo` 由服务端在任务开播后下发，与任务管理凭证是两把钥匙：

| 字段 | 说明 |
|---|---|
| `getAppId()` | 音视频应用 ID（TRTC 为 SDKAppID，接入时转数值） |
| `getChannelId()` | 房间/频道标识（TRTC 按**字符串房间号**进房） |
| `getUserId()` | **客户端**进房身份 |
| `getToken()` | 进房凭证 |
| `getTokenExpireAt()` | 凭证过期时间（Unix 秒）；0 表示未给出 |

实时虚拟人使用的用户 ID 不作为对外约定；订阅房间中出现的主视频与音频即可。

## 7. 线程与生命周期

- 所有回调默认投递到**主线程**。
- SDK 内部使用单独的 daemon 线程做网络与定时，不阻塞调用方。
- SDK 不监听前后台：退后台或进程被杀时，由服务端在心跳超时后结束任务并停止计费；需要主动结束请在退后台时调用 `stop()`。
