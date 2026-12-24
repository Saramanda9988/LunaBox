import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../components/ui/ui.dart';
import '../../../l10n/l10n.dart';
import '../../../stores/stores.dart';

String appLocaleLabel(AppLocale locale, Strings t) => switch (locale) {
  AppLocale.system => t.systemMode,
  AppLocale.zh => t.chinese,
  AppLocale.en => t.english,
};

Future<void> showLanguageSelectionSheet(
  BuildContext context,
  WidgetRef ref,
) async {
  final current = ref.read(localeProvider);
  final selected = await showAppSheet<AppLocale>(
    context: context,
    builder: (sheet) {
      final t = sheet.strings;
      return SheetContainer(
        title: t.selectLanguage,
        child: SheetOptionList(
          items: [
            for (final option in AppLocale.values)
              SheetOptionItem(
                title: appLocaleLabel(option, t),
                selected: option == current,
                onPress: () => Navigator.pop(sheet, option),
              ),
          ],
        ),
      );
    },
  );
  if (selected == null || !context.mounted) return;
  try {
    await ref.read(localeProvider.notifier).setLocale(selected);
  } catch (error) {
    if (context.mounted) notify(context, error);
  }
}
