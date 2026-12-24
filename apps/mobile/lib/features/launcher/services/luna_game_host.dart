import 'dart:async';
import 'dart:convert';

import 'package:flutter/services.dart';
import 'package:umeshu/umeshu.dart';

const _sessionChannel = MethodChannel(
  'io.github.saramanda9988.lunabox.mobile/game_session',
);
const _eventsChannel = EventChannel(
  'io.github.saramanda9988.lunabox.mobile/game_session_events',
);

/// Launches LunaBox's native Android landscape game Activity (`LunaGameActivity`)
/// with floating virtual mouse, key mapping overlay, and right-side performance HUD.
class LunaGameHost {
  LunaGameHost._();

  static final Stream<UmeshuSessionEvent> events = _eventsChannel
      .receiveBroadcastStream()
      .map((raw) {
        if (raw is! String) return null;
        final decoded = jsonDecode(raw) as Map<String, Object?>;
        return UmeshuSessionEvent.fromJson(decoded);
      })
      .where((event) => event != null)
      .cast<UmeshuSessionEvent>();

  static Future<UmeshuSessionResult> launch(UmeshuLaunchRequest request) async {
    final resultJson = await _sessionChannel.invokeMethod<String>('launch', {
      'requestJson': jsonEncode(request.toJson()),
    });
    if (resultJson == null || resultJson.isEmpty) {
      throw const UmeshuException('internal_error', 'Missing session result');
    }
    return UmeshuSessionResult.fromJson(
      jsonDecode(resultJson) as Map<String, Object?>,
    );
  }
}
