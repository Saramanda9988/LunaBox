import 'dart:io';

import 'package:file_picker/file_picker.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';

import '../../../components/ui/ui.dart';
import '../../../l10n/l10n.dart';
import '../../../stores/stores.dart';
import '../../launcher/launcher.dart';

const _componentKinds = [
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

class RuntimeSection extends ConsumerStatefulWidget {
  const RuntimeSection({super.key});

  @override
  ConsumerState<RuntimeSection> createState() => _RuntimeSectionState();
}

class _RuntimeSectionState extends ConsumerState<RuntimeSection> {
  String kind = _componentKinds.first;
  bool installing = false;
  bool showComponents = false;
  bool? showOverride;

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

    return AsyncBody(
      available,
      (supported) => supported
          ? Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (backendInfo != null)
                  AsyncBody(backendInfo, (backend) {
                    final allReady = backend.readyForX86 && backend.readyForX64;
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
                                  child: Text(ready ? t.ready : t.missing),
                                ),
                              ),
                            if (backend.components.isNotEmpty)
                              FTile(
                                prefix: const Icon(FLucideIcons.package),
                                title: Text(t.bundledComponents),
                                details: Text(
                                  '$installedCount / ${backend.components.length}',
                                ),
                                suffix: DisclosureIcon(
                                  expanded: showComponents,
                                ),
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
                              suffix: DisclosureIcon(expanded: overrideOpen),
                              onPress: () =>
                                  setState(() => showOverride = !overrideOpen),
                            ),
                          ],
                        ),
                        if (overrideOpen) ...[
                          const SizedBox(height: 8),
                          FCard(
                            child: Padding(
                              padding: const EdgeInsets.all(16),
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.stretch,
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
                                    items: {
                                      for (final k in _componentKinds) k: k,
                                    },
                                  ),
                                  const SizedBox(height: 12),
                                  FButton(
                                    variant: .outline,
                                    prefix: const Icon(FLucideIcons.download),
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
    );
  }
}
