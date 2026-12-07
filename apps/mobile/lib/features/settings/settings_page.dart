import 'dart:io';

import 'package:file_picker/file_picker.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:permission_handler/permission_handler.dart';

import '../../app/providers.dart';
import '../../app/widgets.dart';
import '../../import/storage_access.dart';

const _kinds = [
  'wine-pe',
  'fex-wow64',
  'fex-arm64ec',
  'dxvk-x86',
  'dxvk-x64',
  'cnc-ddraw',
  'turnip',
  'midi-soundfont',
];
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
  String kind = _kinds.first;
  bool installing = false;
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

  Future<void> _install() async {
    setState(() => installing = true);
    try {
      final selected = await FilePicker.platform.pickFiles();
      if (selected == null || !mounted) {
        return;
      }
      final file = selected.files.single;
      final path = file.path;
      if (path == null) {
        throw FileSystemException('The selected file has no local copy.');
      }
      final runtime = ref.read(runtimeProvider);
      if (file.name.toLowerCase().endsWith('.zip')) {
        await runtime.installComponentZip(kind, path);
      } else {
        await runtime.installComponentFile(kind, path);
      }
      if (mounted) {
        ref.invalidate(backendProvider);
        notify(context, context.strings.installed);
      }
    } catch (e) {
      if (mounted) {
        notify(context, e);
      }
    } finally {
      if (mounted) {
        setState(() => installing = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    final available = ref.watch(availableProvider);
    final backendInfo = available.asData?.value == true
        ? ref.watch(backendProvider)
        : null;
    return Scaffold(
      appBar: AppBar(title: Text(t.settings)),
      body: ListView(
        padding: const EdgeInsets.fromLTRB(16, 4, 16, 24),
        children: [
          Text(t.runtime, style: Theme.of(context).textTheme.titleLarge),
          AsyncBody(
            available,
            (supported) => supported
                ? Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      if (backendInfo != null)
                        AsyncBody(
                          backendInfo,
                          (backend) => Column(
                            children: [
                              for (final (arch, ready, missing) in [
                                (
                                  'x86',
                                  backend.readyForX86,
                                  backend.missingForX86,
                                ),
                                (
                                  'x64',
                                  backend.readyForX64,
                                  backend.missingForX64,
                                ),
                              ])
                                ListTile(
                                  contentPadding: EdgeInsets.zero,
                                  title: Text(arch),
                                  leading: Icon(
                                    ready
                                        ? Icons.check_circle_outline
                                        : Icons.extension_outlined,
                                  ),
                                  subtitle: Text(
                                    ready
                                        ? t.ready
                                        : '${t.missing} · ${missing.join(', ')}',
                                  ),
                                ),
                            ],
                          ),
                        ),
                      DropdownButtonFormField<String>(
                        initialValue: kind,
                        decoration: InputDecoration(labelText: t.component),
                        items: [
                          for (final k in _kinds)
                            DropdownMenuItem(value: k, child: Text(k)),
                        ],
                        onChanged: installing
                            ? null
                            : (value) => setState(() => kind = value!),
                      ),
                      OutlinedButton.icon(
                        icon: const Icon(Icons.file_open_outlined),
                        label: Text(t.install),
                        onPressed: installing ? null : _install,
                      ),
                      if (installing) const LinearProgressIndicator(),
                    ],
                  )
                : Padding(
                    padding: const EdgeInsets.symmetric(vertical: 12),
                    child: Text(t.unavailable),
                  ),
          ),
          const Divider(),
          ListTile(
            contentPadding: EdgeInsets.zero,
            title: Text(t.permission),
            subtitle: Platform.isAndroid
                ? AsyncBody(
                    ref.watch(_permissionProvider),
                    (ok) => Text(ok ? t.granted : t.restricted),
                  )
                : Text(t.systemManaged),
            onTap: Platform.isAndroid
                ? () async {
                    await ensureStorageAccess(context);
                    if (mounted) {
                      ref.invalidate(_permissionProvider);
                    }
                  }
                : null,
          ),
          AsyncBody(
            ref.watch(adultCoversProvider),
            (enabled) => SwitchListTile(
              contentPadding: EdgeInsets.zero,
              title: Text(t.showNsfw),
              value: enabled,
              onChanged: (value) async {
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
          const Divider(),
          ListTile(
            contentPadding: EdgeInsets.zero,
            title: Text(t.about),
            subtitle: AsyncBody(
              ref.watch(versionProvider),
              (version) => Text('LunaBox $version'),
            ),
          ),
        ],
      ),
    );
  }
}
