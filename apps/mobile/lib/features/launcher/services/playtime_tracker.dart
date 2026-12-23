import 'dart:async';

import 'package:umeshu/umeshu.dart';

abstract interface class SessionRecorder {
  Future<void> start(String id, String gameId, DateTime time);
  Future<void> heartbeat(String id, DateTime time);
  Future<void> finish(String id, DateTime time);
}

class _Tracked {
  _Tracked(this.gameId);
  final String gameId;
  DateTime? lastWrite;
}

class PlaytimeTracker {
  PlaytimeTracker(
    this.sessions,
    Stream<UmeshuSessionEvent> events, {
    this.clock = DateTime.now,
  }) {
    _subscription = events.listen((event) {
      final time = clock().toUtc();
      _enqueue(() => _handle(event, time));
    });
  }

  final SessionRecorder sessions;
  final DateTime Function() clock;
  late final StreamSubscription<UmeshuSessionEvent> _subscription;
  final _active = <String, _Tracked>{};
  Future<void> _pending = Future.value();
  Object? _error;

  void register(String sessionId, String gameId) =>
      _active[sessionId] = _Tracked(gameId);

  void _enqueue(Future<void> Function() action) {
    _pending = _pending.then((_) => action()).catchError((Object e) {
      _error ??= e;
    });
  }

  Future<void> drain() async {
    await _pending;
    final error = _error;
    _error = null;
    if (error != null) {
      throw error;
    }
  }

  Future<void> _handle(UmeshuSessionEvent event, DateTime time) async {
    final id = event.sessionId;
    final tracked = _active[id];
    if (tracked == null) {
      return;
    }
    if (event is UmeshuExitEvent) {
      await _finish(id, time);
      return;
    }
    final previous = tracked.lastWrite;
    if (previous == null) {
      if (event is! UmeshuLifecycleEvent ||
          event.state != UmeshuSessionState.running) {
        return;
      }
      await sessions.start(id, tracked.gameId, time);
    } else {
      if (time.difference(previous) < const Duration(seconds: 30)) {
        return;
      }
      await sessions.heartbeat(id, time);
    }
    tracked.lastWrite = time;
  }

  Future<void> _finish(String id, DateTime time) async {
    if (_active[id]?.lastWrite != null) {
      await sessions.finish(id, time);
    }
    _active.remove(id);
  }

  Future<void> finish(String sessionId) {
    final time = clock().toUtc();
    _enqueue(() => _finish(sessionId, time));
    return drain();
  }

  Future<void> close() async {
    await _subscription.cancel();
    await drain();
  }
}
