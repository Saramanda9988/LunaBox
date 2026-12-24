import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';
import 'package:go_router/go_router.dart';

import '../../../l10n/l10n.dart';
import '../../launcher/launcher.dart';
import '../components/setting_row.dart';
import '../components/setting_section.dart';
import '../components/umeshu_runtime_sheet.dart';

class RuntimeScreen extends ConsumerWidget {
  const RuntimeScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final t = context.strings;
    // Pre-warm runtime status so opening the Umeshu sheet renders immediately
    // on frame 0 without a JNI/disk scan stalling the slide-up animation.
    final available = ref.watch(availableProvider);
    if (available.asData?.value == true) {
      ref.watch(backendProvider);
    }

    return FScaffold(
      childPad: false,
      header: FHeader.nested(
        titleAlignment: AlignmentDirectional.centerStart,
        title: Text(t.runtime),
        prefixes: [FHeaderAction.back(onPress: () => context.pop())],
      ),
      child: ListView(
        padding: const EdgeInsets.fromLTRB(16, 8, 16, 32),
        children: [
          SettingSection(
            children: [
              SettingRow(
                title: 'Umeshu',
                onPress: () => showUmeshuRuntimeSheet(context),
              ),
            ],
          ),
        ],
      ),
    );
  }
}
