import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:forui/forui.dart';
import 'package:lunabox_mobile/app/app.dart';
import 'package:lunabox_mobile/db/db.dart';
import 'package:lunabox_mobile/features/launcher/launcher.dart';
import 'package:lunabox_mobile/features/library/library.dart';
import 'package:lunabox_mobile/stores/stores.dart';
import 'package:lunabox_mobile/theme/theme.dart';

Game _game(int index) => Game(
  id: '$index',
  name: '游戏 ${index.toString().padLeft(2, '0')}',
  aliases: '[]',
  coverUrl: '',
  coverSourceUrl: '',
  screenshots: '[]',
  company: index == 0 ? '' : 'Studio ${index.toString().padLeft(2, '0')}',
  summary: '',
  releaseDate: '',
  path: 'app.exe',
  gameDirectory: 'games/$index',
  status: index == 1 ? 'playing' : 'not_started',
  sourceType: 'local',
  createdAt: DateTime.utc(2026, 1, 1 + index),
  updatedAt: DateTime.utc(2026, 1, 1 + index),
  isNsfw: index == 2,
  metadataLocked: false,
);

void main() {
  test(
    'appearance persists the last mode and tolerates invalid or legacy data',
    () async {
      final directory = await Directory.systemTemp.createTemp();
      addTearDown(() => directory.delete(recursive: true));
      final file = File('${directory.path}/appearance.json');
      expect(await loadAppearance(file), defaultThemeMode);
      await file.writeAsString('{');
      expect(await loadAppearance(file), defaultThemeMode);
      await file.writeAsString('{"accent":"old","mode":"light","radius":80}');
      expect(await loadAppearance(file), ThemeMode.light);
      final container = ProviderContainer.test(
        overrides: [
          saveAppearanceProvider.overrideWithValue(
            (value) => saveAppearance(file, value),
          ),
        ],
      );
      final controller = container.read(appearanceProvider.notifier);
      await Future.wait([
        controller.setMode(ThemeMode.light),
        controller.setMode(ThemeMode.dark),
      ]);
      expect(await loadAppearance(file), ThemeMode.dark);
    },
  );

  test('locale persists the last choice and tolerates invalid data', () async {
    final directory = await Directory.systemTemp.createTemp();
    addTearDown(() => directory.delete(recursive: true));
    final file = File('${directory.path}/locale.json');
    expect(await loadLocale(file), defaultAppLocale);
    await file.writeAsString('{');
    expect(await loadLocale(file), defaultAppLocale);
    final container = ProviderContainer.test(
      overrides: [
        saveLocaleProvider.overrideWithValue(
          (value) => saveLocale(file, value),
        ),
      ],
    );
    final controller = container.read(localeProvider.notifier);
    await Future.wait([
      controller.setLocale(AppLocale.zh),
      controller.setLocale(AppLocale.en),
    ]);
    expect(await loadLocale(file), AppLocale.en);
  });

  test('library sort persists choices and orders games accurately', () async {
    final directory = await Directory.systemTemp.createTemp();
    addTearDown(() => directory.delete(recursive: true));
    final file = File('${directory.path}/library-sort.json');
    expect(await loadLibrarySort(file), defaultLibrarySort);
    await file.writeAsString('{');
    expect(await loadLibrarySort(file), defaultLibrarySort);

    final container = ProviderContainer.test(
      overrides: [
        saveLibrarySortProvider.overrideWithValue(
          (value) => saveLibrarySort(file, value),
        ),
      ],
    );
    final controller = container.read(librarySortProvider.notifier);
    await controller.setField(LibrarySortField.name);
    await controller.setDirection(LibrarySortDirection.ascending);
    expect(await loadLibrarySort(file), (
      field: LibrarySortField.name,
      direction: LibrarySortDirection.ascending,
    ));

    final games = [_game(0), _game(1), _game(2)];
    final byRecent = sortLibraryGames(
      games,
      (
        field: LibrarySortField.recentlyPlayed,
        direction: LibrarySortDirection.descending,
      ),
      lastPlayed: {'0': DateTime.utc(2026, 6, 1)},
    );
    expect(byRecent.map((g) => g.id), ['0', '2', '1']);

    final byAddedAsc = sortLibraryGames(games, (
      field: LibrarySortField.addedAt,
      direction: LibrarySortDirection.ascending,
    ));
    expect(byAddedAsc.map((g) => g.id), ['0', '1', '2']);
  });

  testWidgets('library grid, sort dropdown, dark mode and appearance switch', (
    tester,
  ) async {
    tester.platformDispatcher.localesTestValue = const [Locale('zh')];
    tester.platformDispatcher.platformBrightnessTestValue = Brightness.dark;
    addTearDown(tester.platformDispatcher.clearAllTestValues);
    tester.view.devicePixelRatio = 1;
    tester.view.physicalSize = const Size(390, 844);
    addTearDown(tester.view.reset);

    var savedMode = defaultThemeMode;
    var savedLocale = defaultAppLocale;
    var savedSort = defaultLibrarySort;
    await tester.pumpWidget(
      ProviderScope(
        overrides: [
          saveAppearanceProvider.overrideWithValue((value) async {
            savedMode = value;
          }),
          saveLocaleProvider.overrideWithValue((value) async {
            savedLocale = value;
          }),
          saveLibrarySortProvider.overrideWithValue((value) async {
            savedSort = value;
          }),
          libraryProvider.overrideWith(
            (ref) => Stream.value(List.generate(18, _game)),
          ),
          lastPlayedProvider.overrideWith((ref) => Stream.value(const {})),
          availableProvider.overrideWith((ref) => false),
          versionProvider.overrideWith((ref) => '1.2.3'),
          adultCoversProvider.overrideWith((ref) => false),
        ],
        child: const LunaBoxApp(),
      ),
    );
    await tester.pumpAndSettle();

    // Status filter bar and cover status badge are removed from library home.
    expect(find.text('未开始'), findsNothing);
    expect(find.text('已通关'), findsNothing);

    final covers = find.byType(Cover);
    final size = tester.getSize(covers.first);
    expect(size.aspectRatio, closeTo(2 / 3, .001));
    expect(
      tester.getTopLeft(covers.at(2)).dy,
      tester.getTopLeft(covers.first).dy,
    );
    expect(
      tester.getTopLeft(covers.at(3)).dy,
      greaterThan(tester.getTopLeft(covers.first).dy),
    );
    expect(
      tester.element(covers.first).theme.colors.brightness,
      Brightness.dark,
    );

    // Open sort dropdown menu next to the add button.
    await tester.tap(find.bySemanticsLabel('排序依据'));
    await tester.pumpAndSettle();
    expect(find.text('排序依据'), findsOneWidget);
    expect(find.text('添加顺序'), findsOneWidget);
    expect(find.text('最近游玩'), findsOneWidget);
    expect(find.text('游戏名称'), findsOneWidget);
    expect(find.text('开发商'), findsOneWidget);
    expect(find.text('排列方向'), findsOneWidget);
    expect(find.text('升序'), findsOneWidget);
    expect(find.text('降序'), findsOneWidget);

    await tester.tap(find.text('游戏名称'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('升序'));
    await tester.pumpAndSettle();
    expect(savedSort, (
      field: LibrarySortField.name,
      direction: LibrarySortDirection.ascending,
    ));
    // Close dropdown menu by tapping outside.
    await tester.tapAt(const Offset(20, 400));
    await tester.pumpAndSettle();
    expect(find.text('本地游戏'), findsOneWidget);
    expect(find.text('Studio 01'), findsOneWidget);

    // Long press still opens game action sheet with status option.
    await tester.longPress(covers.first);
    await tester.pumpAndSettle();
    expect(find.text('游玩状态'), findsOneWidget);
    await tester.tap(find.text('游玩状态'));
    await tester.pumpAndSettle();
    expect(find.text('放弃'), findsWidgets);
    await tester.tapAt(const Offset(10, 10));
    await tester.pumpAndSettle();

    // Search and clear filters.
    await tester.enterText(find.byType(EditableText), 'Missing');
    await tester.pumpAndSettle();
    await tester.tap(find.text('清除筛选'));
    await tester.pumpAndSettle();
    expect(covers, findsWidgets);
    await tester.enterText(find.byType(EditableText), 'STUDIO 02');
    await tester.pumpAndSettle();
    expect(covers, findsOneWidget);
    expect(find.byType(ImageFiltered), findsOneWidget);
    await tester.enterText(find.byType(EditableText), '');
    await tester.pumpAndSettle();

    // Responsive grid checks.
    tester.view.physicalSize = const Size(541, 1032);
    await tester.pumpAndSettle();
    expect(
      tester.getTopLeft(covers.at(3)).dy,
      greaterThan(tester.getTopLeft(covers.first).dy),
    );
    tester.view.physicalSize = const Size(768, 1024);
    await tester.pumpAndSettle();
    expect(
      tester.getTopLeft(covers.at(4)).dy,
      tester.getTopLeft(covers.first).dy,
    );
    tester.view.physicalSize = const Size(320, 720);
    tester.platformDispatcher.textScaleFactorTestValue = 1.5;
    await tester.pumpAndSettle();
    expect(tester.takeException(), isNull);
    tester.platformDispatcher.textScaleFactorTestValue = 1;
    tester.view.physicalSize = const Size(390, 844);
    await tester.pumpAndSettle();

    // Settings page: theme & language entry rows open bottom sheets, runtime opens its own screen.
    await tester.tap(find.text('设置'));
    await tester.pumpAndSettle();
    expect(find.text('主题'), findsOneWidget);
    expect(find.text('语言'), findsOneWidget);
    expect(find.byType(FSlider), findsNothing);

    await tester.tap(find.text('主题'));
    await tester.pumpAndSettle();
    expect(find.text('选择主题'), findsOneWidget);
    await tester.tap(find.text('浅色'));
    await tester.pumpAndSettle();
    expect(savedMode, ThemeMode.light);
    expect(
      tester.element(find.text('外观')).theme.colors.brightness,
      Brightness.light,
    );

    await tester.tap(find.text('主题'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('跟随系统').last);
    await tester.pumpAndSettle();
    expect(savedMode, ThemeMode.system);
    expect(
      tester.element(find.text('外观')).theme.colors.brightness,
      Brightness.dark,
    );

    await tester.tap(find.text('语言'));
    await tester.pumpAndSettle();
    expect(find.text('选择语言'), findsOneWidget);
    await tester.tap(find.text('English'));
    await tester.pumpAndSettle();
    expect(savedLocale, AppLocale.en);
    expect(find.text('Appearance'), findsOneWidget);

    await tester.tap(find.text('Language'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('System').last);
    await tester.pumpAndSettle();
    expect(savedLocale, AppLocale.system);

    await tester.tap(find.text('运行环境'));
    await tester.pumpAndSettle();
    expect(find.text('Umeshu'), findsOneWidget);
    await tester.tap(find.text('Umeshu'));
    await tester.pumpAndSettle();
    expect(find.textContaining('Android 13'), findsOneWidget);
    await tester.tapAt(const Offset(10, 10));
    await tester.pumpAndSettle();
    await tester.tap(find.byType(FHeaderAction));
    await tester.pumpAndSettle();

    tester.platformDispatcher.localesTestValue = const [Locale('en')];
    tester.platformDispatcher.accessibilityFeaturesTestValue =
        const FakeAccessibilityFeatures(disableAnimations: true);
    tester.view.physicalSize = const Size(320, 720);
    await tester.pumpAndSettle();
    expect(find.text('Appearance'), findsOneWidget);
    expect(
      tester
          .element(find.text('Appearance'))
          .theme
          .modalSheetStyle
          .motion
          .expandDuration,
      Duration.zero,
    );
    await tester.tap(find.text('Library'));
    await tester.pumpAndSettle();
  });
}
