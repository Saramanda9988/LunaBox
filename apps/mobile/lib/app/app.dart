// MaterialApp.router is kept at the root for go_router, fl_chart, and Flutter's
// SDK localization delegates, while all UI surfaces and components use Forui.
// ignore: deprecated_member_use
import 'package:flutter/material.dart' show MaterialApp;
import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';

import '../l10n/l10n.dart';
import '../stores/stores.dart';
import '../theme/theme.dart';
import 'router.dart';

class LunaBoxApp extends ConsumerWidget {
  const LunaBoxApp({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final mode = ref.watch(appearanceProvider);
    final appLocale = ref.watch(localeProvider);
    final reduced = MediaQuery.disableAnimationsOf(context);
    return MaterialApp.router(
      title: 'LunaBox',
      debugShowCheckedModeBanner: false,
      routerConfig: appRouter,
      locale: appLocale.toLocale(),
      themeMode: mode,
      themeAnimationDuration: Duration.zero,
      theme: lunaMaterialLightTheme,
      darkTheme: lunaMaterialDarkTheme,
      localizationsDelegates: const [
        FLocalizations.delegate,
        ...Strings.localizationsDelegates,
      ],
      supportedLocales: const [Locale('zh'), Locale('en')],
      localeListResolutionCallback: (preferred, supported) {
        for (final locale in preferred ?? const <Locale>[]) {
          for (final match in supported) {
            if (locale.languageCode == match.languageCode) {
              return match;
            }
          }
        }
        return const Locale('zh');
      },
      builder: (context, child) {
        final brightness = switch (mode) {
          ThemeMode.system => MediaQuery.platformBrightnessOf(context),
          ThemeMode.dark => Brightness.dark,
          ThemeMode.light => Brightness.light,
        };
        return FBasicTheme(
          data: lunaThemeFor(brightness, reducedMotion: reduced),
          child: FToaster(child: child!),
        );
      },
    );
  }
}
