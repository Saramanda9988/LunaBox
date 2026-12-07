import 'dart:convert';

import 'package:umeshu/umeshu.dart';
import 'package:uuid/uuid.dart';

import '../data/db/database.dart';
import '../data/repositories/games.dart';
import '../tracking/playtime_tracker.dart';

enum LaunchState { finished, failed, unavailable }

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
      final plan = await runtime.plan(
        factsJson: facts,
        settingsJson: profile.settingsJson,
        overridesJson: jsonEncode({'schema_version': 1, 'prefix_id': game.id}),
      );
      tracker.register(session, game.id);
      final result = await runtime.launch(
        UmeshuLaunchRequest(
          title: game.name,
          gameDir: game.gameDirectory,
          sessionId: session,
          planJson: plan,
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
