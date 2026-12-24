import 'package:drift/native.dart';
// ignore: deprecated_member_use
import 'package:flutter/material.dart' show MaterialApp;
import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:forui/forui.dart';
import 'package:lunabox_mobile/db/db.dart';
import 'package:lunabox_mobile/features/game_detail/game_detail.dart';
import 'package:lunabox_mobile/features/launcher/launcher.dart';
import 'package:lunabox_mobile/features/library/library.dart';
import 'package:lunabox_mobile/l10n/l10n.dart';
import 'package:lunabox_mobile/stores/stores.dart';
import 'package:lunabox_mobile/theme/theme.dart';

void main() {
  testWidgets(
    'game detail page renders hero metadata, action bar and secondary tabs',
    (tester) async {
      final db = AppDatabase(NativeDatabase.memory());
      addTearDown(db.close);
      final games = GamesRepository(db);
      final id = (await games.importFolder(
        '/games/Mahoyo',
        '魔法使之夜',
        'mahoyo.exe',
      ))!;
      await games.bind(
        id,
        const Metadata(
          id: 'v777',
          name: 'Witch on the Holy Night',
          source: 'vndb',
          aliases: ['魔法使之夜', '魔法使いの夜'],
          company: 'TYPE-MOON',
          released: '2012-04-12',
          summary: 'A tale of two witches and a boy in late 1980s Japan.',
          rating: 9.2,
        ),
        '',
      );
      final game = (await games.byDirectory('/games/Mahoyo'))!;

      await tester.pumpWidget(
        ProviderScope(
          overrides: [
            databaseProvider.overrideWithValue(db),
            gameProvider(id).overrideWith((ref) => Stream.value(game)),
            timeProvider(id).overrideWith((ref) => Stream.value(3660)),
            recentProvider(id).overrideWith((ref) => Stream.value(const [])),
            availableProvider.overrideWith((ref) => true),
            adultCoversProvider.overrideWith((ref) => false),
          ],
          child: MaterialApp(
            locale: const Locale('zh'),
            localizationsDelegates: const [
              FLocalizations.delegate,
              ...Strings.localizationsDelegates,
            ],
            supportedLocales: const [Locale('zh'), Locale('en')],
            builder: (context, child) => FBasicTheme(
              data: lunaDarkTheme,
              child: FToaster(child: child!),
            ),
            home: DetailPage(id),
          ),
        ),
      );
      await tester.pumpAndSettle();

      // Hero: title, aliases subtitle, company, release date, rating, action bar.
      expect(find.byType(Cover), findsOneWidget);
      expect(find.text('Witch on the Holy Night'), findsOneWidget);
      expect(find.text('魔法使之夜 · 魔法使いの夜'), findsOneWidget);
      expect(find.text('TYPE-MOON'), findsWidgets);
      expect(find.text('2012-04-12'), findsWidgets);
      expect(find.text('9.2'), findsOneWidget);
      expect(find.text('启动游戏'), findsOneWidget);
      expect(find.text('未开始'), findsOneWidget);

      // Secondary tabs: 概览, 启动配置, 游玩数据.
      expect(find.text('概览'), findsOneWidget);
      expect(find.text('启动配置'), findsOneWidget);
      expect(find.text('游玩数据'), findsOneWidget);
      expect(find.textContaining('late 1980s Japan'), findsOneWidget);

      // Switch to 启动配置 tab -> inline launch settings form renders.
      await tester.tap(find.text('启动配置'));
      await tester.pumpAndSettle();
      expect(find.text('触控与悬浮控制栏'), findsOneWidget);
      expect(find.text('保存'), findsOneWidget);

      // Switch to 游玩数据 tab -> playtime summary & sessions render.
      await tester.tap(find.text('游玩数据'));
      await tester.pumpAndSettle();
      expect(find.text('总游玩时长'), findsOneWidget);
      expect(find.text('1 小时 1 分钟'), findsOneWidget);
      expect(find.text('暂无游玩记录'), findsOneWidget);
    },
  );
}
