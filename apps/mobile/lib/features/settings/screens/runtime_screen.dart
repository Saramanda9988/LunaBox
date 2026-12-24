import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';
import 'package:go_router/go_router.dart';

import '../../../l10n/l10n.dart';
import '../components/setting_row.dart';
import '../components/setting_section.dart';
import '../components/umeshu_runtime_sheet.dart';

class RuntimeScreen extends StatelessWidget {
  const RuntimeScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final t = context.strings;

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
