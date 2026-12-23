// MaterialApp.router is kept at the root for go_router, fl_chart, and Flutter's
// SDK localization delegates, while all UI surfaces and components use Forui.
// ignore: deprecated_member_use
import 'package:flutter/material.dart'
    show ColorScheme, MaterialApp, NoSplash, ThemeData;
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../features/game_detail/detail_page.dart';
import '../features/library/library_page.dart';
import '../features/settings/settings_page.dart';
import '../features/stats/stats_page.dart';
import 'appearance.dart';
import 'theme.dart';
import 'widgets.dart';

CustomTransitionPage<void> _tab(
  BuildContext context,
  GoRouterState state,
  Widget child,
) {
  final duration = motionDuration(context, feedbackDuration);
  return CustomTransitionPage<void>(
    key: state.pageKey,
    transitionDuration: duration,
    reverseTransitionDuration: duration,
    transitionsBuilder: (_, animation, _, child) => FadeTransition(
      opacity: animation.drive(CurveTween(curve: Curves.easeOut)),
      child: child,
    ),
    child: child,
  );
}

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
                  icon: AnimatedContainer(
                    duration: motionDuration(context),
                    curve: Curves.easeOut,
                    width: 52,
                    height: 28,
                    decoration: BoxDecoration(
                      color: context.theme.colors.primary.withValues(
                        alpha: i == current ? .12 : 0,
                      ),
                      borderRadius: context.theme.style.borderRadius.pill,
                    ),
                    child: Icon(icons[i], size: 21),
                  ),
                  label: Text(labels[i]),
                ),
            ],
          ),
          child: child,
        );
      },
      routes: [
        GoRoute(
          path: '/',
          pageBuilder: (context, state) =>
              _tab(context, state, const LibraryPage()),
        ),
        GoRoute(
          path: '/stats',
          pageBuilder: (context, state) =>
              _tab(context, state, const StatsPage()),
        ),
        GoRoute(
          path: '/settings',
          pageBuilder: (context, state) =>
              _tab(context, state, const SettingsPage()),
        ),
      ],
    ),
    GoRoute(
      path: '/game/:id',
      builder: (_, state) => DetailPage(state.pathParameters['id']!),
    ),
  ],
);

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
      routerConfig: _router,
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
