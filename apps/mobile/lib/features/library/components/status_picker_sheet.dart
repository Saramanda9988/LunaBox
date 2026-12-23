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
    useRootNavigator: true,
    mainAxisMaxRatio: 0.75,
    builder: (sheet) => SheetContainer(
      title: sheet.strings.status,
      child: SingleChildScrollView(
        child: SheetOptionList(
          items: [
            for (final s in statuses)
              SheetOptionItem(
                title: statusName(s, sheet.strings),
                selected: s == game.status,
                onPress: () => Navigator.pop(sheet, s),
              ),
          ],
        ),
      ),
    ),
  );
  if (status != null && context.mounted) {
    await ref.read(gamesProvider).setStatus(game.id, status);
  }
}
