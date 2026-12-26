import 'dart:convert';
import 'dart:io';

import 'package:flutter/services.dart';
import 'package:http/http.dart' as http;
import 'package:path_provider/path_provider.dart';
import 'package:umeshu/umeshu.dart';

import '../launcher/domain/launch_options.dart';
import '../library/library.dart';

const _remoteChannel = MethodChannel(
  'io.github.saramanda9988.lunabox.mobile/remote_pc',
);

const defaultUsbBridgeUrl = 'http://127.0.0.1:17321';

class RemotePcGame {
  const RemotePcGame({
    required this.id,
    required this.name,
    required this.primaryExecutable,
    required this.totalBytes,
    required this.smallBytes,
    required this.fileCount,
    required this.sparseCount,
    required this.hasCover,
  });

  factory RemotePcGame.fromJson(Map<String, Object?> json) => RemotePcGame(
    id: json['id'] as String,
    name: json['name'] as String,
    primaryExecutable: json['primary_executable'] as String,
    totalBytes: (json['total_bytes'] as num).toInt(),
    smallBytes: (json['small_bytes'] as num).toInt(),
    fileCount: (json['file_count'] as num).toInt(),
    sparseCount: (json['sparse_count'] as num).toInt(),
    hasCover: json['has_cover'] as bool? ?? false,
  );

  final String id;
  final String name;
  final String primaryExecutable;
  final int totalBytes;
  final int smallBytes;
  final int fileCount;
  final int sparseCount;
  final bool hasCover;
}

class RemoteBridgeHealth {
  const RemoteBridgeHealth({
    required this.host,
    required this.gameCount,
    required this.lanIps,
  });

  factory RemoteBridgeHealth.fromJson(Map<String, Object?> json) =>
      RemoteBridgeHealth(
        host: json['host'] as String? ?? 'PC',
        gameCount: (json['game_count'] as num?)?.toInt() ?? 0,
        lanIps: ((json['lan_ips'] as List?) ?? const [])
            .map((e) => e.toString())
            .toList(),
      );

  final String host;
  final int gameCount;
  final List<String> lanIps;
}

class RemoteMirrorInfo {
  const RemoteMirrorInfo({
    required this.localGameDir,
    required this.remoteGameUrl,
    required this.remoteVfsLib,
    required this.virtualBytes,
    required this.physicalBytes,
    required this.sparseFiles,
  });

  factory RemoteMirrorInfo.fromJson(Map<String, Object?> json) =>
      RemoteMirrorInfo(
        localGameDir: json['local_game_dir'] as String,
        remoteGameUrl: json['remote_game_url'] as String,
        remoteVfsLib: json['remote_vfs_lib'] as String,
        virtualBytes: (json['virtual_bytes'] as num).toInt(),
        physicalBytes: (json['physical_bytes'] as num).toInt(),
        sparseFiles: (json['sparse_files'] as num).toInt(),
      );

  final String localGameDir;
  final String remoteGameUrl;
  final String remoteVfsLib;
  final int virtualBytes;
  final int physicalBytes;
  final int sparseFiles;
}

class RemoteCacheStats {
  const RemoteCacheStats({
    this.gameCount = 0,
    this.physicalBytes = 0,
    this.virtualBytes = 0,
  });

  factory RemoteCacheStats.fromJson(Map<String, Object?> json) =>
      RemoteCacheStats(
        gameCount: (json['game_count'] as num?)?.toInt() ?? 0,
        physicalBytes: (json['physical_bytes'] as num?)?.toInt() ?? 0,
        virtualBytes: (json['virtual_bytes'] as num?)?.toInt() ?? 0,
      );

  final int gameCount;
  final int physicalBytes;
  final int virtualBytes;
}

class RemotePcService {
  RemotePcService({http.Client? client, Umeshu? runtime})
    : _client = client ?? http.Client(),
      _runtime = runtime ?? Umeshu.instance;

  final http.Client _client;
  final Umeshu _runtime;

  static String normalizeUrl(String raw) {
    var trimmed = raw.trim();
    if (trimmed.isEmpty) return defaultUsbBridgeUrl;
    if (!trimmed.startsWith('http://') && !trimmed.startsWith('https://')) {
      trimmed = 'http://$trimmed';
    }
    return trimmed.endsWith('/')
        ? trimmed.substring(0, trimmed.length - 1)
        : trimmed;
  }

  static Future<File> _urlFile() async {
    final dir = await getApplicationSupportDirectory();
    return File('${dir.path}${Platform.pathSeparator}remote_pc_url.txt');
  }

  static Future<String> loadSavedUrl() async {
    try {
      final file = await _urlFile();
      if (await file.exists()) {
        final content = (await file.readAsString()).trim();
        if (content.isNotEmpty) return content;
      }
    } catch (_) {}
    return defaultUsbBridgeUrl;
  }

  static Future<void> saveUrl(String url) async {
    try {
      final file = await _urlFile();
      await file.writeAsString(normalizeUrl(url));
    } catch (_) {}
  }

  Future<(RemoteBridgeHealth, List<RemotePcGame>)> fetchLibrary(
    String serverUrl,
  ) async {
    final base = normalizeUrl(serverUrl);
    final healthResp = await _client
        .get(Uri.parse('$base/api/v1/health'))
        .timeout(const Duration(seconds: 6));
    if (healthResp.statusCode != 200) {
      throw HttpException('Bridge health HTTP ${healthResp.statusCode}');
    }
    final health = RemoteBridgeHealth.fromJson(
      jsonDecode(healthResp.body) as Map<String, Object?>,
    );

    final gamesResp = await _client
        .get(Uri.parse('$base/api/v1/games'))
        .timeout(const Duration(seconds: 10));
    if (gamesResp.statusCode != 200) {
      throw HttpException('Bridge games HTTP ${gamesResp.statusCode}');
    }
    final decoded = jsonDecode(gamesResp.body) as Map<String, Object?>;
    final list = (decoded['games'] as List)
        .cast<Map<String, Object?>>()
        .map(RemotePcGame.fromJson)
        .toList();
    return (health, list);
  }

  Future<RemoteMirrorInfo> prepareMirror(
    String serverUrl,
    String gameId,
  ) async {
    final raw = await _remoteChannel.invokeMethod<String>('prepareMirror', {
      'serverUrl': normalizeUrl(serverUrl),
      'gameId': gameId,
    });
    if (raw == null || raw.isEmpty) {
      throw StateError('Empty mirror response');
    }
    return RemoteMirrorInfo.fromJson(jsonDecode(raw) as Map<String, Object?>);
  }

  Future<RemoteCacheStats> cacheStats() async {
    try {
      final raw = await _remoteChannel.invokeMethod<String>('cacheStats');
      if (raw == null || raw.isEmpty) return const RemoteCacheStats();
      return RemoteCacheStats.fromJson(jsonDecode(raw) as Map<String, Object?>);
    } on MissingPluginException {
      return const RemoteCacheStats();
    }
  }

  Future<void> clearCache() async {
    await _remoteChannel.invokeMethod<void>('clearCache');
  }

  Future<String> importRemoteGame({
    required String serverUrl,
    required RemotePcGame game,
    required GamesRepository gamesRepo,
  }) async {
    final normalizedUrl = normalizeUrl(serverUrl);
    final mirror = await prepareMirror(normalizedUrl, game.id);
    String primaryExe = game.primaryExecutable;
    String? factsJson;
    if (await _runtime.isSupported()) {
      try {
        final detected = await _runtime.detect(mirror.localGameDir);
        primaryExe = detected.primaryExecutable;
        factsJson = detected.rawJson;
      } catch (_) {
        // Keep PC-detected executable; UmeshuLauncher will re-detect on launch.
      }
    }

    final existing = await gamesRepo.byDirectory(mirror.localGameDir);
    final String localId;
    if (existing != null) {
      localId = existing.id;
      if (factsJson != null) {
        await gamesRepo.saveFacts(localId, factsJson, primaryExe);
      }
    } else {
      final created = await gamesRepo.importFolder(
        mirror.localGameDir,
        game.name,
        primaryExe,
        facts: factsJson,
      );
      if (created == null) {
        throw StateError('Failed to import remote game ${game.name}');
      }
      localId = created;
    }

    final profile = await gamesRepo.profile(localId);
    final existingOpts = GameLaunchOptions.fromSettingsJson(
      profile.settingsJson,
    );
    final updatedOpts = GameLaunchOptions(
      showOverlay: existingOpts.showOverlay,
      remoteServerUrl: normalizedUrl,
      remoteGameId: game.id,
      touchMode: existingOpts.touchMode,
      fastForwardMode: existingOpts.fastForwardMode,
      upscaler: existingOpts.upscaler,
      scaling: existingOpts.scaling,
      frameRateCap: existingOpts.frameRateCap,
      graphicsOverride: existingOpts.graphicsOverride,
      windowMode: existingOpts.windowMode,
      orientation: existingOpts.orientation,
      virtualDesktop: existingOpts.virtualDesktop,
      gameResolution: existingOpts.gameResolution,
      executable: existingOpts.executable,
      workingDir: existingOpts.workingDir,
      textLocale: existingOpts.textLocale,
      windowsVersion: existingOpts.windowsVersion,
      audioDriver: existingOpts.audioDriver,
      extraArgs: existingOpts.extraArgs,
      dllOverrides: existingOpts.dllOverrides,
      prefixId: existingOpts.prefixId,
      discImages: existingOpts.discImages,
      fontSmoothing: existingOpts.fontSmoothing,
      fontMap: existingOpts.fontMap,
      turnip: existingOpts.turnip,
      turnipDebug: existingOpts.turnipDebug,
      fexTso: existingOpts.fexTso,
      fexX87ReducedPrecision: existingOpts.fexX87ReducedPrecision,
      dxvkConfOverrides: existingOpts.dxvkConfOverrides,
      wineDebug: existingOpts.wineDebug,
      envOverrides: existingOpts.envOverrides,
      extra: existingOpts.extra,
    );
    await gamesRepo.saveSettings(localId, updatedOpts.toProfileJson());
    return localId;
  }

  static String formatBytes(int bytes) {
    if (bytes >= 1024 * 1024 * 1024) {
      return '${(bytes / (1024 * 1024 * 1024)).toStringAsFixed(2)} GB';
    }
    if (bytes >= 1024 * 1024) {
      return '${(bytes / (1024 * 1024)).toStringAsFixed(1)} MB';
    }
    if (bytes >= 1024) {
      return '${(bytes / 1024).toStringAsFixed(0)} KB';
    }
    return '$bytes B';
  }
}
