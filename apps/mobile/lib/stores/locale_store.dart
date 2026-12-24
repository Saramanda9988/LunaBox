import 'dart:convert';
import 'dart:io';
import 'dart:ui' show Locale;

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:path_provider/path_provider.dart';

enum AppLocale {
  system,
  zh,
  en;

  Locale? toLocale() => switch (this) {
    AppLocale.system => null,
    AppLocale.zh => const Locale('zh'),
    AppLocale.en => const Locale('en'),
  };
}

const defaultAppLocale = AppLocale.system;

Future<File> localeFile() async =>
    File('${(await getApplicationSupportDirectory()).path}/locale.json');

Future<AppLocale> loadLocale(File file) async {
  try {
    if (await file.exists()) {
      final json = jsonDecode(await file.readAsString());
      if (json case {'locale': String value}) {
        return AppLocale.values.asNameMap()[value] ?? defaultAppLocale;
      }
    }
  } on IOException {
    return defaultAppLocale;
  } on FormatException {
    return defaultAppLocale;
  }
  return defaultAppLocale;
}

Future<void> saveLocale(File file, AppLocale locale) async {
  await file.writeAsString(jsonEncode({'locale': locale.name}));
}

final saveLocaleProvider = Provider<Future<void> Function(AppLocale)>(
  (ref) =>
      (locale) async => saveLocale(await localeFile(), locale),
);

final initialLocaleProvider = Provider((ref) => defaultAppLocale);

final localeProvider = NotifierProvider<LocaleController, AppLocale>(
  LocaleController.new,
);

class LocaleController extends Notifier<AppLocale> {
  Future<void> _pending = Future.value();

  @override
  AppLocale build() => ref.watch(initialLocaleProvider);

  Future<void> setLocale(AppLocale locale) {
    if (state == locale) return _pending;
    state = locale;
    final persist = ref.read(saveLocaleProvider);
    final save = _pending.then((_) => persist(locale));
    _pending = save.catchError((Object _) {});
    return save;
  }
}
