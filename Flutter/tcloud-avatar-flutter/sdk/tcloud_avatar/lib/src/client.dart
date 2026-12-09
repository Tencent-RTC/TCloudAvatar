import 'dart:async';

import 'channel.dart';
import 'models.dart';

/// Task-management client for one digital-human task.
///
/// Lifecycle: [start] → wait for [joinInfo] (task ACTIVE) → send commands →
/// [stop]. Only one task client can be active at a time.
class TCloudAvatarClient {
  TCloudAvatarClient._(this.options);

  static TCloudAvatarClient? _current;

  /// Creates a task-management client.
  ///
  /// Throws [StateError] when another client is still active. Call [dispose]
  /// on the previous client first.
  static TCloudAvatarClient createAvatarClient(
      TCloudAvatarOptions options) {
    final existing = _current;
    if (existing != null && !existing._disposed) {
      throw StateError(
        'A TCloudAvatarClient is already active. Dispose it before creating '
        'a new one; only one task client can be active at a time.',
      );
    }
    final client = TCloudAvatarClient._(options);
    _current = client;
    return client;
  }

  final TCloudAvatarOptions options;

  final StreamController<TCloudAvatarTaskState> _states =
      StreamController<TCloudAvatarTaskState>.broadcast();
  final StreamController<TCloudAvatarError> _errors =
      StreamController<TCloudAvatarError>.broadcast();
  final StreamController<String> _logs =
      StreamController<String>.broadcast();

  StreamSubscription<Map<dynamic, dynamic>>? _subscription;
  Completer<TCloudAvatarJoinInfo>? _joinCompleter;
  Completer<void>? _endedCompleter;

  TCloudAvatarTaskState _state = TCloudAvatarTaskState.idle;
  TCloudAvatarJoinInfo? _joinInfo;
  TCloudAvatarError? _lastError;
  String? _endReason;

  bool _started = false;
  bool _disposed = false;

  /// Task state changes.
  Stream<TCloudAvatarTaskState> get states => _states.stream;

  /// Errors reported asynchronously by the native SDK.
  Stream<TCloudAvatarError> get errors => _errors.stream;

  /// Diagnostic logs. Only emitted when [TCloudAvatarOptions.enableLog].
  Stream<String> get logs => _logs.stream;

  TCloudAvatarTaskState get state => _state;
  TCloudAvatarJoinInfo? get currentJoinInfo => _joinInfo;
  TCloudAvatarError? get lastError => _lastError;
  String? get endReason => _endReason;

  /// Completes when the task becomes ACTIVE and the join credentials arrive.
  ///
  /// Completes with a [TCloudAvatarError] if the task ends or fails first.
  Future<TCloudAvatarJoinInfo> get joinInfo {
    final completer = _joinCompleter;
    if (completer == null) {
      throw StateError('start() has not been called');
    }
    return completer.future;
  }

  /// Starts task creation. Completes once the native request is accepted;
  /// use [joinInfo] / [states] to wait for the task to become ready.
  Future<void> start() async {
    _ensureNotDisposed();
    if (_started) {
      throw StateError('start() has already been called');
    }
    _started = true;

    _joinCompleter = Completer<TCloudAvatarJoinInfo>();
    _endedCompleter = Completer<void>();

    // Prevent unhandled-error noise when the caller only listens to `errors`.
    unawaited(_joinCompleter!.future.then((_) {}, onError: (Object _) {}));
    unawaited(_endedCompleter!.future.then((_) {}, onError: (Object _) {}));

    _subscription = TCloudAvatarChannel.events.listen(
      _handleEvent,
      onError: (Object error, StackTrace stackTrace) {
        _emitError(TCloudAvatarError(
          code: TCloudAvatarErrorCode.serviceUnavailable,
          message: 'Event channel error: $error',
          retryable: true,
        ));
      },
    );

    try {
      await TCloudAvatarChannel.start(options.toMap());
    } catch (error) {
      _started = false;
      final wrapped = TCloudAvatarError(
        code: TCloudAvatarErrorCode.invalidRequest,
        message: 'Failed to start avatar task: $error',
        retryable: false,
      );
      _emitError(wrapped);
      if (!(_joinCompleter?.isCompleted ?? true)) {
        _joinCompleter!.completeError(wrapped);
      }
      rethrow;
    }
  }

  void _handleEvent(Map<dynamic, dynamic> event) {
    switch (event['type']) {
      case 'state':
        final next = TCloudAvatarTaskState.fromCode(
            (event['state'] as num?)?.toInt());
        _state = next;
        if (next == TCloudAvatarTaskState.ended ||
            next == TCloudAvatarTaskState.failed) {
          _endReason = event['endReason']?.toString();
        }
        if (!_states.isClosed) _states.add(next);

        if (next == TCloudAvatarTaskState.active) {
          // Some native versions emit the joinInfo event right after ACTIVE;
          // also pull it here as a fallback.
          unawaited(_refreshJoinInfo());
        }
        if (next.isTerminal) {
          final completer = _joinCompleter;
          if (completer != null && !completer.isCompleted) {
            completer.completeError(_lastError ??
                TCloudAvatarError(
                  code: TCloudAvatarErrorCode.sessionNotFound,
                  message: 'Task ended before it became active',
                  retryable: false,
                ));
          }
          final ended = _endedCompleter;
          if (ended != null && !ended.isCompleted) ended.complete();
        }
        break;
      case 'joinInfo':
        _setJoinInfo(TCloudAvatarJoinInfo.fromMap(event));
        break;
      case 'error':
        _emitError(TCloudAvatarError.fromEvent(event));
        break;
      case 'log':
        final line = event['message']?.toString();
        if (line != null && !_logs.isClosed) _logs.add(line);
        break;
    }
  }

  Future<void> _refreshJoinInfo() async {
    try {
      final map = await TCloudAvatarChannel.getJoinInfo();
      if (map != null) _setJoinInfo(TCloudAvatarJoinInfo.fromMap(map));
    } catch (_) {
      // The event will normally arrive; ignore transient channel errors.
    }
  }

  void _setJoinInfo(TCloudAvatarJoinInfo joinInfo) {
    _joinInfo = joinInfo;
    final completer = _joinCompleter;
    if (completer != null && !completer.isCompleted) {
      completer.complete(joinInfo);
    }
  }

  void _emitError(TCloudAvatarError error) {
    _lastError = error;
    if (!_errors.isClosed) _errors.add(error);
  }

  /// Asks the service to end the task and stop billing. Idempotent.
  ///
  /// Completion of the task is signalled by [states] / [waitForEnded].
  Future<void> stop() async {
    if (_disposed) return;
    await TCloudAvatarChannel.stop();
  }

  /// Waits until the task reaches ENDED (or the timeout elapses).
  Future<void> waitForEnded(
      {Duration timeout = const Duration(seconds: 10)}) {
    final completer = _endedCompleter;
    if (completer == null || completer.isCompleted) return Future.value();
    return completer.future.timeout(timeout, onTimeout: () {});
  }

  Future<TCloudAvatarUpdateResult> speak(String text) =>
      _command('speak', text);

  /// Sends a dialogue text (only for [TCloudAvatarTtsModel.qwenOmni]).
  ///
  /// [action] controls whether the avatar may also trigger a motion; pass
  /// `null` to leave it unspecified.
  Future<TCloudAvatarUpdateResult> sendText(String text, {bool? action}) =>
      _command('sendText', {'text': text, 'action': action});

  Future<TCloudAvatarUpdateResult> action(String prompt) =>
      _command('action', prompt);

  Future<TCloudAvatarUpdateResult> interrupt() =>
      _command('interrupt');

  Future<TCloudAvatarUpdateResult> updatePersona(String persona) =>
      _command('updatePersona', persona);

  Future<TCloudAvatarUpdateResult> updateVoice(String voiceId) =>
      _command('updateVoice', voiceId);

  /// Updates persona / voice / cloned voice / LLM config in one request.
  ///
  /// At least one field must be set; an empty update is rejected locally.
  Future<TCloudAvatarUpdateResult> updateSession(
          TCloudAvatarSessionUpdate update) =>
      _command('updateSession', update.toMap());

  Future<TCloudAvatarUpdateResult> switchAvatar(
      String resourceId, List<String> videoUrls) async {
    _ensureNotDisposed();
    final name = await TCloudAvatarChannel.switchAvatar(
        resourceId, videoUrls);
    return TCloudAvatarUpdateResult.fromName(name);
  }

  Future<TCloudAvatarUpdateResult> resetPose() =>
      _command('resetPose');

  Future<TCloudAvatarUpdateResult> _command(
      String method, [Object? arguments]) async {
    _ensureNotDisposed();
    final name = await TCloudAvatarChannel.command(method, arguments);
    return TCloudAvatarUpdateResult.fromName(name);
  }

  Future<String?> getTaskId() async {
    if (_disposed) return null;
    return TCloudAvatarChannel.getTaskId();
  }

  Future<int> getRemainingSeconds() async {
    if (_disposed) return 0;
    return await TCloudAvatarChannel.getRemainingSeconds() ?? 0;
  }

  /// Releases Dart resources and stops the native task if still running.
  Future<void> dispose() async {
    if (_disposed) return;
    _disposed = true;

    try {
      if (!_state.isTerminal) {
        await TCloudAvatarChannel.stop();
      }
      await TCloudAvatarChannel.dispose();
    } catch (_) {
      // Best effort cleanup.
    }

    await _subscription?.cancel();
    _subscription = null;
    if (_current == this) _current = null;

    await _states.close();
    await _errors.close();
    await _logs.close();
  }

  void _ensureNotDisposed() {
    if (_disposed) {
      throw StateError('TCloudAvatarClient has been disposed');
    }
  }
}
