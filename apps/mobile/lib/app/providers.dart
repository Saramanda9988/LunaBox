import 'dart:io';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:http/http.dart' as http;
import 'package:package_info_plus/package_info_plus.dart';
import 'package:path_provider/path_provider.dart';
import 'package:umeshu/umeshu.dart';

import '../data/db/database.dart';
import '../data/repositories/games.dart';
import '../data/repositories/sessions.dart';
import '../data/repositories/stats.dart';
import '../launch/game_launcher.dart';
import '../metadata/clients.dart';
import '../tracking/playtime_tracker.dart';

final databaseProvider = Provider<AppDatabase>(
  (ref) => throw StateError('Database required'),
);
final gamesProvider = Provider(
  (ref) => GamesRepository(ref.watch(databaseProvider)),
);
final sessionsProvider = Provider(
  (ref) => SessionsRepository(ref.watch(databaseProvider)),
);
final statsProvider = Provider(
  (ref) => StatsRepository(ref.watch(databaseProvider)),
);
final runtimeProvider = Provider((ref) => Umeshu.instance);
final libraryProvider = StreamProvider(
  (ref) => ref.watch(gamesProvider).watchAll(),
);
final gameProvider = StreamProvider.autoDispose.family<Game?, String>(
  (ref, id) => ref.watch(gamesProvider).watch(id),
);
final recentProvider = StreamProvider.autoDispose
    .family<List<PlaySession>, String>(
      (ref, id) => ref.watch(sessionsProvider).recent(id),
    );
final timeProvider = StreamProvider.autoDispose.family<int, String>(
  (ref, id) => ref.watch(sessionsProvider).total(id),
);
final totalsProvider = StreamProvider.autoDispose(
  (ref) => ref.watch(statsProvider).totals(),
);
final rankingProvider = StreamProvider.autoDispose(
  (ref) => ref.watch(statsProvider).top(),
);
final dailyProvider = StreamProvider.autoDispose.family<List<DayTime>, int>(
  (ref, n) => ref.watch(statsProvider).daily(n, DateTime.now()),
);
final launcherProvider = Provider<GameLauncher>((ref) {
  if (!Platform.isAndroid) {
    return UnavailableLauncher();
  }
  final runtime = ref.watch(runtimeProvider);
  final tracker = PlaytimeTracker(ref.watch(sessionsProvider), runtime.events);
  ref.onDispose(tracker.close);
  return UmeshuLauncher(ref.watch(gamesProvider), tracker, runtime: runtime);
});
final availableProvider = FutureProvider(
  (ref) => ref.watch(launcherProvider).isAvailable(),
);
final backendProvider = FutureProvider.autoDispose(
  (ref) => ref.watch(runtimeProvider).backendInfo(),
);
final httpProvider = Provider((ref) {
  final client = MobileHttpClient(
    http.Client(),
    version: ref.watch(versionProvider.future),
  );
  ref.onDispose(client.close);
  return client;
});
final versionProvider = FutureProvider(
  (ref) async => (await PackageInfo.fromPlatform()).version,
);
Future<File> _adultCoverFlag() async =>
    File('${(await getApplicationSupportDirectory()).path}/show-adult-covers');
final adultCoversProvider = FutureProvider(
  (ref) async => (await _adultCoverFlag()).exists(),
);
Future<void> setAdultCovers(bool enabled) async {
  final file = await _adultCoverFlag();
  if (enabled) {
    await file.create(recursive: true);
  } else if (await file.exists()) {
    await file.delete();
  }
}
