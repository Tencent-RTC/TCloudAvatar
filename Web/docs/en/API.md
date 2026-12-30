# Real-Time Avatar Web SDK API Reference


> Last updated: 2026-12-30
> SDK version: 1.6.0
> Platform: Web (browser)

## 1. Overview

The Real-Time Avatar Web SDK (`tcloud-avatar-web`) covers the full lifecycle of a real-time avatar task: creating the task, waiting for it to go live, joining the real-time audio/video room, subscribing to the real-time avatar's audio and video, keep-alive, text-driven interaction, and ending the task.

This document describes the public interfaces, parameters, return values, states, and error codes. For the integration flow and important notes, see the Integration Guide.

## 2. Interface summary

| Interface / object | Description |
|---|---|
| `TCloudAvatar.createAvatarClient(options)` | Creates the client |
| `client.start()` | Starts the task |
| `client.setOnStateChangeListener(fn)` | Sets the state listener |
| `client.setOnErrorListener(fn)` | Sets the error listener |
| `client.setOnAutoplayBlockedListener(fn)` | Sets the autoplay-blocked listener |
| `client.setLogger(fn)` | Sets the diagnostic logger |
| `client.updateSession()` / `updatePersona()` / `updateVoice()` / `updateVoiceResourceName()` | Updates session configuration |
| `client.switchAvatar()` / `applyReferenceImages()` / `clearReferenceImages()` / `resetPose()` | Switches the avatar, manages reference images, and resets the pose |
| `client.sendText()` / `speak()` / `action()` / `interrupt()` | Drives the real-time avatar |
| `client.setMicrophoneMuted()` / `isMicrophoneMuted()` | Controls the local microphone uplink |
| `client.setCameraEnabled()` / `isCameraEnabled()` | Controls the local camera (off by default) |
| `client.getJoinInfo()` | Returns the join information (available after `ACTIVE`) |
| `client.stop()` | Ends the task and stops billing |

### 2.1 Exports

| Export | Type | Description |
|---|---|---|
| `TCloudAvatar` | class | Entry class (`TCloudAvatar.createAvatarClient(options)`); see section 3 |
| `TCloudAvatarOptions` | class | Creation options; see 3.2.1 |
| `TCloudAvatarRtcInfo` | class | Authentication and identity information; see 3.2.2 |
| `TCloudAvatarIdleMotion` / `TCloudAvatarMotion` / `TCloudAvatarMotionScheduling` | class | Idle-motion configuration; see 3.2.3 |
| `TCloudAvatarVadConfig` | class | Voice activity / turn detection configuration (VAD) |
| `TCloudAvatarReferenceImage` | class | One reference image item; see 4.4 |
| `TCloudAvatarClient` | class | Client; see section 4 |
| `TCloudAvatarTaskState` | object | Task state enum; see 5.1 |
| `TCloudAvatarUpdateResult` | object | Command acceptance result enum; see 5.2 |
| `TCloudAvatarErrorCode` | object | Error code enum; see 5.3 |
| `TCloudAvatarVideoFit` | object | Video fill mode enum; see 5.4 |
| `TCloudAvatarModerationLevel` | object | Content moderation enum; see 5.7 |
| `TCloudAvatarRegion` | object | Service region enum; see 3.2.1 |
| `TCloudAvatarError` | class | Error object; see 5.8 |
| `TTS_MODELS` / `MODELS` / `RESOLUTIONS` / `END_REASONS` | collection | Supported values; see 5.5 |
| `TCloudAvatarTaskStateName` / `TCloudAvatarUpdateResultName` / `TCloudAvatarErrorCodeName` / `TCloudAvatarModerationLevelName` / `TCloudAvatarRegionName` | function | Numeric enum → name; see 5.5 / 5.7 |
| `TCloudAvatarTtsModel` / `TCloudAvatarModel` / `TCloudAvatarResolution` / `TCloudAvatarEndReason` | object | Enums whose member values are the API values; see 5.5 |

## 3. Initialization

### 3.1 Importing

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

Creates a real-time avatar client.

The interface returns a `TCloudAvatarClient` instance synchronously. At this point the client state is `TCloudAvatarTaskState.IDLE`. Creation only validates parameters and initializes the object; it sends no network request. The task is created only after `client.start()` is called.

`options` must be a `TCloudAvatarOptions` instance and `options.rtcInfo` must be a `TCloudAvatarRtcInfo` instance; a plain object throws `TypeError`. If a parameter is invalid, a `TCloudAvatarError` is thrown synchronously with code `INVALID_REQUEST`.

#### 3.2.1 TCloudAvatarOptions

| Field | Type | Required | Description |
|---|---|---|---|
| `rtcInfo` | `TCloudAvatarRtcInfo` | Yes | Authentication and identity information; see 3.2.2 |
| `persona` | string | Yes | Persona description, up to 5,000 UTF-8 characters |
| `avatarResourceName` | string | One of three | Avatar resource name from the resource library (recommended) |
| `resourceId` | string | One of three | Generated avatar asset ID (deprecated, still accepted); not recommended for new integrations |
| `imageUrl` | string | One of three | Real-time avatar image URL; must be a publicly reachable `http(s)` URL |
| `welcomeMessage` | string | No | Opening-line instruction, up to 200 UTF-8 characters |
| `idleMotion` | `TCloudAvatarIdleMotion` | No | Idle-motion configuration; see 3.2.3. Omit it to disable idle motions; it cannot be changed after creation |
| `ttsModel` | number | Yes | Speech model: `TCloudAvatarTtsModel.QWEN_OMNI` (`0`) / `TCloudAvatarTtsModel.DOUBAO` (`1`); cannot be changed after creation |
| `voiceResourceName` | string | No | Voice resource name from the resource library (recommended); mutually exclusive with `voiceId` / `voiceResourceId` |
| `voiceId` | string | No | Preset voice name (from the platform voice library); mutually exclusive with `voiceResourceName` |
| `voiceResourceId` | string | No | Cloned voice ID (deprecated, still accepted); mutually exclusive with `voiceResourceName` |
| `vad` | `TCloudAvatarVadConfig` | No | Voice activity / turn detection configuration; fields below |
| `recording` | boolean | No | Whether to record the session; defaults to `false`; only available with hosted RTC |
| `llmTemperature` | number | No | Sampling temperature in `[0, 2)` |
| `llmMaxTokens` | number | No | Maximum tokens per reply in `[1, 65536]` |
| `model` | string | No | Backend model: `TCloudAvatarModel.AVATAR_VU_V1` / `TCloudAvatarModel.AVATAR_VU_V2` (default); when omitted, the SDK uses `AVATAR_VU_V2`; cannot be changed after creation |
| `resolution` | string | No | Resolution: `TCloudAvatarResolution.P720` (default) / `TCloudAvatarResolution.P1080` / `TCloudAvatarResolution.P2K` |
| `trtcSdk` | object | No | Web only: the real-time audio/video SDK **module** (default export, not an engine instance); required when `videoContainer` is set (or use the global `window.TRTC`) |
| `videoContainer` | Element / string | No | Web only: container for the real-time avatar video (element or its id). **Setting it enables the built-in room layer** (join, subscription, rendering, audio playback, automatic microphone uplink); when omitted, the SDK only handles task management and does not touch the audio/video link |
| `cameraContainer` | Element / string | No | Web only: local camera preview container; effective only when `videoContainer` is set. When omitted, the camera still publishes but no local preview is shown |
| `videoFit` | number | No | Video fill mode: `TCloudAvatarVideoFit.FIT` (default) / `COVER` / `FILL`; see 5.4 |
| `moderation` | number | No | Content moderation policy: `TCloudAvatarModerationLevel.STRICT` / `OFF`; default `STRICT`; see 5.7 |
| `region` | number | No | Service region: `TCloudAvatarRegion.CN` (default) / `GLOBAL`; see below |

Exactly one of `avatarResourceName`, `resourceId`, and `imageUrl` must be provided; `voiceResourceName` is mutually exclusive with `voiceId` / `voiceResourceId`. Every field can be passed in the constructor or set with the matching setter; setters return the options object, so calls can be chained.

**`vad` fields (`TCloudAvatarVadConfig`)**

| Field | Type | Description |
|---|---|---|
| `mode` | number | Turn detection mode: `0` filters back-channel/background (default), `1` interrupts as soon as the user speaks |
| `threshold` | number | Noise suppression strength within `[0, 1]`, default `0.5`; effective only when `mode = 0` |
| `audioFinishDelayMs` | number | Silence duration before responding, `[200, 6000]` ms, default `400`; effective only when `mode = 0` |
| `proactiveChatDelayMs` | number | Delay before proactively starting a dialogue after silence (ms); `0` = disabled (default), otherwise `[500, 30000]` |

**`region` values**

| Enum | Value | Description |
|---|---|---|
| `TCloudAvatarRegion.CN` | `0` | Mainland China (default) |
| `TCloudAvatarRegion.GLOBAL` | `1` | Global |

Overseas services **must explicitly set** `TCloudAvatarRegion.GLOBAL`; otherwise the mainland China backend is used.

#### 3.2.2 TCloudAvatarRtcInfo

| Field | Type | Required | Description |
|---|---|---|---|
| `appId` | string | Yes | SDKAppID of the real-time audio/video application |
| `userId` | string | Yes | Task-management identity, 1–32 characters; only letters, digits, underscores, and hyphens are supported |
| `userSig` | string | Conditional | Task-management signature; required when `userSigProvider` is not provided |
| `userSigProvider` | function | Conditional | Signature provider with the form `(userId: string) => string`; called before every request. When provided, `userSig` can be omitted |

Every field can be passed in the constructor or set with the matching setter.

#### 3.2.3 TCloudAvatarIdleMotion

Idle-motion configuration. **It takes effect only at creation time and cannot be hot-updated while the task is running.** Omit `options.idleMotion` to leave idle motions unconfigured.

| Field | Type | Required | Description |
|---|---|---|---|
| `enabled` | boolean | No | Whether to enable idle motions; defaults to `true`. When `false`, the remaining fields are ignored |
| `recommend` | string | No | Recommendation mode: `random` (weighted random, default) / `intelligent` (based on persona and dialogue) |
| `motions` | `TCloudAvatarMotion[]` | No | Custom motions, up to 50 entries |
| `motions[].name` | string | Yes | Display name, up to 200 characters |
| `motions[].content` | string | Yes | Motion text, 1–200 characters |
| `motions[].weight` | number | No | Selection weight in `[0.1, 10]`; default `1` |
| `motions[].motionDescription` | string | No | Scenario description for this idle motion, used to choose motions when `recommend` is `intelligent`; up to 100 characters |
| `scheduling` | `TCloudAvatarMotionScheduling` | No | Motion pacing |
| `scheduling.motionInterval` | number | No | Interval between motions in `[5, 60]` seconds; default `10` |
| `scheduling.restAfterMotion` | number | No | Rest duration after a motion in `[1, 60]` seconds; default `5` |

`motionDescription` explains **when this motion is appropriate**, for example “suitable for a friendly, relaxed conversation”. When `recommend` is `intelligent`, the server uses it to choose motions. What the motion actually does is described by `content`.

When idle motions are enabled, the SDK automatically uses the custom motion source; no extra configuration is needed.

```js
import {
  TCloudAvatarIdleMotion,
  TCloudAvatarMotion,
  TCloudAvatarMotionScheduling,
} from 'tcloud-avatar-web'

const options = new TCloudAvatarOptions({
  // ...required fields
  idleMotion: new TCloudAvatarIdleMotion({
    enabled: true,
    recommend: 'random',
    motions: [
      new TCloudAvatarMotion({
        name: 'Nod',
        content: 'nod gently',
        weight: 2,
        motionDescription: 'when agreeing or confirming',
      }),
    ],
    scheduling: new TCloudAvatarMotionScheduling({
      motionInterval: 12,
      restAfterMotion: 4,
    }),
  }),
})
```

Idle motions take effect only when the task is created and cannot be changed while the task is running. If `idleMotion` is omitted, the avatar uses its default behavior. Fill in the fields as described above and keep the configuration under 8 KB; larger values return an invalid-parameter error. The server validates the values and combinations when the task starts; if the configuration is rejected, the task fails to start (`Status=failed`). Ask the user to review the idle-motion settings. Confirm that the idle-motion capability is enabled for your server environment before use.

#### 3.2.4 Return value

| Type | Description |
|---|---|
| `TCloudAvatarClient` | Real-time avatar client; see section 4 |

#### 3.2.5 Example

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
    userSig: '<task-management userSig>',
  }),
  persona: 'You are Sweet Tina, warm and concise.',
  imageUrl: 'https://example.com/avatar.png',
  welcomeMessage: 'Greet the audience warmly',
  ttsModel: TCloudAvatarTtsModel.DOUBAO,
  trtcSdk: window.TRTC,
  videoContainer: document.querySelector('#stage'),
  videoFit: TCloudAvatarVideoFit.FIT,
})

const client = TCloudAvatar.createAvatarClient(options)

client.setOnStateChangeListener((state) => {
  if (state === TCloudAvatarTaskState.ACTIVE) {
    // The task is live; commands can be sent (joining completes asynchronously)
  }
})
client.setOnErrorListener((message, error) => {
  console.error(message, error.code)
})
client.start()
```

## 4. Client interfaces

Command methods (`updateSession`, `updatePersona`, `updateVoice`, `switchAvatar`, `resetPose`, `sendText`, `speak`, `action`, `interrupt`) follow the same return rules:

- Task not live yet: `TCloudAvatarUpdateResult.NOT_READY`;
- Task already ended: `TCloudAvatarUpdateResult.RELEASED`;
- Local validation failed: `TCloudAvatarUpdateResult.REJECTED`;
- Otherwise: `TCloudAvatarUpdateResult.ACCEPTED`, which only means the command was sent, not that the service has executed it.

### 4.1 Starting and listeners

#### start()

Starts the task: creates the real-time avatar task, polls until it goes live, joins the real-time audio/video room, and starts the microphone uplink.

- Parameters: none.
- Returns: `TCloudAvatarClient`.
- Calling it repeatedly has no side effects.
- The task is live when `setOnStateChangeListener` receives `TCloudAvatarTaskState.ACTIVE`.

#### setOnStateChangeListener(fn)

Sets the task state listener.

| Parameter | Type | Required | Description |
|---|---|---|---|
| `fn` | function | Yes | `(state: TCloudAvatarTaskState, info?: { endReason: string }) => void`. When `state` is `ENDED`, `info.endReason` is the end reason; for other states `info` is `undefined` |

Returns: `TCloudAvatarClient`.

#### setOnErrorListener(fn)

Sets the error listener. After parameter validation passes, errors from both the creation and running phases are reported through this callback.

| Parameter | Type | Required | Description |
|---|---|---|---|
| `fn` | function | Yes | `(message: string, error: TCloudAvatarError) => void` |

Returns: `TCloudAvatarClient`.

#### setOnAutoplayBlockedListener(fn)

Sets the listener for browser autoplay blocking (Web only).

| Parameter | Type | Required | Description |
|---|---|---|---|
| `fn` | function | Yes | `(info: { userId: string, mediaType: 'audio' | 'video' | 'screen', resume: () => void }) => void`. Call `resume()` inside a user gesture to resume playback |

Returns: `TCloudAvatarClient`.

#### setLogger(fn)

Sets the diagnostic logger.

| Parameter | Type | Required | Description |
|---|---|---|---|
| `fn` | function | Yes | `(message: string) => void` |

Returns: `TCloudAvatarClient`.

> Each log entry is a single line of text; the task id appears only on the `Task created: taskId=…` line, and other lines carry no prefix.

### 4.2 Read-only properties and getters

| Method / property | Type | Description |
|---|---|---|
| `getTaskId()` / `taskId` | string | Task ID. An opaque string used only for pass-through and troubleshooting. Empty until the create response arrives |
| `getRemainingSeconds()` / `remainingSeconds` | number | Remaining task duration in seconds. `0` before the task goes live; this does not mean there is no limit |
| `getJoinInfo()` / `joinInfo` | object \| null | Join information. Guaranteed to be available after `ACTIVE`; `null` before that. Fields are listed below |

**Join information fields**

| Field | Description |
|---|---|
| `appId` | Audio/video application ID |
| `channelId` | Room/channel identifier |
| `userId` | Client-side join identity |
| `token` | Join credential |
| `tokenExpireAt` | Credential expiry (Unix seconds); `0` means not provided |

When `videoContainer` is set, the SDK has already joined with this information; use `joinInfo`
for troubleshooting only and do not join again. When `videoContainer` is not set, it is the
hand-off point between task management and the audio/video link.

State and the end reason are obtained through `setOnStateChangeListener` (`info.endReason` when `ENDED`); errors are obtained through `setOnErrorListener`. Keep the latest value in the callback if you need to display it.

### 4.3 Session configuration

#### updateSession(options)

Updates session configuration. Multiple fields can be sent in one request. At least one field is required; otherwise `TCloudAvatarUpdateResult.REJECTED` is returned.

| Parameter | Type | Required | Description |
|---|---|---|---|
| `options.persona` | string | No | New persona, up to 5,000 UTF-8 characters |
| `options.voiceId` | string | No | New preset voice name (from the platform voice library) |
| `options.voiceResourceId` | string | No | New cloned voice ID (deprecated, still accepted) |
| `options.voiceResourceName` | string | No | New voice resource name; mutually exclusive with `voiceId` / `voiceResourceId` |
| `options.llmConfig` | object | No | LLM configuration: `temperature` / `maxTokens` |

Returns: `TCloudAvatarUpdateResult`.

#### updatePersona(persona)

Updates the persona. Equivalent to `updateSession({ persona })`.

| Parameter | Type | Required | Description |
|---|---|---|---|
| `persona` | string | Yes | New persona, up to 5,000 UTF-8 characters |

Returns: `TCloudAvatarUpdateResult`.

#### updateVoice(voiceId)

Switches the preset voice. Equivalent to `updateSession({ voiceId })`.

| Parameter | Type | Required | Description |
|---|---|---|---|
| `voiceId` | string | Yes | New preset voice name (from the platform voice library) |

Returns: `TCloudAvatarUpdateResult`.

#### updateVoiceResourceName(voiceResourceName)

Switches to a voice resource name from the resource library. Equivalent to `updateSession({ voiceResourceName })`.

| Parameter | Type | Required | Description |
|---|---|---|---|
| `voiceResourceName` | string | Yes | Voice resource name |

Returns: `TCloudAvatarUpdateResult`.

### 4.4 Real-Time Avatar

#### switchAvatar(options)

Switches the real-time avatar.

| Parameter | Type | Required | Description |
|---|---|---|---|
| `options.avatarResourceName` | string | One of three | Target avatar resource name (recommended) |
| `options.imageUrl` | string | One of three | Target avatar image URL (public `http(s)`) |
| `options.resourceId` | string | One of three | Target avatar asset ID (deprecated, still accepted); use together with `videos` |
| `options.videoResourceNames` | string[] | No | Transition video resource names, 0–5 (when using the new target fields) |
| `options.videos` | string[] | No | Transition video URLs, 1–10 `http(s)` URLs (legacy `resourceId` only) |

Provide exactly one of `avatarResourceName`, `imageUrl`, and `resourceId`; do not mix the new fields with the legacy `resourceId` / `videos` pair.

Returns: `TCloudAvatarUpdateResult`.

#### applyReferenceImages(images)

Adds or applies reference images (`ReferenceImageOperation`, `Operation=apply`).

| Parameter | Type | Required | Description |
|---|---|---|---|
| `images` | `TCloudAvatarReferenceImage[]` | Yes | 1–3 reference images |
| `images[].resourceName` | string | One of two | Image resource name from the resource library (image resources only) |
| `images[].imageUrl` | string | One of two | Public `http(s)` image URL |
| `images[].imageId` | string | Yes | Stable identifier, 1–64 characters, unique within one request |
| `images[].sceneType` | string | Yes | Scene type: `TCloudAvatarRefImageSceneType.HANDHELD` (`handheld`, handheld object) / `OUTFIT` (`outfit`) / `BACKGROUND` (`background`) |
| `images[].description` | string | No | Natural-language description, at most 1000 characters |

Returns: `TCloudAvatarUpdateResult`. The call only confirms local dispatch; the final rendering result is not returned synchronously, and failures are reported through `onError`.

#### clearReferenceImages()

Clears all reference images (`ReferenceImageOperation`, `Operation=clear`; partial removal is not supported).

Returns: `TCloudAvatarUpdateResult`.

#### resetPose()

Resets the real-time avatar to its resting pose.

- Parameters: none.
- Returns: `TCloudAvatarUpdateResult`.

### 4.5 Voice driving

#### sendText(text, options)

Sends dialogue text and triggers a reply. Supported only when `ttsModel` is `TCloudAvatarTtsModel.QWEN_OMNI`.

| Parameter | Type | Required | Description |
|---|---|---|---|
| `text` | string | Yes | Dialogue text; must not be empty |
| `options.action` | boolean | No | Whether to trigger an action at the same time; default `true` |

Returns: `TCloudAvatarUpdateResult`.

#### speak(text)

Speaks the specified text. Supported only when `ttsModel` is `TCloudAvatarTtsModel.DOUBAO`.

| Parameter | Type | Required | Description |
|---|---|---|---|
| `text` | string | Yes | Text to speak; must not be empty |

Returns: `TCloudAvatarUpdateResult`.

#### action(prompt)

Triggers an action.

| Parameter | Type | Required | Description |
|---|---|---|---|
| `prompt` | string | Yes | Action description; must not be empty |

Returns: `TCloudAvatarUpdateResult`.

#### interrupt()

Interrupts the current output.

- Parameters: none.
- Returns: `TCloudAvatarUpdateResult`.

### 4.6 Local microphone

After joining the room, the SDK **automatically starts the microphone uplink** (the real-time avatar needs to hear the user). The first start triggers the browser's microphone permission prompt.

> `ACTIVE` means live; joining and the automatic microphone start complete asynchronously afterwards. Use `isMicrophoneMuted()` or the `onError` result as the source of truth.

> ⚠️ The join credential must allow publishing (anchor privilege). If the user denies permission or publishing is not allowed, the automatic start fails, but **the task and subscriptions remain usable**; the error is reported through `setOnErrorListener`.

#### setMicrophoneMuted(muted)

Mutes or unmutes the local microphone. **Only stops the uplink; does not release the capture device.**

| Parameter | Type | Required | Description |
|---|---|---|---|
| `muted` | boolean | Yes | `true` to mute; `false` to resume the uplink |

Returns: `Promise<TCloudAvatarClient>`.

- Can only be called while the task is `ACTIVE`; otherwise it rejects with `INVALID_REQUEST`.
- After an automatic-start failure, call `setMicrophoneMuted(false)` to retry (for example, after the user grants permission).
- If stopping the uplink fails, it rejects with `SERVICE_UNAVAILABLE`.

#### isMicrophoneMuted()

Returns whether the local microphone is currently muted. Returns `true` when the microphone is not active (including a failed automatic start).

### 4.7 Local camera

The camera is **off by default**. When enabled, it is published to the room for video interaction with the real-time avatar; the first enable triggers the browser's camera permission prompt. The local preview renders into `cameraContainer`; if omitted, the camera still publishes but no local preview is shown.

> ⚠️ As with the microphone, the join credential must allow publishing; if permission is denied or publishing is not allowed, enabling rejects but the task is unaffected.

#### setCameraEnabled(enabled)

| Parameter | Type | Required | Description |
|---|---|---|---|
| `enabled` | boolean | Yes | `true` to enable; `false` to disable |

Returns: `Promise<TCloudAvatarClient>`.

- Can only be called while the task is `ACTIVE`; otherwise it rejects with `INVALID_REQUEST`.
- Enabling first probes camera permission (the stream is released immediately), then starts local video at 640×360 @24fps and publishes it.
- If permission is denied, it rejects with message `Camera permission denied` and code `SERVICE_UNAVAILABLE`.
- Disabling unpublishes first, then stops capture/preview.

#### isCameraEnabled()

Whether the local camera is currently enabled (capturing + publishing).

### 4.8 Ending the task

#### stop()

Ends the task and stops billing. Idempotent; may be called repeatedly.

- Parameters: none.
- Returns: nothing.
- The task ends when `setOnStateChangeListener` receives `TCloudAvatarTaskState.ENDED`.

## 5. Enums and data structures

### 5.1 TCloudAvatarTaskState

| Enum member | Value | Description |
|---|---|---|
| `TCloudAvatarTaskState.IDLE` | `0` | Not started |
| `TCloudAvatarTaskState.CREATING` | `1` | Create request in progress |
| `TCloudAvatarTaskState.INITIALIZING` | `2` | Task created, waiting to go live |
| `TCloudAvatarTaskState.ACTIVE` | `3` | Live and billing |
| `TCloudAvatarTaskState.ENDING` | `4` | Ending |
| `TCloudAvatarTaskState.ENDED` | `5` | Ended |
| `TCloudAvatarTaskState.FAILED` | `6` | Failed |

### 5.2 TCloudAvatarUpdateResult

| Enum member | Value | Description |
|---|---|---|
| `TCloudAvatarUpdateResult.ACCEPTED` | `0` | Command sent. Does not mean the service has executed it |
| `TCloudAvatarUpdateResult.NOT_READY` | `1` | The task is not live yet; retry later |
| `TCloudAvatarUpdateResult.REJECTED` | `2` | Local validation failed (invalid parameters, or the current speech model does not support the command) |
| `TCloudAvatarUpdateResult.RELEASED` | `3` | The task has ended |

### 5.3 TCloudAvatarErrorCode

| Enum member | Value | Description |
|---|---|---|
| `TCloudAvatarErrorCode.SERVICE_UNAVAILABLE` | `0` | Service unavailable or unrecognized error |
| `TCloudAvatarErrorCode.SIGNATURE_INVALID` | `1` | Authentication failed |
| `TCloudAvatarErrorCode.INVALID_REQUEST` | `2` | Invalid request parameters |
| `TCloudAvatarErrorCode.CONCURRENCY_LIMIT` | `3` | Concurrency limit exceeded |
| `TCloudAvatarErrorCode.RESOURCE_UNAVAILABLE` | `4` | Task resource unavailable, or the task ended before going live |
| `TCloudAvatarErrorCode.SESSION_NOT_FOUND` | `5` | Task does not exist or has ended |

### 5.4 TCloudAvatarVideoFit

How the video is fitted inside the container. Rendering only; it does not change the generated resolution.

| Enum member | Value | Description |
|---|---|---|
| `TCloudAvatarVideoFit.FIT` | `0` | Keep aspect ratio and show the full frame; may letterbox (default) |
| `TCloudAvatarVideoFit.COVER` | `1` | Keep aspect ratio and fill the container; may crop |
| `TCloudAvatarVideoFit.FILL` | `2` | Stretch to fill the container; may distort |

### 5.5 Helper constants

| Export | Type | Description |
|---|---|---|
| `TCloudAvatarTtsModel` | object | Speech models: `QWEN_OMNI` (`0`) / `DOUBAO` (`1`) |
| `TCloudAvatarModel` | object | Backend models: `AVATAR_VU_V1` (`avatar_vu_v1`) / `AVATAR_VU_V2` (`avatar_vu_v2`) |
| `TCloudAvatarResolution` | object | Resolutions: `P720` / `P1080` / `P2K` |
| `TCloudAvatarEndReason` | object | End reasons; see 5.6 |
| `TTS_MODELS` / `MODELS` / `RESOLUTIONS` / `END_REASONS` | collection | Supported values (for iteration/validation) |
| `TCloudAvatarTaskStateName(state)` | function | State value → state name |
| `TCloudAvatarUpdateResultName(result)` | function | Update result value → name |
| `TCloudAvatarErrorCodeName(code)` | function | Error code value → name |

### 5.6 End reason (endReason)

The service does **not** return an end reason in this version. `endReason` is `user_end` only when the caller invokes `stop()`; for other endings (expiry, disconnect, etc.) it is an empty string. The remaining values in `TCloudAvatarEndReason` are reserved and will not appear in this version.

### 5.7 TCloudAvatarModerationLevel

Content moderation policy for the real-time avatar. Numbers are API-only; the SDK translates them into the service's own values.

| Enum member | Value | Description |
|---|---|---|
| `TCloudAvatarModerationLevel.STRICT` | `0` | Strict moderation (default) |
| `TCloudAvatarModerationLevel.OFF` | `1` | Moderation off |

**Defaults to `STRICT`**: even when unset, `strict` is sent so the policy is deterministic.

### 5.8 TCloudAvatarError

Error object, passed as the second argument to `setOnErrorListener`.

| Property | Type | Description |
|---|---|---|
| `code` | `TCloudAvatarErrorCode` | Error code; see 5.3 |
| `message` | string | Error description, safe to write into logs |
| `detail` | string | Raw error information for troubleshooting only. Do not show it to end users |
| `retryable` | boolean | Whether retrying is advised |

The methods `getCode()` / `getMessage()` / `getDetail()` / `isRetryable()` are also provided and return the same values as the properties above.

## 6. Error handling

Parameter validation errors are thrown synchronously by `TCloudAvatar.createAvatarClient`. After validation passes, errors from the creation and running phases are reported through `setOnErrorListener`.

| Error code | Value | Trigger | Suggested action |
|---|---|---|---|
| `INVALID_REQUEST` | `2` | Missing or malformed parameters, `resourceId` / `imageUrl` conflict, no real-time SDK, etc. | Fix the parameters and retry; do not retry the identical request |
| `SIGNATURE_INVALID` | `1` | No `userSig`, invalid or expired signature, or expired room credential | Check `userSig` / `userSigProvider` and their validity period |
| `SERVICE_UNAVAILABLE` | `0` | Service unavailable, task creation failed, the create response is incomplete, joining the RTC room failed, or microphone/camera start or control failed | Retry later |
| `CONCURRENCY_LIMIT` | `3` | Too many concurrent tasks | End some tasks and retry |
| `RESOURCE_UNAVAILABLE` | `4` | The task ended before going live, or timed out waiting to go live | Create a new task |
| `SESSION_NOT_FOUND` | `5` | The task does not exist, has ended, or was reclaimed | Create a new task |

Use `error.retryable` to decide whether a retry is advised. `error.detail` is for troubleshooting only and must not be used for branching.

## 7. Limits and notes

1. **The voice must match the speech model.** `doubao` (`TCloudAvatarTtsModel.DOUBAO`) and `qwen_omni` (`TCloudAvatarTtsModel.QWEN_OMNI`) have different voice sets. On a mismatch, the task is created successfully but produces no speech, and no error is returned. Provide `voiceId` or a cloned `voiceResourceId` — one of them is required (the demo fills a recommended voice when empty).
2. **The speech model cannot be changed after creation.** `ttsModel` is fixed at task creation; only the voice can be changed while running.
3. **Two sets of credentials.** Task-management requests use `rtcInfo.userId` / `rtcInfo.userSig`; joining the room uses the server-issued `UserId` / `Token` / `ChannelId`: the SDK uses them automatically when `videoContainer` is set, otherwise the integrator gets them from `getJoinInfo()`.
4. **Keep-alive is required.** The SDK sends a keep-alive every 5 seconds while live; the service ends the task after 30 seconds without one.
5. **Signature lifetime.** If `userSig` is shorter-lived than the task, use `rtcInfo.userSigProvider` and return the latest cached signature before every request.
6. **Billing.** Billing starts when the task goes live (`ACTIVE`) and stops when `stop()` is called or the service ends the task. A task is one-shot and cannot be restarted after it ends.
7. **Autoplay policy.** Browsers may block remote audio autoplay. The SDK reports this through `setOnAutoplayBlockedListener`; call `resume()` from the callback inside a user gesture.
8. **Video and the room layer.** Setting `videoContainer` makes the SDK join the room, render video, play audio, and start the microphone uplink. When it is omitted, the SDK only handles task management and does not touch the audio/video link; read the join information through `getJoinInfo()`. The fill mode is controlled by `videoFit`, defaulting to `FIT` (full frame).

## 8. Changelog

| Version | Date | Description |
|---|---|---|
| 1.6.0 | 2026-12-30 | Added resource-library name parameters `avatarResourceName` / `voiceResourceName` (legacy `resourceId` / `voiceResourceId` deprecated but still accepted); added creation parameters `vad` (`TCloudAvatarVadConfig`) and `recording`; added reference-image operations `applyReferenceImages` / `clearReferenceImages` (`ReferenceImageOperation`) and `updateVoiceResourceName`; `switchAvatar` now supports `avatarResourceName` / `imageUrl` / `videoResourceNames` (legacy `resourceId` + `videos` still accepted). |
| 1.5.0 | 2026-12-21 | Added the backend model option `options.model` and enum `TCloudAvatarModel` (`AVATAR_VU_V1` / `AVATAR_VU_V2`), defaulting to `AVATAR_VU_V2`, to switch backend models at task creation; added idle-motion configuration `options.idleMotion` (`TCloudAvatarIdleMotion` / `TCloudAvatarMotion` / `TCloudAvatarMotionScheduling`). |
| 1.4.1 | 2026-11-26 | Unified behaviour across platforms: the built-in room layer (join, subscription, rendering, audio playback, automatic microphone uplink) is enabled only when `videoContainer` is set — this is the **SDK-managed** approach. Without it, the SDK only handles task management and never joins the room, plays audio or starts the microphone — the **self-managed** approach. Added `client.joinInfo` / `getJoinInfo()` as the single hand-off point when self-managed. |
| 1.4.0 | 2026-11-23 | The global region now has its own backend: `TCloudAvatarRegion.GLOBAL` uses a new endpoint; the default (Mainland China) region is unchanged. |
| 1.3.0-beta | 2026-11-20 | Switched to the production protocol: the speech model field is now the integer `ttsModel`; the avatar fields are `resourceId` / `imageUrl`; the opening line is `welcomeMessage`; removed reference images, idle motion, VAD, speech rate and language; commands are consolidated into switch-avatar / reset / speak / chat / action / interrupt. Diagnostics: task logs carry a `[taskId=…]` prefix; command logs include the error code and RequestId; facade logs such as `RTC info` now go through `setLogger`. |
| 1.2.0-beta | 2026-11-10 | Beta release: create an avatar task, join and subscribe, drive it with text, control the microphone/camera, and end it. |
| 1.1.0 | 2026-11-08 | First public release. Public enums use numeric values; listeners and logging are set on the client, and `start()` is called explicitly after creation |
