import 'package:flutter/material.dart';
import 'package:tencent_rtc_sdk/trtc_cloud.dart';
import 'package:tencent_rtc_sdk/trtc_cloud_video_view.dart';

/// 本地摄像头预览。
///
/// `tcloud_avatar` 1.4.1 起不再提供 `TCloudAvatarCameraPreview` 和
/// `setCameraEnabled()`，房间层交给业务层用 `tencent_rtc_sdk` 自行组合，
/// 所以这里用 TRTC 原生的 [TRTCCloudVideoView] + [TRTCCloud.startLocalPreview]
/// 重建同样的能力（与旧 SDK 行为对齐：开启即采集 + 预览 + 把本地视频推流到房间）。
///
/// [enabled] 为 true 时开始采集并预览，为 false 时调用 `stopLocalPreview()`
/// 关闭摄像头。注意摄像头权限由业务层先申请好，本组件不处理。
class LocalCameraPreview extends StatefulWidget {
  const LocalCameraPreview({
    super.key,
    required this.enabled,
    this.frontCamera = true,
  });

  /// 是否开启摄像头（采集 + 预览 + 推流）。
  final bool enabled;

  /// true 用前置摄像头，false 用后置。
  final bool frontCamera;

  @override
  State<LocalCameraPreview> createState() => _LocalCameraPreviewState();
}

class _LocalCameraPreviewState extends State<LocalCameraPreview> {
  TRTCCloud? _trtc;
  int? _viewId;
  bool _disposed = false;

  Future<void> _onViewCreated(int viewId) async {
    _viewId = viewId;
    // 与 TCloudAvatarRealtimeClient 内部是同一个单例，不会重复初始化
    final TRTCCloud trtc = await TRTCCloud.sharedInstance();
    if (_disposed) return;
    _trtc = trtc;
    if (widget.enabled) _startPreview();
  }

  void _startPreview() {
    final int? viewId = _viewId;
    if (viewId == null) return;
    _trtc?.startLocalPreview(widget.frontCamera, viewId);
  }

  void _stopPreview() {
    _trtc?.stopLocalPreview();
  }

  @override
  void didUpdateWidget(covariant LocalCameraPreview oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.enabled == widget.enabled) return;
    if (widget.enabled) {
      _startPreview();
    } else {
      _stopPreview();
    }
  }

  @override
  void dispose() {
    // 页面销毁时确保摄像头释放，否则返回首页后指示灯还亮着
    _disposed = true;
    _stopPreview();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return ColoredBox(
      color: Colors.black,
      child: TRTCCloudVideoView(onViewCreated: _onViewCreated),
    );
  }
}
