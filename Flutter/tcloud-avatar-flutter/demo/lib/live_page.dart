import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:tcloud_avatar/tcloud_avatar.dart';

import 'demo_config.dart';
import 'local_camera_preview.dart';

/// 数字人页：进页面即创建会话，返回即结束并停止计费。
class LivePage extends StatefulWidget {
  const LivePage({super.key, required this.config});

  final AvatarLaunchConfig config;

  @override
  State<LivePage> createState() => _LivePageState();
}

class _LivePageState extends State<LivePage> {
  late final TCloudAvatarRealtimeClient _client;
  final List<StreamSubscription<Object?>> _subs = <StreamSubscription<Object?>>[];
  final List<String> _logs = <String>[];
  final ScrollController _logScroll = ScrollController();

  TCloudAvatarTaskState _state = TCloudAvatarTaskState.idle;
  TCloudAvatarRoomState _roomState = TCloudAvatarRoomState.idle;
  String _endReason = '';
  String? _error;
  bool _micMuted = false;
  bool _cameraOn = false;
  bool _exiting = false;

  /// 1.4.1 的 states 是持续快照（含 rtt/丢包），错误会一直挂在快照里，
  /// 这两个字段只用来做「同一条错误只记一次」的去重。
  TCloudAvatarError? _lastError;
  String? _lastTrtcError;

  /// 已直播时长（active 之后开始计时）。
  Duration _elapsed = Duration.zero;
  Timer? _timer;

  /// 上一次播报的文本，重新打开对话框时带出来，方便连续试几条。
  /// 为空时按模型给一个默认示例（两者的语义不同，见 [_speak]）。
  String? _lastSpeakText;

  @override
  void initState() {
    super.initState();
    // create 只是装配 Dart 对象；原生会话在 start() 里才真正创建
    _client = TCloudAvatarRealtime.createRealtimeClient(widget.config.toOptions());

    // ⚠️ 监听必须先于 start()，否则漏掉最早的状态与错误
    _subs.add(_client.states.listen(_onState));
    // 控制面错误（比 state.lastError 更早，且带服务端 detail）
    _subs.add(_client.avatarClient.errors.listen(_onError));
    // 1.4.1 的日志走控制面 client，需要在 options 里开 enableLog
    _subs.add(_client.avatarClient.logs.listen(_log));

    WidgetsBinding.instance.addPostFrameCallback((_) => _bootstrap());
  }

  @override
  void dispose() {
    _timer?.cancel();
    for (final StreamSubscription<Object?> sub in _subs) {
      sub.cancel();
    }
    _logScroll.dispose();
    // 兜底：正常返回走 _exit()，这里防热重载/异常路径漏掉释放
    _client.dispose();
    super.dispose();
  }

  Future<void> _bootstrap() async {
    try {
      // 1.4.1 的 start() 自带时序：创建任务 → 等形象就绪 → 进房 → 开麦，
      // 全部走完后返回 joinInfo，不需要再等 view 容器（TRTCCloudVideoView 自己绑）
      final TCloudAvatarJoinInfo join = await _client.start();
      _log('start() 返回 joinInfo: channel=${join.channelId} userId=${join.userId}');
    } catch (error) {
      _log('START FAILED: $error');
      if (mounted) setState(() => _error = '$error');
    }
  }

  void _onState(TCloudAvatarRealtimeState state) {
    if (!mounted) return;
    final TCloudAvatarTaskState taskState = state.taskState;
    final TCloudAvatarRoomState roomState = state.roomState;
    // states 每 2 秒左右会因为 rtt/丢包统计推一次，只有「跳变」才值得写日志/重开计时
    final bool taskChanged = taskState != _state;
    final bool roomChanged = roomState != _roomState;

    final TCloudAvatarError? error = state.lastError;
    // TCloudAvatarError 没重写 ==，快照里保留的是同一实例，用引用比较即可去重
    final bool isNewError = error != null && !identical(error, _lastError);
    _lastError = error;

    setState(() {
      _state = taskState;
      _roomState = roomState;
      _micMuted = state.isMuted;
      if (error != null) _endReason = error.code.name;
      if (taskState == TCloudAvatarTaskState.active) _error = null;
    });

    if (taskChanged || roomChanged) {
      _log('状态 -> ${taskState.name}'
          '${roomState == TCloudAvatarRoomState.idle ? '' : ' / 房间 ${roomState.name}'}');
    }

    if (isNewError) {
      final String detail = error.detail ?? '';
      _log('STATE ERROR ${error.code.name}: ${error.message}'
          '${detail.isEmpty ? '' : ' | $detail'}');
      if (mounted) setState(() => _error = '${error.code.name}: ${error.message}');
    }

    final String? trtcError = state.lastTrtcError;
    if (trtcError != null && trtcError.isNotEmpty && trtcError != _lastTrtcError) {
      _lastTrtcError = trtcError;
      _log('TRTC ERROR $trtcError');
    }

    if (taskChanged && taskState == TCloudAvatarTaskState.active) {
      _log('joinInfo: ${state.joinInfo}');
      _startTimer();
    }
    if (taskChanged && taskState.isTerminal) {
      _timer?.cancel();
    }
  }

  void _onError(TCloudAvatarError error) {
    // detail 里是服务端原文（例如 MissingParameter 的具体字段），排障必须看它
    final String detail = error.detail ?? '';
    final String line = detail.isEmpty
        ? '${error.code.name}: ${error.message}'
        : '${error.code.name}: ${error.message} | $detail';
    _log('ERROR $line');
    if (mounted) setState(() => _error = line);
  }

  void _startTimer() {
    _timer?.cancel();
    setState(() => _elapsed = Duration.zero);
    _timer = Timer.periodic(const Duration(seconds: 1), (Timer timer) {
      if (!mounted) return;
      setState(() => _elapsed += const Duration(seconds: 1));
    });
  }

  void _log(String message) {
    if (!mounted) return;
    setState(() {
      _logs.add(message);
      if (_logs.length > 300) _logs.removeAt(0);
    });
  }

  // ---------------------------------------------------------------- 交互

  void _snack(String message) {
    if (!mounted) return;
    ScaffoldMessenger.of(context)
      ..hideCurrentSnackBar()
      ..showSnackBar(SnackBar(content: Text(message)));
  }

  bool get _isLive => _state == TCloudAvatarTaskState.active;

  Future<void> _toggleMic() async {
    if (!_isLive) {
      _snack('还没开播（$_stateLabel），等「直播中」再操作');
      return;
    }
    final bool next = !_micMuted;
    try {
      // 1.4.1：setMicrophoneMuted → muteLocalAudio
      await _client.muteLocalAudio(next);
      if (!mounted) return;
      setState(() => _micMuted = next);
      _log(next ? '麦克风已静音' : '麦克风已恢复');
    } catch (error) {
      _log('MIC FAILED: $error');
      _snack('切换麦克风失败：$error');
    }
  }

  Future<void> _toggleCamera() async {
    if (!_isLive) {
      _snack('还没开播（$_stateLabel），等「直播中」再操作');
      return;
    }
    final bool next = !_cameraOn;
    // 1.4.1 移除了 setCameraEnabled：改由 LocalCameraPreview 按 enabled 自己
    // 调 TRTCCloud.startLocalPreview / stopLocalPreview（采集 + 预览 + 推流）
    setState(() => _cameraOn = next);
    _log(next ? '摄像头已开启（本地预览 + 推流）' : '摄像头已关闭');
  }

  /// 播报：弹一个输入框，两种模型的指令不同（qwen_omni → sendText，doubao → speak）。
  Future<void> _speak() async {
    if (!_isLive) {
      _snack('还没开播（$_stateLabel），等「直播中」再操作');
      return;
    }
    // ⚠️ 别在这里 new TextEditingController 再 dispose：showDialog 的 Future 在 pop
    //    那一刻就返回，但对话框还在放退场动画，TextField 仍会重建 —— 用已 dispose 的
    //    controller 会抛 "A TextEditingController was used after being disposed"。
    //    改成 initialValue + onChanged 收集输入，没有生命周期问题。
    final bool qwen = widget.config.ttsModel == TCloudAvatarTtsModel.qwenOmni;
    // doubao 的 speak 是「逐字朗读」；qwen 的 sendText 走 TextQuery，是「把这句当提问，由模型作答」
    String input = _lastSpeakText ?? (qwen ? '介绍一下你自己吧' : '你好，我是甜甜，很高兴见到你。');
    final String? text = await showDialog<String>(
      context: context,
      builder: (BuildContext context) => AlertDialog(
        title: const Text('让数字人播报'),
        content: TextFormField(
          initialValue: input,
          autofocus: true,
          maxLines: 3,
          minLines: 2,
          textInputAction: TextInputAction.done,
          onChanged: (String value) => input = value,
          onFieldSubmitted: (String value) =>
              Navigator.of(context).pop(value.trim()),
          decoration: InputDecoration(
            hintText: qwen ? '输入要问数字人的话' : '输入要播报的文本',
            helperText: qwen
                ? '当前是千问模型：这句会当作提问，由对话模型组织回答（TextQuery）'
                : '当前是豆包模型：逐字朗读这段文本，不经过对话模型（TextControl / voice）',
            helperMaxLines: 3,
          ),
        ),
        actions: <Widget>[
          TextButton(
            onPressed: () => Navigator.of(context).pop(),
            child: const Text('取消'),
          ),
          FilledButton(
            onPressed: () => Navigator.of(context).pop(input.trim()),
            child: const Text('播报'),
          ),
        ],
      ),
    );
    if (text == null || text.isEmpty) return;
    _lastSpeakText = text;

    try {
      final TCloudAvatarUpdateResult result =
          qwen ? await _client.sendText(text) : await _client.speak(text);
      _log('${qwen ? 'sendText' : 'speak'} -> ${result.name}');
      // 指令只有「已受理」语义，真实效果走画面/声音；这里只提示明显的失败态
      switch (result) {
        case TCloudAvatarUpdateResult.accepted:
          break;
        case TCloudAvatarUpdateResult.notReady:
          _snack('任务还没就绪，稍等一下再试');
        case TCloudAvatarUpdateResult.rejected:
          _snack('指令被拒绝：当前模型不支持，或文本为空');
        case TCloudAvatarUpdateResult.released:
          _snack('任务已结束，无法播报');
      }
    } catch (error) {
      _log('SPEAK FAILED: $error');
      _snack('播报失败：$error');
    }
  }

  // ---------------------------------------------------------------- 退出

  Future<void> _confirmExit() async {
    if (_exiting) return;
    final bool running = _state != TCloudAvatarTaskState.idle &&
        _state != TCloudAvatarTaskState.ended &&
        _state != TCloudAvatarTaskState.failed;
    if (running) {
      final bool? ok = await showDialog<bool>(
        context: context,
        builder: (BuildContext context) => AlertDialog(
          title: const Text('结束数字人？'),
          content: const Text('返回首页会结束当前会话并停止计费。'),
          actions: <Widget>[
            TextButton(
              onPressed: () => Navigator.of(context).pop(false),
              child: const Text('继续观看'),
            ),
            FilledButton(
              onPressed: () => Navigator.of(context).pop(true),
              style: FilledButton.styleFrom(backgroundColor: const Color(0xFFDC2626)),
              child: const Text('结束并返回'),
            ),
          ],
        ),
      );
      if (ok != true) return;
    }
    await _exit();
  }

  Future<void> _exit() async {
    if (_exiting) return;
    setState(() => _exiting = true);
    _timer?.cancel();
    try {
      // hangup 会退出房间并结束任务（停止计费）；dispose 释放监听与流
      await _client.hangup();
    } catch (_) {
      // hangup 幂等，失败也只是可能多计费一小段
    }
    await _client.dispose();
    if (!mounted) return;
    Navigator.of(context).pop();
  }

  // ---------------------------------------------------------------- 展示映射

  String get _stateLabel {
    switch (_state) {
      case TCloudAvatarTaskState.idle:
        return '待启动';
      case TCloudAvatarTaskState.creating:
        return '创建任务中';
      case TCloudAvatarTaskState.initializing:
        return '形象准备中';
      case TCloudAvatarTaskState.active:
        return '直播中';
      case TCloudAvatarTaskState.ending:
        return '结束中';
      case TCloudAvatarTaskState.ended:
        return '已结束';
      case TCloudAvatarTaskState.failed:
        return '启动失败';
    }
  }

  /// 房间层状态：已开播但还没进房时画面是黑的，得让用户知道在连什么。
  String get _roomLabel {
    switch (_roomState) {
      case TCloudAvatarRoomState.connecting:
        return '进房中';
      case TCloudAvatarRoomState.reconnecting:
        return '重连中';
      case TCloudAvatarRoomState.disconnected:
        return '已断开';
      case TCloudAvatarRoomState.failed:
        return '房间失败';
      case TCloudAvatarRoomState.idle:
      case TCloudAvatarRoomState.connected:
        return '';
    }
  }

  Color get _stateColor {
    switch (_state) {
      case TCloudAvatarTaskState.active:
        return const Color(0xFF34D399);
      case TCloudAvatarTaskState.failed:
        return const Color(0xFFF87171);
      case TCloudAvatarTaskState.ended:
        return const Color(0xFF9CA3AF);
      default:
        return const Color(0xFFFBBF24);
    }
  }

  String get _elapsedText {
    final String mm = _elapsed.inMinutes.toString().padLeft(2, '0');
    final String ss = (_elapsed.inSeconds % 60).toString().padLeft(2, '0');
    return '$mm:$ss';
  }

  // ---------------------------------------------------------------- UI

  @override
  Widget build(BuildContext context) {
    final double topPadding = MediaQuery.of(context).padding.top;
    final bool waiting = !_isLive;

    return Scaffold(
      backgroundColor: Colors.black,
      body: PopScope(
        canPop: _exiting,
        onPopInvokedWithResult: (bool didPop, Object? result) {
          if (!didPop) _confirmExit();
        },
        child: Stack(
          fit: StackFit.expand,
          children: <Widget>[
            // 远端数字人画面（1.4.1：由 TRTCCloudVideoView 承载，自动发现对端）
            TCloudAvatarRealtimeView(client: _client),

            // 等待遮罩：不开播时是纯黑的，得告诉用户在等什么
            if (waiting && _error == null)
              IgnorePointer(child: _buildWaitingOverlay()),

            // 顶部渐变 + 返回 / 状态 / 日志
            Positioned(left: 0, right: 0, top: 0, child: _buildTopBar()),

            // 本地摄像头预览：**固定尺寸常驻**（0 尺寸会被 PlatformView 按 1×1 创建）
            Positioned(
              right: 16,
              top: topPadding + 76,
              width: 132,
              height: 176,
              child: _buildCameraCard(),
            ),

            if (_error != null)
              Positioned(
                left: 16,
                right: 16,
                top: topPadding + 76,
                child: _buildErrorCard(_error!),
              ),

            // 底部控制面板
            Positioned(left: 0, right: 0, bottom: 0, child: _buildBottomPanel()),
          ],
        ),
      ),
    );
  }

  Widget _buildTopBar() {
    return Container(
      decoration: const BoxDecoration(
        gradient: LinearGradient(
          begin: Alignment.topCenter,
          end: Alignment.bottomCenter,
          colors: <Color>[Color(0xD9000000), Color(0x00000000)],
        ),
      ),
      child: SafeArea(
        bottom: false,
        child: Padding(
          padding: const EdgeInsets.fromLTRB(12, 8, 12, 20),
          child: Row(
            children: <Widget>[
              _GlassIconButton(
                icon: Icons.arrow_back_ios_new,
                onTap: _confirmExit,
                tooltip: '返回首页',
              ),
              const SizedBox(width: 10),
              Expanded(
                child: Align(
                  alignment: Alignment.centerLeft,
                  child: _buildStatusPill(),
                ),
              ),
              const SizedBox(width: 10),
              _GlassIconButton(
                icon: Icons.receipt_long_outlined,
                onTap: _showLogs,
                tooltip: '日志',
                badge: _logs.length,
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildStatusPill() {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
      decoration: BoxDecoration(
        color: Colors.black.withValues(alpha: 0.45),
        borderRadius: BorderRadius.circular(20),
        border: Border.all(color: Colors.white.withValues(alpha: 0.14)),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: <Widget>[
          Container(
            width: 7,
            height: 7,
            decoration: BoxDecoration(color: _stateColor, shape: BoxShape.circle),
          ),
          const SizedBox(width: 8),
          Flexible(
            child: Text(
              _stateLabel,
              overflow: TextOverflow.ellipsis,
              style: const TextStyle(
                color: Colors.white,
                fontSize: 12,
                fontWeight: FontWeight.w500,
              ),
            ),
          ),
          if (_roomLabel.isNotEmpty) ...<Widget>[
            const SizedBox(width: 6),
            Text(
              _roomLabel,
              style: const TextStyle(color: Colors.white54, fontSize: 11),
            ),
          ],
          if (_endReason.isNotEmpty) ...<Widget>[
            const SizedBox(width: 6),
            Text(
              _endReason,
              style: const TextStyle(color: Colors.white54, fontSize: 11),
            ),
          ],
          if (_isLive) ...<Widget>[
            const SizedBox(width: 8),
            Container(width: 1, height: 10, color: Colors.white24),
            const SizedBox(width: 8),
            Text(
              _elapsedText,
              style: const TextStyle(
                color: Colors.white70,
                fontSize: 12,
                fontFeatures: <FontFeature>[FontFeature.tabularFigures()],
              ),
            ),
          ],
        ],
      ),
    );
  }

  Widget _buildCameraCard() {
    return GestureDetector(
      onTap: _cameraOn ? _toggleCamera : null,
      child: Container(
        decoration: BoxDecoration(
          borderRadius: BorderRadius.circular(14),
          border: Border.all(color: Colors.white.withValues(alpha: 0.18)),
          boxShadow: <BoxShadow>[
            BoxShadow(
              color: Colors.black.withValues(alpha: 0.35),
              blurRadius: 16,
              offset: const Offset(0, 6),
            ),
          ],
        ),
        clipBehavior: Clip.antiAlias,
        child: Stack(
          fit: StackFit.expand,
          children: <Widget>[
            // 本地摄像头预览（1.4.1 SDK 不再提供，改由 LocalCameraPreview 自建）
            LocalCameraPreview(enabled: _cameraOn),
            if (!_cameraOn)
              Container(
                color: const Color(0xFF111114),
                alignment: Alignment.center,
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  children: <Widget>[
                    Icon(
                      Icons.videocam_off_outlined,
                      color: Colors.white.withValues(alpha: 0.35),
                      size: 22,
                    ),
                    const SizedBox(height: 6),
                    Text(
                      '摄像头已关',
                      style: TextStyle(
                        color: Colors.white.withValues(alpha: 0.45),
                        fontSize: 10,
                      ),
                    ),
                  ],
                ),
              ),
            if (_cameraOn)
              Positioned(
                left: 6,
                bottom: 6,
                child: Container(
                  padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 3),
                  decoration: BoxDecoration(
                    color: Colors.black.withValues(alpha: 0.55),
                    borderRadius: BorderRadius.circular(6),
                  ),
                  child: const Text(
                    '本地预览',
                    style: TextStyle(color: Colors.white70, fontSize: 9),
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }

  Widget _buildErrorCard(String message) {
    return Container(
      padding: const EdgeInsets.fromLTRB(12, 10, 6, 10),
      decoration: BoxDecoration(
        color: const Color(0xFF7F1D1D).withValues(alpha: 0.94),
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: const Color(0xFFFCA5A5).withValues(alpha: 0.3)),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          const Padding(
            padding: EdgeInsets.only(top: 1),
            child: Icon(Icons.error_outline, color: Colors.white, size: 16),
          ),
          const SizedBox(width: 8),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                const Text(
                  '出错了',
                  style: TextStyle(
                    color: Colors.white,
                    fontSize: 12,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                const SizedBox(height: 3),
                Text(
                  message,
                  maxLines: 4,
                  overflow: TextOverflow.ellipsis,
                  style: const TextStyle(color: Colors.white70, fontSize: 11, height: 1.4),
                ),
                const SizedBox(height: 6),
                Row(
                  children: <Widget>[
                    _MiniAction(
                      label: '复制',
                      onTap: () async {
                        await Clipboard.setData(ClipboardData(text: message));
                        _snack('错误信息已复制');
                      },
                    ),
                    const SizedBox(width: 8),
                    _MiniAction(label: '看日志', onTap: _showLogs),
                    const SizedBox(width: 8),
                    _MiniAction(label: '返回首页', onTap: _exit),
                  ],
                ),
              ],
            ),
          ),
          IconButton(
            onPressed: () => setState(() => _error = null),
            icon: const Icon(Icons.close, color: Colors.white70, size: 16),
            visualDensity: VisualDensity.compact,
            padding: EdgeInsets.zero,
            constraints: const BoxConstraints(minWidth: 28, minHeight: 28),
          ),
        ],
      ),
    );
  }

  Widget _buildWaitingOverlay() {
    return Container(
      color: Colors.black.withValues(alpha: 0.55),
      alignment: Alignment.center,
      child: Container(
        width: 260,
        padding: const EdgeInsets.fromLTRB(20, 22, 20, 18),
        decoration: BoxDecoration(
          color: const Color(0xFF17171C).withValues(alpha: 0.94),
          borderRadius: BorderRadius.circular(20),
          border: Border.all(color: Colors.white.withValues(alpha: 0.08)),
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: <Widget>[
            SizedBox(
              width: 34,
              height: 34,
              child: CircularProgressIndicator(
                strokeWidth: 2.4,
                valueColor: AlwaysStoppedAnimation<Color>(_stateColor),
              ),
            ),
            const SizedBox(height: 16),
            Text(
              _stateLabel,
              style: const TextStyle(
                color: Colors.white,
                fontSize: 15,
                fontWeight: FontWeight.w600,
              ),
            ),
            const SizedBox(height: 6),
            Text(
              _state == TCloudAvatarTaskState.idle
                  ? '正在建立会话…'
                  : '首次开播通常需要 10~30 秒',
              style: const TextStyle(color: Colors.white54, fontSize: 11),
            ),
            const SizedBox(height: 18),
            _buildSteps(),
          ],
        ),
      ),
    );
  }

  /// 三步进度：创建任务 → 生成形象 → 开播。state.code 越大表示越靠后。
  Widget _buildSteps() {
    const List<String> labels = <String>['创建任务', '生成形象', '开播'];
    int current;
    switch (_state) {
      case TCloudAvatarTaskState.creating:
        current = 0;
      case TCloudAvatarTaskState.initializing:
        current = 1;
      default:
        current = 2;
    }
    return Row(
      children: <Widget>[
        for (int i = 0; i < labels.length; i++) ...<Widget>[
          if (i > 0)
            Expanded(
              child: Container(
                height: 1.5,
                margin: const EdgeInsets.symmetric(horizontal: 4),
                color: i <= current
                    ? _stateColor.withValues(alpha: 0.7)
                    : Colors.white.withValues(alpha: 0.12),
              ),
            ),
          Column(
            children: <Widget>[
              Container(
                width: 16,
                height: 16,
                decoration: BoxDecoration(
                  shape: BoxShape.circle,
                  color: i <= current
                      ? _stateColor.withValues(alpha: 0.2)
                      : Colors.white.withValues(alpha: 0.06),
                  border: Border.all(
                    color: i <= current
                        ? _stateColor
                        : Colors.white.withValues(alpha: 0.2),
                    width: 1.5,
                  ),
                ),
                child: i < current
                    ? Icon(Icons.check, size: 9, color: _stateColor)
                    : null,
              ),
              const SizedBox(height: 6),
              Text(
                labels[i],
                style: TextStyle(
                  fontSize: 9,
                  color: i <= current ? Colors.white70 : Colors.white38,
                ),
              ),
            ],
          ),
        ],
      ],
    );
  }

  Widget _buildBottomPanel() {
    return Container(
      padding: const EdgeInsets.only(top: 28),
      decoration: const BoxDecoration(
        gradient: LinearGradient(
          begin: Alignment.topCenter,
          end: Alignment.bottomCenter,
          colors: <Color>[Color(0x00000000), Color(0xCC000000)],
        ),
      ),
      child: SafeArea(
        top: false,
        child: Container(
          margin: const EdgeInsets.fromLTRB(12, 0, 12, 12),
          padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 14),
          decoration: BoxDecoration(
            color: const Color(0xFF1A1A20).withValues(alpha: 0.86),
            borderRadius: BorderRadius.circular(22),
            border: Border.all(color: Colors.white.withValues(alpha: 0.08)),
          ),
          // ⚠️ 用 Expanded 均分而不是 spaceAround：窄屏（如 360dp）下
          //    5 个固定宽度的按钮会超出容器零点几个像素，Flutter 会画出溢出条。
          child: Row(
            children: <Widget>[
              Expanded(
                child: _ControlButton(
                  icon: _micMuted ? Icons.mic_off_rounded : Icons.mic_rounded,
                  label: _micMuted ? '开麦' : '静音',
                  enabled: _isLive,
                  active: _micMuted,
                  onTap: _toggleMic,
                ),
              ),
              Expanded(
                child: _ControlButton(
                  icon: _cameraOn ? Icons.videocam_rounded : Icons.videocam_off_outlined,
                  label: _cameraOn ? '关摄像头' : '开摄像头',
                  enabled: _isLive,
                  active: _cameraOn,
                  onTap: _toggleCamera,
                ),
              ),
              Expanded(
                child: _ControlButton(
                  icon: Icons.record_voice_over_outlined,
                  label: '播报',
                  enabled: _isLive,
                  onTap: _speak,
                ),
              ),
              Expanded(
                child: _ControlButton(
                  icon: Icons.receipt_long_outlined,
                  label: '日志',
                  enabled: true,
                  onTap: _showLogs,
                ),
              ),
              Expanded(
                child: _ControlButton(
                  icon: Icons.call_end_rounded,
                  label: '结束',
                  enabled: true,
                  danger: true,
                  onTap: _confirmExit,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Future<void> _showLogs() async {
    await showModalBottomSheet<void>(
      context: context,
      backgroundColor: const Color(0xFF15151A),
      isScrollControlled: true,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(20)),
      ),
      builder: (BuildContext context) => SafeArea(
        child: SizedBox(
          height: MediaQuery.of(context).size.height * 0.72,
          child: Column(
            children: <Widget>[
              const SizedBox(height: 10),
              Container(
                width: 36,
                height: 4,
                decoration: BoxDecoration(
                  color: Colors.white24,
                  borderRadius: BorderRadius.circular(2),
                ),
              ),
              Padding(
                padding: const EdgeInsets.fromLTRB(16, 12, 8, 8),
                child: Row(
                  children: <Widget>[
                    Text(
                      '运行日志 · ${_logs.length} 条',
                      style: const TextStyle(
                        color: Colors.white,
                        fontSize: 14,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    const Spacer(),
                    TextButton.icon(
                      onPressed: () async {
                        await Clipboard.setData(ClipboardData(text: _logs.join('\n')));
                        _snack('日志已复制');
                      },
                      icon: const Icon(Icons.copy_all_outlined, size: 16),
                      label: const Text('复制全部', style: TextStyle(fontSize: 12)),
                    ),
                    IconButton(
                      onPressed: () => Navigator.of(context).pop(),
                      icon: const Icon(Icons.close, color: Colors.white70, size: 20),
                    ),
                  ],
                ),
              ),
              Expanded(
                child: _logs.isEmpty
                    ? const Center(
                        child: Text(
                          '暂无日志',
                          style: TextStyle(color: Colors.white38, fontSize: 12),
                        ),
                      )
                    : ListView.builder(
                        controller: _logScroll,
                        padding: const EdgeInsets.fromLTRB(16, 0, 16, 16),
                        itemCount: _logs.length,
                        itemBuilder: (BuildContext context, int index) {
                          final String line = _logs[_logs.length - 1 - index];
                          final bool isError = line.contains('ERROR') ||
                              line.contains('FAILED');
                          return Padding(
                            padding: const EdgeInsets.symmetric(vertical: 2.5),
                            child: SelectableText(
                              line,
                              style: TextStyle(
                                color: isError
                                    ? const Color(0xFFFCA5A5)
                                    : Colors.white.withValues(alpha: 0.66),
                                fontSize: 11,
                                height: 1.45,
                                fontFamily: 'monospace',
                              ),
                            ),
                          );
                        },
                      ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// 顶部半透明圆形图标按钮。
class _GlassIconButton extends StatelessWidget {
  const _GlassIconButton({
    required this.icon,
    required this.onTap,
    this.tooltip,
    this.badge,
  });

  final IconData icon;
  final VoidCallback onTap;
  final String? tooltip;
  final int? badge;

  @override
  Widget build(BuildContext context) {
    final Widget button = GestureDetector(
      onTap: onTap,
      child: Container(
        width: 38,
        height: 38,
        decoration: BoxDecoration(
          color: Colors.black.withValues(alpha: 0.4),
          shape: BoxShape.circle,
          border: Border.all(color: Colors.white.withValues(alpha: 0.14)),
        ),
        child: Stack(
          alignment: Alignment.center,
          children: <Widget>[
            Icon(icon, color: Colors.white, size: 17),
            if (badge != null && badge! > 0)
              Positioned(
                right: 4,
                top: 5,
                child: Container(
                  padding: const EdgeInsets.symmetric(horizontal: 3, vertical: 1),
                  decoration: BoxDecoration(
                    color: const Color(0xFF534AB7),
                    borderRadius: BorderRadius.circular(6),
                  ),
                  child: Text(
                    badge! > 99 ? '99+' : '$badge',
                    style: const TextStyle(
                      color: Colors.white,
                      fontSize: 7,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
              ),
          ],
        ),
      ),
    );
    return tooltip == null ? button : Tooltip(message: tooltip!, child: button);
  }
}

/// 底部圆形控制按钮（图标 + 文案）。
class _ControlButton extends StatelessWidget {
  const _ControlButton({
    required this.icon,
    required this.label,
    required this.onTap,
    this.enabled = true,
    this.active = false,
    this.danger = false,
  });

  final IconData icon;
  final String label;
  final Future<void> Function() onTap;
  final bool enabled;
  final bool active;
  final bool danger;

  @override
  Widget build(BuildContext context) {
    final Color background = danger
        ? const Color(0xFFDC2626)
        : (active
            ? const Color(0xFF534AB7)
            : Colors.white.withValues(alpha: 0.09));
    final Color iconColor = enabled
        ? Colors.white
        : Colors.white.withValues(alpha: 0.3);

    return Opacity(
      opacity: enabled ? 1 : 0.55,
      child: InkWell(
        onTap: enabled ? () => onTap() : null,
        borderRadius: BorderRadius.circular(16),
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: <Widget>[
              Container(
                width: 50,
                height: 50,
                decoration: BoxDecoration(
                  color: background,
                  shape: BoxShape.circle,
                  border: Border.all(
                    color: Colors.white.withValues(alpha: 0.12),
                  ),
                ),
                child: Icon(icon, color: iconColor, size: 22),
              ),
              const SizedBox(height: 7),
              Text(
                label,
                style: TextStyle(
                  color: enabled ? Colors.white70 : Colors.white30,
                  fontSize: 10.5,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// 错误卡片里的小按钮。
class _MiniAction extends StatelessWidget {
  const _MiniAction({required this.label, required this.onTap});

  final String label;
  final Future<void> Function() onTap;

  @override
  Widget build(BuildContext context) {
    return GestureDetector(
      onTap: () => onTap(),
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
        decoration: BoxDecoration(
          color: Colors.white.withValues(alpha: 0.16),
          borderRadius: BorderRadius.circular(6),
        ),
        child: Text(
          label,
          style: const TextStyle(color: Colors.white, fontSize: 10.5),
        ),
      ),
    );
  }
}
