import 'package:go_router/go_router.dart';

import '../features/library/library_page.dart';
import '../features/game_detail/detail_page.dart';
import '../features/stats/stats_page.dart';
import '../features/settings/settings_page.dart';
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
          Icons.auto_stories_outlined,
          Icons.bar_chart_outlined,
          Icons.settings_outlined,
        ];
        return Scaffold(
          body: child,
          bottomNavigationBar: NavigationBar(
            selectedIndex: paths.indexOf(state.uri.path),
            onDestinationSelected: (index) => context.go(paths[index]),
            destinations: [
              for (var i = 0; i < paths.length; i++)
                NavigationDestination(icon: Icon(icons[i]), label: labels[i]),
            ],
          ),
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
  @override
  Widget build(BuildContext context) {
    ThemeData theme(Brightness brightness) => ThemeData(
      colorScheme: ColorScheme.fromSeed(
        seedColor: const Color(0xFF526C60),
        brightness: brightness,
      ),
      useMaterial3: true,
    );
    return MaterialApp.router(
      title: 'LunaBox',
      debugShowCheckedModeBanner: false,
      routerConfig: _router,
      theme: theme(Brightness.light),
      darkTheme: theme(Brightness.dark),
      localizationsDelegates: Strings.localizationsDelegates,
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
    );
  }
}
