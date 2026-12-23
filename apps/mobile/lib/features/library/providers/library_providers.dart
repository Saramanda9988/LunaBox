import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../db/db.dart';
import '../../../stores/stores.dart';
import '../repositories/games_repository.dart';

final gamesProvider = Provider(
  (ref) => GamesRepository(ref.watch(databaseProvider)),
);

final libraryProvider = StreamProvider(
  (ref) => ref.watch(gamesProvider).watchAll(),
);

final lastPlayedProvider = StreamProvider<Map<String, DateTime>>(
  (ref) => ref.watch(gamesProvider).watchLastPlayed(),
);

final gameProvider = StreamProvider.autoDispose.family<Game?, String>(
  (ref, id) => ref.watch(gamesProvider).watch(id),
);
