import 'package:drift/drift.dart';

import '../../tracking/playtime_tracker.dart';
import '../db/database.dart';

class SessionsRepository implements SessionRecorder {
  SessionsRepository(this.db);
  final AppDatabase db;

  @override
  Future<void> start(String id, String gameId, DateTime time) async {
    final utc = time.toUtc();
    await db
        .into(db.playSessions)
        .insert(
          PlaySessionsCompanion.insert(
            id: id,
            gameId: gameId,
            startTime: utc,
            endTime: Value(utc),
            updatedAt: utc,
          ),
          mode: InsertMode.insertOrIgnore,
        );
  }

  @override
  Future<void> heartbeat(String id, DateTime time) async {
    final utc = time.toUtc();
    await (db.update(
      db.playSessions,
    )..where((s) => s.id.equals(id) & s.duration.isNull())).write(
      PlaySessionsCompanion(endTime: Value(utc), updatedAt: Value(utc)),
    );
  }

  @override
  Future<void> finish(String id, DateTime time) => db.transaction(() async {
    final session = await (db.select(
      db.playSessions,
    )..where((s) => s.id.equals(id) & s.duration.isNull())).getSingleOrNull();
    if (session != null) {
      await _close(session, time);
    }
  });

  Future<void> recover() => db.transaction(() async {
    final dangling = await (db.select(
      db.playSessions,
    )..where((s) => s.duration.isNull() | s.endTime.isNull())).get();
    for (final session in dangling) {
      await _close(
        session,
        session.endTime ??
            session.startTime.add(Duration(seconds: session.duration ?? 0)),
      );
    }
  });
  Future<void> _close(PlaySession s, DateTime time) async {
    final checkpoint = s.endTime ?? s.startTime;
    final end = (time.isBefore(checkpoint) ? checkpoint : time).toUtc();
    await (db.update(
      db.playSessions,
    )..where((row) => row.id.equals(s.id))).write(
      PlaySessionsCompanion(
        endTime: Value(end),
        duration: Value(end.difference(s.startTime).inSeconds),
        updatedAt: Value(end),
      ),
    );
  }

  Stream<List<PlaySession>> recent(String id) =>
      (db.select(db.playSessions)
            ..where((s) => s.gameId.equals(id))
            ..orderBy([(s) => OrderingTerm.desc(s.startTime)])
            ..limit(10))
          .watch();

  Stream<int> total(String id) => db
      .customSelect(
        'SELECT COALESCE(SUM(duration), 0) AS seconds FROM play_sessions WHERE game_id = ?',
        variables: [Variable.withString(id)],
        readsFrom: {db.playSessions},
      )
      .watchSingle()
      .map((r) => r.read<int>('seconds'));
}
