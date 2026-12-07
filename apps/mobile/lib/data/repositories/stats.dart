import 'package:drift/drift.dart';

import '../db/database.dart';

typedef Totals = ({int seconds, int games, int sessions});
typedef GameTime = ({String id, String name, int seconds});
typedef DayTime = ({DateTime day, int seconds});

class StatsRepository {
  StatsRepository(this.db);
  final AppDatabase db;

  Stream<Totals> totals() => db
      .customSelect(
        'SELECT COALESCE(SUM(duration),0) AS seconds, COUNT(DISTINCT game_id) AS games, COUNT(*) AS sessions FROM play_sessions',
        readsFrom: {db.playSessions},
      )
      .watchSingle()
      .map(
        (r) => (
          seconds: r.read<int>('seconds'),
          games: r.read<int>('games'),
          sessions: r.read<int>('sessions'),
        ),
      );

  Stream<List<GameTime>> top() => db
      .customSelect(
        'SELECT g.id, g.name, COALESCE(SUM(s.duration),0) AS seconds FROM games g JOIN play_sessions s ON g.id = s.game_id GROUP BY g.id ORDER BY seconds DESC, g.name LIMIT 10',
        readsFrom: {db.games, db.playSessions},
      )
      .watch()
      .map(
        (rows) => [
          for (final r in rows)
            (
              id: r.read<String>('id'),
              name: r.read<String>('name'),
              seconds: r.read<int>('seconds'),
            ),
        ],
      );

  /// Calendar boundaries use local midnight, including daylight-saving changes.
  Stream<List<DayTime>> daily(int count, DateTime today) {
    final local = today.toLocal();
    final days = List.generate(
      count + 1,
      (i) => DateTime(local.year, local.month, local.day - count + 1 + i),
    );
    final windows = List.filled(count, '(?, ?)').join(',');
    final variables = <Variable<int>>[];
    for (var i = 0; i < count; i++) {
      variables.addAll([
        Variable.withInt(days[i].millisecondsSinceEpoch ~/ 1000),
        Variable.withInt(days[i + 1].millisecondsSinceEpoch ~/ 1000),
      ]);
    }
    return db
        .customSelect(
          '''
      WITH days(lo, hi) AS (VALUES $windows)
      SELECT lo, COALESCE(SUM(MIN(hi, unixepoch(s.start_time) + s.duration) - MAX(lo, unixepoch(s.start_time))),0) AS seconds
      FROM days LEFT JOIN play_sessions s ON unixepoch(s.start_time) + s.duration > lo AND unixepoch(s.start_time) < hi AND s.duration IS NOT NULL
      GROUP BY lo ORDER BY lo
    ''',
          variables: variables,
          readsFrom: {db.playSessions},
        )
        .watch()
        .map(
          (rows) => [
            for (var i = 0; i < rows.length; i++)
              (day: days[i], seconds: rows[i].read<int>('seconds')),
          ],
        );
  }
}
