# tcloud-avatarkit-lite-go

「实时虚拟人渲染组件」协议的 Go SDK，面向**后端开发者**集成。通过 HTTP 创建任务、WebSocket 建连驱动实时虚拟人，将 PCM 音频流式推送给服务端换取同步的实时虚拟人形象画面。
SDK 内置鉴权签名、断线重连、保活处理，业务侧无需关心协议细节即可接入。

## Install

```bash
go get github.com/Tencent-RTC/tcloud-avatarkit-lite-go
```

## Quick Start

协议是两段式的，SDK 也是两步调用：

| 步骤 | API | 产生什么 |
|---|---|---|
| ① 创建任务 | `Client.CreateAvatarSession` | 一个**会话任务**（服务端 `connecting`），返回 `StateIdle` 的 `*Session` | 
| ② 启动会话 | `Session.Start` | 一条 **WebSocket 长连接**（`Type=5/6` 初始化） | 


```go
client, err := avatarkit.NewClient(avatarkit.ClientOptions{
    Region:    avatarkit.RegionCN,                    // 零值即国内
    SDKAppID:  1400000000,
    SecretKey: os.Getenv("TRTC_SDK_SECRET_KEY"),      // 唯一需要保管的秘密
})
if err != nil {
    return err // SDKAppID/密钥缺失、Region 未知、UserSigExpire 越界
}

session, err := client.CreateAvatarSession(ctx, avatarkit.SessionOptions{
    Avatar: avatarkit.AvatarSpec{Persona: "你是实时虚拟人助手", ResourceId: "res_001"},
})
if err != nil {
    return err
}

session.On(avatarkit.EventStateChanged, func(e avatarkit.Event) {
    if e.State == avatarkit.StateLive && e.LiveInfo != nil && e.LiveInfo.RTC != nil {
        deliverToApp(e.LiveInfo.RTC) // 托管 RTC：进房凭证下发给 APP 端
    }
})

if err := session.Start(ctx); err != nil {
    return err
}
_ = session.SendAudio(pcm)        // 原始 PCM：24kHz / 单声道 / s16le


_ = session.Close(ctx)          //结束会话
```

## License

MIT