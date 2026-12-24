import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'app/app.dart';
import 'db/db.dart';
import 'features/launcher/launcher.dart';
import 'stores/stores.dart';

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
        initialLocaleProvider.overrideWithValue(
          await loadLocale(await localeFile()),
        ),
        initialLibrarySortProvider.overrideWithValue(
          await loadLibrarySort(await librarySortFile()),
        ),
      ],
      child: const LunaBoxApp(),
    ),
  );
}
