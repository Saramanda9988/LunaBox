import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';

import '../../../components/ui/ui.dart';
import '../../../l10n/l10n.dart';
import '../../../stores/stores.dart';
import '../../../theme/theme.dart';

class AppearanceCard extends ConsumerWidget {
  const AppearanceCard({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final t = context.strings;
    final mode = ref.watch(appearanceProvider);
    final typography = context.theme.typography;

    return FCard(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              t.appearance,
              style: typography.display.md.copyWith(
                fontWeight: FontWeight.w600,
              ),
            ),
            const SizedBox(height: 12),
            Segments(
              labels: [t.systemMode, t.lightMode, t.darkMode],
              selected: mode.index,
              onChange: (i) {
                ref
                    .read(appearanceProvider.notifier)
                    .setMode(ThemeMode.values[i])
                    .catchError((Object error) {
                      if (context.mounted) notify(context, error);
                    });
              },
            ),
          ],
        ),
      ),
    );
  }
}
