import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:tencent_rtc_sdk/trtc_cloud.dart';
import 'package:tencent_rtc_sdk/trtc_cloud_def.dart';
import 'package:tencent_rtc_sdk/trtc_cloud_listener.dart';
import 'package:tencent_rtc_sdk/tx_device_manager.dart';

import '../client.dart';
import '../models.dart';
import 'state.dart';

/// Manages one 1:1 avatar call.
///
/// Creates the digital-human task, joins the room, publishes the microphone
/// and renders the avatar. Only one realtime call can be active at a time.
class TCloudAvatarRealtimeClient {
  TCloudAvatarRealtimeClient._(
    this.options,
    this._trtc,
    this._autoStartLocalAudio,
    this._audioQuality,
  ) {
    _avatar = TCloudAvatarClient.createAvatarClient(options);
  }

  /// 仅供 `TCloudAvatarRealtime.createRealtimeClient` 使用，不要直接调用。
  static TCloudAvatarRealtimeClient internal(
    TCloudAvatarOptions options, {
    TRTCCloud? trtc,
    bool autoStartLocalAudio = true,
    TRTCAudioQuality audioQuality = TRTCAudioQuality.speech,
  }) {
    return TCloudAvatarRealtimeClient._(
      options,
      trtc,
      autoStartLocalAudio,
      audioQuality,
    );
  }

  final TCloudAvatarOptions options;
  final bool _autoStartLocalAudio;
  final TRTCAudioQuality _audioQuality;

  TRTCCloud? _trtc;
  late final TCloudAvatarClient _avatar;

  final StreamController<TCloudAvatarRealtimeState> _stateController =
      StreamController<TCloudAvatarRealtimeState>.broadcast();

  StreamSubscription<TCloudAvatarTaskState>? _avatarStateSub;
  StreamSubscription<TCloudAvatarError>? _avatarErrorSub;
  StreamSubscription<String>? _avatarLogSub;

  TCloudAvatarRealtimeState _state = const TCloudAvatarRealtimeState();
  TCloudAvatarJoinInfo? _joinInfo;

  late final TRTCCloudListener _listener = TRTCCloudListener(
    onEnterRoom: _onEnterRoom,
    onExitRoom: _onExitRoom,
    onRemoteUserEnterRoom: _onRemoteUserEnterRoom,
    onRemoteUserLeaveRoom: _onRemoteUserLeaveRoom,
    onUserVideoAvailable: _onUserVideoAvailable,
    onError: (code, message) {
      if (_disposed) return;
      _emit(_state.copyWith(lastTrtcError: '$code: $message'));
    },
    onTryToReconnect: () {
      if (_disposed || _hangingUp) return;
      _emit(_state.copyWith(roomState: TCloudAvatarRoomState.reconnecting));
    },
    onConnectionLost: () {
      if (_disposed || _hangingUp) return;
      _emit(_state.copyWith(roomState: TCloudAvatarRoomState.disconnected));
    },
    onConnectionRecovery: () {
      if (_disposed || _hangingUp) return;
      _emit(_state.copyWith(roomState: TCloudAvatarRoomState.connected));
    },
    onStatistics: (statistics) {
      if (_disposed) return;
      _emit(_state.copyWith(rtt: statistics.rtt, downLoss: statistics.downLoss));
    },
  );

  bool _started = false;
  bool _disposed = false;
  bool _hangingUp = false;

  Completer<void>? _enterRoomCompleter;
  Completer<void>? _endedCompleter;

  int? _viewId;
  String? _attachedUserId;

  /// State snapshots for UI.
  Stream<TCloudAvatarRealtimeState> get states => _stateController.stream;

  TCloudAvatarRealtimeState get currentState => _state;

  /// The underlying control-plane client (advanced use).
  TCloudAvatarClient get avatarClient => _avatar;

  /// The TRTC engine used by this call.
  TRTCCloud? get trtc => _trtc;

  TCloudAvatarJoinInfo? get joinInfo => _joinInfo;

  /// Creates the task, joins the avatar room and publishes the microphone.
  ///
  /// Completes when the room has been entered. Throws on task/room failure.
  Future<TCloudAvatarJoinInfo> start() async {
    if (_disposed) throw StateError('TCloudAvatarRealtimeClient is disposed');
    if (_started) throw StateError('start() has already been called');
    _started = true;

    _emit(_state.copyWith(taskState: TCloudAvatarTaskState.creating));

    _avatarStateSub = _avatar.states.listen(_onTaskState);
    _avatarErrorSub = _avatar.errors.listen((error) {
      if (_disposed) return;
      debugPrint(
        '[TCloudAvatar] error ${error.code.name}: ${error.message}'
        '${error.detail == null ? '' : ' detail=${error.detail}'}',
      );
      _emit(_state.copyWith(lastError: error));
    });
    if (options.enableLog) {
      _avatarLogSub = _avatar.logs.listen((line) {
        debugPrint('[TCloudAvatar] $line');
      });
    }
    _endedCompleter = Completer<void>();

    try {
      _trtc ??= await TRTCCloud.sharedInstance();
      _trtc!.registerListener(_listener);

      await _avatar.start();
      final join = await _avatar.joinInfo
          .timeout(const Duration(seconds: 90));
      _joinInfo = join;

      _emit(_state.copyWith(
        taskState: TCloudAvatarTaskState.active,
        roomState: TCloudAvatarRoomState.connecting,
        joinInfo: join,
      ));

      _enterRoomCompleter = Completer<void>();
      _trtc!.enterRoom(
        TRTCParams(
          sdkAppId: int.parse(join.appId),
          userId: join.userId,
          roomId: 0,
          strRoomId: join.channelId,
          role: TRTCRoleType.anchor,
          userSig: join.token,
        ),
        TRTCAppScene.videoCall,
      );

      await _enterRoomCompleter!.future
          .timeout(const Duration(seconds: 20), onTimeout: () {});

      if (_autoStartLocalAudio) {
        _trtc!.startLocalAudio(_audioQuality);
      }
      await setSpeakerphone(true);
      return join;
    } catch (error) {
      _emit(_state.copyWith(
        taskState: TCloudAvatarTaskState.failed,
        roomState: TCloudAvatarRoomState.failed,
        lastError: error is TCloudAvatarError
            ? error
            : TCloudAvatarError(
                code: TCloudAvatarErrorCode.serviceUnavailable,
                message: error.toString(),
                retryable: true,
              ),
      ));
      rethrow;
    }
  }

  void _onTaskState(TCloudAvatarTaskState taskState) {
    if (_disposed) return;
    switch (taskState) {
      case TCloudAvatarTaskState.active:
        _emit(_state.copyWith(taskState: taskState));
        break;
      case TCloudAvatarTaskState.ended:
      case TCloudAvatarTaskState.failed:
        final ended = _endedCompleter;
        if (ended != null && !ended.isCompleted) ended.complete();
        if (!_hangingUp) {
          _detachView();
          _trtc?.exitRoom();
        }
        _emit(_state.copyWith(
          taskState: taskState,
          roomState: TCloudAvatarRoomState.idle,
          hasVideo: false,
          clearAvatarUserId: true,
        ));
        break;
      default:
        _emit(_state.copyWith(taskState: taskState));
        break;
    }
  }

  void _onEnterRoom(int result) {
    if (_disposed) return;
    final completer = _enterRoomCompleter;
    if (result > 0) {
      if (completer != null && !completer.isCompleted) completer.complete();
      _emit(_state.copyWith(
        roomState: TCloudAvatarRoomState.connected,
        connectedAt: DateTime.now(),
      ));
    } else {
      final error = TCloudAvatarError(
        code: TCloudAvatarErrorCode.invalidRequest,
        message: 'Failed to enter room (code: $result)',
        retryable: true,
      );
      if (completer != null && !completer.isCompleted) {
        completer.completeError(error);
      }
      _emit(_state.copyWith(
        roomState: TCloudAvatarRoomState.failed,
        lastError: error,
      ));
    }
  }

  void _onExitRoom(int reason) {
    if (_disposed) return;
    _detachView();
    _emit(_state.copyWith(
      roomState: TCloudAvatarRoomState.idle,
      hasVideo: false,
      clearAvatarUserId: true,
    ));
  }

  void _onRemoteUserEnterRoom(String userId) {
    if (_disposed) return;
    if (userId == _joinInfo?.userId) return;
    _emit(_state.copyWith(avatarUserId: userId));
  }

  void _onRemoteUserLeaveRoom(String userId, int reason) {
    if (_disposed) return;
    if (userId != _state.avatarUserId) return;
    _detachView();
    _emit(_state.copyWith(
      hasVideo: false,
      clearAvatarUserId: true,
    ));
  }

  void _onUserVideoAvailable(String userId, bool available) {
    if (_disposed) return;
    if (available) {
      _emit(_state.copyWith(avatarUserId: userId, hasVideo: true));
      _tryAttachView();
    } else if (userId == _state.avatarUserId) {
      _emit(_state.copyWith(hasVideo: false));
    }
  }

  void _emit(TCloudAvatarRealtimeState next) {
    _state = next;
    if (!_stateController.isClosed) _stateController.add(next);
  }

  /// Binds a [TRTCCloudVideoView] view id to this call.
  void bindVideoView(int viewId) {
    _viewId = viewId;
    _tryAttachView();
  }

  /// Unbinds the current render view.
  void unbindVideoView() {
    _detachView();
    _viewId = null;
  }

  void _tryAttachView() {
    final userId = _state.avatarUserId;
    final viewId = _viewId;
    if (!_state.hasVideo || userId == null || viewId == null) return;
    if (_attachedUserId == userId) return;

    if (_attachedUserId != null) {
      _trtc?.stopRemoteView(_attachedUserId!, TRTCVideoStreamType.big);
    }
    _trtc?.startRemoteView(userId, TRTCVideoStreamType.big, viewId);
    _attachedUserId = userId;
  }

  void _detachView() {
    final attached = _attachedUserId;
    if (attached != null) {
      _trtc?.stopRemoteView(attached, TRTCVideoStreamType.big);
      _attachedUserId = null;
    }
  }

  Future<void> muteLocalAudio(bool mute) async {
    _trtc?.muteLocalAudio(mute);
    _emit(_state.copyWith(isMuted: mute));
  }

  Future<void> setSpeakerphone(bool on) async {
    _trtc ??= await TRTCCloud.sharedInstance();
    final deviceManager = _trtc!.getDeviceManager();
    deviceManager.setAudioRoute(
      on ? TXAudioRoute.speakerPhone : TXAudioRoute.earpiece,
    );
    _emit(_state.copyWith(isSpeakerphone: on));
  }

  Future<TCloudAvatarUpdateResult> speak(String text) =>
      _avatar.speak(text);

  Future<TCloudAvatarUpdateResult> sendText(String text) =>
      _avatar.sendText(text);

  Future<TCloudAvatarUpdateResult> action(String prompt) =>
      _avatar.action(prompt);

  Future<TCloudAvatarUpdateResult> interrupt() => _avatar.interrupt();

  /// Ends the call: leaves the room and stops the avatar task (billing).
  Future<void> hangup() async {
    if (_disposed || _hangingUp) return;
    _hangingUp = true;
    _emit(_state.copyWith(taskState: TCloudAvatarTaskState.ending));

    _detachView();
    try {
      _trtc?.exitRoom();
    } catch (_) {
      // Best effort.
    }
    try {
      await _avatar.stop();
    } catch (_) {
      // Best effort.
    }
    try {
      await _avatar.waitForEnded(
        timeout: _joinInfo == null
            ? const Duration(seconds: 2)
            : const Duration(seconds: 8),
      );
    } catch (_) {
      // Best effort.
    }

    _emit(_state.copyWith(
      taskState: TCloudAvatarTaskState.ended,
      roomState: TCloudAvatarRoomState.idle,
      hasVideo: false,
      clearAvatarUserId: true,
    ));
  }

  /// Releases all resources. Stops the task if it is still running.
  Future<void> dispose() async {
    if (_disposed) return;

    if (!_hangingUp && !_state.taskState.isTerminal) {
      try {
        await hangup();
      } catch (_) {
        // Best effort.
      }
    }

    _disposed = true;
    _detachView();
    await _avatarStateSub?.cancel();
    await _avatarErrorSub?.cancel();
    await _avatarLogSub?.cancel();
    _avatarStateSub = null;
    _avatarErrorSub = null;
    _avatarLogSub = null;

    try {
      await _avatar.dispose();
    } catch (_) {
      // Best effort.
    }

    await _stateController.close();
  }
}
