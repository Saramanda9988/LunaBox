import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:lunabox_mobile/app/app.dart';
import 'package:lunabox_mobile/features/launcher/launcher.dart';
import 'package:lunabox_mobile/features/library/library.dart';
import 'package:lunabox_mobile/features/statistics/statistics.dart';
import 'package:lunabox_mobile/stores/stores.dart';

void main() {
  testWidgets('Chinese empty library and all navigation destinations', (
    tester,
  ) async {
    tester.platformDispatcher.localesTestValue = const [Locale('zh')];
    addTearDown(tester.platformDispatcher.clearLocalesTestValue);
    await tester.pumpWidget(
      ProviderScope(
        overrides: [
          libraryProvider.overrideWith((ref) => Stream.value([])),
          lastPlayedProvider.overrideWith((ref) => Stream.value(const {})),
          totalsProvider.overrideWith(
            (ref) => Stream.value((seconds: 0, games: 0, sessions: 0)),
          ),
          rankingProvider.overrideWith((ref) => Stream.value([])),
          dailyProvider(7).overrideWith((ref) => Stream.value([])),
          availableProvider.overrideWith((ref) => false),
          versionProvider.overrideWith((ref) => '1.2.3'),
          adultCoversProvider.overrideWith((ref) => false),
        ],
        child: const LunaBoxApp(),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('游戏库为空'), findsOneWidget);
    expect(find.text('游戏库'), findsWidgets);
    expect(find.text('统计'), findsOneWidget);
    expect(find.text('设置'), findsOneWidget);
    expect(find.text('导入文件夹'), findsOneWidget);
    await tester.tap(find.text('统计'));
    await tester.pumpAndSettle();
    expect(find.text('总游玩时长'), findsOneWidget);
    expect(find.text('0 秒'), findsOneWidget);
    await tester.tap(find.text('设置'));
    await tester.pumpAndSettle();
    expect(find.text('Umeshu 运行环境'), findsOneWidget);
    expect(find.text('外观'), findsOneWidget);
    await tester.drag(find.byType(ListView).first, const Offset(0, -450));
    await tester.pumpAndSettle();
    expect(find.text('LunaBox 1.2.3'), findsOneWidget);
    await tester.tap(find.text('游戏库'));
    await tester.pumpAndSettle();
    expect(find.text('游戏库为空'), findsOneWidget);
  });
}
