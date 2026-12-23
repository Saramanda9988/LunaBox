import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

import '../../../components/ui/ui.dart';
import '../../../l10n/l10n.dart';
import '../services/folder_importer.dart';

Future<ImportMode?> showImportModeSheet(BuildContext context) =>
    showFSheet<ImportMode>(
      context: context,
      side: FLayout.btt,
      builder: (sheet) => SheetContainer(
        child: FTileGroup(
          physics: const NeverScrollableScrollPhysics(),
          children: [
            FTile(
              prefix: const Icon(FLucideIcons.folder),
              title: Text(sheet.strings.single),
              onPress: () => Navigator.pop(sheet, ImportMode.single),
            ),
            FTile(
              prefix: const Icon(FLucideIcons.folderPlus),
              title: Text(sheet.strings.batch),
              onPress: () => Navigator.pop(sheet, ImportMode.batch),
            ),
          ],
        ),
      ),
    );
