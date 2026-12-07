import 'package:drift/native.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:lunabox_mobile/data/db/database.dart';
import 'package:lunabox_mobile/data/repositories/games.dart';
import 'package:lunabox_mobile/data/repositories/sessions.dart';
import 'package:lunabox_mobile/data/repositories/stats.dart';
import 'package:lunabox_mobile/metadata/clients.dart';

void main() {
  late AppDatabase db;
  late GamesRepository games;
  setUp(() {
    db = AppDatabase(NativeDatabase.memory());
    games = GamesRepository(db);
  });
  tearDown(() => db.close());
  test(
    'folder identity, profile, metadata bindings and cascading removal',
    () async {
      final ids = await Future.wait([
        games.importFolder('/games/Moon', 'Moon', 'a.exe'),
        games.importFolder('/games/Moon', 'Moon', 'a.exe'),
      ]);
      final id = ids.nonNulls.single;
      expect((await games.profile(id)).prefixId, id);
      await games.setStatus(id, 'playing');
      const entry = Metadata(
        id: 'v3',
        name: 'Moon',
        source: 'vndb',
        nsfw: true,
        cover: 'https://example.org/v3.jpg',
      );
      await games.bind(id, entry, '/cache/v3.jpg');
      await games.bind(id, entry, '/cache/v3.jpg');
      final row = (await games.byDirectory('/games/Moon'))!;
      expect(row.status, 'playing');
      expect(row.coverUrl, '/cache/v3.jpg');
      expect(row.coverSourceUrl, entry.cover);
      expect(row.isNsfw, isTrue);
      expect(row.createdAt.isUtc, isTrue);
      expect(
        (await db.select(db.gameMetadataSources).get()).single.sourceId,
        'v3',
      );
      await SessionsRepository(db).start('session', id, DateTime.utc(2026));
      await games.remove(id);
      expect(await games.watch(id).first, isNull);
      expect(await db.select(db.playSessions).get(), isEmpty);
      expect(await db.select(db.gameLaunchProfiles).get(), isEmpty);
      expect(await db.select(db.gameMetadataSources).get(), isEmpty);
    },
  );
  test('statistics split midnight sessions and include silent days', () async {
    final id = (await games.importFolder('/one', 'One', 'one.exe'))!;
    final sessions = SessionsRepository(db);
    final midnight = DateTime(2026, 3, 4);
    await sessions.start(
      'one',
      id,
      midnight.subtract(const Duration(minutes: 5)),
    );
    await sessions.finish('one', midnight.add(const Duration(minutes: 10)));
    final stats = StatsRepository(db);
    expect(await stats.totals().first, (seconds: 900, games: 1, sessions: 1));
    expect((await stats.top().first).single.seconds, 900);
    expect((await stats.daily(7, midnight).first).map((d) => d.seconds), [
      0,
      0,
      0,
      0,
      0,
      300,
      600,
    ]);
    expect((await stats.daily(30, midnight).first).length, 30);
    expect(await sessions.total(id).first, 900);
  });
}
