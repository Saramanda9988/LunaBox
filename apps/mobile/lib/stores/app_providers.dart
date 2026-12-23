import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:http/http.dart' as http;
import 'package:package_info_plus/package_info_plus.dart';
import 'package:umeshu/umeshu.dart';

import '../db/db.dart';
import 'http_client.dart';

final databaseProvider = Provider<AppDatabase>(
  (ref) => throw StateError('Database required'),
);

final runtimeProvider = Provider((ref) => Umeshu.instance);

final versionProvider = FutureProvider(
  (ref) async => (await PackageInfo.fromPlatform()).version,
);

final httpProvider = Provider((ref) {
  final client = MobileHttpClient(
    http.Client(),
    version: ref.watch(versionProvider.future),
  );
  ref.onDispose(client.close);
  return client;
});
