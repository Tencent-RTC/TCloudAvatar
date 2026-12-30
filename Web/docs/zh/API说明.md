# 实时虚拟人 Web SDK 接口文档


> 最近更新时间：2026-12-30
> SDK 版本：1.6.0
> 适用平台：Web（浏览器）

## 1. 概述

实时虚拟人 Web SDK（`tcloud-avatar-web`）封装实时虚拟人任务的完整生命周期：创建任务、等待开播、加入实时音视频房间、订阅实时虚拟人音视频、保活、文本驱动和结束任务。

本文档介绍 SDK 的对外接口、参数、返回值、状态与错误码。接入流程与注意事项请参见《集成文档》。

## 2. 接口概览

| 接口 / 对象 | 说明 |
|---|---|
| `TCloudAvatar.createAvatarClient(options)` | 创建客户端 |
| `client.start()` | 启动任务 |
| `client.setOnStateChangeListener(fn)` | 设置状态监听 |
| `client.setOnErrorListener(fn)` | 设置错误监听 |
| `client.setOnAutoplayBlockedListener(fn)` | 设置自动播放被拦截监听 |
| `client.setLogger(fn)` | 设置诊断日志 |
| `client.updateSession()` / `updatePersona()` / `updateVoice()` / `updateVoiceResourceName()` | 更新会话配置 |
| `client.switchAvatar()` / `applyReferenceImages()` / `clearReferenceImages()` / `resetPose()` | 切换形象、参考图与复位 |
| `client.sendText()` / `speak()` / `action()` / `interrupt()` | 驱动实时虚拟人 |
| `client.setMicrophoneMuted()` / `isMicrophoneMuted()` | 控制本地麦克风上行 |
| `client.setCameraEnabled()` / `isCameraEnabled()` | 控制本地摄像头（默认关闭） |
| `client.getJoinInfo()` | 获取进房信息（`ACTIVE` 后可用） |
| `client.stop()` | 结束任务并停止计费 |

### 2.1 导出项

| 导出项 | 类型 | 说明 |
|---|---|---|
| `TCloudAvatar` | class | 入口类（`TCloudAvatar.createAvatarClient(options)`），见第 3 节 |
| `TCloudAvatarOptions` | class | 创建参数，见 3.2.1 |
| `TCloudAvatarRtcInfo` | class | 鉴权与身份信息，见 3.2.2 |
| `TCloudAvatarIdleMotion` / `TCloudAvatarMotion` / `TCloudAvatarMotionScheduling` | class | 待机动作配置，见 3.2.3 |
| `TCloudAvatarVadConfig` | class | 说话结束与轮次判断参数（VAD） |
| `TCloudAvatarReferenceImage` | class | 参考图条目，见 4.4 |
| `TCloudAvatarClient` | class | 客户端，见第 4 节 |
| `TCloudAvatarTaskState` | object | 任务状态枚举，见 5.1 |
| `TCloudAvatarUpdateResult` | object | 指令受理结果枚举，见 5.2 |
| `TCloudAvatarErrorCode` | object | 错误码枚举，见 5.3 |
| `TCloudAvatarVideoFit` | object | 画面填充方式枚举，见 5.4 |
| `TCloudAvatarModerationLevel` | object | 内容审核策略枚举，见 5.7 |
| `TCloudAvatarRegion` | object | 服务区域枚举，见 3.2.1 |
| `TCloudAvatarError` | class | 错误对象，见 5.6 |
| `TTS_MODELS` / `MODELS` / `RESOLUTIONS` / `END_REASONS` | string[] / object | 受支持的取值，见 5.5 |
| `TCloudAvatarTaskStateName` / `TCloudAvatarUpdateResultName` / `TCloudAvatarErrorCodeName` / `TCloudAvatarModerationLevelName` / `TCloudAvatarRegionName` | function | 数值枚举转名称，见 5.5 / 5.7 |
| `TCloudAvatarTtsModel` / `TCloudAvatarModel` / `TCloudAvatarResolution` / `TCloudAvatarEndReason` | object | 枚举，成员值即接口取值，见 5.5 |

## 3. 初始化

### 3.1 引入

```js
import {
  TCloudAvatar,
  TCloudAvatarOptions,
  TCloudAvatarRtcInfo,
  TCloudAvatarTaskState,
  TCloudAvatarUpdateResult,
  TCloudAvatarError,
  TCloudAvatarErrorCode,
} from 'tcloud-avatar-web'
```

### 3.2 TCloudAvatar.createAvatarClient(options)

创建实时虚拟人客户端。

该接口同步返回 `TCloudAvatarClient` 实例，此时客户端状态为 `TCloudAvatarTaskState.IDLE`。创建接口仅完成参数校验与对象初始化，不发起网络请求；调用 `client.start()` 后才开始创建任务。

`options` 必须是 `TCloudAvatarOptions` 实例，`options.rtcInfo` 必须是 `TCloudAvatarRtcInfo` 实例；传入普通对象会抛出 `TypeError`。参数不合法时同步抛出 `TCloudAvatarError`，错误码为 `INVALID_REQUEST`。

#### 3.2.1 TCloudAvatarOptions

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `rtcInfo` | `TCloudAvatarRtcInfo` | 是 | 任务管理鉴权与身份信息，见 3.2.2 |
| `persona` | string | 是 | 人设描述，最长 5,000 个 UTF-8 字符 |
| `avatarResourceName` | string | 三选一 | 资源库中的实时虚拟人资源名（推荐） |
| `resourceId` | string | 三选一 | 已生成实时虚拟人资产 ID（已废弃，仍兼容）；不推荐新接入使用 |
| `imageUrl` | string | 三选一 | 实时虚拟人形象图地址，需为公网可访问的 `http(s)` 地址 |
| `welcomeMessage` | string | 否 | 开场白指令，最长 200 个 UTF-8 字符 |
| `idleMotion` | `TCloudAvatarIdleMotion` | 否 | 待机动作配置，见 3.2.3；不传则不配置，创建后不可热更新 |
| `ttsModel` | number | 是 | 语音模型，取值 `TCloudAvatarTtsModel.QWEN_OMNI`（`0`）/ `TCloudAvatarTtsModel.DOUBAO`（`1`）；创建后不可修改 |
| `voiceResourceName` | string | 否 | 资源库中的声纹/音色资源名（推荐）；与 `voiceId`、`voiceResourceId` 互斥 |
| `voiceId` | string | 否 | 预设音色名称（平台内置音色库）；与 `voiceResourceName` 互斥 |
| `voiceResourceId` | string | 否 | 克隆音色 ID（已废弃，仍兼容）；与 `voiceResourceName` 互斥 |
| `vad` | `TCloudAvatarVadConfig` | 否 | 说话结束与轮次判断参数，字段见下方 |
| `recording` | boolean | 否 | 是否开启录制，默认 `false`；仅托管 RTC 可开启 |
| `llmTemperature` | number | 否 | 采样温度，取值范围 `[0, 2)` |
| `llmMaxTokens` | number | 否 | 单轮回复最大 token 数，取值范围 `[1, 65536]` |
| `model` | string | 否 | 后端模型，取值 `TCloudAvatarModel.AVATAR_VU_V1` / `TCloudAvatarModel.AVATAR_VU_V2`（默认）；不传时 SDK 默认使用 `AVATAR_VU_V2`，创建后不可修改 |
| `resolution` | string | 否 | 分辨率，取值 `TCloudAvatarResolution.P720`（默认）/ `TCloudAvatarResolution.P1080` / `TCloudAvatarResolution.P2K` |
| `trtcSdk` | object | 否 | Web 专用：实时音视频 SDK **模块**（默认导出对象，不是引擎实例）；设置 `videoContainer` 时必填（或使用全局 `window.TRTC`） |
| `videoContainer` | Element / string | 否 | Web 专用：实时虚拟人画面容器（元素或其 id）。**设置后启用内置房间层**（进房、订阅、渲染、音频播放、自动开麦）；省略时只做任务管理，不接触音视频链路 |
| `cameraContainer` | Element / string | 否 | Web 专用：本地摄像头预览容器；仅在设置 `videoContainer` 时生效，省略时只发布、不显示本地小窗 |
| `videoFit` | number | 否 | 画面填充方式，取值 `TCloudAvatarVideoFit.FIT`（默认）/ `COVER` / `FILL`，见 5.4 |
| `moderation` | number | 否 | 内容审核策略，取值 `TCloudAvatarModerationLevel.STRICT` / `OFF`；默认 `STRICT`，见 5.7 |
| `region` | number | 否 | 服务区域，取值 `TCloudAvatarRegion.CN`（默认）/ `GLOBAL`，见下方 |

`avatarResourceName`、`resourceId` 与 `imageUrl` 必须且只能填写一个；`voiceResourceName` 与 `voiceId`、`voiceResourceId` 互斥。所有字段均可通过构造参数或同名 setter 设置，setter 返回 options 本身，支持链式调用。

**`vad` 字段（`TCloudAvatarVadConfig`）**

| 字段 | 类型 | 说明 |
|---|---|---|
| `mode` | number | 轮次判断模式：`0` 过滤附和/背景音（默认），`1` 用户开口即打断 |
| `threshold` | number | 拟声词、嘈杂声屏蔽力度，`[0, 1]`，默认 `0.5`；仅 `mode=0` 生效 |
| `audioFinishDelayMs` | number | 语音结束后静音多久触发响应，`[200, 6000]` 毫秒，默认 `400`；仅 `mode=0` 生效 |
| `proactiveChatDelayMs` | number | 用户静默后主动发起对话的延迟（毫秒）；`0` 表示不主动（默认），否则 `[500, 30000]` |

**`region` 取值**

| 枚举成员 | 数值 | 说明 |
|---|---|---|
| `TCloudAvatarRegion.CN` | `0` | 中国大陆（默认） |
| `TCloudAvatarRegion.GLOBAL` | `1` | 全球 |

海外业务**必须显式设置** `TCloudAvatarRegion.GLOBAL`；不设置会走中国大陆后端。

#### 3.2.2 TCloudAvatarRtcInfo

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `appId` | string | 是 | 实时音视频应用的 SDKAppID |
| `userId` | string | 是 | 任务管理鉴权身份，1~32 个字符，仅支持字母、数字、下划线、连字符 |
| `userSig` | string | 条件必填 | 任务管理鉴权签名；未提供 `userSigProvider` 时必填 |
| `userSigProvider` | function | 条件必填 | 签名获取函数，格式为 `(userId: string) => string`；每次请求前调用，提供后 `userSig` 可省略 |

所有字段均可通过构造参数或同名 setter 设置。

#### 3.2.3 TCloudAvatarIdleMotion

待机动作配置。**仅在创建时生效，任务运行中不可热更新**；不设置 `options.idleMotion` 时不启用待机动作。

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `enabled` | boolean | 否 | 是否启用待机动作，默认 `true`；为 `false` 时其余字段无意义 |
| `recommend` | string | 否 | 推荐方式：`random`（加权随机，默认）/ `intelligent`（按人设与对话推荐） |
| `motions` | `TCloudAvatarMotion[]` | 否 | 自定义动作列表，最多 50 条 |
| `motions[].name` | string | 是 | 动作展示名，最长 200 字符 |
| `motions[].content` | string | 是 | 动作执行文本，1~200 字符 |
| `motions[].weight` | number | 否 | 抽取权重，取值范围 `[0.1, 10]`，默认 `1` |
| `motions[].motionDescription` | string | 否 | 该静默动作的适用场景说明，用于 `intelligent` 推荐时选择动作；最长 100 字符 |
| `scheduling` | `TCloudAvatarMotionScheduling` | 否 | 动作节奏配置 |
| `scheduling.motionInterval` | number | 否 | 两次动作间隔，取值范围 `[5, 60]` 秒，默认 `10` |
| `scheduling.restAfterMotion` | number | 否 | 动作后静止时长，取值范围 `[1, 60]` 秒，默认 `5` |

`motionDescription` 用于说明这个动作**“何时适合使用”**，例如「适合友好、轻松的交流氛围」；当 `recommend` 为 `intelligent` 时，服务端会据此选择动作。动作具体做什么由 `content` 描述。

启用待机动作时，SDK 会自动使用自定义动作来源，无需额外配置。

```js
import {
  TCloudAvatarIdleMotion,
  TCloudAvatarMotion,
  TCloudAvatarMotionScheduling,
} from 'tcloud-avatar-web'

const options = new TCloudAvatarOptions({
  // ...必填项
  idleMotion: new TCloudAvatarIdleMotion({
    enabled: true,
    recommend: 'random',
    motions: [
      new TCloudAvatarMotion({
        name: '点头',
        content: '轻轻点头',
        weight: 2,
        motionDescription: '赞同或确认时',
      }),
    ],
    scheduling: new TCloudAvatarMotionScheduling({
      motionInterval: 12,
      restAfterMotion: 4,
    }),
  }),
})
```

待机动作仅在创建任务时生效，任务运行期间不能修改；不设置 `idleMotion` 时，实时虚拟人按默认行为运行。请按上表填写配置，单次配置内容请控制在 8 KB 以内，超出时会返回参数错误。配置中的取值和组合由服务端在启动任务时校验；若配置不被接受，任务会启动失败（`Status=failed`），请提示用户检查待机动作设置。使用前请确认对应服务端环境已开通待机动作能力。

#### 3.2.4 返回参数

| 类型 | 说明 |
|---|---|
| `TCloudAvatarClient` | 实时虚拟人客户端，接口见第 4 节 |

#### 3.2.5 示例

```js
import {
  TCloudAvatar,
  TCloudAvatarOptions,
  TCloudAvatarRtcInfo,
  TCloudAvatarTaskState,
  TCloudAvatarTtsModel,
  TCloudAvatarVideoFit,
} from 'tcloud-avatar-web'

const options = new TCloudAvatarOptions({
  rtcInfo: new TCloudAvatarRtcInfo({
    appId: '1400000000',
    userId: 'user_001',
    userSig: '<任务管理鉴权签名>',
  }),
  persona: '你是甜甜 Tina，声音温暖亲切，回答问题简洁有条理。',
  imageUrl: 'https://example.com/avatar.png',
  welcomeMessage: '热情打招呼',
  ttsModel: TCloudAvatarTtsModel.DOUBAO,
  trtcSdk: window.TRTC,
  videoContainer: document.querySelector('#stage'),
  videoFit: TCloudAvatarVideoFit.FIT,
})

const client = TCloudAvatar.createAvatarClient(options)

client.setOnStateChangeListener((state) => {
  if (state === TCloudAvatarTaskState.ACTIVE) {
    // 已开播，可以下发指令；进房随后异步完成
  }
})
client.setOnErrorListener((message, error) => {
  console.error(message, error.code)
})
client.start()
```

## 4. 客户端接口

指令方法（`updateSession`、`updatePersona`、`updateVoice`、`switchAvatar`、`resetPose`、`sendText`、`speak`、`action`、`interrupt`）遵循统一的返回规则：

- 任务未开播：返回 `TCloudAvatarUpdateResult.NOT_READY`；
- 任务已结束：返回 `TCloudAvatarUpdateResult.RELEASED`；
- 本地校验未通过：返回 `TCloudAvatarUpdateResult.REJECTED`；
- 其余情况：返回 `TCloudAvatarUpdateResult.ACCEPTED`，仅表示指令已下发，不代表服务端已执行。

### 4.1 启动与监听

#### start()

启动任务：创建实时虚拟人任务、轮询至开播，并加入实时音视频房间、开启麦克风上行。

- 参数：无。
- 返回：`TCloudAvatarClient`。
- 重复调用无副作用。
- 任务开播以 `setOnStateChangeListener` 收到 `TCloudAvatarTaskState.ACTIVE` 为标志。

#### setOnStateChangeListener(fn)

设置任务状态监听。

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `fn` | function | 是 | 回调函数，格式为 `(state: TCloudAvatarTaskState, info?: { endReason: string }) => void`。`state` 为 `ENDED` 时，`info.endReason` 为结束原因；其他状态 `info` 为 `undefined` |

返回：`TCloudAvatarClient`。

#### setOnErrorListener(fn)

设置错误监听。参数校验通过后，创建期与运行期的错误均通过该回调上报。

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `fn` | function | 是 | 回调函数，格式为 `(message: string, error: TCloudAvatarError) => void` |

返回：`TCloudAvatarClient`。

#### setOnAutoplayBlockedListener(fn)

设置自动播放被浏览器拦截时的监听（Web 专用）。

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `fn` | function | 是 | 回调函数，格式为 `(info: { userId: string, mediaType: 'audio' \| 'video' \| 'screen', resume: () => void }) => void`。需在用户手势中调用 `resume()` 恢复播放 |

返回：`TCloudAvatarClient`。

#### setLogger(fn)

设置诊断日志回调。

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `fn` | function | 是 | 回调函数，格式为 `(message: string) => void` |

返回：`TCloudAvatarClient`。

> 日志是一行纯文本；任务身份只出现在 `Task created: taskId=…` 那一行，其余日志不加前缀。

### 4.2 只读属性与读取方法

| 方法 / 属性 | 类型 | 说明 |
|---|---|---|
| `getTaskId()` / `taskId` | string | 任务号，不透明字符串，仅用于透传与问题定位。创建接口响应到达前为空串 |
| `getRemainingSeconds()` / `remainingSeconds` | number | 任务剩余时长（秒）。开播前为 `0`，不代表无时长限制 |
| `getJoinInfo()` / `joinInfo` | object \| null | 进房信息，`ACTIVE` 后一定可用，此前为 `null`。字段见下方 |

**进房信息字段**

| 字段 | 说明 |
|---|---|
| `appId` | 音视频应用 ID |
| `channelId` | 房间/频道标识 |
| `userId` | 客户端进房身份 |
| `token` | 进房凭证 |
| `tokenExpireAt` | 凭证过期时间（Unix 秒）；`0` 表示未给出 |

设置 `videoContainer` 时 SDK 已使用该信息进房，`joinInfo` 仅用于排障，不要重复进房；
不设置 `videoContainer` 时它是任务管理与音视频链路之间的交接点。

状态与结束原因通过 `setOnStateChangeListener` 获取（`ENDED` 时的 `info.endReason`），错误通过 `setOnErrorListener` 获取。需要展示时请在回调中保存最新值。

### 4.3 会话配置

#### updateSession(options)

更新会话配置，可一次下发多个字段。至少需要传入一个字段，否则返回 `TCloudAvatarUpdateResult.REJECTED`。

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `options.persona` | string | 否 | 新人设，最长 5,000 个 UTF-8 字符 |
| `options.voiceId` | string | 否 | 新预设音色名称（平台内置音色库） |
| `options.voiceResourceId` | string | 否 | 新克隆音色 ID（已废弃，仍兼容） |
| `options.voiceResourceName` | string | 否 | 新声纹/音色资源名；与 `voiceId`、`voiceResourceId` 互斥 |
| `options.llmConfig` | object | 否 | 大模型配置：`temperature` / `maxTokens` |

返回：`TCloudAvatarUpdateResult`。

#### updatePersona(persona)

修改人设，等价于 `updateSession({ persona })`。

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `persona` | string | 是 | 新人设，最长 5,000 个 UTF-8 字符 |

返回：`TCloudAvatarUpdateResult`。

#### updateVoice(voiceId)

切换预设音色，等价于 `updateSession({ voiceId })`。

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `voiceId` | string | 是 | 新预设音色名称（平台内置音色库） |

返回：`TCloudAvatarUpdateResult`。

#### updateVoiceResourceName(voiceResourceName)

切换为资源库中的声纹/音色资源名，等价于 `updateSession({ voiceResourceName })`。

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `voiceResourceName` | string | 是 | 声纹/音色资源名 |

返回：`TCloudAvatarUpdateResult`。

### 4.4 形象

#### switchAvatar(options)

切换实时虚拟人形象。

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `options.avatarResourceName` | string | 三选一 | 目标实时虚拟人资源名（推荐） |
| `options.imageUrl` | string | 三选一 | 目标形象图地址，公网 `http(s)` |
| `options.resourceId` | string | 三选一 | 目标实时虚拟人资产 ID（已废弃，仍兼容）；需配合 `videos` 使用 |
| `options.videoResourceNames` | string[] | 否 | 转场视频资源名列表，0~5 个（使用新目标字段时） |
| `options.videos` | string[] | 否 | 转场视频地址列表，1~10 个 `http(s)` 地址（仅旧版 `resourceId` 使用） |

`avatarResourceName`、`imageUrl` 与 `resourceId` 三选一；使用新字段时不要同时传旧版 `resourceId` / `videos`。

返回：`TCloudAvatarUpdateResult`。

#### applyReferenceImages(images)

添加或应用参考图（`ReferenceImageOperation`，`Operation=apply`）。

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `images` | `TCloudAvatarReferenceImage[]` | 是 | 参考图列表，1~3 张 |
| `images[].resourceName` | string | 二选一 | 资源库图片资源名，仅支持图片类型 |
| `images[].imageUrl` | string | 二选一 | 参考图公网 `http(s)` 地址 |
| `images[].imageId` | string | 是 | 参考图稳定标识，1~64 字符，单次请求内不可重复 |
| `images[].sceneType` | string | 是 | 场景类型：`TCloudAvatarRefImageSceneType.HANDHELD`（`handheld`，手持物）/ `OUTFIT`（`outfit`，换装）/ `BACKGROUND`（`background`，换背景） |
| `images[].description` | string | 否 | 自然语言描述，最多 1000 字符 |

返回：`TCloudAvatarUpdateResult`。该指令仅表示本地已下发，不同步返回渲染结果；最终效果通过 `onError` 上报失败。

#### clearReferenceImages()

清除全部参考图（`ReferenceImageOperation`，`Operation=clear`，不支持定点删除）。

返回：`TCloudAvatarUpdateResult`。

#### resetPose()

将实时虚拟人复位到闭口静息态。

- 参数：无。
- 返回：`TCloudAvatarUpdateResult`。

### 4.5 语音驱动

#### sendText(text, options)

发送对话文本并触发实时虚拟人回复。仅 `ttsModel` 为 `TCloudAvatarTtsModel.QWEN_OMNI` 时支持。

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `text` | string | 是 | 对话文本，不可为空 |
| `options.action` | boolean | 否 | 是否同时触发动作，默认 `true` |

返回：`TCloudAvatarUpdateResult`。

#### speak(text)

指定文本播报。仅 `ttsModel` 为 `TCloudAvatarTtsModel.DOUBAO` 时支持。

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `text` | string | 是 | 播报文本，不可为空 |

返回：`TCloudAvatarUpdateResult`。

#### action(prompt)

触发实时虚拟人动作。

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `prompt` | string | 是 | 动作描述，不可为空 |

返回：`TCloudAvatarUpdateResult`。

#### interrupt()

打断实时虚拟人当前输出。

- 参数：无。
- 返回：`TCloudAvatarUpdateResult`。

### 4.6 本地麦克风

进入房间后 SDK 会**自动开启麦克风上行**（实时虚拟人需要听到用户）。首次会触发浏览器的麦克风授权。

> `ACTIVE` 表示已开播；进房与自动开麦随后异步完成。以 `isMicrophoneMuted()` 或 `onError` 的结果为准。

> ⚠️ 进房使用的凭证必须允许发布（主播权限）；权限不足或用户拒绝授权时，自动开麦会失败，但**任务与订阅仍然可用**，错误通过 `setOnErrorListener` 上报。

#### setMicrophoneMuted(muted)

设置本地麦克风是否静音。**只停止上行，不释放采集设备**。

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `muted` | boolean | 是 | `true` 闭麦；`false` 恢复上行 |

返回：`Promise<TCloudAvatarClient>`。

- 仅在任务状态为 `ACTIVE` 后可调用，否则 reject（`INVALID_REQUEST`）。
- 自动开麦失败后，可调用 `setMicrophoneMuted(false)` 重新尝试开麦（例如用户授权后）。
- 关闭上行失败时 reject，错误码为 `SERVICE_UNAVAILABLE`。

#### isMicrophoneMuted()

返回当前本地麦克风是否静音。未开麦（包括自动开麦失败）时返回 `true`。

### 4.7 本地摄像头

摄像头**默认关闭**。开启后会发布到房间，用于和实时虚拟人做视频交互；第一次开启会触发浏览器的摄像头授权。
本地预览渲染到 `cameraContainer`；未提供该容器时只发布、不显示本地小窗。

> ⚠️ 与麦克风一样，进房凭证必须允许发布；权限不足或用户拒绝授权时，开启会 reject，但任务不受影响。

#### setCameraEnabled(enabled)

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `enabled` | boolean | 是 | `true` 开启；`false` 关闭 |

返回：`Promise<TCloudAvatarClient>`。

- 仅在任务状态为 `ACTIVE` 后可调用，否则 reject（`INVALID_REQUEST`）。
- 开启流程：先探测摄像头权限（拿到流后立即释放），再以 640×360 @24fps 启动本地视频并发布。
- 权限被拒时 reject，`message` 为 `Camera permission denied`，错误码为 `SERVICE_UNAVAILABLE`。
- 关闭时先取消发布，再停止采集/预览。

#### isCameraEnabled()

当前本地摄像头是否已开启（采集 + 发布）。

### 4.8 结束任务

#### stop()

结束任务并停止计费。该接口幂等，可重复调用。

- 参数：无。
- 返回值：无。
- 结束以 `setOnStateChangeListener` 收到 `TCloudAvatarTaskState.ENDED` 为准。

## 5. 枚举与数据结构

### 5.1 TCloudAvatarTaskState

| 枚举成员 | 数值 | 说明 |
|---|---|---|
| `TCloudAvatarTaskState.IDLE` | `0` | 未开始 |
| `TCloudAvatarTaskState.CREATING` | `1` | 创建请求进行中 |
| `TCloudAvatarTaskState.INITIALIZING` | `2` | 任务已创建，等待开播 |
| `TCloudAvatarTaskState.ACTIVE` | `3` | 已开播，计费中 |
| `TCloudAvatarTaskState.ENDING` | `4` | 正在结束 |
| `TCloudAvatarTaskState.ENDED` | `5` | 已结束 |
| `TCloudAvatarTaskState.FAILED` | `6` | 已失败 |

### 5.2 TCloudAvatarUpdateResult

| 枚举成员 | 数值 | 说明 |
|---|---|---|
| `TCloudAvatarUpdateResult.ACCEPTED` | `0` | 指令已下发。不代表服务端已执行 |
| `TCloudAvatarUpdateResult.NOT_READY` | `1` | 任务尚未开播，请稍后重试 |
| `TCloudAvatarUpdateResult.REJECTED` | `2` | 本地校验未通过（参数不合法，或当前语音模型不支持该指令） |
| `TCloudAvatarUpdateResult.RELEASED` | `3` | 任务已结束 |

### 5.3 TCloudAvatarErrorCode

| 枚举成员 | 数值 | 说明 |
|---|---|---|
| `TCloudAvatarErrorCode.SERVICE_UNAVAILABLE` | `0` | 服务不可用或发生未识别错误 |
| `TCloudAvatarErrorCode.SIGNATURE_INVALID` | `1` | 鉴权失败 |
| `TCloudAvatarErrorCode.INVALID_REQUEST` | `2` | 请求参数不合法 |
| `TCloudAvatarErrorCode.CONCURRENCY_LIMIT` | `3` | 并发任务数超限 |
| `TCloudAvatarErrorCode.RESOURCE_UNAVAILABLE` | `4` | 任务资源不可用，或任务在开播前结束 |
| `TCloudAvatarErrorCode.SESSION_NOT_FOUND` | `5` | 任务不存在或已结束 |

### 5.4 TCloudAvatarVideoFit

画面在容器内的填充方式。只影响渲染，不改变实时虚拟人输出分辨率。

| 枚举成员 | 数值 | 说明 |
|---|---|---|
| `TCloudAvatarVideoFit.FIT` | `0` | 保持比例完整显示，可能留边（默认） |
| `TCloudAvatarVideoFit.COVER` | `1` | 保持比例填满容器，可能裁切 |
| `TCloudAvatarVideoFit.FILL` | `2` | 拉伸填满容器，可能变形 |

### 5.5 辅助常量

| 导出项 | 类型 | 说明 |
|---|---|---|
| `TCloudAvatarTtsModel` | object | 语音模型：`QWEN_OMNI`（`0`）/ `DOUBAO`（`1`） |
| `TCloudAvatarModel` | object | 后端模型：`AVATAR_VU_V1`（`avatar_vu_v1`）/ `AVATAR_VU_V2`（`avatar_vu_v2`） |
| `TCloudAvatarResolution` | object | 分辨率：`P720` / `P1080` / `P2K` |
| `TCloudAvatarEndReason` | object | 结束原因，见 5.6 |
| `TTS_MODELS` / `MODELS` / `RESOLUTIONS` / `END_REASONS` | 受支持取值的集合 | 用于遍历/校验 |
| `TCloudAvatarTaskStateName(state)` | function | 状态数值转状态名 |
| `TCloudAvatarUpdateResultName(result)` | function | 指令结果数值转名称 |
| `TCloudAvatarErrorCodeName(code)` | function | 错误码数值转名称 |

### 5.6 结束原因（endReason）

本版本服务端**不返回**结束原因。仅当调用方主动调用 `stop()` 时，`endReason` 为 `user_end`；其余结束（到期、断线等）`endReason` 为空串。枚举 `TCloudAvatarEndReason` 中其余取值为预留，当前不会出现。

### 5.7 TCloudAvatarModerationLevel

实时虚拟人内容审核策略。数值只用于对外 API，请求时由 SDK 转换为服务端识别的取值。

| 枚举成员 | 数值 | 说明 |
|---|---|---|
| `TCloudAvatarModerationLevel.STRICT` | `0` | 严格审核（默认） |
| `TCloudAvatarModerationLevel.OFF` | `1` | 关闭审核 |

**默认 `STRICT`**：不设置时也按 `strict` 下发，保证策略确定。

### 5.8 TCloudAvatarError

错误对象，作为 `setOnErrorListener` 的第二个参数传入。

| 属性 | 类型 | 说明 |
|---|---|---|
| `code` | `TCloudAvatarErrorCode` | 错误码，见 5.3 |
| `message` | string | 错误描述，可直接写入日志 |
| `detail` | string | 原始错误信息，仅用于问题定位，不建议展示给终端用户 |
| `retryable` | boolean | 是否建议重试 |

同时提供 `getCode()` / `getMessage()` / `getDetail()` / `isRetryable()` 方法，返回值与上述属性一致。

## 6. 错误处理

参数校验错误在调用 `TCloudAvatar.createAvatarClient` 时同步抛出；参数校验通过后，创建期与运行期的错误通过 `setOnErrorListener` 上报。

| 错误码 | 数值 | 触发场景 | 建议处理 |
|---|---|---|---|
| `INVALID_REQUEST` | `2` | 参数缺失、格式错误、`resourceId` 与 `imageUrl` 冲突、未提供实时音视频 SDK 等 | 检查参数后重试；相同请求无需重试 |
| `SIGNATURE_INVALID` | `1` | 取不到 `userSig`、签名无效或已过期、进房凭证过期 | 检查 `userSig` / `userSigProvider` 的返回值与有效期 |
| `SERVICE_UNAVAILABLE` | `0` | 服务不可用、任务创建失败、创建响应信息不完整、实时音视频房间进房失败、麦克风/摄像头开启或控制失败 | 可稍后重试 |
| `CONCURRENCY_LIMIT` | `3` | 并发任务数超出限制 | 结束部分任务后重试 |
| `RESOURCE_UNAVAILABLE` | `4` | 任务在开播前结束，或等待开播超时 | 重新创建任务 |
| `SESSION_NOT_FOUND` | `5` | 任务不存在、已结束或被回收 | 重新创建任务 |

可通过 `error.retryable` 判断是否建议重试。`error.detail` 仅用于排障，不应作为条件判断依据。

## 7. 使用限制与注意事项

1. **音色与语音模型必须匹配。** `doubao`（`TCloudAvatarTtsModel.DOUBAO`）与 `qwen_omni`（`TCloudAvatarTtsModel.QWEN_OMNI`）可用的音色不同。音色不匹配时任务可以创建成功，但不会产生语音，也不会返回错误。`voiceId` 与克隆音色 `voiceResourceId` 至少提供一个；不确定时选一个与模型匹配的音色（示例页留空会自动填入推荐音色）。
2. **语音模型创建后不可修改。** `ttsModel` 在任务创建时确定，运行期只能修改音色。
3. **两套凭证不能混用。** 任务管理请求使用 `rtcInfo.userId` / `rtcInfo.userSig`；加入房间使用服务端下发的进房信息 `UserId` / `Token` / `ChannelId`：设置 `videoContainer` 时由 SDK 自动使用，否则通过 `getJoinInfo()` 交给接入方。
4. **保活是任务存续的必要条件。** SDK 在开播后每 5 秒自动发送保活；服务端 30 秒未收到保活会结束任务。
5. **签名有效期。** `userSig` 有效期短于任务时长时，请使用 `rtcInfo.userSigProvider`，每次请求前返回缓存的最新签名。
6. **计费时机。** 任务开播（状态变为 `ACTIVE`）后开始计费；调用 `stop()` 或服务端结束任务后停止计费。任务为一次性对象，结束后不能再次启动。
7. **自动播放策略。** 浏览器可能拦截远端音频自动播放，此时会触发 `setOnAutoplayBlockedListener`；请在用户手势中调用回调参数中的 `resume()`。
8. **画面与房间层。** 设置 `videoContainer` 时 SDK 进房、渲染画面、播放音频并自动开麦；不设置时只做任务管理，不接触音视频链路，进房信息通过 `getJoinInfo()` 取得。填充方式由 `videoFit` 控制，默认 `FIT`（完整显示）。

## 8. 更新历史

| 版本 | 更新时间 | 更新说明 |
|---|---|---|
| 1.6.0 | 2026-12-30 | 新增资源库资源名参数 `avatarResourceName` / `voiceResourceName`（旧 `resourceId` / `voiceResourceId` 已废弃但仍兼容）；新增创建参数 `vad`（`TCloudAvatarVadConfig`）与 `recording`；新增参考图操作 `applyReferenceImages` / `clearReferenceImages`（`ReferenceImageOperation`）与 `updateVoiceResourceName`；`switchAvatar` 支持新字段 `avatarResourceName` / `imageUrl` / `videoResourceNames`（旧 `resourceId` + `videos` 仍兼容）。 |
| 1.5.0 | 2026-12-21 | 新增后端模型选择参数 `options.model` 及枚举 `TCloudAvatarModel`（`AVATAR_VU_V1` / `AVATAR_VU_V2`），默认使用 `AVATAR_VU_V2`，支持在创建任务时切换后端模型；新增待机动作配置 `options.idleMotion`（`TCloudAvatarIdleMotion` / `TCloudAvatarMotion` / `TCloudAvatarMotionScheduling`）。 |
| 1.4.1 | 2026-11-26 | 统一各端行为：设置 `videoContainer` 时才启用内置房间层（进房、订阅、渲染、音频播放、自动开麦）即 **SDK 托管**；不设置时 SDK 只负责任务管理，不会自动进房、播放音频或开启麦克风，即 **自行接管**。新增 `client.joinInfo` / `getJoinInfo()`，作为自行接管时的唯一交接点。 |
| 1.4.0 | 2026-11-23 | 全球区域启用独立后端：`region` 选择 `TCloudAvatarRegion.GLOBAL` 时使用新的接入地址；默认（中国大陆）区域不变。 |
| 1.3.0-beta | 2026-11-20 | 切换正式环境协议：语音模型字段改为整型 `ttsModel`；形象字段改为 `resourceId` / `imageUrl`；开场白改为 `welcomeMessage`；移除参考图、待机动作、VAD、语速与语言参数；指令收敛为「切换形象 / 复位 / 播报 / 对话 / 动作 / 打断」。诊断日志：任务日志统一带 TaskId 前缀，指令日志补充错误码与 RequestId；`RTC info` 等门面日志也走 `setLogger` 通道。 |
| 1.2.0-beta | 2026-11-10 | Beta 测试版：提供实时虚拟人任务创建、进房订阅、文本驱动、麦克风/摄像头控制与结束。 |
| 1.1.0 | 2026-11-08 | 首次对外发布。公开枚举采用数值枚举；监听器与日志通过客户端对象设置，创建后显式调用 `start()` |
