import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'app/app.dart';
import 'app/appearance.dart';
import 'app/providers.dart';
import 'data/db/database.dart';
import 'data/repositories/sessions.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  final db = AppDatabase();
  await SessionsRepository(db).recover();
  runApp(
    ProviderScope(
      overrides: [
        databaseProvider.overrideWithValue(db),
        initialAppearanceProvider.overrideWithValue(
          await loadAppearance(await appearanceFile()),
        ),
      ],
      child: const LunaBoxApp(),
    ),
  );
}
