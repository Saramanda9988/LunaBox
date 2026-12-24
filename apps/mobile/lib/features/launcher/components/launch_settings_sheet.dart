import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

import '../../../components/ui/ui.dart';
import '../../../db/db.dart';
import '../../../l10n/l10n.dart';
import 'launch_settings_panel.dart';

class LaunchSettingsSheet extends StatefulWidget {
  const LaunchSettingsSheet(this.game, {super.key});
  final Game game;

  @override
  State<LaunchSettingsSheet> createState() => _LaunchSettingsSheetState();
}

class _LaunchSettingsSheetState extends State<LaunchSettingsSheet> {
  bool _busy = false;

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    return SheetContainer(
      title: t.launchSettings,
      trailing: FButton.icon(
        variant: .ghost,
        size: .xs,
        onPress: _busy ? null : () => Navigator.pop(context),
        child: const Icon(FLucideIcons.x),
      ),
      padding: EdgeInsets.fromLTRB(
        10,
        10,
        10,
        12 + MediaQuery.viewInsetsOf(context).bottom,
      ),
      child: SizedBox(
        height: MediaQuery.sizeOf(context).height * 0.78,
        child: LaunchSettingsPanel(
          widget.game,
          scrollable: true,
          onBusyChanged: (busy) => setState(() => _busy = busy),
          onSaved: () {
            if (mounted) Navigator.pop(context);
          },
        ),
      ),
    );
  }
}
