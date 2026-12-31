简体中文 | [English](./README.en.md)

# 实时虚拟人 Web SDK · 交付包


　版本：**1.6.0**

这个包里是一个把实时虚拟人整条链路封装好的 Web SDK：创建任务、等待开播、加入实时音视频房间订阅画面、保活、文本驱动、结束。

## 目录

| 路径 | 内容 |
|---|---|
| `sdk/` | `tcloud-avatar-web-tcloud-avatar-web-1.6.0.tgz`（npm 包）与可直接 `<script type="module">` 引入的单文件 |
| `docs/zh/`、`docs/en/` | 集成文档、API 说明与音色列表 |
| `demo/` | 可运行的示例页面 |

## 先读

1. `docs/zh/集成文档.md` —— 怎么接、必须知道的约束
2. `docs/zh/API说明.md` —— 参数、状态、错误码
3. `demo/README.md` —— 本地跑一遍

## 一句话跑起来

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
  trtcSdk: window.TRTC,             // 或 npm 安装后传入
  videoContainer: document.querySelector('#stage'),
})
const client = TCloudAvatar.createAvatarClient(options)
client.setOnStateChangeListener((state) => {
  if (state === TCloudAvatarTaskState.ACTIVE) {
    client.speak('大家好')       // 已开播且已进房，用指令驱动实时虚拟人
  }
})
client.setOnErrorListener((message, error) => console.error(message, error.code))
client.start()
// ...
client.stop()                    // 结束并停止计费；完成看 ENDED
```

## 必须记住的

1. **两套凭证别混**：任务管理用 `rtcInfo`，进房用创建响应下发的 `RTC.*`。
2. **保活是生命线**：SDK 每 5 秒自动保活；服务端 30 秒收不到心跳会结束任务。
3. **签名会过期**：长会话请用 `userSigProvider`，返回缓存的当前签名。
4. **实时音视频 SDK 不在包内**：`trtc-sdk-v5` 是 peer dependency，
   通过 CDN `<script>` 或 npm 安装后传给 `trtcSdk`。
