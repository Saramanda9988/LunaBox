import '../../../l10n/l10n.dart';

const statuses = [
  'not_started',
  'want_to_play',
  'playing',
  'completed',
  'on_hold',
  'dropped',
];

String statusName(String status, Strings text) => switch (status) {
  'not_started' => text.notStarted,
  'want_to_play' => text.wantToPlay,
  'playing' => text.playing,
  'completed' => text.completed,
  'on_hold' => text.onHold,
  'dropped' => text.dropped,
  _ => status,
};
