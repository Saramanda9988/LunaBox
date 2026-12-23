import 'dart:async';

import 'package:flutter_test/flutter_test.dart';
import 'package:lunabox_mobile/features/launcher/launcher.dart';
import 'package:umeshu/umeshu.dart';

class _SessionLog implements SessionRecorder {
  final writes = <(String, DateTime)>[];
  @override
  Future<void> start(String id, String gameId, DateTime time) async {
    await Future<void>.delayed(Duration.zero);
    writes.add(('start $gameId', time));
  }

  @override
  Future<void> heartbeat(String id, DateTime time) async =>
      writes.add(('heartbeat', time));
  @override
  Future<void> finish(String id, DateTime time) async =>
      writes.add(('finish', time));
}

void main() {
  test('queued lifecycle events keep receipt times when result arrives during insert', () async {
    final initial = DateTime.utc(2026, 12, 1);
    var time = initial;
    final log = _SessionLog();
    final events = StreamController<UmeshuSessionEvent>.broadcast(sync: true);
    final tracker = PlaytimeTracker(log, events.stream, clock: () => time);
    addTearDown(() async {
      await events.close();
      await tracker.close();
    });
    tracker.register('s', 'g');
    void running(String id) => events.add(
      UmeshuLifecycleEvent.fromJson({'session_id': id, 'state': 'running'}),
    );
    running('another-session');
    running('s');
    time = initial.add(const Duration(seconds: 29));
    running('s');
    time = initial.add(const Duration(seconds: 30));
    running('s');
    time = initial.add(const Duration(seconds: 35));
    await tracker.finish('s');
    await tracker.finish('s');
    expect(log.writes, [
      ('start g', initial),
      ('heartbeat', initial.add(const Duration(seconds: 30))),
      ('finish', time),
    ]);
  });
}
