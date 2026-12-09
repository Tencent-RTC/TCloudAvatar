import 'package:tcloud_avatar/tcloud_avatar.dart';

/// example 的默认参数与「首页 → 数字人页」的启动参数。

/// 权限状态由业务层维护（SDK 不提供权限 API）。
typedef AvatarPermissions = ({bool camera, bool microphone});

/// 测试凭证：**有值就默认预填**到输入框，留空则输入框为空、需要手填。
///
/// ⚠️ 仅供本地联调。SecretKey 打进客户端等于公开密钥，
///    生产必须由服务端签发 UserSig（见集成文档第 6 节）。
///
/// 全部可通过 `--dart-define-from-file=secrets.local.json` 注入。
const String kTestSdkAppId =
    String.fromEnvironment('TCLOUD_SDK_APP_ID');
const String kTestSecretKey =
    String.fromEnvironment('TCLOUD_SECRET_KEY');
const String kTestUserId = String.fromEnvironment(
  'TCLOUD_CONTROL_USER_ID',
  defaultValue: 'flutter_demo',
);

/// 默认形象图：公网可访问的人像。后端会去下载这张图生成数字人。
const String kDemoAvatarImageUrl = String.fromEnvironment(
  'TCLOUD_AVATAR_IMAGE_URL',
  defaultValue: 'https://pic.rmb.bdstatic'
      '.com/bjh/down/T8wbXwgHVr0zZv6d8WU8wwb5f40af3deaa19ca155b4ef8954c5fe5.jpg?for=bg',
);

/// 语音模型：`qwen_omni` 或 `doubao`；留空使用 `doubao`。
const String kDemoTtsModel = String.fromEnvironment('TCLOUD_TTS_MODEL');

/// 默认音色；留空时按模型取推荐音色。
const String kDemoVoiceId = String.fromEnvironment('TCLOUD_VOICE_ID');

/// 服务区域：`cn` 或 `global`；留空使用 `cn`。
const String kDemoRegion = String.fromEnvironment('TCLOUD_REGION');

/// 默认人设。
const String kDemoPersona = '你是甜甜 Tina，声音温暖亲切，回答简短口语化。';

/// 首页点击「开始」后，带到数字人页的一整套参数。
///
/// 把「收集参数」和「创建会话」分开，数字人页才能只负责渲染与交互，
/// 返回首页时页面整体销毁，`client` 也随 `dispose()` 一起结束。
class AvatarLaunchConfig {
  const AvatarLaunchConfig({
    required this.appId,
    required this.userId,
    required this.userSig,
    required this.persona,
    required this.imageUrl,
    required this.voiceId,
    required this.ttsModel,
    this.region = TCloudAvatarRegion.cn,
  });

  final String appId;
  final String userId;
  final String userSig;
  final String persona;
  final String imageUrl;
  final String voiceId;
  final TCloudAvatarTtsModel ttsModel;

  /// 服务区域：国内业务用 cn，海外业务**必须**用 global。建任务时生效，之后改不了。
  final TCloudAvatarRegion region;

  /// 语音模型的展示名（搭 UI 用）。
  String get ttsModelLabel =>
      ttsModel == TCloudAvatarTtsModel.qwenOmni ? '千问 qwen_omni' : '豆包 doubao';

  /// 区域展示名（搭 UI 用）。
  String get regionLabel =>
      region == TCloudAvatarRegion.global ? '海外站 global' : '中国站 cn';

  TCloudAvatarOptions toOptions() => TCloudAvatarOptions(
        rtcInfo: TCloudAvatarRtcInfo(
          appId: appId,
          userId: userId,
          userSig: userSig,
        ),
        persona: persona,
        imageUrl: imageUrl,
        voiceId: voiceId,
        ttsModel: ttsModel,
        region: region,
        // 1.4.1 起日志走 TCloudAvatarClient.logs，必须先打开这个开关才会产出
        enableLog: true,
      );
}
