# 示例页面

　版本：**1.5.0**

## 怎么跑

```bash
node serve.mjs          # 默认 http://localhost:5184/demo/index.html
```

页面会把控制请求经同源 `/api/avatar` 代理出去（避免浏览器跨域）。
要换服务地址：

```bash
AVATAR_ENDPOINT=https://your-endpoint.example.com node serve.mjs
```

## 填什么

| 字段 | 说明 |
|---|---|
| AppId / UserId | 任务管理鉴权身份 |
| Secret | TRTC SDK SecretKey，仅在本页本地用于计算 userSig，不会上传 |
| Model | 后端模型：`avatar_vu_v2`（默认）或 `avatar_vu_v1` |
| Persona | 人设，必填 |
| ImageUri / 实时虚拟人 ID | 二选一 |
| TTS Provider | `doubao`（支持指定播报）或 `qwen_omni`（支持对话） |
| VoiceId | 音色 |

> 示例页为了方便本地调试才在浏览器里签名。生产环境不要把 SecretKey 放在页面里，
> userSig 应由你的业务服务器签发。

填好后点「创建并连接」。开播并进房后，用右侧的文本框发指令。

## 操作提示

- 实时虚拟人**不会自动说话**，需要「发送对话」「指定播报」或「触发动作」。
- 页面右上角可切换中英文，默认跟随浏览器语言；也可用 `?lang=zh` / `?lang=en` 固定。
- 指令能力受 Provider 约束：对话仅 `qwen_omni`，播报仅 `doubao`。
- 如果浏览器拦截了自动播放，会出现「点击开启声音」按钮。
- 点「停止」会结束任务并停止计费。
