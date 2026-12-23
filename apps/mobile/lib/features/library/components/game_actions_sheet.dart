import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

import '../../../components/ui/ui.dart';
import '../../../l10n/l10n.dart';

enum GameAction { status, remove }

Future<GameAction?> showGameActionsSheet(BuildContext context) =>
    showFSheet<GameAction>(
      context: context,
      side: FLayout.btt,
      builder: (sheet) => SheetContainer(
        child: FTileGroup(
          physics: const NeverScrollableScrollPhysics(),
          children: [
            FTile(
              prefix: const Icon(FLucideIcons.tag),
              title: Text(sheet.strings.status),
              onPress: () => Navigator.pop(sheet, GameAction.status),
            ),
            FTile(
              variant: .destructive,
              prefix: const Icon(FLucideIcons.trash2),
              title: Text(sheet.strings.remove),
              onPress: () => Navigator.pop(sheet, GameAction.remove),
            ),
          ],
        ),
      ),
    );
