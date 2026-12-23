import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

import '../../../components/ui/ui.dart';
import '../../../l10n/l10n.dart';

enum GameAction { status, remove }

Future<GameAction?> showGameActionsSheet(
  BuildContext context, {
  String? title,
}) => showFSheet<GameAction>(
  context: context,
  side: FLayout.btt,
  useRootNavigator: true,
  builder: (sheet) => SheetContainer(
    title: title,
    child: SheetOptionList(
      items: [
        SheetOptionItem(
          icon: FLucideIcons.tag,
          title: sheet.strings.status,
          showChevron: true,
          onPress: () => Navigator.pop(sheet, GameAction.status),
        ),
        SheetOptionItem(
          icon: FLucideIcons.trash2,
          title: sheet.strings.remove,
          destructive: true,
          onPress: () => Navigator.pop(sheet, GameAction.remove),
        ),
      ],
    ),
  ),
);
