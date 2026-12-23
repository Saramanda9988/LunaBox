import 'dart:io';

import 'package:file_picker/file_picker.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:permission_handler/permission_handler.dart';

import '../../app/providers.dart';
import '../../app/theme.dart';
import '../../app/widgets.dart';
import '../../import/storage_access.dart';
import 'appearance_card.dart';

const _kinds = [
  'wine-pe',
  'fex-wow64',
  'fex-arm64ec',
  'dxvk-x86',
  'dxvk-x86-native',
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
  bool showComponents = false;
  bool? showOverride;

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
        throw const FileSystemException('The selected file has no local copy.');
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

    return FScaffold(
      childPad: false,
      header: FHeader(title: Text(t.settings)),
      child: ListView(
        padding: const EdgeInsets.fromLTRB(16, 6, 16, 32),
        children: [
          const AppearanceCard(),
          const SizedBox(height: 20),
          AsyncBody(
            available,
            (supported) => supported
                ? Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      if (backendInfo != null)
                        AsyncBody(backendInfo, (backend) {
                          final allReady =
                              backend.readyForX86 && backend.readyForX64;
                          final overrideOpen = showOverride ?? !allReady;
                          final installedCount = backend.components
                              .where((c) => c.installed)
                              .length;
                          return Column(
                            crossAxisAlignment: CrossAxisAlignment.stretch,
                            children: [
                              FTileGroup(
                                physics: const NeverScrollableScrollPhysics(),
                                label: Text(t.runtime),
                                description: Text(
                                  allReady
                                      ? t.runtimeBundledHint
                                      : t.runtimeMissingHint,
                                ),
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
                                    FTile(
                                      prefix: Icon(
                                        ready
                                            ? FLucideIcons.circleCheck
                                            : FLucideIcons.circleAlert,
                                      ),
                                      title: Text(arch),
                                      subtitle: Text(
                                        ready
                                            ? t.ready
                                            : '${t.missing} · ${missing.join(', ')}',
                                      ),
                                      suffix: FBadge(
                                        variant: ready ? .secondary : .outline,
                                        child: Text(
                                          ready ? t.ready : t.missing,
                                        ),
                                      ),
                                    ),
                                  if (backend.components.isNotEmpty)
                                    FTile(
                                      prefix: const Icon(FLucideIcons.package),
                                      title: Text(t.bundledComponents),
                                      details: Text(
                                        '$installedCount / ${backend.components.length}',
                                      ),
                                      suffix: _DisclosureIcon(showComponents),
                                      onPress: () => setState(
                                        () => showComponents = !showComponents,
                                      ),
                                    ),
                                  if (showComponents)
                                    for (final c in backend.components)
                                      FTile(
                                        prefix: Icon(
                                          c.installed
                                              ? FLucideIcons.check
                                              : FLucideIcons.minus,
                                        ),
                                        title: Text(c.kind),
                                        subtitle:
                                            (c.version?.isNotEmpty == true ||
                                                c.detail?.isNotEmpty == true)
                                            ? Text(
                                                c.version?.isNotEmpty == true
                                                    ? c.version!
                                                    : c.detail!,
                                              )
                                            : null,
                                        suffix: FBadge(
                                          variant: c.installed
                                              ? .secondary
                                              : .outline,
                                          child: Text(
                                            c.installed ? t.ready : t.missing,
                                          ),
                                        ),
                                      ),
                                ],
                              ),
                              const SizedBox(height: 12),
                              FTileGroup(
                                physics: const NeverScrollableScrollPhysics(),
                                children: [
                                  FTile(
                                    prefix: const Icon(FLucideIcons.wrench),
                                    title: Text(t.overrideComponent),
                                    subtitle: Text(t.overrideComponentHint),
                                    suffix: _DisclosureIcon(overrideOpen),
                                    onPress: () => setState(
                                      () => showOverride = !overrideOpen,
                                    ),
                                  ),
                                ],
                              ),
                              if (overrideOpen) ...[
                                const SizedBox(height: 8),
                                FCard(
                                  child: Padding(
                                    padding: const EdgeInsets.all(16),
                                    child: Column(
                                      crossAxisAlignment:
                                          CrossAxisAlignment.stretch,
                                      children: [
                                        FSelect<String>(
                                          label: Text(t.component),
                                          enabled: !installing,
                                          control: .lifted(
                                            value: kind,
                                            onChange: (value) {
                                              if (value != null) {
                                                setState(() => kind = value);
                                              }
                                            },
                                          ),
                                          items: {for (final k in _kinds) k: k},
                                        ),
                                        const SizedBox(height: 12),
                                        FButton(
                                          variant: .outline,
                                          prefix: const Icon(
                                            FLucideIcons.download,
                                          ),
                                          onPress: installing ? null : _install,
                                          child: Text(t.install),
                                        ),
                                        if (installing) ...[
                                          const SizedBox(height: 12),
                                          const FProgress(),
                                        ],
                                      ],
                                    ),
                                  ),
                                ),
                              ],
                            ],
                          );
                        }),
                    ],
                  )
                : FTileGroup(
                    physics: const NeverScrollableScrollPhysics(),
                    label: Text(t.runtime),
                    children: [
                      FTile(
                        prefix: const Icon(FLucideIcons.cpu),
                        title: Text(t.unavailable, maxLines: 5),
                      ),
                    ],
                  ),
          ),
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

class _DisclosureIcon extends StatelessWidget {
  const _DisclosureIcon(this.expanded);
  final bool expanded;

  @override
  Widget build(BuildContext context) => AnimatedRotation(
    turns: expanded ? .5 : 0,
    duration: motionDuration(context),
    curve: Curves.easeOut,
    child: const Icon(FLucideIcons.chevronDown),
  );
}
