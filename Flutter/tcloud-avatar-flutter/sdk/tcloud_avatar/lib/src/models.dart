/// Public models mirroring the native TCloud Avatar SDK (v1.4.1).
library;

/// Digital human task state.
enum TCloudAvatarTaskState {
  idle(0),
  creating(1),
  initializing(2),
  active(3),
  ending(4),
  ended(5),
  failed(6);

  const TCloudAvatarTaskState(this.code);

  final int code;

  static TCloudAvatarTaskState fromCode(int? code) {
    for (final value in values) {
      if (value.code == code) return value;
    }
    return TCloudAvatarTaskState.failed;
  }

  bool get isTerminal => this == ended || this == failed;
}

/// Result of a command such as [TCloudAvatarClient.speak].
enum TCloudAvatarUpdateResult {
  accepted(0),
  notReady(1),
  rejected(2),
  released(3);

  const TCloudAvatarUpdateResult(this.code);

  final int code;

  static TCloudAvatarUpdateResult fromName(String? name) {
    switch (name) {
      case 'ACCEPTED':
        return accepted;
      case 'NOT_READY':
        return notReady;
      case 'REJECTED':
        return rejected;
      case 'RELEASED':
        return released;
      default:
        return rejected;
    }
  }
}

/// Error codes.
enum TCloudAvatarErrorCode {
  serviceUnavailable(0),
  signatureInvalid(1),
  invalidRequest(2),
  concurrencyLimit(3),
  resourceUnavailable(4),
  sessionNotFound(5),
  unknown(-1);

  const TCloudAvatarErrorCode(this.code);

  final int code;

  static TCloudAvatarErrorCode fromCode(int? code) {
    for (final value in values) {
      if (value.code == code) return value;
    }
    return TCloudAvatarErrorCode.unknown;
  }

  bool get retryable =>
      this == serviceUnavailable || this == resourceUnavailable;
}

/// Voice model. Cannot be changed after the task is created.
enum TCloudAvatarTtsModel {
  qwenOmni(0),
  doubao(1);

  const TCloudAvatarTtsModel(this.code);

  final int code;
}

/// Service region. Overseas business must use [global].
enum TCloudAvatarRegion {
  cn(0),
  global(1);

  const TCloudAvatarRegion(this.code);

  final int code;
}

/// Output resolution. Names match the native enum constants.
enum TCloudAvatarResolution { p720, p1080, p2k }

/// Content moderation policy. Names match the native enum constants.
enum TCloudAvatarModerationLevel { strict, off }

extension TCloudAvatarResolutionNative on TCloudAvatarResolution {
  String get nativeName => switch (this) {
        TCloudAvatarResolution.p720 => 'P720',
        TCloudAvatarResolution.p1080 => 'P1080',
        TCloudAvatarResolution.p2k => 'P2K',
      };
}

extension TCloudAvatarModerationNative on TCloudAvatarModerationLevel {
  String get nativeName => switch (this) {
        TCloudAvatarModerationLevel.strict => 'STRICT',
        TCloudAvatarModerationLevel.off => 'OFF',
      };
}

/// Authentication credentials for task management.
///
/// Sign [userSig] with the SDKAppID and SecretKey on your server. Never ship
/// the SecretKey in the client.
class TCloudAvatarRtcInfo {
  const TCloudAvatarRtcInfo({
    required this.appId,
    required this.userId,
    required this.userSig,
  });

  final String appId;
  final String userId;
  final String userSig;

  Map<String, dynamic> toMap() => {
        'appId': appId,
        'userId': userId,
        'userSig': userSig,
      };
}

/// Credentials returned by the cloud after the task becomes ACTIVE.
///
/// These are **not** the task-management credentials. Use them to join the
/// digital human's room with your own RTC engine.
class TCloudAvatarJoinInfo {
  const TCloudAvatarJoinInfo({
    required this.appId,
    required this.channelId,
    required this.userId,
    required this.token,
    required this.tokenExpireAt,
  });

  /// TRTC SDKAppID (string).
  final String appId;

  /// TRTC room id — must be used as a **string** room id.
  final String channelId;

  /// The client's identity when joining the room.
  final String userId;

  /// Room entry token (userSig). Not the control-plane userSig.
  final String token;

  /// Unix seconds; 0 when unknown.
  final int tokenExpireAt;

  factory TCloudAvatarJoinInfo.fromMap(Map<dynamic, dynamic> map) {
    return TCloudAvatarJoinInfo(
      appId: map['appId']?.toString() ?? '',
      channelId: map['channelId']?.toString() ?? '',
      userId: map['userId']?.toString() ?? '',
      token: map['token']?.toString() ?? '',
      tokenExpireAt: (map['tokenExpireAt'] as num?)?.toInt() ?? 0,
    );
  }

  DateTime? get tokenExpiresAt =>
      tokenExpireAt <= 0
          ? null
          : DateTime.fromMillisecondsSinceEpoch(tokenExpireAt * 1000);

  @override
  String toString() =>
      'TCloudAvatarJoinInfo(appId: $appId, channelId: $channelId, userId: $userId, '
      'tokenExpireAt: $tokenExpireAt)';
}

/// Error reported by the SDK.
class TCloudAvatarError implements Exception {
  const TCloudAvatarError({
    required this.code,
    required this.message,
    required this.retryable,
    this.detail,
  });

  final TCloudAvatarErrorCode code;
  final String message;
  final bool retryable;

  /// Diagnostic detail. Never show this to end users.
  final String? detail;

  factory TCloudAvatarError.fromEvent(Map<dynamic, dynamic> event) {
    return TCloudAvatarError(
      code: TCloudAvatarErrorCode.fromCode((event['code'] as num?)?.toInt()),
      message: event['message']?.toString() ?? 'Unknown avatar error',
      retryable: event['retryable'] == true,
      detail: event['detail']?.toString(),
    );
  }

  @override
  String toString() =>
      'TCloudAvatarError(${code.name}: $message'
      '${detail == null ? '' : ', detail: $detail'})';
}

/// LLM configuration used by [TCloudAvatarSessionUpdate].
class TCloudAvatarLlmConfig {
  const TCloudAvatarLlmConfig({this.temperature, this.maxTokens});

  /// Within `[0, 2)`.
  final double? temperature;

  /// Integer within `[1, 65536]`.
  final int? maxTokens;

  Map<String, dynamic> toMap() => {
        'temperature': temperature,
        'maxTokens': maxTokens,
      };
}

/// Session configuration update. Fields may be combined in one request.
///
/// At least one field must be set; an empty update is rejected by the SDK.
class TCloudAvatarSessionUpdate {
  const TCloudAvatarSessionUpdate({
    this.persona,
    this.voiceId,
    this.voiceResourceId,
    this.llmConfig,
  });

  final String? persona;

  /// Preset voice name (platform built-in voice library).
  final String? voiceId;

  /// Cloned-voice resource id.
  final String? voiceResourceId;

  final TCloudAvatarLlmConfig? llmConfig;

  bool get isEmpty =>
      persona == null &&
      voiceId == null &&
      voiceResourceId == null &&
      llmConfig == null;

  Map<String, dynamic> toMap() => {
        'persona': persona,
        'voiceId': voiceId,
        'voiceResourceId': voiceResourceId,
        'llmConfig': llmConfig?.toMap(),
      };
}

/// Options for creating a digital-human task.
///
/// Either [resourceId] or [imageUrl] must be provided, and either [voiceId]
/// or [voiceResourceId] must be provided.
class TCloudAvatarOptions {
  TCloudAvatarOptions({
    required this.rtcInfo,
    required this.persona,
    this.resourceId,
    this.imageUrl,
    this.welcomeMessage,
    this.ttsModel = TCloudAvatarTtsModel.qwenOmni,
    this.voiceId,
    this.voiceResourceId,
    this.llmTemperature,
    this.llmMaxTokens,
    this.resolution,
    this.moderationLevel,
    this.region = TCloudAvatarRegion.cn,
    this.enableLog = false,
  }) {
    if (rtcInfo.appId.isEmpty) {
      throw ArgumentError.value(rtcInfo.appId, 'rtcInfo.appId', 'must not be empty');
    }
    if (rtcInfo.userId.isEmpty) {
      throw ArgumentError.value(rtcInfo.userId, 'rtcInfo.userId', 'must not be empty');
    }
    if (rtcInfo.userSig.isEmpty) {
      throw ArgumentError.value(
          rtcInfo.userSig, 'rtcInfo.userSig', 'must not be empty');
    }
    if (persona.trim().isEmpty) {
      throw ArgumentError.value(persona, 'persona', 'must not be empty');
    }
    final hasResourceId = resourceId != null && resourceId!.isNotEmpty;
    final hasImageUrl = imageUrl != null && imageUrl!.isNotEmpty;
    if (hasResourceId == hasImageUrl) {
      throw ArgumentError(
          'Exactly one of resourceId / imageUrl must be provided');
    }
    if ((voiceId == null || voiceId!.isEmpty) &&
        (voiceResourceId == null || voiceResourceId!.isEmpty)) {
      throw ArgumentError('Either voiceId or voiceResourceId must be provided');
    }
    if (llmTemperature != null &&
        (llmTemperature! < 0 || llmTemperature! >= 2)) {
      throw ArgumentError.value(
          llmTemperature, 'llmTemperature', 'must be in [0, 2)');
    }
    if (llmMaxTokens != null &&
        (llmMaxTokens! < 1 || llmMaxTokens! > 65536)) {
      throw ArgumentError.value(
          llmMaxTokens, 'llmMaxTokens', 'must be in [1, 65536]');
    }
  }

  final TCloudAvatarRtcInfo rtcInfo;
  final String persona;
  final String? resourceId;
  final String? imageUrl;
  final String? welcomeMessage;
  final TCloudAvatarTtsModel ttsModel;
  final String? voiceId;
  final String? voiceResourceId;
  final double? llmTemperature;
  final int? llmMaxTokens;
  final TCloudAvatarResolution? resolution;
  final TCloudAvatarModerationLevel? moderationLevel;
  final TCloudAvatarRegion region;

  /// Enable diagnostic logs. They are available through
  /// [TCloudAvatarClient.logs].
  final bool enableLog;

  Map<String, dynamic> toMap() => {
        'rtcInfo': rtcInfo.toMap(),
        'persona': persona,
        'resourceId': resourceId,
        'imageUrl': imageUrl,
        'welcomeMessage': welcomeMessage,
        'ttsModel': ttsModel.code,
        'voiceId': voiceId,
        'voiceResourceId': voiceResourceId,
        'llmTemperature': llmTemperature,
        'llmMaxTokens': llmMaxTokens,
        'resolution': resolution?.nativeName,
        'moderationLevel': moderationLevel?.nativeName,
        'region': region.code,
        'enableLog': enableLog,
      };
}
