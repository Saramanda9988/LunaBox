import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:drift/native.dart';
// ignore: deprecated_member_use
import 'package:flutter/material.dart' show MaterialApp;
import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:forui/forui.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:lunabox_mobile/components/ui/ui.dart';
import 'package:lunabox_mobile/db/db.dart';
import 'package:lunabox_mobile/features/game_detail/game_detail.dart';
import 'package:lunabox_mobile/features/launcher/launcher.dart';
import 'package:lunabox_mobile/features/library/library.dart';
import 'package:lunabox_mobile/l10n/l10n.dart';
import 'package:lunabox_mobile/stores/stores.dart';
import 'package:lunabox_mobile/theme/theme.dart';

// Minimal valid 1x1 transparent PNG.
const _png1x1 = <int>[
  0x89,
  0x50,
  0x4e,
  0x47,
  0x0d,
  0x0a,
  0x1a,
  0x0a,
  0x00,
  0x00,
  0x00,
  0x0d,
  0x49,
  0x48,
  0x44,
  0x52,
  0x00,
  0x00,
  0x00,
  0x01,
  0x00,
  0x00,
  0x00,
  0x01,
  0x08,
  0x06,
  0x00,
  0x00,
  0x00,
  0x1f,
  0x15,
  0xc4,
  0x89,
  0x00,
  0x00,
  0x00,
  0x0a,
  0x49,
  0x44,
  0x41,
  0x54,
  0x78,
  0x9c,
  0x63,
  0x00,
  0x01,
  0x00,
  0x00,
  0x05,
  0x00,
  0x01,
  0x0d,
  0x0a,
  0x2d,
  0xb4,
  0x00,
  0x00,
  0x00,
  0x00,
  0x49,
  0x45,
  0x4e,
  0x44,
  0xae,
  0x42,
  0x60,
  0x82,
];

// Same PNG with a trailing marker byte so tests distinguish original vs thumb.
final _fullPng = Uint8List.fromList([..._png1x1, 0x42]);
final _thumbPng = Uint8List.fromList(_png1x1);

void main() {
  test('RemoteImageCache deduplicates requests and persists to disk', () async {
    final dir = await Directory.systemTemp.createTemp('lunabox-img-cache');
    addTearDown(() => dir.delete(recursive: true));
    var hits = 0;
    final client = MockClient((_) async {
      hits++;
      return http.Response.bytes(_fullPng, 200);
    });
    addTearDown(client.close);

    final cache1 = RemoteImageCache(client, directory: () async => dir);
    final results = await Future.wait([
      cache1.get('https://example.org/a.png'),
      cache1.get('https://example.org/a.png'),
    ]);
    expect(hits, 1);
    expect(results[0], _fullPng);
    expect(cache1.peek('https://example.org/a.png'), _fullPng);

    // Wait briefly for fire-and-forget disk write, then verify cold cache hits disk.
    await Future<void>.delayed(const Duration(milliseconds: 50));
    final cache2 = RemoteImageCache(client, directory: () async => dir);
    final fromDisk = await cache2.get('https://example.org/a.png');
    expect(hits, 1);
    expect(fromDisk, _fullPng);
  });

  testWidgets(
    'game detail page renders hero, screenshots viewer toolbar, and debounced launch config',
    (tester) async {
      final db = AppDatabase(NativeDatabase.memory());
      addTearDown(db.close);
      final httpClient = MobileHttpClient(
        MockClient((request) async {
          final isThumb = request.url.path.contains('_t.png');
          return http.Response.bytes(isThumb ? _thumbPng : _fullPng, 200);
        }),
        version: Future.value('1.0.0'),
      );
      addTearDown(httpClient.close);

      Uint8List? savedBytes;
      String? savedName;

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
          screenshots: [
            GameScreenshot(
              url: 'https://example.org/mahoyo_1.png',
              thumbnailUrl: 'https://example.org/mahoyo_1_t.png',
            ),
            GameScreenshot(
              url: 'https://example.org/mahoyo_2.png',
              thumbnailUrl: 'https://example.org/mahoyo_2_t.png',
            ),
          ],
        ),
        '',
      );
      final game = (await games.byDirectory('/games/Mahoyo'))!;

      await tester.pumpWidget(
        ProviderScope(
          overrides: [
            databaseProvider.overrideWithValue(db),
            httpProvider.overrideWithValue(httpClient),
            imageCacheProvider.overrideWithValue(
              RemoteImageCache(httpClient, useDiskCache: false),
            ),
            gallerySaverProvider.overrideWithValue((bytes, {baseName}) async {
              savedBytes = bytes;
              savedName = baseName;
              return '/Pictures/LunaBox/saved.png';
            }),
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

      // Overview: summary + screenshots gallery + tap opens ImageViewer.
      expect(find.text('概览'), findsOneWidget);
      expect(find.text('启动配置'), findsOneWidget);
      expect(find.text('游玩数据'), findsOneWidget);
      expect(find.textContaining('late 1980s Japan'), findsOneWidget);
      expect(find.text('截图'), findsOneWidget);

      await tester.scrollUntilVisible(
        find.text('截图'),
        150,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.pumpAndSettle();

      // Tap first screenshot to open ImageViewer.
      final images = find.byType(Image);
      expect(images, findsWidgets);
      await tester.tap(images.first);
      await tester.pumpAndSettle();
      expect(find.byType(ImageViewer), findsOneWidget);
      expect(find.text('1 / 2'), findsOneWidget);

      // Bottom capsule toolbar: zoom in, zoom out, reset, save original image.
      expect(find.bySemanticsLabel('放大'), findsOneWidget);
      expect(find.bySemanticsLabel('缩小'), findsOneWidget);
      expect(find.bySemanticsLabel('还原'), findsOneWidget);
      expect(find.bySemanticsLabel('保存到相册'), findsOneWidget);

      await tester.tap(find.bySemanticsLabel('放大'));
      await tester.pumpAndSettle();
      await tester.tap(find.bySemanticsLabel('还原'));
      await tester.pumpAndSettle();

      await tester.tap(find.bySemanticsLabel('保存到相册'));
      await tester.pumpAndSettle();
      expect(savedBytes, _fullPng);
      expect(savedName, contains('Witch on the Holy Night'));
      expect(find.text('已保存到相册'), findsOneWidget);

      // Clear toast timers cleanly.
      await tester.pump(const Duration(seconds: 4));

      // Close ImageViewer.
      await tester.tap(find.bySemanticsLabel('关闭'));
      await tester.pumpAndSettle();
      expect(find.byType(ImageViewer), findsNothing);

      // Switch to 启动配置 tab -> unified panel without removed controls or Save button.
      await tester.scrollUntilVisible(
        find.text('启动配置'),
        -200,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.pumpAndSettle();
      await tester.tap(find.text('启动配置'));
      await tester.pumpAndSettle();
      expect(find.text('超分辨率'), findsOneWidget);
      expect(find.text('高级设置'), findsOneWidget);
      expect(find.text('游戏内悬浮控制栏'), findsNothing);
      expect(find.text('快进键（Ctrl）模式'), findsNothing);
      expect(find.text('保存'), findsNothing);

      // Select FSR 1.0 upscaler -> auto-saves after debounce without clicking Save.
      await tester.scrollUntilVisible(
        find.text('关闭'),
        150,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.pumpAndSettle();
      await tester.tap(find.text('关闭').first);
      await tester.pumpAndSettle();
      expect(find.text('FSR 1.0 (2x)'), findsOneWidget);
      await tester.tap(find.text('FSR 1.0 (2x)'));
      await tester.pumpAndSettle();
      expect(find.text('Anime4K Fast (2x)'), findsNothing);
      expect(find.text('FSR 1.0 (2x)'), findsOneWidget);
      expect((await games.profile(id)).settingsJson, isNull);

      await tester.pump(const Duration(milliseconds: 550));
      await tester.pumpAndSettle();
      final saved = await games.profile(id);
      expect(saved.settingsJson, isNotNull);
      expect(jsonDecode(saved.settingsJson!), containsPair('upscaler', 'fsr1'));

      // Switch to 游玩数据 tab -> playtime summary & sessions render.
      await tester.scrollUntilVisible(
        find.text('游玩数据'),
        -150,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.pumpAndSettle();
      await tester.tap(find.text('游玩数据'));
      await tester.pumpAndSettle();
      expect(find.text('总游玩时长'), findsOneWidget);
      expect(find.text('1 小时 1 分钟'), findsOneWidget);
      expect(find.text('暂无游玩记录'), findsOneWidget);
    },
  );
}
