// Command basic 演示 AvatarKit 的最小接入流程：创建 → 启动 → 交互 → 关闭。
//
// 运行前设置环境变量（密钥不要写进代码或提交到仓库）：
//
//	export TRTC_SDK_APP_ID=1400000000
//	export TRTC_SDK_SECRET_KEY=....
//	# 可选：export TRTC_REGION=overseas
//
// 音频部分只生成静音 PCM：SDK 不做采集、不做编码，生产中由业务方采集后将
// 24kHz / 单声道 / s16le 的 PCM 交给 SendAudio。
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	avatarkit "github.com/Tencent-RTC/tcloud-avatarkit-lite-go"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	appID, err := strconv.ParseUint(os.Getenv("TRTC_SDK_APP_ID"), 10, 32)
	if err != nil || appID == 0 {
		return errors.New("TRTC_SDK_APP_ID is required (public, e.g. 1400000000)")
	}
	secret := os.Getenv("TRTC_SDK_SECRET_KEY")
	if secret == "" {
		return errors.New("TRTC_SDK_SECRET_KEY is required; read it from a secret manager, not from source")
	}

	region := avatarkit.RegionCN
	if os.Getenv("TRTC_REGION") == "overseas" {
		region = avatarkit.RegionOverseas
	}

	// ① 启动期：一个 Client = 一个应用（SDKAppID + 该应用的 SDK 密钥）。
	//    这是唯一会因配置错误返回 error 的地方。
	client, err := avatarkit.NewClient(avatarkit.ClientOptions{
		Region:    region,
		SDKAppID:  uint32(appID),
		SecretKey: secret,
		Logger:    slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo})),
	})
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// ② 创建任务：只传用户身份。UserSig / Timestamp / Action / RequestId 全部由 SDK 生成。
	avatar := avatarkit.AvatarSpec{Persona: "你是一位数字人助手，回答简洁友好"}
	if id := os.Getenv("TRTC_AVATAR_RESOURCE_ID"); id != "" {
		avatar.ResourceId = id
	} else {
		// ResourceId 与 ImageUrl 必须二选一。
		avatar.ImageUrl = os.Getenv("TRTC_AVATAR_IMAGE_URL")
		if avatar.ImageUrl == "" {
			return errors.New("set TRTC_AVATAR_RESOURCE_ID or TRTC_AVATAR_IMAGE_URL (exactly one of them)")
		}
	}

	session, err := client.CreateAvatarSession(ctx, avatarkit.SessionOptions{
		UserID: "user_001",
		Avatar: avatar,
		// Resolution: avatarkit.Resolution1080P,
		// Rtc: &avatarkit.RtcInfo{RoomId: "room_8888", UserId: "avatar_stream"}, // 自有 RTC
	})
	if err != nil {
		var e *avatarkit.Error
		if errors.As(err, &e) && e.Code == avatarkit.CodeAuthRejected {
			return fmt.Errorf("server rejected UserSig — rebuild the Client with a correct secret key: %w", err)
		}
		return err
	}
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		if err := session.Close(closeCtx); err != nil {
			log.Printf("close: %v", err)
		}
	}()

	// ③ 事件：务必在 Start 之前注册，否则会漏掉首次状态迁移与进房信息。
	done := make(chan struct{})
	session.On(avatarkit.EventStateChanged, func(e avatarkit.Event) {
		switch e.State {
		case avatarkit.StateStarting:
			log.Println("state: starting")
		case avatarkit.StateInitializing:
			log.Println("state: initializing")
		case avatarkit.StateLive:
			if e.LiveInfo != nil && e.LiveInfo.RTC != nil {
				// 托管 RTC：把这 5 个字段下发给 APP 端进房（Token 不要写日志）。
				fmt.Printf("hosted RTC room=%s user=%s expireAt=%s\n",
					e.LiveInfo.RTC.RoomId, e.LiveInfo.RTC.UserId, e.LiveInfo.RTC.TokenExpireAt.Format(time.RFC3339))
			}
			// LiveInfo 为 nil 表示这是重连成功：房间未变，不要重新下发进房信息。
		case avatarkit.StateEnded, avatarkit.StateFailed:
			log.Printf("state: %v err=%v taskID=%s", e.State, e.Err, e.TaskID)
			close(done)
		}
	})
	session.On(avatarkit.EventReconnecting, func(e avatarkit.Event) {
		log.Printf("reconnecting (connID=%d): %v", e.ConnID, e.Err)
	})
	session.On(avatarkit.EventReconnected, func(e avatarkit.Event) {
		log.Printf("reconnected (connID=%d)", e.ConnID)
	})
	session.On(avatarkit.EventWarning, func(e avatarkit.Event) {
		log.Printf("warning: %v", e.Err)
	})

	// ④ 启动会话：WS 建连 + Type=5/6。返回时首次 StateLive 事件已被处理。
	if err := session.Start(ctx); err != nil {
		var e *avatarkit.Error
		if errors.As(err, &e) {
			log.Printf("start failed: phase=%s code=%s taskID=%s retry=%v", e.Phase, e.Code, e.TaskID, e.Retry)
			// 状态已回到 Idle：可以再 Start 一次，或直接 Close 放弃（任务由服务端按超时回收）。
		}
		return err
	}
	log.Println("session is live")

	// ⑤ 交互
	if err := session.Action(ctx, "挥手打招呼"); err != nil {
		log.Printf("action: %v", err)
	}

	// 上行音频：20ms 一帧的静音，演示分片与背压处理。
	// 真实场景把你采集到的 PCM 直接交给 SendAudio 即可，SDK 内部按 960 字节切分。
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	silence := make([]byte, 960)
	for i := 0; i < 50; i++ { // 约 1 秒
		select {
		case <-ctx.Done():
			return nil
		case <-done:
			return nil
		case <-ticker.C:
			if err := session.SendAudio(silence); err != nil {
				var e *avatarkit.Error
				if errors.As(err, &e) && e.Code == avatarkit.CodeBackpressure {
					log.Println("backpressure: audio not sent, slow down")
					continue
				}
				log.Printf("send audio: %v", err)
			}
		}
	}

	if err := session.Interrupt(ctx); err != nil {
		log.Printf("interrupt: %v", err)
	}
	if err := session.ResetPose(ctx); err != nil { // 这个会等到最终执行结果
		log.Printf("reset pose: %v", err)
	}

	// ⑥ 关闭（defer 里已调用；这里显式调用一次演示幂等）
	closeCtx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	return session.Close(closeCtx)
}
