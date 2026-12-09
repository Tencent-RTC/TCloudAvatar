import '../models.dart';

/// Realtime room state of a call.
enum TCloudAvatarRoomState {
  idle,
  connecting,
  connected,
  reconnecting,
  disconnected,
  failed,
}

/// Immutable snapshot consumed by UI.
class TCloudAvatarRealtimeState {
  const TCloudAvatarRealtimeState({
    this.taskState = TCloudAvatarTaskState.idle,
    this.roomState = TCloudAvatarRoomState.idle,
    this.avatarUserId,
    this.joinInfo,
    this.hasVideo = false,
    this.lastError,
    this.lastTrtcError,
    this.rtt,
    this.downLoss,
    this.connectedAt,
    this.isMuted = false,
    this.isSpeakerphone = true,
  });

  final TCloudAvatarTaskState taskState;
  final TCloudAvatarRoomState roomState;

  /// Remote user that publishes the digital human's video.
  final String? avatarUserId;

  final TCloudAvatarJoinInfo? joinInfo;
  final bool hasVideo;
  final TCloudAvatarError? lastError;
  final String? lastTrtcError;
  final int? rtt;
  final int? downLoss;
  final DateTime? connectedAt;
  final bool isMuted;
  final bool isSpeakerphone;

  Duration get duration {
    final start = connectedAt;
    if (start == null) return Duration.zero;
    return DateTime.now().difference(start);
  }

  TCloudAvatarRealtimeState copyWith({
    TCloudAvatarTaskState? taskState,
    TCloudAvatarRoomState? roomState,
    String? avatarUserId,
    bool clearAvatarUserId = false,
    TCloudAvatarJoinInfo? joinInfo,
    bool? hasVideo,
    TCloudAvatarError? lastError,
    String? lastTrtcError,
    int? rtt,
    int? downLoss,
    DateTime? connectedAt,
    bool? isMuted,
    bool? isSpeakerphone,
  }) {
    return TCloudAvatarRealtimeState(
      taskState: taskState ?? this.taskState,
      roomState: roomState ?? this.roomState,
      avatarUserId:
          clearAvatarUserId ? null : (avatarUserId ?? this.avatarUserId),
      joinInfo: joinInfo ?? this.joinInfo,
      hasVideo: hasVideo ?? this.hasVideo,
      lastError: lastError ?? this.lastError,
      lastTrtcError: lastTrtcError ?? this.lastTrtcError,
      rtt: rtt ?? this.rtt,
      downLoss: downLoss ?? this.downLoss,
      connectedAt: connectedAt ?? this.connectedAt,
      isMuted: isMuted ?? this.isMuted,
      isSpeakerphone: isSpeakerphone ?? this.isSpeakerphone,
    );
  }
}
