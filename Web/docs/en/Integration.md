# Real-Time Avatar Web SDK · Integration Guide


`tcloud-avatar-web` consists of two parts. Understand what core functionality each side is responsible for before integrating:

- **Task management**: create the real-time avatar task, wait until live, keep-alive, send commands, stop billing.
- **Audio/video link**: join the RTC room, subscribe to the real-time avatar's video and audio, microphone uplink, rendering.

**Task management** is always handled by the SDK.

**Audio/video link** has two integration modes:

| Mode | Trigger | Who owns the audio/video link |
|---|---|---|
| **Mode A: built-in link integration** | `videoContainer` is set | The SDK's built-in room layer |
| **Mode B: self-built link integration** | `videoContainer` is not set | Your own stack, using `client.joinInfo` |

## 1. Requirements

- **Built-in link integration** requires a separate integration with the real-time audio/video SDK `trtc-sdk-v5` (currently only TRTC SDK is supported, Version >= 5.19).
- A modern browser (ES2020, ES modules, `fetch`)

```html
<!-- Mode A-1: CDN (recommended, zero config) -->
<script src="https://unpkg.com/trtc-sdk-v5/trtc.js"></script>
```

```js
// Mode A-2: npm — import it and pass it to the SDK
import TRTC from 'trtc-sdk-v5'
import { TCloudAvatar, TCloudAvatarOptions, TCloudAvatarRtcInfo } from 'tcloud-avatar-web'
```

**Self-built link integration** does not require a separate integration with the real-time audio/video SDK.

## 2. Integration Modes and Responsibilities

### 2.1 Responsibilities

| | Task management | Audio/video link |
|---|---|---|
| What it does | Create the task, wait until live, keep-alive, commands, stop billing | Join the room, subscribe to the avatar's video and audio, microphone uplink, rendering, reconnection |
| Credentials | `rtcInfo.userId` / `rtcInfo.userSig` | `client.joinInfo`'s `userId` / `channelId` / `token` |
| Available | After calling `start()` | After the state becomes `ACTIVE` |
| Owned by | The SDK | Mode A: the SDK; Mode B: the integrator |

The two credential sets must never be mixed. `client.joinInfo` is the only hand-off point between them.

### 2.2 Mode A: Built-in Link Integration

Setting `videoContainer` enables the built-in room layer. After going live, the SDK automatically:

- joins the room with the issued join information;
- subscribes to the avatar's video, renders it into `videoContainer`, and plays the avatar's audio;
- starts the microphone uplink so the real-time avatar can hear the user;
- reconnects and re-subscribes after a network drop.

`videoContainer` sets the remote view container; `cameraContainer` sets the optional local camera preview.

### 2.3 Mode B: Self-built Link Integration

When `videoContainer` is not set, the SDK only handles task management:

- `trtcSdk` is not required;
- no room join, subscription, rendering, audio playback, or microphone uplink;
- `cameraContainer` and `videoFit` have no effect;
- `setMicrophoneMuted` / `setCameraEnabled` reject with `INVALID_REQUEST`; `isMicrophoneMuted()` is `true` and `isCameraEnabled()` is `false`.

After `ACTIVE`, read `client.joinInfo` and handle joining, subscription, rendering, microphone uplink, and reconnection yourself.

### 2.4 Choosing a Mode

| Your situation | Recommendation |
|---|---|
| The page needs to display the avatar and can let the SDK manage the room | Mode A |
| You already have an RTC stack, room lifecycle, or rendering layer | Mode B |
| You need to manage other members or custom layouts in the same room | Mode B |

### 2.5 Integration Sequence

#### 2.5.1 Mode A: Built-in Link Integration

```mermaid
sequenceDiagram
    autonumber
    participant App as Integrator app
    participant Server as Business server
    participant SDK as Real-Time Avatar SDK

    App->>Server: Request task-management userSig
    Server-->>App: userSig
    App->>SDK: createAvatarClient({ rtcInfo, ..., videoContainer })
    App->>SDK: Register state/error listeners, call start()

    SDK-->>App: onStateChange(ACTIVE) (live, billing starts)
    SDK-->>App: Real-Time Avatar video and audio (rendered into videoContainer)

    App->>SDK: speak / sendText / action / interrupt
    App->>SDK: stop()
    SDK-->>App: onStateChange(ENDED) (billing stops)
```

#### 2.5.2 Mode B: Self-built Link Integration

```mermaid
sequenceDiagram
    autonumber
    participant App as Integrator app
    participant Server as Business server
    participant SDK as Real-Time Avatar SDK
    participant TRTC as RTC SDK

    App->>Server: Request task-management userSig
    Server-->>App: userSig
    App->>SDK: createAvatarClient({ rtcInfo, ... }) without videoContainer
    App->>SDK: Register listeners, call start()

    SDK-->>App: onStateChange(ACTIVE) (live, billing starts)
    App->>SDK: client.joinInfo
    SDK-->>App: appId / channelId / userId / token / tokenExpireAt

    App->>TRTC: Join with joinInfo
    App->>TRTC: Subscribe to the avatar's video and audio
    App->>TRTC: Capture and publish the microphone (for voice interaction)
    App->>TRTC: Render

    App->>SDK: speak / sendText / action / interrupt
    App->>SDK: stop()
    SDK-->>App: onStateChange(ENDED) (billing stops)
    App->>TRTC: Release the room
```

## 3. Quick Start (Mode A)

### 3.1 Import

```js
import {
  TCloudAvatar,
  TCloudAvatarIdleMotion,
  TCloudAvatarMotion,
  TCloudAvatarMotionScheduling,
  TCloudAvatarOptions,
  TCloudAvatarRtcInfo,
  TCloudAvatarTaskState,
  TCloudAvatarTtsModel,
} from 'tcloud-avatar-web'
```

### 3.2 Create and Wait

```js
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
  // The voice must match ttsModel; provide voiceId or a cloned voice (the demo fills a recommended voice when empty)
  voiceId: '',
  trtcSdk: window.TRTC,             // required in Mode A
  videoContainer: document.querySelector('#stage'),
})

const client = TCloudAvatar.createAvatarClient(options)

// Register listeners first, then start — every event happens after registration
client.setOnStateChangeListener((state) => {
  if (state === TCloudAvatarTaskState.ACTIVE) {
    // live; commands can be sent now (joining completes asynchronously)
  }
})
client.setOnErrorListener((message, error) => console.error(message, error.code))
client.start()
```

> **Overseas services must explicitly set** `region: TCloudAvatarRegion.GLOBAL`; otherwise the mainland China backend is used.

`TCloudAvatar.createAvatarClient()` returns the client **synchronously**
(the state is `TCloudAvatarTaskState.IDLE`; creation only validates parameters and initializes the object).
Calling `start()` moves it to `CREATING`; observe the creation phase via `setOnStateChangeListener` —
`TCloudAvatarTaskState.ACTIVE` means "live, ready to use"; joining and the microphone start asynchronously afterwards.

**Idle motion (optional)**

`idleMotion` only takes effect at creation and cannot be hot-updated while the task is running; if omitted, no idle motion is configured. You only need to construct the objects — the SDK handles serialization:

```js
const options = new TCloudAvatarOptions({
  // ...required fields above
  idleMotion: new TCloudAvatarIdleMotion({
    enabled: true,
    recommend: 'random',
    motions: [
      new TCloudAvatarMotion({
        name: 'Nod',
        content: 'Nod gently',
        weight: 2,
        motionDescription: 'When agreeing or confirming',
      }),
    ],
    scheduling: new TCloudAvatarMotionScheduling({
      motionInterval: 12,
      restAfterMotion: 4,
    }),
  }),
})
```

### 3.3 Joining, Subscription, and Media

In Mode A, after `ACTIVE` the SDK joins the room, subscribes to the remote video, renders it into
`videoContainer`, and starts the microphone uplink:

- `client.setMicrophoneMuted(true/false)` mutes/resumes; `client.isMicrophoneMuted()` reads the state;
- `client.setCameraEnabled(true/false)` toggles the camera; `client.isCameraEnabled()` reads the state;
- when the browser blocks remote audio autoplay, `setOnAutoplayBlockedListener` fires.

Both the microphone and camera require the join credential to allow publishing. A permission denial
does not end the task; the error is reported through `onError`.

### 3.4 Drive the Real-Time Avatar

The avatar stays silent until driven (unless `welcomeMessage` is configured):

```js
client.speak('Hello everyone, welcome to the stream')  // explicit speech (ttsModel = DOUBAO)
client.sendText('Tell me about yourself')              // dialogue + reply (ttsModel = QWEN_OMNI)
client.action('Wave at the audience')                  // trigger an action
client.interrupt()                                     // interrupt current output
```

Command availability depends on the voice model chosen at creation:

| Command | qwen_omni (`TCloudAvatarTtsModel.QWEN_OMNI`) | doubao (`TCloudAvatarTtsModel.DOUBAO`) |
|---|---|---|
| `sendText` (dialogue) | yes | no |
| `speak` (explicit speech) | no | yes |
| `action` | yes | yes |
| `interrupt` | yes | yes |

Unsupported combinations return `REJECTED` locally without sending a request.

### 3.5 Stop

```js
client.stop()   // sends the stop request (idempotent); observe TCloudAvatarTaskState.ENDED for completion
```

## 4. Self-built Link Integration (Mode B)

### 4.1 JoinInfo Hand-off

`client.joinInfo` is guaranteed to be available after the state becomes `ACTIVE`:

| Field | Description |
|---|---|
| `appId` | Audio/video application ID |
| `channelId` | Room/channel identifier |
| `userId` | Client-side join identity |
| `token` | Join credential |
| `tokenExpireAt` | Credential expiry (Unix seconds); 0 means not provided |

The user ID used by the real-time avatar is not part of the public contract; subscribe to the main video
and audio streams that appear in the room.

```js
client.setOnStateChangeListener((state) => {
  if (state !== TCloudAvatarTaskState.ACTIVE) return
  const rtc = client.joinInfo   // read-only copy
  // Use rtc.appId / rtc.channelId / rtc.userId / rtc.token with your own RTC stack
})
```

### 4.2 Responsibilities of the Self-Managed Link

In Mode B, the integrator implements all of the following on their own:

- joining the room with `client.joinInfo`;
- subscribing to the avatar's video and audio, including autoplay handling;
- capturing and publishing the microphone (for voice interaction);
- reconnecting and re-subscribing after a network drop;
- releasing the room when the page closes or the task ends.

The SDK still owns task creation, keep-alive, commands, and stopping.

### 4.3 Notes

- Re-create the task after the join credential expires;
- `joinInfo` contains a join credential; do not log it or report it to monitoring;
- Mode B provides no `videoContainer` / `cameraContainer` rendering;
- Do not join again with `joinInfo` when `videoContainer` is set — the SDK already joined with the same identity.

## 5. Seven Things You Must Know

1. **Two different credentials.** Task-management requests use `rtcInfo.userId` /
   `rtcInfo.userSig`. Room joining uses the server-issued join information: Mode A uses it
   automatically, Mode B reads it from `client.joinInfo`.
2. **Keep-alive is vital.** The SDK sends a heartbeat every 5 seconds while live; the service ends the task after 30 seconds without one. Avoid long main-thread stalls.
3. **Signatures expire.** If your `userSig` is shorter-lived than the session, use
   `userSigProvider`: it is called before every request and must return a **cached**
   current signature (do not perform network I/O in the callback).
4. **On page close** the SDK does its best to end the task, but delivery is not
   guaranteed; the service ends the task and stops billing after the heartbeat timeout.
5. **The voice must match the speech model.** `doubao` and `qwen_omni` have different
   voice sets. On a mismatch, **task creation still succeeds and speech fails silently**
   (the API still reports success and no error callback fires). Provide `voiceId` or a cloned `voiceResourceId` — one is required;
   choose a voice that matches the model (the demo fills a recommended voice when empty). See [Voice List](VoiceList.md) for all available voice IDs.
6. **The microphone uplink starts automatically after joining (Mode A).** The first start triggers
   the browser's microphone permission prompt, and the join credential must allow publishing.
   Use `client.setMicrophoneMuted(true/false)` to mute/resume and `client.isMicrophoneMuted()`
   to read the state. A failure does not end the task, but the real-time avatar cannot hear the
   user; the error is reported through `onError`.
7. **The camera is off by default (Mode A).** When enabled, it is published to the room for video
   interaction; the local preview renders into `cameraContainer`, and the first enable triggers
   the camera permission prompt. If denied, `setCameraEnabled(true)` rejects and the task is
   unaffected.

## 6. Errors and Events

```js
let lastError = null

const client = TCloudAvatar.createAvatarClient(options)

// Set listeners/logging first, then start — every event happens after registration
client.setOnErrorListener((message, error) => {
  lastError = error
  console.error('[avatar]', message, error.code, error.detail)
})

client.setOnStateChangeListener((state, info) => {
  switch (state) {
    case TCloudAvatarTaskState.CREATING:
    case TCloudAvatarTaskState.INITIALIZING:
      setStatus('Connecting…')
      break
    case TCloudAvatarTaskState.ACTIVE:
      // Live and joined; billing starts here
      setStatus('Ready')
      enableCommands(true)
      break
    case TCloudAvatarTaskState.ENDING:
      setStatus('Ending…')
      break
    case TCloudAvatarTaskState.ENDED:
      enableCommands(false)
      setStatus(`Ended: ${info.endReason || 'unknown'}`)
      break
    case TCloudAvatarTaskState.FAILED:
      enableCommands(false)
      setStatus(`Failed: ${lastError?.message || 'unknown error'}`)
      break
  }
})

client.setOnAutoplayBlockedListener(({ resume }) => {
  // The browser blocked autoplay: call resume() inside a user gesture.
  document.querySelector('#unmute').onclick = () => resume()
})
client.setLogger((msg) => console.log('[sdk]', msg))
client.start()
```

Key points:

- **Set listeners before `start()`**; each setter keeps one listener, and a later call replaces the earlier one.
- `setOnStateChangeListener` reports only the new state. **`ACTIVE` is the only success signal** (and the billing start).
- Read the end reason from `info.endReason` when `ENDED`. Handle both `ENDED` and `FAILED` — **a failure does not trigger `ENDED`**.
- Error details for `FAILED` come from `setOnErrorListener` (the `error` argument); keep `lastError` in `onError` for the state handler to display.
- `onError` can also fire while the task is still `ACTIVE` (for example, an asynchronous command failure); do not treat every error as terminal.
- State and errors have no snapshot API; keep the latest value in the callback if you need to display it.

- Runtime errors are reported through `setOnErrorListener`; `error.code` is stable (see the API reference).
- The service does **not** return an end reason in this version: `endReason` is `user_end`
  only when the caller invokes `stop()`; other endings (expiry, disconnect, etc.) are empty.
- `onAutoplayBlocked` means remote audio was blocked by the browser's autoplay policy
  and needs a user gesture to resume.

### 6.1 Logging and Troubleshooting

Call `client.setLogger(fn)` to get process logs suitable for troubleshooting (**no userSig, RTC token,
or persona content is logged**):

```
→ CreateAvatarEffect requestId=req-a1b2c3
← CreateAvatarEffect requestId=srv-789 ok
Task created: taskId=T-1 status=connecting
RTC info: room=room_123 user=audience_001 expireAt=1793003600
State: creating → initializing
Query: status=on_live expire=1793007200
State: initializing → active
Joined the TRTC room (room=room_123 user=audience_001)
Microphone uplink started
Task is live (billing started, expires 1793007200)
Action sent: ModifyAvatarEffect (textControl)
← ModifyAvatarEffect requestId=req-d4e5f6 ok
KeepAlive: ok (status=on_live)
```

Mode B does not emit `Joined the TRTC room` or `Microphone uplink started`; audio/video-link logs belong to your own implementation.

Failure lines carry the error code and RequestId:

```
Create failed (code=InvalidParameter requestId=srv-790): bad persona
```

Give the `RequestId` to support to pinpoint that exact request.

## 7. FAQ

**No picture?** In Mode A, make sure `videoContainer` is provided (an element or an element id) and not covered;
the avatar must also be driven before it speaks. In Mode B, check your own subscription and rendering.

**Signature errors?** Check that `userSig` is current and `appId` matches; use
`userSigProvider` for long sessions.

**CORS failures?** Direct browser access requires the endpoint to allow cross-origin
requests. If it does not, proxy the endpoint from your own server (the demo ships
an `/api/avatar` proxy).

**Can I pass an existing TRTC engine instance as `trtcSdk`?**
No. `trtcSdk` takes the TRTC **SDK module** (the default export of `import TRTC from 'trtc-sdk-v5'`,
or `window.TRTC`), not the engine instance returned by `TRTC.create()`; the SDK creates and manages
its own engine.

**How do I mute the microphone?**
In Mode A, the SDK starts the microphone uplink automatically after joining. Call
`client.setMicrophoneMuted(true)` to mute and `false` to resume. The first start triggers the
browser permission prompt; if it fails, the task still works but the real-time avatar cannot hear
the user. In Mode B, the microphone is controlled by your own implementation.

**Audio only?** Not supported in this version; the avatar always provides video + audio.
