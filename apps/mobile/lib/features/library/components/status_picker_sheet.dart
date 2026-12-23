import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';

import '../../../components/ui/ui.dart';
import '../../../db/db.dart';
import '../../../l10n/l10n.dart';
import '../domain/game_status.dart';
import '../providers/library_providers.dart';

Future<void> chooseStatus(
  BuildContext context,
  WidgetRef ref,
  Game game,
) async {
  final status = await showFSheet<String>(
    context: context,
    side: FLayout.btt,
    mainAxisMaxRatio: 0.75,
    builder: (sheet) {
      final colors = sheet.theme.colors;
      final typo = sheet.theme.typography;
      return SheetContainer(
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Padding(
                padding: const EdgeInsets.fromLTRB(4, 0, 4, 12),
                child: Text(
                  sheet.strings.status,
                  style: typo.display.md.copyWith(
                    fontWeight: FontWeight.w600,
                    color: colors.foreground,
                  ),
                ),
              ),
              FTileGroup(
                children: [
                  for (final s in statuses)
                    FTile(
                      title: Text(statusName(s, sheet.strings)),
                      selected: s == game.status,
                      suffix: s == game.status
                          ? Icon(FLucideIcons.check, color: colors.primary)
                          : null,
                      onPress: () => Navigator.pop(sheet, s),
                    ),
                ],
              ),
            ],
          ),
        ),
      );
    },
  );
  if (status != null && context.mounted) {
    await ref.read(gamesProvider).setStatus(game.id, status);
  }
}
