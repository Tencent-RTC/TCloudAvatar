package avatarkit

// 业务帧保活（本方案的关键差异化）。
//
// 协议要求已开播后约 30s 内必须有有效业务帧（文本信令或合法音频帧），否则任务被回收；
// WS 层 Ping/Pong 不能可靠地为任务续租。可选手段里 ResetPose / Interrupt / TextControl 都有副作用，
// 只有「静音 PCM 帧」是唯一无副作用的业务帧（不产生唇动、不触发 ASR），因此保活策略固定为
// 「静默超时注入静音帧」，不提供可选模式。
//
// 三层保活职责：TCP keepalive（wsx.Dial 的 NetDialer）探测链路半开；
// WS Ping/Pong（wsx）探测应用层存活；本文件的静音帧保证任务不被回收。

// silenceFrameBytes 是一帧静音：20ms @ 24kHz mono s16le，全 0。
const silenceFrameBytes = 960

// keepAliveLoop 每 idleTimeout/2 检查一次；距上次上行已满 idleTimeout 则注入一帧静音。
// 带宽成本约 48 B/s，可忽略。
//
// 仅 StateLive 生效：建流期协议宽限约 60s，无需注入；重连期间同样跳过。
// lastUplink 在 SendAudio 与注入的成功路径、以及文本信令发送时都会更新，
// 因此真实上行与注入静音共享同一套节流，不会重复注入。
func (s *Session) keepAliveLoop() {
	t := s.clk.NewTicker(s.cfg.idleTimeout / 2)
	defer t.Stop()
	silence := make([]byte, silenceFrameBytes)
	for {
		select {
		case <-t.C():
			if s.currentState() != StateLive || s.closing.Load() {
				continue
			}
			idle := s.clk.Now().UnixNano() - s.lastUplink.Load()
			if idle < int64(s.cfg.idleTimeout) {
				continue // 近期有真实上行，无需注入
			}
			if err := s.sendFrames(silence, "keepalive"); err != nil {
				s.stats.keepAliveFailed.Add(1)
				s.warn(err)
				continue
			}
			s.stats.keepAliveInjected.Add(1)
		case <-s.done:
			return
		}
	}
}
