import 'package:drift/drift.dart';
import 'package:drift_flutter/drift_flutter.dart';

part 'database.g.dart';

class Games extends Table {
  TextColumn get id => text()();
  TextColumn get name => text()();
  TextColumn get aliases => text().withDefault(const Constant('[]'))();
  TextColumn get coverUrl => text().withDefault(const Constant(''))();
  TextColumn get coverSourceUrl => text().withDefault(const Constant(''))();
  TextColumn get screenshots => text().withDefault(const Constant('[]'))();
  TextColumn get company => text().withDefault(const Constant(''))();
  TextColumn get summary => text().withDefault(const Constant(''))();
  RealColumn get rating => real().nullable()();
  TextColumn get releaseDate => text().withDefault(const Constant(''))();
  TextColumn get path => text()();
  TextColumn get gameDirectory => text().unique()();
  TextColumn get status => text().withDefault(const Constant('not_started'))();
  TextColumn get sourceType => text().withDefault(const Constant('local'))();
  TextColumn get sourceId => text().nullable()();
  DateTimeColumn get cachedAt => dateTime().nullable()();
  DateTimeColumn get createdAt => dateTime()();
  DateTimeColumn get updatedAt => dateTime()();
  BoolColumn get isNsfw => boolean().withDefault(const Constant(false))();
  BoolColumn get metadataLocked =>
      boolean().withDefault(const Constant(false))();
  @override
  Set<Column> get primaryKey => {id};
  @override
  List<String> get customConstraints => [
    "CHECK (source_type IN ('local', 'vndb', 'bangumi'))",
  ];
}

@TableIndex(name: 'idx_session_game_start', columns: {#gameId, #startTime})
class PlaySessions extends Table {
  TextColumn get id => text()();
  TextColumn get gameId =>
      text().references(Games, #id, onDelete: KeyAction.cascade)();
  DateTimeColumn get startTime => dateTime()();
  DateTimeColumn get endTime => dateTime().nullable()();
  // NULL marks a running session. end_time is its durable heartbeat.
  IntColumn get duration => integer().nullable()();
  DateTimeColumn get updatedAt => dateTime()();
  @override
  Set<Column> get primaryKey => {id};
}

class GameMetadataSources extends Table {
  TextColumn get gameId =>
      text().references(Games, #id, onDelete: KeyAction.cascade)();
  TextColumn get sourceType => text()();
  TextColumn get sourceId => text()();
  DateTimeColumn get cachedAt => dateTime()();
  DateTimeColumn get createdAt => dateTime()();
  DateTimeColumn get updatedAt => dateTime()();
  @override
  Set<Column> get primaryKey => {gameId, sourceType};
}

class GameLaunchProfiles extends Table {
  TextColumn get gameId =>
      text().references(Games, #id, onDelete: KeyAction.cascade)();
  TextColumn get launcher => text().withDefault(const Constant('umeshu'))();
  TextColumn get factsJson => text().nullable()();
  TextColumn get settingsJson => text().nullable()();
  TextColumn get prefixId => text()();
  DateTimeColumn get updatedAt => dateTime()();
  @override
  Set<Column> get primaryKey => {gameId};
}

/// games, play_sessions and game_metadata_sources preserve desktop UUIDs,
/// source IDs, status values, duration in seconds and UTC instants for sync v2.
/// path is relative to game_directory. game_launch_profiles is device-local.
@DriftDatabase(
  tables: [Games, PlaySessions, GameMetadataSources, GameLaunchProfiles],
)
class AppDatabase extends _$AppDatabase {
  AppDatabase([QueryExecutor? executor])
    : super(executor ?? driftDatabase(name: 'lunabox'));
  @override
  int get schemaVersion => 2;
  @override
  MigrationStrategy get migration => MigrationStrategy(
    onUpgrade: (m, from, to) async {
      if (from < 2) {
        await m.addColumn(games, games.screenshots);
      }
    },
    beforeOpen: (_) => customStatement('PRAGMA foreign_keys = ON'),
  );
}
