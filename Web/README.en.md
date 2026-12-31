English | [简体中文](./README.md)

# Real-Time Avatar Web SDK · Delivery Package


　Version: **1.6.0**

This package contains a Web SDK that wraps the whole real-time avatar lifecycle: create a
task, wait until live, join the RTC room, subscribe to the picture, keep-alive, drive it with
text, and stop.

## Contents

| Path | What |
|---|---|
| `sdk/` | `tcloud-avatar-web-tcloud-avatar-web-1.6.0.tgz` (npm package) and a single-file ES module |
| `docs/en/`, `docs/zh/` | Integration guide, API reference, and voice list |
| `demo/` | A runnable verification page |

## Read first

1. `docs/en/Integration.md` — how to integrate, and the constraints that matter
2. `docs/en/API.md` — parameters, states, error codes
3. `demo/README.md` — run it locally

## In one call

```js
import {
  TCloudAvatar,
  TCloudAvatarOptions,
  TCloudAvatarRtcInfo,
  TCloudAvatarTaskState,
  TCloudAvatarTtsProvider,
} from 'tcloud-avatar-web'

const options = new TCloudAvatarOptions({
  rtcInfo: new TCloudAvatarRtcInfo({ appId, userId, userSig }),
  persona,
  imageUri,
  ttsProvider: TCloudAvatarTtsProvider.DOUBAO,
  voiceId,
  trtcSdk: window.TRTC,             // or pass the imported TRTC
  videoContainer: document.querySelector('#stage'),
})
const client = TCloudAvatar.createAvatarClient(options)
client.setOnStateChangeListener((state) => {
  if (state === TCloudAvatarTaskState.ACTIVE) {
    client.speak('Hello everyone')  // live and joined; drive it with commands
  }
})
client.setOnErrorListener((message, error) => console.error(message, error.code))
client.start()
// ...
client.stop()                    // end and stop billing; ENDED means done
```

## Must remember

1. **Two credential sets**: task-management requests use `rtcInfo`; joining the room uses
   the server-issued `RTC.*` from the create response.
2. **Keep-alive is vital**: the SDK heartbeats every 5 seconds; the service ends the task
   after 30 seconds without one.
3. **Signatures expire**: for long sessions use `userSigProvider` returning a cached,
   current signature.
4. **The RTC SDK is not bundled**: `trtc-sdk-v5` is a peer dependency — add it via CDN
   `<script>` or npm and pass it as `trtcSdk`.
