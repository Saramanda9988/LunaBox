// MaterialApp.router is kept at the root for go_router, fl_chart, and Flutter's
// SDK localization delegates, while all UI surfaces and components use Forui.
// ignore: deprecated_member_use
import 'package:flutter/material.dart'
    show ColorScheme, MaterialApp, NoSplash, ThemeData;
import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';

import '../l10n/l10n.dart';
import '../stores/stores.dart';
import '../theme/theme.dart';
import 'router.dart';

class LunaBoxApp extends ConsumerWidget {
  const LunaBoxApp({super.key});

  ThemeData _materialFallback(FThemeData theme) {
    final c = theme.colors;
    return ThemeData(
      brightness: c.brightness,
      scaffoldBackgroundColor: c.background,
      splashFactory: NoSplash.splashFactory,
      colorScheme: ColorScheme(
        brightness: c.brightness,
        primary: c.primary,
        onPrimary: c.primaryForeground,
        secondary: c.secondary,
        onSecondary: c.secondaryForeground,
        error: c.error,
        onError: c.errorForeground,
        surface: c.background,
        onSurface: c.foreground,
      ),
    );
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final appearance = ref.watch(appearanceProvider);
    final reduced = MediaQuery.disableAnimationsOf(context);
    final duration = reduced ? Duration.zero : transitionDuration;
    final light = lunaThemeFor(
      Brightness.light,
      accent: appearance.accent,
      radius: appearance.radius,
      reducedMotion: reduced,
    );
    final dark = lunaThemeFor(
      Brightness.dark,
      accent: appearance.accent,
      radius: appearance.radius,
      reducedMotion: reduced,
    );
    return MaterialApp.router(
      title: 'LunaBox',
      debugShowCheckedModeBanner: false,
      routerConfig: appRouter,
      themeMode: appearance.mode,
      themeAnimationDuration: duration,
      theme: _materialFallback(light),
      darkTheme: _materialFallback(dark),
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
        final theme = switch (appearance.mode) {
          ThemeMode.system =>
            MediaQuery.platformBrightnessOf(context) == Brightness.dark
                ? dark
                : light,
          ThemeMode.dark => dark,
          ThemeMode.light => light,
        };
        return FTheme(
          data: theme,
          motion: FThemeMotion(duration: duration, curve: Curves.easeOut),
          child: FToaster(child: child!),
        );
      },
    );
  }
}
