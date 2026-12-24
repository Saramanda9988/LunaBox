import 'dart:io';

import 'package:file_picker/file_picker.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';

import '../../../components/ui/ui.dart';
import '../../../l10n/l10n.dart';
import '../../../stores/stores.dart';
import '../../launcher/launcher.dart';
import 'setting_row.dart';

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

Future<void> showUmeshuRuntimeSheet(BuildContext context) => showAppSheet<void>(
  context: context,
  maxHeightRatio: 0.85,
  builder: (_) => const UmeshuRuntimeSheet(),
);

class UmeshuRuntimeSheet extends ConsumerStatefulWidget {
  const UmeshuRuntimeSheet({super.key});

  @override
  ConsumerState<UmeshuRuntimeSheet> createState() => _UmeshuRuntimeSheetState();
}

class _UmeshuRuntimeSheetState extends ConsumerState<UmeshuRuntimeSheet> {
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
    final typo = context.theme.typography;
    final dark = colors.brightness == Brightness.dark;
    final divider = dark ? const Color(0x1affffff) : const Color(0xffe4e4e7);
    final available = ref.watch(availableProvider);
    final backendInfo = available.asData?.value == true
        ? ref.watch(backendProvider)
        : null;

    return SheetContainer(
      title: 'Umeshu',
      trailing: FButton.icon(
        variant: .ghost,
        size: .xs,
        onPress: _installingKind != null ? null : () => Navigator.pop(context),
        child: const Icon(FLucideIcons.x),
      ),
      child: AsyncBody(available, (supported) {
        if (!supported) {
          return SheetPanel(
            padding: const EdgeInsets.all(16),
            child: Row(
              children: [
                Icon(FLucideIcons.cpu, size: 18, color: colors.mutedForeground),
                const SizedBox(width: 12),
                Expanded(
                  child: Text(
                    t.unavailable,
                    style: typo.body.sm.copyWith(color: colors.mutedForeground),
                  ),
                ),
              ],
            ),
          );
        }

        if (backendInfo == null) {
          return const SizedBox.shrink();
        }

        return SizedBox(
          height: MediaQuery.sizeOf(context).height * 0.72,
          child: AsyncBody(backendInfo, (backend) {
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

            return SingleChildScrollView(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  SheetPanel(
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        for (final (index, entry) in [
                          ('x86', backend.readyForX86, backend.missingForX86),
                          ('x64', backend.readyForX64, backend.missingForX64),
                        ].indexed) ...[
                          if (index > 0)
                            Container(height: 0.75, color: divider),
                          SettingRow(
                            icon: entry.$2
                                ? FLucideIcons.circleCheck
                                : FLucideIcons.circleAlert,
                            iconColor: entry.$2
                                ? colors.primary
                                : colors.mutedForeground,
                            title: entry.$1,
                            subtitle: entry.$2
                                ? t.ready
                                : '${t.missing} · ${entry.$3.join(', ')}',
                            trailing: FBadge(
                              variant: entry.$2 ? .secondary : .outline,
                              child: Text(entry.$2 ? t.ready : t.missing),
                            ),
                          ),
                        ],
                      ],
                    ),
                  ),
                  Padding(
                    padding: const EdgeInsets.fromLTRB(6, 8, 6, 16),
                    child: Text(
                      allReady ? t.runtimeBundledHint : t.runtimeMissingHint,
                      style: typo.body.xs.copyWith(
                        color: colors.mutedForeground,
                      ),
                    ),
                  ),
                  Padding(
                    padding: const EdgeInsets.fromLTRB(6, 0, 6, 8),
                    child: Text(
                      '${t.bundledComponents} · $installedCount / ${items.length}',
                      style: typo.body.xs.copyWith(
                        fontSize: 13,
                        fontWeight: FontWeight.w500,
                        color: colors.mutedForeground,
                      ),
                    ),
                  ),
                  SheetPanel(
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        for (final (index, item) in items.indexed) ...[
                          if (index > 0)
                            Container(height: 0.75, color: divider),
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
                      ],
                    ),
                  ),
                  Padding(
                    padding: const EdgeInsets.fromLTRB(6, 8, 6, 4),
                    child: Text(
                      t.installComponentHint,
                      style: typo.body.xs.copyWith(
                        color: colors.mutedForeground,
                      ),
                    ),
                  ),
                ],
              ),
            );
          }),
        );
      }),
    );
  }
}

class _InstallComponentButton extends StatelessWidget {
  const _InstallComponentButton({
    required this.semanticsLabel,
    required this.installing,
    required this.disabled,
    required this.onPress,
  });

  final String semanticsLabel;
  final bool installing;
  final bool disabled;
  final VoidCallback onPress;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    return Semantics(
      label: semanticsLabel,
      button: true,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: (installing || disabled) ? null : onPress,
        child: DecoratedBox(
          decoration: BoxDecoration(
            color: colors.muted,
            borderRadius: BorderRadius.circular(10),
            border: Border.all(color: colors.border, width: 0.75),
          ),
          child: SizedBox.square(
            dimension: 34,
            child: Center(
              child: installing
                  ? const SizedBox.square(
                      dimension: 15,
                      child: FCircularProgress(),
                    )
                  : Icon(
                      FLucideIcons.download,
                      size: 16,
                      color: disabled
                          ? colors.mutedForeground
                          : colors.foreground,
                    ),
            ),
          ),
        ),
      ),
    );
  }
}
