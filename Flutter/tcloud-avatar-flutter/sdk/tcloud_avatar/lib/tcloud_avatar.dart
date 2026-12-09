/// Tencent Cloud Avatar (数字人) Flutter SDK.
///
/// One package, two entry points:
///
/// - `package:tcloud_avatar/tcloud_avatar.dart` — everything
/// - `package:tcloud_avatar/realtime.dart` — realtime call layer only
///
/// The control-plane client manages the task lifecycle and exposes
/// [TCloudAvatarJoinInfo]. The realtime layer composes it with
/// `tencent_rtc_sdk` to join the room, publish the microphone and render the
/// digital human.
library tcloud_avatar;

export 'src/client.dart';
export 'src/models.dart';
export 'src/realtime/client.dart';
export 'src/realtime/realtime.dart';
export 'src/realtime/state.dart';
export 'src/realtime/view.dart';
