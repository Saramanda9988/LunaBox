import 'dart:convert';
import 'dart:io';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:path_provider/path_provider.dart';

import '../theme/theme.dart';

typedef Appearance = ({ThemeMode mode, Accent accent, int radius});

const defaultAppearance = (
  mode: ThemeMode.system,
  accent: Accent.iceBlue,
  radius: 16,
);

Future<File> appearanceFile() async =>
    File('${(await getApplicationSupportDirectory()).path}/appearance.json');

Future<Appearance> loadAppearance(File file) async {
  try {
    if (await file.exists()) {
      final json = jsonDecode(await file.readAsString());
      if (json case {
        'mode': String mode,
        'accent': String accent,
        'radius': int radius,
      }) {
        return (
          mode: ThemeMode.values.asNameMap()[mode] ?? defaultAppearance.mode,
          accent: Accent.values.asNameMap()[accent] ?? defaultAppearance.accent,
          radius: radius.clamp(4, 24),
        );
      }
    }
  } on IOException {
    return defaultAppearance;
  } on FormatException {
    return defaultAppearance;
  }
  return defaultAppearance;
}

Future<void> saveAppearance(File file, Appearance appearance) async {
  await file.writeAsString(
    jsonEncode({
      'mode': appearance.mode.name,
      'accent': appearance.accent.name,
      'radius': appearance.radius,
    }),
  );
}

final saveAppearanceProvider = Provider<Future<void> Function(Appearance)>(
  (ref) =>
      (appearance) async => saveAppearance(await appearanceFile(), appearance),
);

final initialAppearanceProvider = Provider((ref) => defaultAppearance);

final appearanceProvider = NotifierProvider<AppearanceController, Appearance>(
  AppearanceController.new,
);

class AppearanceController extends Notifier<Appearance> {
  Future<void> _pending = Future.value();

  @override
  Appearance build() => ref.watch(initialAppearanceProvider);

  Future<void> update({ThemeMode? mode, Accent? accent, int? radius}) {
    final next = (
      mode: mode ?? state.mode,
      accent: accent ?? state.accent,
      radius: radius ?? state.radius,
    );
    state = next;
    // Serialize writes so an older selection cannot overwrite a newer one.
    final persist = ref.read(saveAppearanceProvider);
    final save = _pending.then((_) => persist(next));
    _pending = save.catchError((Object _) {});
    return save;
  }
}
