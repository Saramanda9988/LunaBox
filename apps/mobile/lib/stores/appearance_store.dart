import 'dart:convert';
import 'dart:io';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:path_provider/path_provider.dart';

import '../theme/theme.dart';

const defaultThemeMode = ThemeMode.system;

Future<File> appearanceFile() async =>
    File('${(await getApplicationSupportDirectory()).path}/appearance.json');

Future<ThemeMode> loadAppearance(File file) async {
  try {
    if (await file.exists()) {
      final json = jsonDecode(await file.readAsString());
      if (json case {'mode': String mode}) {
        return ThemeMode.values.asNameMap()[mode] ?? defaultThemeMode;
      }
    }
  } on IOException {
    return defaultThemeMode;
  } on FormatException {
    return defaultThemeMode;
  }
  return defaultThemeMode;
}

Future<void> saveAppearance(File file, ThemeMode mode) async {
  await file.writeAsString(jsonEncode({'mode': mode.name}));
}

final saveAppearanceProvider = Provider<Future<void> Function(ThemeMode)>(
  (ref) =>
      (mode) async => saveAppearance(await appearanceFile(), mode),
);

final initialAppearanceProvider = Provider((ref) => defaultThemeMode);

final appearanceProvider = NotifierProvider<AppearanceController, ThemeMode>(
  AppearanceController.new,
);

class AppearanceController extends Notifier<ThemeMode> {
  Future<void> _pending = Future.value();

  @override
  ThemeMode build() => ref.watch(initialAppearanceProvider);

  Future<void> setMode(ThemeMode mode) {
    if (state == mode) return _pending;
    state = mode;
    // Serialize writes so an older selection cannot overwrite a newer one.
    final persist = ref.read(saveAppearanceProvider);
    final save = _pending.then((_) => persist(mode));
    _pending = save.catchError((Object _) {});
    return save;
  }
}
