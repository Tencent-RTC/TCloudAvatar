// Package avatarkit 是「数字人组件」协议的 Go SDK，面向业务后端。
//
// 协议是两段式的，SDK 也提供两步显式调用：
//
//	① client.CreateAvatarSession → HTTP 建任务，返回 StateIdle 的 *Session（计费任务的产生点）
//	② session.Start(ctx)         → WS 建连 + Type=5/6 初始化（长连接的产成点）
//
// 两步分开的理由：创建是计费任务的产生点，启动是长连接的产成点，两者的失败原因、
// 重试风险与排障方式完全不同。把两者拆开，可以在 Start 之前做鉴权/配额判定，
// 也可以让 Start 失败就地重试而不产生第二个任务。
//
// 最小用法：
//
//	client, err := avatarkit.NewClient(avatarkit.ClientOptions{
//	    Region:    avatarkit.RegionCN,
//	    SDKAppID:  1400000000,
//	    SecretKey: os.Getenv("TRTC_SDK_SECRET_KEY"),
//	})
//	if err != nil {
//	    return err
//	}
//
//	session, err := client.CreateAvatarSession(ctx, avatarkit.SessionOptions{
//	    UserID: "user_001",
//	    Avatar: avatarkit.AvatarSpec{Persona: "你是数字人助手", ResourceId: "res_xxx"},
//	})
//	if err != nil {
//	    return err
//	}
//
//	session.On(avatarkit.EventStateChanged, func(e avatarkit.Event) {
//	    if e.State == avatarkit.StateLive && e.LiveInfo != nil && e.LiveInfo.RTC != nil {
//	        deliverToApp(e.LiveInfo.RTC) // 托管 RTC：进房凭证下发给 APP 端
//	    }
//	})
//
//	if err := session.Start(ctx); err != nil {
//	    return err
//	}
//	defer session.Close(context.Background()) // 唯一的关闭接口；返回后会话必为终态
//
//	_ = session.SendAudio(pcm)      // 原始 PCM：24kHz / 单声道 / s16le
//
// 安全边界（务必阅读）：
//
//   - SDK 只负责「用密钥签名」，不解决「调用者是否有权拿到签名」。必须在
//     CreateAvatarSession 之前完成自己的用户鉴权——把签名能力开放给未鉴权的调用者，
//     是本类系统最常见的实际漏洞。
//   - SDK 密钥、UserSig、WsSess、进房 Token 不得写入日志、错误消息、指标标签或链路追踪。
//     SDK 内部已用不可导出类型兜住打印，但你自己的代码仍需避免主动传递它们。
//   - 仅支持「业务后端持有 WebSocket」这一种拓扑；APP 端不直接连信令服务。
package avatarkit
