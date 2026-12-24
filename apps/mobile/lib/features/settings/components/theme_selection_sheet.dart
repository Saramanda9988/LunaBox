import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../components/ui/ui.dart';
import '../../../l10n/l10n.dart';
import '../../../stores/stores.dart';
import '../../../theme/theme.dart';

String themeModeLabel(ThemeMode mode, Strings t) => switch (mode) {
  ThemeMode.system => t.systemMode,
  ThemeMode.light => t.lightMode,
  ThemeMode.dark => t.darkMode,
};

Future<void> showThemeSelectionSheet(
  BuildContext context,
  WidgetRef ref,
) async {
  final current = ref.read(appearanceProvider);
  final selected = await showAppSheet<ThemeMode>(
    context: context,
    builder: (sheet) {
      final t = sheet.strings;
      return SheetContainer(
        title: t.selectTheme,
        child: SheetOptionList(
          items: [
            for (final mode in const [
              ThemeMode.system,
              ThemeMode.light,
              ThemeMode.dark,
            ])
              SheetOptionItem(
                title: themeModeLabel(mode, t),
                selected: mode == current,
                onPress: () => Navigator.pop(sheet, mode),
              ),
          ],
        ),
      );
    },
  );
  if (selected == null || !context.mounted) return;
  try {
    await ref.read(appearanceProvider.notifier).setMode(selected);
  } catch (error) {
    if (context.mounted) notify(context, error);
  }
}
