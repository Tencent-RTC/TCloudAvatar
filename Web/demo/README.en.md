# Verification Demo

　Version: **1.5.0**

## Run

```bash
node serve.mjs          # default: http://localhost:5184/demo/index.html
```

Control requests are proxied through the same-origin `/api/avatar` path to avoid
browser CORS. To use another endpoint:

```bash
AVATAR_ENDPOINT=https://your-endpoint.example.com node serve.mjs
```

## What to fill in

| Field | Description |
|---|---|
| AppId / UserId | Task-management identity |
| Secret | TRTC SDK SecretKey, used only in this page to compute the userSig; never uploaded |
| Model | Backend model: `avatar_vu_v2` (default) or `avatar_vu_v1` |
| Persona | Required |
| ImageUri / Real-Time Avatar Id | Pick one |
| TTS Provider | `doubao` (explicit speech) or `qwen_omni` (dialogue) |
| VoiceId | Voice |

> The in-browser signing exists only to make local verification convenient. Do not put a
> SecretKey in a production page — your backend should issue the userSig.

Then click "Create and Connect". Once live and joined, use the text box on the right.

## Tips

- The avatar **does not speak by itself** — use dialogue, explicit speech, or an action.
- The top-right corner switches between Chinese and English; the default follows the browser
  language, and `?lang=zh` / `?lang=en` pins it.
- Command support depends on the provider: dialogue only with `qwen_omni`, speech only
  with `doubao`.
- If the browser blocks autoplay, a "click to enable audio" button appears.
- "Stop" ends the task and stops billing.
