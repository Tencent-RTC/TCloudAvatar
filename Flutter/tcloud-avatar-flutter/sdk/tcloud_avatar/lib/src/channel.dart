import 'dart:async';

import 'package:flutter/services.dart';

/// Thin wrapper around the platform channels used by the core plugin.
class TCloudAvatarChannel {
  TCloudAvatarChannel._();

  static const MethodChannel _methods =
      MethodChannel('tcloud_avatar/methods');
  static const EventChannel _events = EventChannel('tcloud_avatar/events');

  static Stream<Map<dynamic, dynamic>> get events {
    return _events.receiveBroadcastStream().where((event) {
      return event is Map;
    }).cast<Map<dynamic, dynamic>>();
  }

  static Future<void> start(Map<String, dynamic> options) async {
    await _methods.invokeMethod<void>('start', options);
  }

  static Future<void> stop() async {
    await _methods.invokeMethod<void>('stop');
  }

  static Future<void> dispose() async {
    await _methods.invokeMethod<void>('dispose');
  }

  static Future<String?> command(String method, [Object? arguments]) {
    return _methods.invokeMethod<String>(method, arguments);
  }

  static Future<Map<dynamic, dynamic>?> getJoinInfo() {
    return _methods.invokeMethod<Map<dynamic, dynamic>>('getJoinInfo');
  }

  static Future<int?> getState() {
    return _methods.invokeMethod<int>('getState');
  }

  static Future<String?> getTaskId() {
    return _methods.invokeMethod<String>('getTaskId');
  }

  static Future<int?> getRemainingSeconds() {
    return _methods.invokeMethod<int>('getRemainingSeconds');
  }

  static Future<String?> getEndReason() {
    return _methods.invokeMethod<String>('getEndReason');
  }

  static Future<String?> switchAvatar(
      String resourceId, List<String> videoUrls) {
    return _methods.invokeMethod<String>('switchAvatar', {
      'resourceId': resourceId,
      'videoUrls': videoUrls,
    });
  }
}
