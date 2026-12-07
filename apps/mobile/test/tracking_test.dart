import 'dart:async';

import 'package:drift/native.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:lunabox_mobile/data/db/database.dart';
import 'package:lunabox_mobile/data/repositories/games.dart';
import 'package:lunabox_mobile/data/repositories/sessions.dart';
import 'package:lunabox_mobile/tracking/playtime_tracker.dart';
import 'package:umeshu/umeshu.dart';

void main() {
  test(
    'running, throttled frames, recovery and duplicate exit fallback',
    () async {
      final db = AppDatabase(NativeDatabase.memory());
      final repo = SessionsRepository(db);
      final id = (await GamesRepository(db)
          .importFolder('/game', 'Game', 'g.exe'))!;
      final events = StreamController<UmeshuSessionEvent>.broadcast(sync: true);
      final start = DateTime.utc(2026, 2, 3, 12);
      var time = start;
      final tracker = PlaytimeTracker(repo, events.stream, clock: () => time);
      addTearDown(() async {
        await tracker.close();
        await events.close();
        await db.close();
      });
      tracker.register('s', id);
      Future<void> send(Map<String, Object?> json, int seconds) async {
        time = start.add(Duration(seconds: seconds));
        events.add(UmeshuSessionEvent.fromJson({'session_id': 's', ...json})!);
        await tracker.drain();
      }

      final frame = {
        'type': 'frame',
        'frame': 3,
        'width': 1,
        'height': 1,
        'content_width': 1,
        'content_height': 1,
        'scaling': 'fit',
      };
      Future<PlaySession> row() => db.select(db.playSessions).getSingle();
      await send({'type': 'lifecycle', 'state': 'preparing'}, 0);
      expect(await db.select(db.playSessions).get(), isEmpty);
      await send({'type': 'lifecycle', 'state': 'running'}, 1);
      expect((await row()).startTime, (await row()).endTime);
      await send(frame, 30);
      expect((await row()).endTime, start.add(const Duration(seconds: 1)));
      await send(frame, 31);
      expect((await row()).endTime, time);
      await send({
        'type': 'exit',
        'result': {
          'session_id': 's',
          'title': 'Game',
          'abnormal': false,
          'summary': 'ok',
        },
      }, 41);
      time = start.add(const Duration(seconds: 90));
      await tracker.finish('s');
      expect((await row()).duration, 40);
      await repo.start('crashed', id, start);
      await repo.heartbeat('crashed', start.add(const Duration(seconds: 30)));
      await repo.recover();
      await repo.recover();
      final rows = await db.select(db.playSessions).get();
      expect(rows.singleWhere((s) => s.id == 'crashed').duration, 30);
      expect(rows.singleWhere((s) => s.id == 's').duration, 40);
    },
  );
}
