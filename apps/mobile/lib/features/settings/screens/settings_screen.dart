import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';
import 'package:permission_handler/permission_handler.dart';

import '../../../components/ui/ui.dart';
import '../../../l10n/l10n.dart';
import '../../../stores/stores.dart';
import '../../library/library.dart';
import '../components/appearance_card.dart';
import '../components/runtime_section.dart';

final _permissionProvider = FutureProvider.autoDispose(
  (ref) => Permission.manageExternalStorage.isGranted,
);

class SettingsPage extends ConsumerStatefulWidget {
  const SettingsPage({super.key});

  @override
  ConsumerState<SettingsPage> createState() => _SettingsState();
}

class _SettingsState extends ConsumerState<SettingsPage>
    with WidgetsBindingObserver {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed) {
      ref.invalidate(_permissionProvider);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = context.strings;

    return FScaffold(
      childPad: false,
      header: FHeader(title: Text(t.settings)),
      child: ListView(
        padding: const EdgeInsets.fromLTRB(16, 6, 16, 32),
        children: [
          const AppearanceCard(),
          const SizedBox(height: 20),
          const RuntimeSection(),
          const SizedBox(height: 20),
          FTileGroup(
            physics: const NeverScrollableScrollPhysics(),
            children: [
              FTile(
                prefix: const Icon(FLucideIcons.hardDrive),
                title: Text(t.permission),
                subtitle: Platform.isAndroid
                    ? AsyncBody(
                        ref.watch(_permissionProvider),
                        (ok) => Text(ok ? t.granted : t.restricted),
                      )
                    : Text(t.systemManaged),
                suffix: Platform.isAndroid
                    ? const Icon(FLucideIcons.chevronRight)
                    : null,
                onPress: Platform.isAndroid
                    ? () async {
                        await ensureStorageAccess(context);
                        if (mounted) {
                          ref.invalidate(_permissionProvider);
                        }
                      }
                    : null,
              ),
              FTile(
                prefix: const Icon(FLucideIcons.eyeOff),
                title: Text(t.showNsfw),
                suffix: AsyncBody(
                  ref.watch(adultCoversProvider),
                  (enabled) => FSwitch(
                    value: enabled,
                    onChange: (value) async {
                      try {
                        await setAdultCovers(value);
                        if (mounted) {
                          ref.invalidate(adultCoversProvider);
                        }
                      } catch (e) {
                        if (context.mounted) {
                          notify(context, e);
                        }
                      }
                    },
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: 20),
          FTileGroup(
            physics: const NeverScrollableScrollPhysics(),
            children: [
              FTile(
                prefix: const Icon(FLucideIcons.info),
                title: Text(t.about),
                subtitle: AsyncBody(
                  ref.watch(versionProvider),
                  (version) => Text('LunaBox $version'),
                ),
              ),
            ],
          ),
        ],
      ),
    );
  }
}
