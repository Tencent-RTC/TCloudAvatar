# @tencent-rtc/avatarkit (Node.js / TypeScript)

「实时虚拟人渲染组件」协议的 TypeScript SDK，面向**业务后端**集成，是 `tcloud-avatarkit-lite-go` 的移植版，行为与错误码保持一致。通过 HTTP 创建任务、WebSocket 建连驱动实时虚拟人，将 PCM 音频流式推送给服务端换取同步的实时虚拟人形象画面。
SDK 内置鉴权签名、断线重连、保活处理，业务侧无需关心协议细节即可接入。

## Install

```bash
npm install @tencent-rtc/avatarkit
```

## Quick Start

协议是两段式的，SDK 也是两步调用：

| 步骤 | API | 产生什么 |
|---|---|---|
| ① 创建任务 | `client.createAvatarSession()` | 一个**会话任务**（服务端 `connecting`），返回 `State.Idle` 的 `Session` |
| ② 启动会话 | `session.start()` | 一条 **WebSocket 长连接**（`Type=5/6` 初始化） |

```ts
import { createClient, EventType, Region, State } from '@tencent-rtc/avatarkit';

const client = createClient({
  region: Region.CN, // 海外必须显式设置 Region.Overseas
  sdkAppId: 1400000000,
  secretKey: process.env.TRTC_SDK_SECRET_KEY!,
});

const session = await client.createAvatarSession({
  avatar: { persona: '你是实时虚拟人助手', resourceId: 'res_001' },
});

session.on(EventType.StateChanged, (e) => {
  if (e.state === State.Live && e.liveInfo?.rtc) {
    deliverToApp(e.liveInfo.rtc); // 托管 RTC：进房凭证下发给 APP 端
  }
});

await session.start();
await session.sendAudio(pcmChunk); // 原始 PCM：24kHz / 单声道 / s16le

await session.close();          // 结束会话
```

## License

MIT
