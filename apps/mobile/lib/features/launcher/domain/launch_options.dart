import 'dart:convert';

enum LaunchState { finished, failed, unavailable }

class LaunchOutcome {
  const LaunchOutcome(this.state, this.message);
  final LaunchState state;
  final String message;
}

class LaunchResolution {
  const LaunchResolution(this.width, this.height);

  final int width;
  final int height;

  static LaunchResolution? fromJson(Object? raw) {
    if (raw is! Map<String, Object?>) return null;
    final w = raw['width'];
    final h = raw['height'];
    if (w is! num || h is! num) return null;
    final wi = w.toInt();
    final hi = h.toInt();
    if (wi <= 0 || hi <= 0) return null;
    return LaunchResolution(wi, hi);
  }

  static LaunchResolution? tryParse(String raw) {
    final trimmed = raw.trim();
    if (trimmed.isEmpty) return null;
    final match = RegExp(r'^(\d+)\s*[xX×*,\s]\s*(\d+)$').firstMatch(trimmed);
    if (match == null) return null;
    final w = int.tryParse(match.group(1)!);
    final h = int.tryParse(match.group(2)!);
    if (w == null || h == null || w <= 0 || h <= 0) return null;
    return LaunchResolution(w, h);
  }

  String format() => '${width}x$height';

  Map<String, Object?> toJson() => {'width': width, 'height': height};

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is LaunchResolution &&
          width == other.width &&
          height == other.height;

  @override
  int get hashCode => Object.hash(width, height);
}

class GameLaunchOptions {
  const GameLaunchOptions({
    // LunaBox-only overlay & remote PC link
    this.showOverlay = true,
    this.remoteServerUrl,
    this.remoteGameId,
    // Input
    this.touchMode = 'direct',
    this.fastForwardMode = 'hold',
    // Graphics
    this.upscaler = 'off',
    this.scaling = 'fit',
    this.frameRateCap,
    this.graphicsOverride = 'auto',
    this.windowMode = 'auto',
    this.orientation = 'auto',
    this.virtualDesktop,
    this.gameResolution,
    // Runtime
    this.executable,
    this.workingDir,
    this.textLocale,
    this.windowsVersion,
    this.audioDriver = 'auto',
    this.extraArgs = const [],
    this.dllOverrides = const {},
    this.prefixId,
    this.discImages = const [],
    // Fonts
    this.fontSmoothing = 'game',
    this.fontMap = const {},
    // Advanced
    this.turnip = 'auto',
    this.turnipDebug,
    this.fexTso = 'auto',
    this.fexX87ReducedPrecision = 'auto',
    this.dxvkConfOverrides = const {},
    this.wineDebug,
    this.envOverrides = const {},
    // Forward-compatible unknown keys
    this.extra = const {},
  });

  static const _managedKeys = {
    'schema_version',
    'show_overlay',
    'remote_server_url',
    'remote_game_id',
    // Runtime
    'executable',
    'working_dir',
    'text_locale',
    'windows_version',
    'extra_args',
    'dll_overrides',
    'prefix_id',
    'disc_images',
    'audio_driver',
    // Graphics
    'virtual_desktop',
    'game_resolution',
    'window_mode',
    'scaling',
    'upscaler',
    'frame_rate_cap',
    'graphics_override',
    'orientation',
    // Fonts
    'font_map',
    'font_smoothing',
    // Input
    'touch_mode',
    'fast_forward_mode',
    // Advanced
    'turnip',
    'turnip_debug',
    'fex_tso',
    'fex_x87_reduced_precision',
    'dxvk_conf_overrides',
    'wine_debug',
    'env_overrides',
  };

  final bool showOverlay;
  final String? remoteServerUrl;
  final String? remoteGameId;
  // Input
  final String touchMode;
  final String fastForwardMode;
  // Graphics
  final String upscaler;
  final String scaling;
  final int? frameRateCap;
  final String graphicsOverride;
  final String windowMode;
  final String orientation;
  final LaunchResolution? virtualDesktop;
  final LaunchResolution? gameResolution;
  // Runtime
  final String? executable;
  final String? workingDir;
  final String? textLocale;
  final String? windowsVersion;
  final String audioDriver;
  final List<String> extraArgs;
  final Map<String, String> dllOverrides;
  final String? prefixId;
  final List<String> discImages;
  // Fonts
  final String fontSmoothing;
  final Map<String, String> fontMap;
  // Advanced
  final String turnip;
  final String? turnipDebug;
  final String fexTso;
  final String fexX87ReducedPrecision;
  final Map<String, String> dxvkConfOverrides;
  final String? wineDebug;
  final Map<String, String> envOverrides;
  final Map<String, Object?> extra;

  static String? normalizeOptionalString(Object? raw) {
    if (raw is! String) return null;
    final trimmed = raw.trim();
    return trimmed.isEmpty ? null : trimmed;
  }

  static List<String> _parseJsonStringList(Object? raw) {
    if (raw is! List) return const [];
    final out = <String>[];
    for (final item in raw) {
      if (item is String) {
        final trimmed = item.trim();
        if (trimmed.isNotEmpty) out.add(trimmed);
      }
    }
    return List.unmodifiable(out);
  }

  static Map<String, String> _parseJsonStringMap(Object? raw) {
    if (raw is! Map) return const {};
    final out = <String, String>{};
    for (final entry in raw.entries) {
      final k = entry.key?.toString().trim() ?? '';
      final v = entry.value?.toString().trim() ?? '';
      if (k.isNotEmpty) out[k] = v;
    }
    return Map.unmodifiable(out);
  }

  static List<String> parseMultilineList(String raw) {
    final out = <String>[];
    for (final line in raw.split(RegExp(r'\r?\n'))) {
      final trimmed = line.trim();
      if (trimmed.isNotEmpty) out.add(trimmed);
    }
    return out;
  }

  static String formatMultilineList(List<String> values) => values.join('\n');

  static Map<String, String> parseKeyValueLines(String raw) {
    final out = <String, String>{};
    for (final line in raw.split(RegExp(r'\r?\n'))) {
      final trimmed = line.trim();
      if (trimmed.isEmpty) continue;
      final eq = trimmed.indexOf('=');
      if (eq <= 0) continue;
      final key = trimmed.substring(0, eq).trim();
      final value = trimmed.substring(eq + 1).trim();
      if (key.isNotEmpty) out[key] = value;
    }
    return out;
  }

  static String formatKeyValueLines(Map<String, String> values) =>
      values.entries.map((e) => '${e.key}=${e.value}').join('\n');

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
      String readEnum(String key, String fallback) =>
          decoded[key] is String && (decoded[key] as String).isNotEmpty
          ? decoded[key] as String
          : fallback;

      return GameLaunchOptions(
        showOverlay: decoded['show_overlay'] is bool
            ? decoded['show_overlay'] as bool
            : true,
        remoteServerUrl: normalizeOptionalString(decoded['remote_server_url']),
        remoteGameId: normalizeOptionalString(decoded['remote_game_id']),
        touchMode: readEnum('touch_mode', 'direct'),
        fastForwardMode: readEnum('fast_forward_mode', 'hold'),
        upscaler: readEnum('upscaler', 'off'),
        scaling: readEnum('scaling', 'fit'),
        frameRateCap: rawCap is num ? rawCap.toInt() : null,
        graphicsOverride: readEnum('graphics_override', 'auto'),
        windowMode: readEnum('window_mode', 'auto'),
        orientation: readEnum('orientation', 'auto'),
        virtualDesktop: LaunchResolution.fromJson(decoded['virtual_desktop']),
        gameResolution: LaunchResolution.fromJson(decoded['game_resolution']),
        executable: normalizeOptionalString(decoded['executable']),
        workingDir: normalizeOptionalString(decoded['working_dir']),
        textLocale: normalizeOptionalString(decoded['text_locale']),
        windowsVersion: normalizeOptionalString(decoded['windows_version']),
        audioDriver: readEnum('audio_driver', 'auto'),
        extraArgs: _parseJsonStringList(decoded['extra_args']),
        dllOverrides: _parseJsonStringMap(decoded['dll_overrides']),
        prefixId: normalizeOptionalString(decoded['prefix_id']),
        discImages: _parseJsonStringList(decoded['disc_images']),
        fontSmoothing: readEnum('font_smoothing', 'game'),
        fontMap: _parseJsonStringMap(decoded['font_map']),
        turnip: readEnum('turnip', 'auto'),
        turnipDebug: normalizeOptionalString(decoded['turnip_debug']),
        fexTso: readEnum('fex_tso', 'auto'),
        fexX87ReducedPrecision: readEnum('fex_x87_reduced_precision', 'auto'),
        dxvkConfOverrides: _parseJsonStringMap(decoded['dxvk_conf_overrides']),
        wineDebug: normalizeOptionalString(decoded['wine_debug']),
        envOverrides: _parseJsonStringMap(decoded['env_overrides']),
        extra: extra,
      );
    } on FormatException {
      return const GameLaunchOptions();
    }
  }

  /// Number of non-default entries inside the Advanced Settings sheet.
  int get advancedSettingsCount {
    var count = 0;
    if (graphicsOverride != 'auto') count++;
    if (normalizeOptionalString(windowsVersion) != null &&
        windowsVersion != 'auto') {
      count++;
    }
    if (turnip != 'auto') count++;
    if (fexTso != 'auto') count++;
    if (fexX87ReducedPrecision != 'auto') count++;
    if (virtualDesktop != null) count++;
    if (gameResolution != null) count++;
    if (normalizeOptionalString(workingDir) != null) count++;
    if (normalizeOptionalString(prefixId) != null) count++;
    if (extraArgs.isNotEmpty) count++;
    if (discImages.isNotEmpty) count++;
    if (dllOverrides.isNotEmpty) count++;
    if (fontMap.isNotEmpty) count++;
    if (normalizeOptionalString(turnipDebug) != null) count++;
    if (dxvkConfOverrides.isNotEmpty) count++;
    if (normalizeOptionalString(wineDebug) != null) count++;
    if (envOverrides.isNotEmpty) count++;
    return count;
  }

  bool get _hasUmeshuOverrides =>
      touchMode != 'direct' ||
      fastForwardMode != 'hold' ||
      upscaler != 'off' ||
      scaling != 'fit' ||
      frameRateCap != null ||
      graphicsOverride != 'auto' ||
      windowMode != 'auto' ||
      orientation != 'auto' ||
      virtualDesktop != null ||
      gameResolution != null ||
      normalizeOptionalString(executable) != null ||
      normalizeOptionalString(workingDir) != null ||
      normalizeOptionalString(textLocale) != null ||
      (normalizeOptionalString(windowsVersion) != null &&
          windowsVersion != 'auto') ||
      audioDriver != 'auto' ||
      extraArgs.isNotEmpty ||
      dllOverrides.isNotEmpty ||
      normalizeOptionalString(prefixId) != null ||
      discImages.isNotEmpty ||
      fontSmoothing != 'game' ||
      fontMap.isNotEmpty ||
      turnip != 'auto' ||
      normalizeOptionalString(turnipDebug) != null ||
      fexTso != 'auto' ||
      fexX87ReducedPrecision != 'auto' ||
      dxvkConfOverrides.isNotEmpty ||
      normalizeOptionalString(wineDebug) != null ||
      envOverrides.isNotEmpty ||
      extra.isNotEmpty;

  Map<String, Object?> _umeshuFields() {
    final cleanExec = normalizeOptionalString(executable);
    final cleanWorkDir = normalizeOptionalString(workingDir);
    final cleanLocale = normalizeOptionalString(textLocale);
    final rawWinVer = normalizeOptionalString(windowsVersion);
    final cleanWinVer = rawWinVer == 'auto' ? null : rawWinVer;
    final cleanPrefixId = normalizeOptionalString(prefixId);
    final cleanTurnipDebug = normalizeOptionalString(turnipDebug);
    final cleanWineDebug = normalizeOptionalString(wineDebug);

    return {
      ...extra,
      'schema_version': 1,
      'executable': ?cleanExec,
      'working_dir': ?cleanWorkDir,
      'text_locale': ?cleanLocale,
      'windows_version': ?cleanWinVer,
      if (extraArgs.isNotEmpty) 'extra_args': extraArgs,
      if (dllOverrides.isNotEmpty) 'dll_overrides': dllOverrides,
      'prefix_id': ?cleanPrefixId,
      if (discImages.isNotEmpty) 'disc_images': discImages,
      if (audioDriver != 'auto') 'audio_driver': audioDriver,
      if (virtualDesktop != null) 'virtual_desktop': virtualDesktop!.toJson(),
      if (gameResolution != null) 'game_resolution': gameResolution!.toJson(),
      if (windowMode != 'auto') 'window_mode': windowMode,
      if (scaling != 'fit') 'scaling': scaling,
      if (upscaler != 'off') 'upscaler': upscaler,
      'frame_rate_cap': ?frameRateCap,
      if (graphicsOverride != 'auto') 'graphics_override': graphicsOverride,
      if (orientation != 'auto') 'orientation': orientation,
      if (fontMap.isNotEmpty) 'font_map': fontMap,
      if (fontSmoothing != 'game') 'font_smoothing': fontSmoothing,
      if (touchMode != 'direct') 'touch_mode': touchMode,
      if (fastForwardMode != 'hold') 'fast_forward_mode': fastForwardMode,
      if (turnip != 'auto') 'turnip': turnip,
      'turnip_debug': ?cleanTurnipDebug,
      if (fexTso != 'auto') 'fex_tso': fexTso,
      if (fexX87ReducedPrecision != 'auto')
        'fex_x87_reduced_precision': fexX87ReducedPrecision,
      if (dxvkConfOverrides.isNotEmpty)
        'dxvk_conf_overrides': dxvkConfOverrides,
      'wine_debug': ?cleanWineDebug,
      if (envOverrides.isNotEmpty) 'env_overrides': envOverrides,
    };
  }

  bool get isRemotePc => normalizeOptionalString(remoteGameId) != null;

  /// Returns a copy with additional `env_overrides` merged (used at launch time
  /// to inject `LD_PRELOAD` / `UMESHU_REMOTE_*` without mutating stored config).
  GameLaunchOptions withMergedEnvOverrides(Map<String, String> injected) =>
      GameLaunchOptions(
        showOverlay: showOverlay,
        remoteServerUrl: remoteServerUrl,
        remoteGameId: remoteGameId,
        touchMode: touchMode,
        fastForwardMode: fastForwardMode,
        upscaler: upscaler,
        scaling: scaling,
        frameRateCap: frameRateCap,
        graphicsOverride: graphicsOverride,
        windowMode: windowMode,
        orientation: orientation,
        virtualDesktop: virtualDesktop,
        gameResolution: gameResolution,
        executable: executable,
        workingDir: workingDir,
        textLocale: textLocale,
        windowsVersion: windowsVersion,
        audioDriver: audioDriver,
        extraArgs: extraArgs,
        dllOverrides: dllOverrides,
        prefixId: prefixId,
        discImages: discImages,
        fontSmoothing: fontSmoothing,
        fontMap: fontMap,
        turnip: turnip,
        turnipDebug: turnipDebug,
        fexTso: fexTso,
        fexX87ReducedPrecision: fexX87ReducedPrecision,
        dxvkConfOverrides: dxvkConfOverrides,
        wineDebug: wineDebug,
        envOverrides: {...injected, ...envOverrides},
        extra: extra,
      );

  /// Returns pure Umeshu `GameSettings` JSON (without LunaBox-only keys),
  /// or `null` when all Umeshu fields are at their defaults.
  String? toUmeshuSettingsJson() =>
      _hasUmeshuOverrides ? jsonEncode(_umeshuFields()) : null;

  /// Returns the persisted profile JSON (including LunaBox-only keys such as
  /// `show_overlay` and remote PC metadata), or `null` when all options are at
  /// their defaults.
  String? toProfileJson() {
    final cleanRemoteUrl = normalizeOptionalString(remoteServerUrl);
    final cleanRemoteId = normalizeOptionalString(remoteGameId);
    if (!_hasUmeshuOverrides &&
        showOverlay &&
        cleanRemoteUrl == null &&
        cleanRemoteId == null) {
      return null;
    }
    return jsonEncode({
      ..._umeshuFields(),
      if (!showOverlay) 'show_overlay': false,
      'remote_server_url': ?cleanRemoteUrl,
      'remote_game_id': ?cleanRemoteId,
    });
  }
}
