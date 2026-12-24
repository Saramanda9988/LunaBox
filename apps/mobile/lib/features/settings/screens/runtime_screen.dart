import 'dart:io';

import 'package:file_picker/file_picker.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';
import 'package:go_router/go_router.dart';

import '../../../components/ui/ui.dart';
import '../../../l10n/l10n.dart';
import '../../../stores/stores.dart';
import '../../launcher/launcher.dart';
import '../components/setting_row.dart';
import '../components/setting_section.dart';

const _fallbackComponentKinds = [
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

class RuntimeScreen extends ConsumerStatefulWidget {
  const RuntimeScreen({super.key});

  @override
  ConsumerState<RuntimeScreen> createState() => _RuntimeScreenState();
}

class _RuntimeScreenState extends ConsumerState<RuntimeScreen> {
  String? _installingKind;

  Future<void> _installComponent(String kind) async {
    if (_installingKind != null) return;
    setState(() => _installingKind = kind);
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
        setState(() => _installingKind = null);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    final colors = context.theme.colors;
    final available = ref.watch(availableProvider);
    final backendInfo = available.asData?.value == true
        ? ref.watch(backendProvider)
        : null;

    return FScaffold(
      childPad: false,
      header: FHeader.nested(
        titleAlignment: AlignmentDirectional.centerStart,
        title: Text(t.runtime),
        prefixes: [FHeaderAction.back(onPress: () => context.pop())],
      ),
      child: AsyncBody(
        available,
        (supported) => ListView(
          padding: const EdgeInsets.fromLTRB(16, 8, 16, 32),
          children: [
            if (!supported)
              SettingSection(
                children: [
                  SettingRow(
                    icon: FLucideIcons.cpu,
                    title: t.runtime,
                    subtitle: t.unavailable,
                  ),
                ],
              )
            else if (backendInfo != null)
              AsyncBody(backendInfo, (backend) {
                final allReady = backend.readyForX86 && backend.readyForX64;
                final knownKinds = {for (final c in backend.components) c.kind};
                final items = [
                  for (final c in backend.components)
                    (
                      kind: c.kind,
                      installed: c.installed,
                      subtitle: c.version?.isNotEmpty == true
                          ? c.version
                          : (c.detail?.isNotEmpty == true ? c.detail : null),
                    ),
                  for (final kind in _fallbackComponentKinds)
                    if (!knownKinds.contains(kind))
                      (kind: kind, installed: false, subtitle: null),
                ];
                final installedCount = items.where((c) => c.installed).length;

                return Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    SettingSection(
                      description: allReady
                          ? t.runtimeBundledHint
                          : t.runtimeMissingHint,
                      children: [
                        for (final (arch, ready, missing) in [
                          ('x86', backend.readyForX86, backend.missingForX86),
                          ('x64', backend.readyForX64, backend.missingForX64),
                        ])
                          SettingRow(
                            icon: ready
                                ? FLucideIcons.circleCheck
                                : FLucideIcons.circleAlert,
                            iconColor: ready
                                ? colors.primary
                                : colors.mutedForeground,
                            title: arch,
                            subtitle: ready
                                ? t.ready
                                : '${t.missing} · ${missing.join(', ')}',
                            trailing: FBadge(
                              variant: ready ? .secondary : .outline,
                              child: Text(ready ? t.ready : t.missing),
                            ),
                          ),
                      ],
                    ),
                    const SizedBox(height: 24),
                    SettingSection(
                      title:
                          '${t.bundledComponents} · $installedCount / ${items.length}',
                      description: t.installComponentHint,
                      children: [
                        for (final item in items)
                          SettingRow(
                            icon: item.installed
                                ? FLucideIcons.check
                                : FLucideIcons.minus,
                            iconColor: item.installed
                                ? colors.primary
                                : colors.mutedForeground,
                            title: item.kind,
                            subtitle:
                                item.subtitle ??
                                (item.installed ? null : t.missing),
                            trailing: _InstallComponentButton(
                              kind: item.kind,
                              semanticsLabel:
                                  '${t.replaceComponent}: ${item.kind}',
                              installing: _installingKind == item.kind,
                              disabled:
                                  _installingKind != null &&
                                  _installingKind != item.kind,
                              onPress: () => _installComponent(item.kind),
                            ),
                          ),
                      ],
                    ),
                  ],
                );
              }),
          ],
        ),
      ),
    );
  }
}

class _InstallComponentButton extends StatelessWidget {
  const _InstallComponentButton({
    required this.kind,
    required this.semanticsLabel,
    required this.installing,
    required this.disabled,
    required this.onPress,
  });

  final String kind;
  final String semanticsLabel;
  final bool installing;
  final bool disabled;
  final VoidCallback onPress;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    return FTappable(
      semanticsLabel: semanticsLabel,
      onPress: (installing || disabled) ? null : onPress,
      builder: (context, variants, child) {
        final active =
            variants.contains(FTappableVariant.pressed) ||
            variants.contains(FTappableVariant.hovered);
        return DecoratedBox(
          decoration: BoxDecoration(
            color: active ? colors.border : colors.muted,
            borderRadius: BorderRadius.circular(10),
            border: Border.all(color: colors.border, width: 0.75),
          ),
          child: child,
        );
      },
      child: SizedBox.square(
        dimension: 36,
        child: Center(
          child: installing
              ? const SizedBox.square(dimension: 16, child: FCircularProgress())
              : Icon(
                  FLucideIcons.download,
                  size: 16,
                  color: disabled ? colors.mutedForeground : colors.foreground,
                ),
        ),
      ),
    );
  }
}
