import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

import '../../../components/ui/ui.dart';
import '../../../l10n/l10n.dart';
import '../services/folder_importer.dart';

Future<ImportMode?> showImportModeSheet(BuildContext context) =>
    showFSheet<ImportMode>(
      context: context,
      side: FLayout.btt,
      useRootNavigator: true,
      builder: (sheet) => SheetContainer(
        title: sheet.strings.importFolder,
        child: SheetOptionList(
          items: [
            SheetOptionItem(
              icon: FLucideIcons.folder,
              title: sheet.strings.single,
              showChevron: true,
              onPress: () => Navigator.pop(sheet, ImportMode.single),
            ),
            SheetOptionItem(
              icon: FLucideIcons.folderPlus,
              title: sheet.strings.batch,
              showChevron: true,
              onPress: () => Navigator.pop(sheet, ImportMode.batch),
            ),
          ],
        ),
      ),
    );
