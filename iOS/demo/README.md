# 数字人 Avatar iOS Demo

本目录是可独立构建的 demo 工程，用来验证交付包里的 `sdk/TCloudAvatar.xcframework`：
建任务 → 等待开播 → 进房订阅 → 指令驱动 → 结束。

## 环境

- Xcode 14+、iOS 12+
- CocoaPods
- 真机：需要摄像头、麦克风与网络（模拟器没有摄像头，只能看界面）

## 运行

在本目录执行：

```bash
pod install
open Demo.xcworkspace
```

⚠️ 用 **`Demo.xcworkspace`**，不要用 `Demo.xcodeproj`。选择真机运行 `Demo` target，
然后在页面上填写 SDKAppID、SecretKey 与形象图 URL，点「开始」。

SDK 通过 `../sdk/TCloudAvatar.xcframework` 链接，工程里已经配好路径。

## 免手输配置（可选）

```bash
cp Demo/DemoConfig.local.h.example Demo/DemoConfig.local.h
# 编辑 DemoConfig.local.h：DEMO_APP_ID / DEMO_SECRET_KEY / DEMO_AVATAR_ID 或 DEMO_IMAGE_URI
```

重新编译即可预填。⚠️ 仅用于测试包：SecretKey 会被编进二进制。正式接入应由业务服务器
签发 userSig。

## 相关文档

- 接入流程：`../docs/zh/集成文档.md`
- 接口说明：`../docs/zh/API说明.md`
- 音色列表：`../docs/zh/音色列表.md`
