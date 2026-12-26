import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';
import 'package:go_router/go_router.dart';

import '../components/ui/ui.dart';
import '../features/game_detail/game_detail.dart';
import '../features/library/library.dart';
import '../features/settings/settings.dart';
import '../features/statistics/statistics.dart';
import '../l10n/l10n.dart';
import '../theme/theme.dart';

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

final appRouter = GoRouter(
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
        return IgnoreKeyboardInsets(
          child: FScaffold(
            resizeToAvoidBottomInset: false,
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
          ),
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
    GoRoute(
      path: '/settings/runtime',
      builder: (_, _) => const RuntimeScreen(),
    ),
  ],
);
