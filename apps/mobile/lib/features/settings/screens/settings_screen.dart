import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';
import 'package:go_router/go_router.dart';
import 'package:permission_handler/permission_handler.dart';

import '../../../components/ui/ui.dart';
import '../../../l10n/l10n.dart';
import '../../../stores/stores.dart';
import '../../launcher/launcher.dart';
import '../../library/library.dart';
import '../components/language_selection_sheet.dart';
import '../components/setting_row.dart';
import '../components/setting_section.dart';
import '../components/theme_selection_sheet.dart';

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

  String? _runtimeStatusLabel(Strings t) {
    final available = ref.watch(availableProvider);
    final supported = available.asData?.value;
    if (supported == null) return null;
    if (!supported) return t.runtimeUnavailableShort;
    final backend = ref.watch(backendProvider).asData?.value;
    if (backend == null) return null;
    return backend.readyForX86 && backend.readyForX64 ? t.ready : t.missing;
  }

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    final themeMode = ref.watch(appearanceProvider);
    final locale = ref.watch(localeProvider);
    final permission = Platform.isAndroid
        ? ref.watch(_permissionProvider).asData?.value
        : null;
    final adultCovers = ref.watch(adultCoversProvider).asData?.value;
    final version = ref.watch(versionProvider).asData?.value;

    return FScaffold(
      childPad: false,
      child: SafeArea(
        bottom: false,
        child: ListView(
          padding: const EdgeInsets.fromLTRB(16, 16, 16, 32),
          children: [
            SettingSection(
              title: t.appearance,
              children: [
                SettingRow(
                  title: t.theme,
                  value: themeModeLabel(themeMode, t),
                  onPress: () => showThemeSelectionSheet(context, ref),
                ),
                SettingRow(
                  title: t.language,
                  value: appLocaleLabel(locale, t),
                  onPress: () => showLanguageSelectionSheet(context, ref),
                ),
              ],
            ),
            const SizedBox(height: 24),
            SettingSection(
              children: [
                SettingRow(
                  title: t.runtime,
                  value: _runtimeStatusLabel(t),
                  onPress: () => context.push('/settings/runtime'),
                ),
                SettingRow(
                  title: t.permission,
                  value: Platform.isAndroid
                      ? (permission == null
                            ? null
                            : (permission ? t.granted : t.restricted))
                      : t.systemManaged,
                  showChevron: Platform.isAndroid,
                  onPress: Platform.isAndroid
                      ? () async {
                          await ensureStorageAccess(context);
                          if (mounted) {
                            ref.invalidate(_permissionProvider);
                          }
                        }
                      : null,
                ),
                SettingRow(
                  title: t.showNsfw,
                  onPress: adultCovers == null
                      ? null
                      : () async {
                          try {
                            await setAdultCovers(!adultCovers);
                            if (mounted) {
                              ref.invalidate(adultCoversProvider);
                            }
                          } catch (e) {
                            if (context.mounted) {
                              notify(context, e);
                            }
                          }
                        },
                  trailing: SizedBox(
                    height: 28,
                    child: FittedBox(
                      child: FSwitch(
                        value: adultCovers ?? false,
                        enabled: adultCovers != null,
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
                ),
              ],
            ),
            const SizedBox(height: 24),
            SettingSection(
              children: [
                SettingRow(
                  title: t.about,
                  value: version == null ? null : 'LunaBox $version',
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
