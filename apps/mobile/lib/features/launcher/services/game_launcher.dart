import 'dart:convert';

import 'package:umeshu/umeshu.dart';
import 'package:uuid/uuid.dart';

import '../../../db/db.dart';
import '../../library/library.dart';
import '../../remote_pc/remote_pc_service.dart';
import '../domain/launch_options.dart';
import 'playtime_tracker.dart';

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
  UmeshuLauncher(
    this.games,
    this.tracker, {
    Umeshu? runtime,
    this.launchSession,
    RemotePcService? remotePc,
  }) : runtime = runtime ?? Umeshu.instance,
       remotePc = remotePc ?? RemotePcService(runtime: runtime);

  final Umeshu runtime;
  final GamesRepository games;
  final PlaytimeTracker tracker;
  final RemotePcService remotePc;
  final Future<UmeshuSessionResult> Function(UmeshuLaunchRequest)?
  launchSession;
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
      var options = GameLaunchOptions.fromSettingsJson(profile.settingsJson);
      var launchDir = game.gameDirectory;
      if (options.isRemotePc) {
        final savedUrl = await RemotePcService.loadSavedUrl();
        final serverUrl = savedUrl.isNotEmpty
            ? savedUrl
            : (options.remoteServerUrl ?? defaultUsbBridgeUrl);
        final mirror = await remotePc.prepareMirror(
          serverUrl,
          options.remoteGameId!,
        );
        launchDir = mirror.localGameDir;
        if (mirror.sparseFiles > 0) {
          options = options.withMergedEnvOverrides({
            'LD_PRELOAD': mirror.remoteVfsLib,
            'UMESHU_REMOTE_DIR': mirror.localGameDir,
            'UMESHU_REMOTE_URL': mirror.remoteGameUrl,
          });
        }
      }

      var facts = profile.factsJson;
      if (facts == null || facts.isEmpty) {
        final detected = await runtime.detect(launchDir);
        facts = detected.rawJson;
        await games.saveFacts(game.id, facts, detected.primaryExecutable);
      }
      final effectivePrefixId =
          GameLaunchOptions.normalizeOptionalString(options.prefixId) ??
          game.id;
      final plan = await runtime.plan(
        factsJson: facts,
        settingsJson: options.toUmeshuSettingsJson(),
        overridesJson: jsonEncode({
          'schema_version': 1,
          'prefix_id': effectivePrefixId,
        }),
      );
      tracker.register(session, game.id);
      final request = UmeshuLaunchRequest(
        title: game.name,
        gameDir: launchDir,
        sessionId: session,
        planJson: plan,
        showOverlay: options.showOverlay,
      );
      final result = await (launchSession ?? runtime.launch)(request);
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
