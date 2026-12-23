import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../stores/stores.dart';
import '../domain/stats_models.dart';
import '../repositories/stats_repository.dart';

final statsProvider = Provider(
  (ref) => StatsRepository(ref.watch(databaseProvider)),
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
