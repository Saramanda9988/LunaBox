import 'dart:convert';

enum LaunchState { finished, failed, unavailable }

class LaunchOutcome {
  const LaunchOutcome(this.state, this.message);
  final LaunchState state;
  final String message;
}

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
