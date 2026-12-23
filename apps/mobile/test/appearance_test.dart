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
  name: '游戏 $index',
  aliases: '[]',
  coverUrl: '',
  coverSourceUrl: '',
  company: index == 0 ? '' : 'Studio $index',
  summary: '',
  releaseDate: '',
  path: 'app.exe',
  gameDirectory: 'games/$index',
  status: index == 1 ? 'playing' : 'not_started',
  sourceType: 'local',
  createdAt: DateTime.utc(2026),
  updatedAt: DateTime.utc(2026),
  isNsfw: index == 2,
  metadataLocked: false,
);

void main() {
  test(
    'appearance persists the last choice and tolerates invalid data',
    () async {
      final directory = await Directory.systemTemp.createTemp();
      addTearDown(() => directory.delete(recursive: true));
      final file = File('${directory.path}/appearance.json');
      expect(await loadAppearance(file), defaultAppearance);
      await file.writeAsString('{');
      expect(await loadAppearance(file), defaultAppearance);
      await file.writeAsString('{"accent":"old","mode":"light","radius":80}');
      expect(await loadAppearance(file), (
        mode: ThemeMode.light,
        accent: Accent.iceBlue,
        radius: 24,
      ));
      final container = ProviderContainer.test(
        overrides: [
          saveAppearanceProvider.overrideWithValue(
            (value) => saveAppearance(file, value),
          ),
        ],
      );
      final controller = container.read(appearanceProvider.notifier);
      await Future.wait([
        controller.update(mode: ThemeMode.dark),
        controller.update(accent: Accent.rose, radius: 12),
      ]);
      expect(await loadAppearance(file), (
        mode: ThemeMode.dark,
        accent: Accent.rose,
        radius: 12,
      ));
    },
  );

  testWidgets('library grid, filters, dark mode and appearance controls', (
    tester,
  ) async {
    tester.platformDispatcher.localesTestValue = const [Locale('zh')];
    tester.platformDispatcher.platformBrightnessTestValue = Brightness.dark;
    addTearDown(tester.platformDispatcher.clearAllTestValues);
    tester.view.devicePixelRatio = 1;
    tester.view.physicalSize = const Size(390, 844);
    addTearDown(tester.view.reset);
    var saved = defaultAppearance;
    await tester.pumpWidget(
      ProviderScope(
        overrides: [
          saveAppearanceProvider.overrideWithValue((value) async {
            saved = value;
          }),
          libraryProvider.overrideWith(
            (ref) => Stream.value(List.generate(18, _game)),
          ),
          availableProvider.overrideWith((ref) => false),
          versionProvider.overrideWith((ref) => '1.2.3'),
          adultCoversProvider.overrideWith((ref) => false),
        ],
        child: const LunaBoxApp(),
      ),
    );
    await tester.pumpAndSettle();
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
    expect(find.text('本地游戏'), findsOneWidget);
    expect(find.text('Studio 1'), findsOneWidget);
    expect(
      tester.element(covers.first).theme.colors.brightness,
      Brightness.dark,
    );
    await tester.longPress(covers.first);
    await tester.pumpAndSettle();
    expect(find.text('游玩状态'), findsOneWidget);
    await tester.tap(find.text('游玩状态'));
    await tester.pumpAndSettle();
    expect(find.text('放弃'), findsWidgets);
    await tester.tapAt(const Offset(10, 10));
    await tester.pumpAndSettle();
    await tester.tap(find.text('游玩中').first);
    await tester.pumpAndSettle();
    expect(covers, findsOneWidget);
    await tester.enterText(find.byType(EditableText), 'Missing');
    await tester.pumpAndSettle();
    await tester.tap(find.text('清除筛选'));
    await tester.pumpAndSettle();
    expect(covers, findsWidgets);
    await tester.enterText(find.byType(EditableText), 'STUDIO 2');
    await tester.pumpAndSettle();
    expect(covers, findsOneWidget);
    expect(find.byType(ImageFiltered), findsOneWidget);
    await tester.enterText(find.byType(EditableText), '');
    await tester.pumpAndSettle();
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
    await tester.tap(find.text('设置'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('浅色'));
    await tester.pumpAndSettle();
    expect(
      tester.element(find.text('外观')).theme.colors.brightness,
      Brightness.light,
    );
    await tester.tap(find.bySemanticsLabel('玫瑰'));
    await tester.pumpAndSettle();
    expect(
      tester.element(find.text('外观')).theme.colors.primary,
      Accent.rose.primary(Brightness.light),
    );
    expect(saved.accent, Accent.rose);
    final slider = find.byType(FSlider);
    await tester.tapAt(
      tester.getTopLeft(slider) + Offset(48, tester.getSize(slider).height / 2),
    );
    await tester.pumpAndSettle();
    expect(saved.radius, lessThan(16));
    await tester.tap(find.bySemanticsLabel('恢复默认外观'));
    await tester.pumpAndSettle();
    expect(
      tester.element(find.text('外观')).theme.colors.primary,
      Accent.iceBlue.primary(Brightness.dark),
    );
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
