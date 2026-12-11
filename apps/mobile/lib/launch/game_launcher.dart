import 'dart:convert';

import 'package:umeshu/umeshu.dart';
import 'package:uuid/uuid.dart';

import '../data/db/database.dart';
import '../data/repositories/games.dart';
import '../tracking/playtime_tracker.dart';

enum LaunchState { finished, failed, unavailable }

class GameLaunchOptions {
  const GameLaunchOptions({
    this.showOverlay = true,
    this.touchMode = 'direct',
    this.fastForwardMode = 'hold',
    this.scaling = 'fit',
    this.frameRateCap,
    this.graphicsOverride = 'auto',
    this.textLocale,
    this.fexTso = 'auto',
    this.extra = const {},
  });

  static const _managedKeys = {
    'schema_version',
    'show_overlay',
    'touch_mode',
    'fast_forward_mode',
    'scaling',
    'frame_rate_cap',
    'graphics_override',
    'text_locale',
    'fex_tso',
  };

  final bool showOverlay;
  final String touchMode;
  final String fastForwardMode;
  final String scaling;
  final int? frameRateCap;
  final String graphicsOverride;
  final String? textLocale;
  final String fexTso;
  final Map<String, Object?> extra;

  factory GameLaunchOptions.fromSettingsJson(String? raw) {
    if (raw == null || raw.trim().isEmpty) {
      return const GameLaunchOptions();
    }
    try {
      final decoded = jsonDecode(raw);
      if (decoded is! Map<String, Object?>) {
        return const GameLaunchOptions();
      }
      final extra = <String, Object?>{
        for (final entry in decoded.entries)
          if (!_managedKeys.contains(entry.key)) entry.key: entry.value,
      };
      final rawCap = decoded['frame_rate_cap'];
      return GameLaunchOptions(
        showOverlay: decoded['show_overlay'] is bool
            ? decoded['show_overlay'] as bool
            : true,
        touchMode: decoded['touch_mode'] is String
            ? decoded['touch_mode'] as String
            : 'direct',
        fastForwardMode: decoded['fast_forward_mode'] is String
            ? decoded['fast_forward_mode'] as String
            : 'hold',
        scaling: decoded['scaling'] is String
            ? decoded['scaling'] as String
            : 'fit',
        frameRateCap: rawCap is num ? rawCap.toInt() : null,
        graphicsOverride: decoded['graphics_override'] is String
            ? decoded['graphics_override'] as String
            : 'auto',
        textLocale: decoded['text_locale'] is String
            ? decoded['text_locale'] as String
            : null,
        fexTso: decoded['fex_tso'] is String
            ? decoded['fex_tso'] as String
            : 'auto',
        extra: extra,
      );
    } on FormatException {
      return const GameLaunchOptions();
    }
  }

  bool get _hasUmeshuOverrides =>
      touchMode != 'direct' ||
      fastForwardMode != 'hold' ||
      scaling != 'fit' ||
      frameRateCap != null ||
      graphicsOverride != 'auto' ||
      textLocale != null ||
      fexTso != 'auto' ||
      extra.isNotEmpty;

  Map<String, Object?> _umeshuFields() => {
    ...extra,
    'schema_version': 1,
    if (touchMode != 'direct') 'touch_mode': touchMode,
    if (fastForwardMode != 'hold') 'fast_forward_mode': fastForwardMode,
    if (scaling != 'fit') 'scaling': scaling,
    if (frameRateCap != null) 'frame_rate_cap': frameRateCap,
    if (graphicsOverride != 'auto') 'graphics_override': graphicsOverride,
    if (textLocale != null) 'text_locale': textLocale,
    if (fexTso != 'auto') 'fex_tso': fexTso,
  };

  /// Returns pure Umeshu `GameSettings` JSON (without LunaBox-only keys),
  /// or `null` when all Umeshu fields are at their defaults.
  String? toUmeshuSettingsJson() =>
      _hasUmeshuOverrides ? jsonEncode(_umeshuFields()) : null;

  /// Returns the persisted profile JSON (including `show_overlay`),
  /// or `null` when all options are at their defaults.
  String? toProfileJson() {
    if (!_hasUmeshuOverrides && showOverlay) {
      return null;
    }
    return jsonEncode({
      ..._umeshuFields(),
      if (!showOverlay) 'show_overlay': false,
    });
  }
}

class LaunchOutcome {
  const LaunchOutcome(this.state, this.message);
  final LaunchState state;
  final String message;
}

abstract class GameLauncher {
  Future<bool> isAvailable();
  Future<LaunchOutcome> launch(Game game, GameLaunchProfile profile);
}

class UnavailableLauncher implements GameLauncher {
  @override
  Future<bool> isAvailable() async => false;
  @override
  Future<LaunchOutcome> launch(Game game, GameLaunchProfile profile) async =>
      const LaunchOutcome(
        LaunchState.unavailable,
        'Game launch requires Android 13 or later on an arm64 device.',
      );
}

class UmeshuLauncher implements GameLauncher {
  UmeshuLauncher(this.games, this.tracker, {Umeshu? runtime})
    : runtime = runtime ?? Umeshu.instance;
  final Umeshu runtime;
  final GamesRepository games;
  final PlaytimeTracker tracker;
  bool _busy = false;
  @override
  Future<bool> isAvailable() => runtime.isSupported();
  @override
  Future<LaunchOutcome> launch(Game game, GameLaunchProfile profile) async {
    if (_busy) {
      return const LaunchOutcome(
        LaunchState.failed,
        'A game is already running.',
      );
    }
    _busy = true;
    final session = const Uuid().v4();
    try {
      if (!await isAvailable()) {
        return await UnavailableLauncher().launch(game, profile);
      }
      var facts = profile.factsJson;
      if (facts == null || facts.isEmpty) {
        final detected = await runtime.detect(game.gameDirectory);
        facts = detected.rawJson;
        await games.saveFacts(game.id, facts, detected.primaryExecutable);
      }
      final options = GameLaunchOptions.fromSettingsJson(profile.settingsJson);
      final plan = await runtime.plan(
        factsJson: facts,
        settingsJson: options.toUmeshuSettingsJson(),
        overridesJson: jsonEncode({'schema_version': 1, 'prefix_id': game.id}),
      );
      tracker.register(session, game.id);
      final result = await runtime.launch(
        UmeshuLaunchRequest(
          title: game.name,
          gameDir: game.gameDirectory,
          sessionId: session,
          planJson: plan,
          showOverlay: options.showOverlay,
        ),
      );
      return LaunchOutcome(
        result.abnormal ? LaunchState.failed : LaunchState.finished,
        result.summary,
      );
    } on Exception catch (e) {
      return LaunchOutcome(LaunchState.failed, e.toString());
    } finally {
      _busy = false;
      await tracker.finish(session);
    }
  }
}
