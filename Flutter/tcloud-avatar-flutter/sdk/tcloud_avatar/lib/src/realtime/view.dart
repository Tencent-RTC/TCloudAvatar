import 'dart:async';

import 'package:flutter/material.dart';
import 'package:tencent_rtc_sdk/trtc_cloud_video_view.dart';

import 'client.dart';
import 'state.dart';

/// Renders the digital human's remote video.
///
/// The remote avatar is discovered automatically; no fixed user ID is needed.
/// [placeholder] is shown until video is available.
class TCloudAvatarRealtimeView extends StatefulWidget {
  const TCloudAvatarRealtimeView({
    super.key,
    required this.client,
    this.placeholder,
  });

  final TCloudAvatarRealtimeClient client;
  final Widget? placeholder;

  @override
  State<TCloudAvatarRealtimeView> createState() =>
      _TCloudAvatarRealtimeViewState();
}

class _TCloudAvatarRealtimeViewState extends State<TCloudAvatarRealtimeView> {
  StreamSubscription<TCloudAvatarRealtimeState>? _subscription;
  TCloudAvatarRealtimeState _state = const TCloudAvatarRealtimeState();
  int? _viewId;

  @override
  void initState() {
    super.initState();
    _state = widget.client.currentState;
    _subscription = widget.client.states.listen((state) {
      if (!mounted) return;
      setState(() => _state = state);
    });
  }

  @override
  void dispose() {
    _subscription?.cancel();
    if (_viewId != null) {
      widget.client.unbindVideoView();
    }
    super.dispose();
  }

  void _onViewCreated(int viewId) {
    if (_viewId == viewId) return;
    _viewId = viewId;
    widget.client.bindVideoView(viewId);
  }

  @override
  Widget build(BuildContext context) {
    return Stack(
      fit: StackFit.expand,
      children: [
        const ColoredBox(color: Colors.black),
        TRTCCloudVideoView(onViewCreated: _onViewCreated),
        if (!_state.hasVideo)
          Positioned.fill(
            child: widget.placeholder ?? const SizedBox.shrink(),
          ),
      ],
    );
  }
}
