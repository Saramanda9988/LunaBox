import 'dart:io';

import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../db/db.dart';
import '../../../stores/stores.dart';
import '../../library/library.dart';
import '../repositories/sessions_repository.dart';
import '../services/game_launcher.dart';
import '../services/luna_game_host.dart';
import '../services/playtime_tracker.dart';

final sessionsProvider = Provider(
  (ref) => SessionsRepository(ref.watch(databaseProvider)),
);

final recentProvider = StreamProvider.autoDispose
    .family<List<PlaySession>, String>(
      (ref, id) => ref.watch(sessionsProvider).recent(id),
    );

final timeProvider = StreamProvider.autoDispose.family<int, String>(
  (ref, id) => ref.watch(sessionsProvider).total(id),
);

final launcherProvider = Provider<GameLauncher>((ref) {
  if (!Platform.isAndroid) {
    return UnavailableLauncher();
  }
  final runtime = ref.watch(runtimeProvider);
  final tracker = PlaytimeTracker(
    ref.watch(sessionsProvider),
    LunaGameHost.events,
  );
  ref.onDispose(tracker.close);
  return UmeshuLauncher(
    ref.watch(gamesProvider),
    tracker,
    runtime: runtime,
    launchSession: LunaGameHost.launch,
  );
});

final availableProvider = FutureProvider(
  (ref) => ref.watch(launcherProvider).isAvailable(),
);

final backendProvider = FutureProvider(
  (ref) => ref.watch(runtimeProvider).backendInfo(),
);
