import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';
import 'package:go_router/go_router.dart';

import '../../../l10n/l10n.dart';
import '../domain/stats_models.dart';

class TopGamesSection extends StatelessWidget {
  const TopGamesSection(this.rows, {super.key});
  final List<GameTime> rows;

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    if (rows.isEmpty) {
      return FTileGroup(
        physics: const NeverScrollableScrollPhysics(),
        label: Text(t.top),
        children: [
          FTile(
            prefix: const Icon(FLucideIcons.clock),
            title: Text(t.noSessions),
          ),
        ],
      );
    }
    return FTileGroup(
      physics: const NeverScrollableScrollPhysics(),
      label: Text(t.top),
      children: [
        for (final row in rows)
          FTile(
            title: Text(row.name),
            details: Text(elapsed(row.seconds, t)),
            suffix: const Icon(FLucideIcons.chevronRight),
            onPress: () => context.push('/game/${row.id}'),
          ),
      ],
    );
  }
}
