// MaterialApp.router is kept at the root for go_router, fl_chart, and Flutter's
// SDK localization delegates, while all UI surfaces and components use Forui.
// ignore: deprecated_member_use
import 'package:flutter/material.dart'
    show ColorScheme, MaterialApp, NoSplash, ThemeData;
import 'package:go_router/go_router.dart';

import '../features/game_detail/detail_page.dart';
import '../features/library/library_page.dart';
import '../features/settings/settings_page.dart';
import '../features/stats/stats_page.dart';
import 'theme.dart';
import 'widgets.dart';

final _router = GoRouter(
  routes: [
    ShellRoute(
      builder: (context, state, child) {
        const paths = ['/', '/stats', '/settings'];
        final labels = [
          context.strings.library,
          context.strings.stats,
          context.strings.settings,
        ];
        const icons = [
          FLucideIcons.bookOpen,
          FLucideIcons.chartColumn,
          FLucideIcons.settings,
        ];
        final current = paths.indexOf(state.uri.path);
        return FScaffold(
          childPad: false,
          footer: FBottomNavigationBar(
            index: current < 0 ? 0 : current,
            onChange: (index) => context.go(paths[index]),
            children: [
              for (var i = 0; i < paths.length; i++)
                FBottomNavigationBarItem(
                  icon: Icon(icons[i]),
                  label: Text(labels[i]),
                ),
            ],
          ),
          child: child,
        );
      },
      routes: [
        GoRoute(path: '/', builder: (_, _) => const LibraryPage()),
        GoRoute(path: '/stats', builder: (_, _) => const StatsPage()),
        GoRoute(path: '/settings', builder: (_, _) => const SettingsPage()),
      ],
    ),
    GoRoute(
      path: '/game/:id',
      builder: (_, state) => DetailPage(state.pathParameters['id']!),
    ),
  ],
);

class LunaBoxApp extends StatelessWidget {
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
  Widget build(BuildContext context) {
    return MaterialApp.router(
      title: 'LunaBox',
      debugShowCheckedModeBanner: false,
      routerConfig: _router,
      theme: _materialFallback(lunaLightTheme),
      darkTheme: _materialFallback(lunaDarkTheme),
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
        final theme = lunaThemeFor(MediaQuery.platformBrightnessOf(context));
        return FTheme(
          data: theme,
          child: FToaster(child: child!),
        );
      },
    );
  }
}
