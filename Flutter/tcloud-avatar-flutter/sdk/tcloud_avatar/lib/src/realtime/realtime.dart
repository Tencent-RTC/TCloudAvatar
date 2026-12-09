import 'package:tencent_rtc_sdk/trtc_cloud.dart';
import 'package:tencent_rtc_sdk/trtc_cloud_def.dart';

import '../models.dart';
import 'client.dart';

/// Entry point of the one-stop realtime avatar layer.
class TCloudAvatarRealtime {
  const TCloudAvatarRealtime._();

  /// Creates a 1:1 realtime avatar client.
  ///
  /// Pass [trtc] to use a specific engine; otherwise the current engine is
  /// used.
  static TCloudAvatarRealtimeClient createRealtimeClient(
    TCloudAvatarOptions options, {
    TRTCCloud? trtc,
    bool autoStartLocalAudio = true,
    TRTCAudioQuality audioQuality = TRTCAudioQuality.speech,
  }) {
    return TCloudAvatarRealtimeClient.internal(
      options,
      trtc: trtc,
      autoStartLocalAudio: autoStartLocalAudio,
      audioQuality: audioQuality,
    );
  }
}
