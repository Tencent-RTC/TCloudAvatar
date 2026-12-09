# 数字人 Avatar Android Demo

本目录是可独立构建的 demo 工程，用来验证交付包里的 `sdk/tcloud-avatar-android-release.aar`：
建任务 → 等待开播 → 进房订阅 → 指令驱动 → 结束。

## 环境

- Android Studio，或 JDK 11+ 与 Android SDK Platform 33
- 真机：需要摄像头、麦克风与网络（模拟器只能看界面）
- 首次构建需要能访问 Google Maven 与腾讯镜像仓库（TRTC 依赖）

## 运行

在本目录执行：

```bash
./gradlew :app:assembleDebug
```

产物在 `app/build/outputs/apk/debug/app-debug.apk`。安装到真机后，在页面上填写
SDKAppID、SecretKey 与形象图 URL，点「开始」。

> demo 通过 `app/libs/` 下的 aar 引入 SDK，和客户拿到交付包后的接入方式一致。
> TRTC 版本在 `gradle.properties` 的 `TRTC_SDK` 中配置，仓库地址在 `settings.gradle`。

## 免手输配置（可选）

```bash
cp demo.properties.example demo.properties
# 编辑 demo.properties：demo.appId / demo.secretKey / demo.avatarId 或 demo.imageUri
./gradlew :app:assembleDebug
```

⚠️ 仅用于测试包：SecretKey 会被编进 APK。正式接入应由业务服务器签发 userSig。

## 相关文档

- 接入流程：`../docs/zh/集成文档.md`
- 接口说明：`../docs/zh/API说明.md`
- 音色列表：`../docs/zh/音色列表.md`
