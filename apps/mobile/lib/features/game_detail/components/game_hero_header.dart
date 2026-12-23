import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

import '../../../db/db.dart';
import '../../../l10n/l10n.dart';
import '../../library/library.dart';

class GameHeroHeader extends StatelessWidget {
  const GameHeroHeader({
    required this.game,
    required this.onChangeStatus,
    super.key,
  });

  final Game game;
  final VoidCallback onChangeStatus;

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    final colors = context.theme.colors;
    final typo = context.theme.typography;

    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        SizedBox(width: 112, height: 168, child: Cover(game)),
        const SizedBox(width: 16),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                game.name,
                style: typo.display.lg.copyWith(
                  fontWeight: FontWeight.w700,
                  color: colors.foreground,
                ),
              ),
              if (game.company.isNotEmpty) ...[
                const SizedBox(height: 4),
                Text(
                  game.company,
                  style: typo.body.sm.copyWith(color: colors.mutedForeground),
                ),
              ],
              if (game.releaseDate.isNotEmpty) ...[
                const SizedBox(height: 2),
                Text(
                  game.releaseDate,
                  style: typo.body.xs.copyWith(color: colors.mutedForeground),
                ),
              ],
              if (game.rating != null) ...[
                const SizedBox(height: 8),
                FBadge(
                  variant: .secondary,
                  child: Text(
                    '${t.rating}  ${game.rating!.toStringAsFixed(1)} / 10',
                  ),
                ),
              ],
              const SizedBox(height: 10),
              FButton(
                variant: .outline,
                size: .xs,
                mainAxisSize: .min,
                prefix: const Icon(FLucideIcons.tag, size: 14),
                onPress: onChangeStatus,
                child: Text(statusName(game.status, t)),
              ),
            ],
          ),
        ),
      ],
    );
  }
}
