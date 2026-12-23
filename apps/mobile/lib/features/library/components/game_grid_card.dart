import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

import '../../../db/db.dart';
import '../../../l10n/l10n.dart';
import '../domain/game_status.dart';
import 'game_cover.dart';

class GameGridCard extends StatelessWidget {
  const GameGridCard({
    required this.game,
    required this.coverHeight,
    required this.onPress,
    required this.onLongPress,
    super.key,
  });

  final Game game;
  final double coverHeight;
  final VoidCallback onPress;
  final VoidCallback onLongPress;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final typo = context.theme.typography;
    final company = game.company.trim();
    return FTappable(
      onPress: onPress,
      onLongPress: onLongPress,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          SizedBox(
            height: coverHeight,
            child: Stack(
              fit: StackFit.expand,
              children: [
                Cover(game),
                PositionedDirectional(
                  bottom: 6,
                  end: 6,
                  start: 6,
                  child: Align(
                    alignment: AlignmentDirectional.bottomEnd,
                    child: DecoratedBox(
                      decoration: BoxDecoration(
                        color: const Color(0xd9ffffff),
                        borderRadius: context.theme.style.borderRadius.pill,
                      ),
                      child: Padding(
                        padding: const EdgeInsets.symmetric(
                          horizontal: 7,
                          vertical: 2,
                        ),
                        child: Text(
                          statusName(game.status, context.strings),
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: typo.body.xs.copyWith(
                            fontSize: 10,
                            height: 1.4,
                            color: const Color(0xff171717),
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(height: 8),
          Text(
            game.name,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: typo.body.sm.copyWith(
              fontSize: 14,
              height: 1.35,
              fontWeight: FontWeight.w600,
              color: colors.foreground,
            ),
          ),
          const SizedBox(height: 2),
          Text(
            company.isEmpty ? context.strings.localGame : company,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: typo.body.xs.copyWith(
              fontSize: 12,
              height: 1.35,
              color: colors.mutedForeground,
            ),
          ),
        ],
      ),
    );
  }
}
