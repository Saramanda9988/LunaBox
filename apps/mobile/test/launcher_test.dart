import 'dart:async';
import 'dart:convert';

import 'package:drift/native.dart';
// ignore: deprecated_member_use
import 'package:flutter/material.dart' show MaterialApp;
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:lunabox_mobile/app/providers.dart';
import 'package:lunabox_mobile/app/theme.dart';
import 'package:lunabox_mobile/app/widgets.dart';
import 'package:lunabox_mobile/data/db/database.dart';
import 'package:lunabox_mobile/data/repositories/games.dart';
import 'package:lunabox_mobile/data/repositories/sessions.dart';
import 'package:lunabox_mobile/features/game_detail/launch_settings_sheet.dart';
import 'package:lunabox_mobile/launch/game_launcher.dart';
import 'package:lunabox_mobile/tracking/playtime_tracker.dart';
import 'package:umeshu/umeshu.dart';

class FakeRuntime extends Umeshu {
  int detections = 0;
  bool supported = true;
  bool abnormal = false;
  Map<String, Object?> detectedFacts = const {
    'arch': 'x86',
    'engine': 'unknown',
    'primary_executable': 'bin/game.exe',
    'detected_locale': 'ja',
    'recommended_graphics': 'dxvk',
  };
  final launchStarted = Completer<void>();
  Completer<void>? waitForExit;
  late UmeshuLaunchRequest request;
  late Map<String, dynamic> overrides;
  String? settings;
  String? lastFactsJson;
  final stream = StreamController<UmeshuSessionEvent>.broadcast(sync: true);
  @override
  Future<bool> isSupported() async => supported;
  @override
  Future<UmeshuGameFacts> detect(String gameDir) async {
    detections++;
    return UmeshuGameFacts.fromJson(detectedFacts);
  }

  @override
  Future<String> plan({
    required String factsJson,
    String? settingsJson,
    String? overridesJson,
  }) async {
    lastFactsJson = factsJson;
    expect(jsonDecode(factsJson)['arch'], detectedFacts['arch']);
    settings = settingsJson;
    overrides = jsonDecode(overridesJson!);
    return '{"plan":1}';
  }

  @override
  Future<UmeshuSessionResult> launch(UmeshuLaunchRequest value) async {
    request = value;
    stream.add(
      UmeshuLifecycleEvent.fromJson({
        'session_id': value.sessionId,
        'state': 'running',
      }),
    );
    if (!launchStarted.isCompleted) {
      launchStarted.complete();
    }
    await waitForExit?.future;
    return UmeshuSessionResult.fromJson({
      'session_id': value.sessionId,
      'title': value.title,
      'abnormal': abnormal,
      'summary': abnormal ? 'Game failed' : 'OK',
    });
  }
}

void main() {
  test(
    'detect once, persist relative executable and use a stable per-game prefix',
    () async {
      final db = AppDatabase(NativeDatabase.memory());
      final repo = GamesRepository(db);
      final id = (await repo.importFolder('/Novel', 'Novel', 'other.exe'))!;
      final game = (await repo.byDirectory('/Novel'))!;
      final runtime = FakeRuntime();
      final tracker = PlaytimeTracker(
        SessionsRepository(db),
        runtime.stream.stream,
      );
      addTearDown(() async {
        await tracker.close();
        await runtime.stream.close();
        await db.close();
      });
      final launcher = UmeshuLauncher(repo, tracker, runtime: runtime);
      final profile = await repo.profile(id);
      expect(
        (await launcher.launch(game, profile)).state,
        LaunchState.finished,
      );
      expect(runtime.overrides, {'schema_version': 1, 'prefix_id': id});
      expect(runtime.request.planJson, '{"plan":1}');
      expect(runtime.request.gameDir, '/Novel');
      expect(runtime.request.title, 'Novel');
      expect(runtime.request.showOverlay, isTrue);
      expect(runtime.settings, isNull);
      expect((await repo.byDirectory('/Novel'))!.path, 'bin/game.exe');
      final saved = await repo.profile(id);
      expect(saved.factsJson, isNotEmpty);
      final first = runtime.request.sessionId;
      await launcher.launch(game, saved);
      expect(runtime.detections, 1);
      expect(runtime.request.sessionId, isNot(first));
      final sessions = await db.select(db.playSessions).get();
      expect(
        sessions.map((s) => s.id),
        unorderedEquals([first, runtime.request.sessionId]),
      );
      expect(
        sessions.every((s) => s.duration != null && s.gameId == id),
        isTrue,
      );
      expect(await UnavailableLauncher().isAvailable(), isFalse);
      expect(
        (await UnavailableLauncher().launch(game, profile)).state,
        LaunchState.unavailable,
      );
    },
  );
  test(
    'unsupported, concurrent and abnormal launches preserve session state',
    () async {
      final db = AppDatabase(NativeDatabase.memory());
      final games = GamesRepository(db);
      final id = (await games.importFolder('/Novel', 'Novel', 'game.exe'))!;
      final game = (await games.watch(id).first)!;
      final profile = await games.profile(id);
      final runtime = FakeRuntime()..supported = false;
      final tracker = PlaytimeTracker(
        SessionsRepository(db),
        runtime.stream.stream,
      );
      addTearDown(() async {
        await tracker.close();
        await runtime.stream.close();
        await db.close();
      });
      final launcher = UmeshuLauncher(games, tracker, runtime: runtime);
      expect(
        (await launcher.launch(game, profile)).state,
        LaunchState.unavailable,
      );
      expect(runtime.detections, 0);
      runtime
        ..supported = true
        ..abnormal = true
        ..waitForExit = Completer<void>();
      final first = launcher.launch(game, profile);
      await runtime.launchStarted.future;
      expect((await launcher.launch(game, profile)).state, LaunchState.failed);
      runtime.waitForExit!.complete();
      final result = await first;
      expect(
        (result.state, result.message),
        (LaunchState.failed, 'Game failed'),
      );
      expect(
        (await db.select(db.playSessions).getSingle()).duration,
        isNotNull,
      );
      runtime.abnormal = false;
      expect(
        (await launcher.launch(game, await games.profile(id))).state,
        LaunchState.finished,
      );
    },
  );
  test(
    'launch options persist per-game settings and separate overlay toggle',
    () async {
      final db = AppDatabase(NativeDatabase.memory());
      final games = GamesRepository(db);
      final id = (await games.importFolder('/VN', 'VN', 'game.exe'))!;
      final game = (await games.watch(id).first)!;
      final runtime = FakeRuntime();
      final tracker = PlaytimeTracker(
        SessionsRepository(db),
        runtime.stream.stream,
      );
      addTearDown(() async {
        await tracker.close();
        await runtime.stream.close();
        await db.close();
      });
      final launcher = UmeshuLauncher(games, tracker, runtime: runtime);
      const custom = GameLaunchOptions(
        showOverlay: false,
        touchMode: 'trackpad',
        fastForwardMode: 'toggle',
        scaling: 'integer',
        frameRateCap: 45,
        graphicsOverride: 'cnc_ddraw',
        textLocale: 'ja_jp_sjis',
        fexTso: 'on',
      );
      await games.saveSettings(id, custom.toProfileJson());
      final profile = await games.profile(id);
      expect(
        (await launcher.launch(game, profile)).state,
        LaunchState.finished,
      );
      expect(runtime.request.showOverlay, isFalse);
      final plannedSettings =
          jsonDecode(runtime.settings!) as Map<String, dynamic>;
      expect(plannedSettings.containsKey('show_overlay'), isFalse);
      expect(plannedSettings['touch_mode'], 'trackpad');
      expect(plannedSettings['fast_forward_mode'], 'toggle');
      expect(plannedSettings['scaling'], 'integer');
      expect(plannedSettings['frame_rate_cap'], 45);
      expect(plannedSettings['graphics_override'], 'cnc_ddraw');
      expect(plannedSettings['text_locale'], 'ja_jp_sjis');
      expect(plannedSettings['fex_tso'], 'on');

      await games.saveSettings(id, const GameLaunchOptions().toProfileJson());
      final reset = await games.profile(id);
      expect(reset.settingsJson, isNull);
    },
  );
  test(
    'opengl graphics override serializes cleanly for Umeshu and profile',
    () {
      const options = GameLaunchOptions(graphicsOverride: 'opengl');
      final umeshuJson = options.toUmeshuSettingsJson();
      final profileJson = options.toProfileJson();
      expect(umeshuJson, isNotNull);
      expect(profileJson, isNotNull);
      expect(jsonDecode(umeshuJson!), {
        'schema_version': 1,
        'graphics_override': 'opengl',
      });
      expect(jsonDecode(profileJson!), {
        'schema_version': 1,
        'graphics_override': 'opengl',
      });
      final parsed = GameLaunchOptions.fromSettingsJson(profileJson);
      expect(parsed.graphicsOverride, 'opengl');
    },
  );
  testWidgets(
    'launch settings sheet supports opengl backend and re-detecting game facts',
    (tester) async {
      final db = AppDatabase(NativeDatabase.memory());
      final games = GamesRepository(db);
      final id = (await games.importFolder(
        '/OpenGLGame',
        'OpenGLGame',
        'old.exe',
        facts: jsonEncode({
          'arch': 'x86',
          'engine': 'unknown',
          'primary_executable': 'old.exe',
          'detected_locale': 'ja',
          'recommended_graphics': 'dxvk',
        }),
      ))!;
      final game = (await games.byDirectory('/OpenGLGame'))!;
      final runtime = FakeRuntime()
        ..detectedFacts = const {
          'arch': 'x64',
          'engine': 'unity',
          'primary_executable': 'game_x64.exe',
          'detected_locale': 'utf8',
          'recommended_graphics': 'opengl',
        };
      addTearDown(runtime.stream.close);
      addTearDown(db.close);

      await tester.pumpWidget(
        ProviderScope(
          overrides: [
            databaseProvider.overrideWithValue(db),
            runtimeProvider.overrideWithValue(runtime),
          ],
          child: MaterialApp(
            locale: const Locale('en'),
            localizationsDelegates: const [
              FLocalizations.delegate,
              ...Strings.localizationsDelegates,
            ],
            supportedLocales: const [Locale('zh'), Locale('en')],
            builder: (context, child) => FTheme(
              data: lunaLightTheme,
              child: FToaster(child: child!),
            ),
            home: LaunchSettingsSheet(game),
          ),
        ),
      );
      await tester.pumpAndSettle();

      // Scroll down to reveal Prefix maintenance / Re-detect game.
      final redetectFinder = find.text('Re-detect game');
      await tester.scrollUntilVisible(
        redetectFinder,
        200,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.pumpAndSettle();
      expect(redetectFinder, findsOneWidget);

      await tester.tap(redetectFinder);
      await tester.pumpAndSettle();

      expect(runtime.detections, 1);
      final updatedGame = (await games.byDirectory('/OpenGLGame'))!;
      final updatedProfile = await games.profile(id);
      expect(updatedGame.path, 'game_x64.exe');
      expect(
        jsonDecode(updatedProfile.factsJson!),
        containsPair('recommended_graphics', 'opengl'),
      );
      expect(find.text('Game info refreshed (x64 / opengl)'), findsOneWidget);

      // Clear toast timers cleanly.
      await tester.pump(const Duration(seconds: 4));

      // Scroll back up to Graphics backend and verify OpenGL (Zink / Vulkan) is selectable.
      final graphicsLabel = find.text('Graphics backend');
      await tester.scrollUntilVisible(
        graphicsLabel,
        -200,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.pumpAndSettle();

      await tester.tap(find.text('Auto').first);
      await tester.pumpAndSettle();
      expect(find.text('OpenGL (Zink / Vulkan)'), findsOneWidget);

      await tester.tap(find.text('OpenGL (Zink / Vulkan)'));
      await tester.pumpAndSettle();

      await tester.tap(find.text('Save'));
      await tester.pumpAndSettle();

      final savedProfile = await games.profile(id);
      expect(
        jsonDecode(savedProfile.settingsJson!),
        containsPair('graphics_override', 'opengl'),
      );

      // Clear toast timers cleanly.
      await tester.pump(const Duration(seconds: 4));
    },
  );
}
