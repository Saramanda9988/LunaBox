import 'dart:convert';

import 'package:drift/drift.dart';
import 'package:uuid/uuid.dart';

import '../../../db/db.dart';
import '../domain/game_status.dart';
import '../domain/metadata.dart';

class GamesRepository {
  GamesRepository(this.db);
  final AppDatabase db;

  Stream<List<Game>> watchAll() =>
      (db.select(db.games)..orderBy([(g) => OrderingTerm.asc(g.name)])).watch();

  Stream<Map<String, DateTime>> watchLastPlayed() {
    final latest = db.playSessions.startTime.max();
    final query = db.selectOnly(db.playSessions)
      ..addColumns([db.playSessions.gameId, latest])
      ..groupBy([db.playSessions.gameId]);
    return query.watch().map((rows) {
      final result = <String, DateTime>{};
      for (final row in rows) {
        final gameId = row.read(db.playSessions.gameId);
        final time = row.read(latest);
        if (gameId != null && time != null) {
          result[gameId] = time;
        }
      }
      return result;
    });
  }

  Stream<Game?> watch(String id) =>
      (db.select(db.games)..where((g) => g.id.equals(id))).watchSingleOrNull();

  Future<Game?> byDirectory(String dir) => (db.select(
    db.games,
  )..where((g) => g.gameDirectory.equals(dir))).getSingleOrNull();

  Future<GameLaunchProfile> profile(String id) => (db.select(
    db.gameLaunchProfiles,
  )..where((p) => p.gameId.equals(id))).getSingle();

  Future<String?> importFolder(
    String directory,
    String name,
    String path, {
    String? facts,
  }) => db.transaction(() async {
    if (await byDirectory(directory) != null) {
      return null;
    }
    final id = const Uuid().v4();
    final now = DateTime.now().toUtc();
    await db
        .into(db.games)
        .insert(
          GamesCompanion.insert(
            id: id,
            name: name,
            gameDirectory: directory,
            path: path,
            createdAt: now,
            updatedAt: now,
          ),
        );
    await db
        .into(db.gameLaunchProfiles)
        .insert(
          GameLaunchProfilesCompanion.insert(
            gameId: id,
            prefixId: id,
            factsJson: Value(facts),
            updatedAt: now,
          ),
        );
    return id;
  });

  Future<void> saveFacts(String id, String facts, String executable) =>
      db.transaction(() async {
        final now = DateTime.now().toUtc();
        await (db.update(
          db.gameLaunchProfiles,
        )..where((p) => p.gameId.equals(id))).write(
          GameLaunchProfilesCompanion(
            factsJson: Value(facts),
            updatedAt: Value(now),
          ),
        );
        if (executable.isNotEmpty) {
          await (db.update(db.games)..where((g) => g.id.equals(id))).write(
            GamesCompanion(path: Value(executable), updatedAt: Value(now)),
          );
        }
      });

  Future<void> saveSettings(String id, String? settingsJson) async {
    await (db.update(
      db.gameLaunchProfiles,
    )..where((p) => p.gameId.equals(id))).write(
      GameLaunchProfilesCompanion(
        settingsJson: Value(settingsJson),
        updatedAt: Value(DateTime.now().toUtc()),
      ),
    );
  }

  Future<void> bind(String id, Metadata entry, String coverPath) =>
      db.transaction(() async {
        final now = DateTime.now().toUtc();
        await (db.update(db.games)..where((g) => g.id.equals(id))).write(
          GamesCompanion(
            name: Value(entry.name),
            aliases: Value(jsonEncode(entry.aliases)),
            company: Value(entry.company),
            summary: Value(entry.summary),
            rating: Value(entry.rating),
            releaseDate: Value(entry.released),
            coverUrl: Value(coverPath),
            coverSourceUrl: Value(entry.cover),
            screenshots: Value(GameScreenshot.encodeList(entry.screenshots)),
            isNsfw: Value(entry.nsfw),
            sourceType: Value(entry.source),
            sourceId: Value(entry.id),
            cachedAt: Value(now),
            updatedAt: Value(now),
          ),
        );
        await db
            .into(db.gameMetadataSources)
            .insert(
              GameMetadataSourcesCompanion.insert(
                gameId: id,
                sourceType: entry.source,
                sourceId: entry.id,
                cachedAt: now,
                createdAt: now,
                updatedAt: now,
              ),
              onConflict: DoUpdate(
                (_) => GameMetadataSourcesCompanion(
                  sourceId: Value(entry.id),
                  cachedAt: Value(now),
                  updatedAt: Value(now),
                ),
              ),
            );
      });

  Future<void> setStatus(String id, String status) async {
    if (!statuses.contains(status)) {
      throw ArgumentError.value(status);
    }
    await (db.update(db.games)..where((g) => g.id.equals(id))).write(
      GamesCompanion(
        status: Value(status),
        updatedAt: Value(DateTime.now().toUtc()),
      ),
    );
  }

  Future<void> remove(String id) async {
    await (db.delete(db.games)..where((g) => g.id.equals(id))).go();
  }
}
