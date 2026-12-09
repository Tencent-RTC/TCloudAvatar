import 'dart:async';

import 'package:flutter/material.dart';
import 'package:tcloud_avatar/tcloud_avatar.dart';
import 'package:tencent_rtc_sdk/trtc_cloud.dart';
import 'package:tencent_rtc_sdk/trtc_cloud_def.dart';
import 'package:tencent_rtc_sdk/trtc_cloud_listener.dart';
import 'package:tencent_rtc_sdk/trtc_cloud_video_view.dart';
import 'package:tencent_rtc_sdk/tx_device_manager.dart';

import 'demo_config.dart';

/// 1V1 数字人视频通话 —— **控制面（control plane）接入**。
///
/// 页面版式对齐 Tencent RTC Flutter demo 里的 1V1 通话页（`TCloudAvatarCallPage`）：
/// 全屏封面 + 顶部标题/状态/网络质量 + 底部四个圆形按钮 + 错误/结束全屏遮罩。
///
/// 接入方式与 `LivePage`（一站式 `TCloudAvatarRealtimeClient`）的区别在于：
/// SDK 只负责「建任务 + 下发 JoinInfo」，进房、订阅远端画面、上行麦克风与音频路由
/// 全部由业务层自己用 `tencent_rtc_sdk` 完成。
class ControlPlaneCallPage extends StatefulWidget {
  const ControlPlaneCallPage({super.key, required this.config, this.title});

  final AvatarLaunchConfig config;
  final String? title;

  @override
  State<ControlPlaneCallPage> createState() => _ControlPlaneCallPageState();
}

class _ControlPlaneCallPageState extends State<ControlPlaneCallPage> {
  static const Duration _joinTimeout = Duration(seconds: 90);
  static const Color _accent = Color(0xFF4C6EF5);

  TCloudAvatarClient? _avatar;
  TRTCCloud? _trtc;
  TRTCCloudListener? _listener;
  final List<StreamSubscription<Object?>> _subs = <StreamSubscription<Object?>>[];

  TCloudAvatarTaskState _taskState = TCloudAvatarTaskState.idle;
  TCloudAvatarJoinInfo? _joinInfo;
  Object? _error;

  /// 业务层自己维护的房间状态（控制面不提供）
  bool _inRoom = false;
  bool _reconnecting = false;
  bool _hasVideo = false;

  bool _micMuted = false;
  bool _speakerOn = true;
  bool _hangingUp = false;
  bool _popped = false;

  DateTime? _connectedAt;
  int? _rtt;
  int? _downLoss;
  Timer? _ticker;

  int? _remoteViewId;
  String? _remoteUserId;
  String? _attachedUserId;

  @override
  void initState() {
    super.initState();
    _ticker = Timer.periodic(const Duration(seconds: 1), (_) {
      if (mounted && _connectedAt != null) setState(() {});
    });
    unawaited(_start());
  }

  @override
  void dispose() {
    _ticker?.cancel();
    for (final StreamSubscription<Object?> sub in _subs) {
      sub.cancel();
    }
    _subs.clear();
    final TCloudAvatarClient? avatar = _avatar;
    if (avatar != null) unawaited(avatar.dispose());
    super.dispose();
  }

  // ---------------------------------------------------------------- 启动

  Future<void> _start() async {
    try {
      // 1) 控制面：创建数字人任务
      final TCloudAvatarClient avatar =
          TCloudAvatarClient.createAvatarClient(widget.config.toOptions());
      _avatar = avatar;
      _subs.add(avatar.states.listen(_onTaskState));
      _subs.add(avatar.errors.listen(_onAvatarError));

      await avatar.start();

      // 2) 等任务 ACTIVE，拿进房凭证
      final TCloudAvatarJoinInfo join =
          await avatar.joinInfo.timeout(_joinTimeout);
      if (!mounted) return;
      setState(() => _joinInfo = join);

      // 3) 自己用 TRTC 进房
      await _enterRoom(join);
    } catch (error) {
      if (!mounted) return;
      setState(() => _error = error);
    }
  }

  Future<void> _enterRoom(TCloudAvatarJoinInfo join) async {
    final int? sdkAppId = int.tryParse(join.appId);
    if (sdkAppId == null || join.channelId.isEmpty || join.token.isEmpty) {
      setState(() => _error = StateError('joinInfo 不完整：$join'));
      return;
    }

    final TRTCCloud trtc = await TRTCCloud.sharedInstance();
    if (!mounted) return;
    _trtc = trtc;

    _listener = TRTCCloudListener(
      onEnterRoom: (int result) {
        if (result < 0) {
          if (mounted) setState(() => _error = StateError('进房失败，错误码 $result'));
          return;
        }
        // 进房成功后再开麦，避免未入房就采集
        trtc.startLocalAudio(TRTCAudioQuality.speech);
        trtc.getDeviceManager().setAudioRoute(
              _speakerOn ? TXAudioRoute.speakerPhone : TXAudioRoute.earpiece,
            );
        if (!mounted) return;
        setState(() {
          _inRoom = true;
          _reconnecting = false;
          _connectedAt ??= DateTime.now();
        });
      },
      onExitRoom: (int reason) {
        if (!mounted) return;
        setState(() {
          _inRoom = false;
          _connectedAt = null;
        });
      },
      onTryToReconnect: () {
        if (mounted) setState(() => _reconnecting = true);
      },
      onConnectionRecovery: () {
        if (mounted) setState(() => _reconnecting = false);
      },
      onConnectionLost: () {
        if (mounted) setState(() => _reconnecting = true);
      },
      onUserVideoAvailable: (String userId, bool available) {
        if (available) {
          _remoteUserId = userId;
        } else if (_remoteUserId == userId) {
          _remoteUserId = null;
          if (mounted) setState(() => _hasVideo = false);
        }
        if (!available && _attachedUserId == userId) {
          trtc.stopRemoteView(userId, TRTCVideoStreamType.big);
          _attachedUserId = null;
        }
        _tryAttachRemote();
      },
      onRemoteUserLeaveRoom: (String userId, int reason) {
        if (_attachedUserId == userId) {
          trtc.stopRemoteView(userId, TRTCVideoStreamType.big);
          _attachedUserId = null;
        }
        _remoteUserId = null;
        if (mounted) setState(() => _hasVideo = false);
      },
      onStatistics: (TRTCStatistics statistics) {
        if (!mounted) return;
        if (statistics.rtt == _rtt && statistics.downLoss == _downLoss) return;
        setState(() {
          _rtt = statistics.rtt;
          _downLoss = statistics.downLoss;
        });
      },
      onError: (int code, String message) {
        if (mounted) setState(() => _error = StateError('TRTC $code: $message'));
      },
    );

    trtc.registerListener(_listener!);
    // 数字人房间用字符串房间号，roomId 必须为 0
    trtc.enterRoom(
      TRTCParams(
        sdkAppId: sdkAppId,
        userId: join.userId,
        userSig: join.token,
        roomId: 0,
        strRoomId: join.channelId,
        role: TRTCRoleType.anchor,
      ),
      TRTCAppScene.videoCall,
    );
  }

  void _onTaskState(TCloudAvatarTaskState state) {
    if (!mounted) return;
    setState(() => _taskState = state);
  }

  void _onAvatarError(TCloudAvatarError error) {
    if (!mounted) return;
    setState(() => _error = error);
  }

  void _tryAttachRemote() {
    final TRTCCloud? trtc = _trtc;
    final int? viewId = _remoteViewId;
    final String? userId = _remoteUserId;
    if (trtc == null || viewId == null || userId == null) return;
    if (_attachedUserId == userId) return;
    trtc.startRemoteView(userId, TRTCVideoStreamType.big, viewId);
    _attachedUserId = userId;
    if (mounted) setState(() => _hasVideo = true);
  }

  // ---------------------------------------------------------------- 重试 / 结束

  Future<void> _retry() async {
    if (_hangingUp) return;
    await _teardown();
    if (!mounted) return;
    setState(() {
      _taskState = TCloudAvatarTaskState.idle;
      _joinInfo = null;
      _error = null;
      _hasVideo = false;
      _connectedAt = null;
      _rtt = null;
      _downLoss = null;
      _inRoom = false;
      _reconnecting = false;
      _micMuted = false;
    });
    await _start();
  }

  /// 释放房间与任务，可重复调用。
  Future<void> _teardown() async {
    final TRTCCloud? trtc = _trtc;
    if (trtc != null) {
      try {
        trtc.stopLocalAudio();
        trtc.exitRoom();
      } catch (_) {
        // Best effort.
      }
      final TRTCCloudListener? listener = _listener;
      if (listener != null) trtc.unRegisterListener(listener);
    }
    _listener = null;
    _attachedUserId = null;
    _remoteUserId = null;

    for (final StreamSubscription<Object?> sub in _subs) {
      await sub.cancel();
    }
    _subs.clear();

    final TCloudAvatarClient? avatar = _avatar;
    _avatar = null;
    if (avatar != null) {
      try {
        // 结束任务 = 停止计费
        await avatar.stop();
      } catch (_) {
        // 幂等，失败也只是可能多计费一小段
      }
      await avatar.dispose();
    }
  }

  Future<void> _confirmHangup() async {
    if (_hangingUp || _popped) return;
    final bool? confirmed = await showDialog<bool>(
      context: context,
      builder: (BuildContext context) => AlertDialog(
        title: const Text('结束通话？'),
        content: const Text('将结束本次数字人会话并停止计费。'),
        actions: <Widget>[
          TextButton(
            onPressed: () => Navigator.of(context).pop(false),
            child: const Text('取消'),
          ),
          TextButton(
            onPressed: () => Navigator.of(context).pop(true),
            child: const Text('结束'),
          ),
        ],
      ),
    );
    if (confirmed == true) await _hangup();
  }

  Future<void> _hangup() async {
    if (_hangingUp) return;
    _hangingUp = true;
    _ticker?.cancel();
    await _teardown();
    if (mounted) _close();
  }

  void _close() {
    if (_popped || !mounted) return;
    _popped = true;
    Navigator.of(context).pop<Duration>(_duration);
  }

  void _handleBack() {
    if (_popped) return;
    if (_taskState.isTerminal || _error != null) {
      _close();
      return;
    }
    unawaited(_confirmHangup());
  }

  // ---------------------------------------------------------------- 展示

  Duration get _duration {
    final DateTime? start = _connectedAt;
    if (start == null) return Duration.zero;
    return DateTime.now().difference(start);
  }

  String get _statusText {
    if (_error != null) return '通话失败';
    switch (_taskState) {
      case TCloudAvatarTaskState.idle:
      case TCloudAvatarTaskState.creating:
      case TCloudAvatarTaskState.initializing:
        return '数字人准备中…';
      case TCloudAvatarTaskState.active:
        if (!_inRoom) return '正在连接…';
        if (_reconnecting) return '网络重连中…';
        return '通话中';
      case TCloudAvatarTaskState.ending:
        return '挂断中…';
      case TCloudAvatarTaskState.ended:
        return '通话已结束';
      case TCloudAvatarTaskState.failed:
        return '通话失败';
    }
  }

  String _formatDuration(Duration duration) {
    final String minutes =
        duration.inMinutes.remainder(60).toString().padLeft(2, '0');
    final String seconds =
        duration.inSeconds.remainder(60).toString().padLeft(2, '0');
    final int hours = duration.inHours;
    return hours > 0 ? '$hours:$minutes:$seconds' : '$minutes:$seconds';
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: Colors.black,
      body: PopScope<Object?>(
        canPop: false,
        onPopInvokedWithResult: (bool didPop, Object? result) {
          if (!didPop) _handleBack();
        },
        child: Stack(
          fit: StackFit.expand,
          children: <Widget>[
            // 远端数字人画面：TRTCCloudVideoView + 自己 startRemoteView
            TRTCCloudVideoView(
              onViewCreated: (int viewId) {
                _remoteViewId = viewId;
                _tryAttachRemote();
              },
            ),
            if (!_hasVideo) _buildCover(),
            _buildTopBar(),
            if (_joinInfo != null || _avatar != null) _buildBottomBar(),
            if (_error != null &&
                _taskState != TCloudAvatarTaskState.ended &&
                _taskState != TCloudAvatarTaskState.ending)
              _buildErrorOverlay(),
            if (_taskState == TCloudAvatarTaskState.ended)
              _buildEndedOverlay(),
          ],
        ),
      ),
    );
  }

  /// 视频就绪前盖在画面上的封面：形象图 + loading + 状态。
  Widget _buildCover() {
    final String imageUrl = widget.config.imageUrl;
    final Widget background = imageUrl.isNotEmpty
        ? Image.network(
            imageUrl,
            fit: BoxFit.cover,
            errorBuilder: (_, __, ___) => _gradientBackground(),
          )
        : _gradientBackground();

    return Stack(
      fit: StackFit.expand,
      children: <Widget>[
        background,
        ColoredBox(color: Colors.black.withValues(alpha: 0.42)),
        Center(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: <Widget>[
              if (_error == null)
                const CircularProgressIndicator(color: _accent),
              const SizedBox(height: 18),
              Text(
                _statusText,
                style: const TextStyle(color: Colors.white70, fontSize: 14),
              ),
            ],
          ),
        ),
      ],
    );
  }

  Widget _gradientBackground() {
    return const DecoratedBox(
      decoration: BoxDecoration(
        gradient: LinearGradient(
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
          colors: <Color>[_accent, Colors.black],
        ),
      ),
      child: Center(
        child: Icon(Icons.person, size: 96, color: Colors.white24),
      ),
    );
  }

  Widget _buildTopBar() {
    final Duration duration = _duration;
    final String status = duration > Duration.zero
        ? '$_statusText · ${_formatDuration(duration)}'
        : _statusText;
    return Positioned(
      top: 0,
      left: 0,
      right: 0,
      child: Container(
        padding: const EdgeInsets.fromLTRB(4, 8, 12, 24),
        decoration: BoxDecoration(
          gradient: LinearGradient(
            begin: Alignment.topCenter,
            end: Alignment.bottomCenter,
            colors: <Color>[
              Colors.black.withValues(alpha: 0.75),
              Colors.transparent,
            ],
          ),
        ),
        child: SafeArea(
          bottom: false,
          child: Row(
            children: <Widget>[
              IconButton(
                onPressed: _handleBack,
                icon: const Icon(Icons.arrow_back_ios_new,
                    color: Colors.white, size: 20),
              ),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    Text(
                      widget.title ?? '甜甜 Tina',
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: const TextStyle(
                        color: Colors.white,
                        fontSize: 18,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    const SizedBox(height: 2),
                    Text(
                      status,
                      style: const TextStyle(color: Colors.white70, fontSize: 12),
                    ),
                  ],
                ),
              ),
              if (_inRoom) ...<Widget>[
                if (_rtt != null) _qualityChip('RTT ${_rtt}ms'),
                if (_downLoss != null) _qualityChip('↓$_downLoss%'),
              ],
            ],
          ),
        ),
      ),
    );
  }

  Widget _qualityChip(String text) {
    return Container(
      margin: const EdgeInsets.only(left: 6),
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
      decoration: BoxDecoration(
        color: Colors.white.withValues(alpha: 0.12),
        borderRadius: BorderRadius.circular(10),
      ),
      child: Text(
        text,
        style: const TextStyle(color: Colors.white70, fontSize: 10),
      ),
    );
  }

  Widget _buildBottomBar() {
    final bool connected = _taskState == TCloudAvatarTaskState.active;
    return Positioned(
      left: 0,
      right: 0,
      bottom: 0,
      child: Container(
        padding: const EdgeInsets.fromLTRB(16, 32, 16, 24),
        decoration: BoxDecoration(
          gradient: LinearGradient(
            begin: Alignment.bottomCenter,
            end: Alignment.topCenter,
            colors: <Color>[
              Colors.black.withValues(alpha: 0.8),
              Colors.transparent,
            ],
          ),
        ),
        child: SafeArea(
          top: false,
          child: Row(
            mainAxisAlignment: MainAxisAlignment.spaceEvenly,
            children: <Widget>[
              _actionButton(
                icon: _micMuted ? Icons.mic_off : Icons.mic,
                label: _micMuted ? '取消静音' : '静音',
                enabled: connected,
                onTap: _toggleMute,
              ),
              _actionButton(
                icon: _speakerOn ? Icons.volume_up : Icons.hearing,
                label: _speakerOn ? '扬声器' : '听筒',
                enabled: connected,
                onTap: _toggleSpeaker,
              ),
              _actionButton(
                icon: Icons.pan_tool,
                label: '打断',
                enabled: connected,
                onTap: _interrupt,
              ),
              _actionButton(
                icon: Icons.call_end,
                label: '挂断',
                enabled: true,
                danger: true,
                onTap: _confirmHangup,
              ),
            ],
          ),
        ),
      ),
    );
  }

  Future<void> _toggleMute() async {
    final bool next = !_micMuted;
    _trtc?.muteLocalAudio(next);
    setState(() => _micMuted = next);
  }

  Future<void> _toggleSpeaker() async {
    final bool next = !_speakerOn;
    _trtc
        ?.getDeviceManager()
        .setAudioRoute(next ? TXAudioRoute.speakerPhone : TXAudioRoute.earpiece);
    setState(() => _speakerOn = next);
  }

  Future<void> _interrupt() async {
    try {
      await _avatar?.interrupt();
    } catch (_) {
      // 任务可能还没就绪
    }
  }

  Widget _actionButton({
    required IconData icon,
    required String label,
    required Future<void> Function() onTap,
    bool enabled = true,
    bool danger = false,
  }) {
    final Color background = danger
        ? const Color(0xFFE5484D)
        : Colors.white.withValues(alpha: enabled ? 0.16 : 0.06);
    final Color foreground =
        enabled ? Colors.white : Colors.white.withValues(alpha: 0.35);
    return Column(
      mainAxisSize: MainAxisSize.min,
      children: <Widget>[
        Material(
          color: background,
          shape: const CircleBorder(),
          child: InkWell(
            customBorder: const CircleBorder(),
            onTap: enabled ? () => onTap() : null,
            child: SizedBox(
              width: 56,
              height: 56,
              child: Icon(icon, color: foreground, size: 26),
            ),
          ),
        ),
        const SizedBox(height: 8),
        Text(label, style: TextStyle(color: foreground, fontSize: 11)),
      ],
    );
  }

  Widget _buildErrorOverlay() {
    final Object? error = _error;
    final String message =
        error is TCloudAvatarError ? error.message : (error?.toString() ?? '通话失败');
    return Positioned.fill(
      child: ColoredBox(
        color: Colors.black.withValues(alpha: 0.82),
        child: Center(
          child: Padding(
            padding: const EdgeInsets.all(32),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: <Widget>[
                const Icon(Icons.error_outline, color: Colors.white70, size: 48),
                const SizedBox(height: 16),
                const Text(
                  '通话失败',
                  style: TextStyle(
                    color: Colors.white,
                    fontSize: 18,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                const SizedBox(height: 8),
                Text(
                  message,
                  textAlign: TextAlign.center,
                  style: const TextStyle(color: Colors.white60, fontSize: 12),
                ),
                const SizedBox(height: 24),
                FilledButton(
                  style: FilledButton.styleFrom(backgroundColor: _accent),
                  onPressed: _retry,
                  child: const Text('重试'),
                ),
                TextButton(
                  onPressed: _close,
                  child: const Text('关闭',
                      style: TextStyle(color: Colors.white70)),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }

  Widget _buildEndedOverlay() {
    return Positioned.fill(
      child: ColoredBox(
        color: Colors.black.withValues(alpha: 0.78),
        child: Center(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: <Widget>[
              const Icon(Icons.call_end, color: Colors.white70, size: 48),
              const SizedBox(height: 16),
              const Text(
                '通话已结束',
                style: TextStyle(
                  color: Colors.white,
                  fontSize: 18,
                  fontWeight: FontWeight.w600,
                ),
              ),
              const SizedBox(height: 24),
              FilledButton(
                style: FilledButton.styleFrom(backgroundColor: _accent),
                onPressed: _close,
                child: const Text('关闭'),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
