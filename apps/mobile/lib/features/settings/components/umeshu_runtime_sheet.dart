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
    final surface = dark ? const Color(0xff0d0d0d) : const Color(0xffffffff);
    final border = dark ? const Color(0x1fffffff) : const Color(0xffe4e4e7);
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

            // Lazy ListView.builder with per-row framed borders: zero ClipRRect
            // saveLayers during open animation and 120fps scrolling.
            final totalItems = 3 + items.length;
            return ListView.builder(
              physics: const AlwaysScrollableScrollPhysics(),
              itemCount: totalItems,
              itemBuilder: (context, index) {
                if (index == 0) {
                  return SheetPanel(
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        _ArchRow(
                          arch: 'x86',
                          ready: backend.readyForX86,
                          missing: backend.missingForX86,
                        ),
                        Container(height: 0.75, color: divider),
                        _ArchRow(
                          arch: 'x64',
                          ready: backend.readyForX64,
                          missing: backend.missingForX64,
                        ),
                      ],
                    ),
                  );
                }
                if (index == 1) {
                  return Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Padding(
                        padding: const EdgeInsets.fromLTRB(6, 8, 6, 16),
                        child: Text(
                          allReady
                              ? t.runtimeBundledHint
                              : t.runtimeMissingHint,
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
                    ],
                  );
                }
                final compIndex = index - 2;
                if (compIndex < items.length) {
                  final item = items[compIndex];
                  return _FramedRow(
                    surface: surface,
                    border: border,
                    divider: divider,
                    index: compIndex,
                    count: items.length,
                    child: SettingRow(
                      icon: item.installed
                          ? FLucideIcons.check
                          : FLucideIcons.minus,
                      iconColor: item.installed
                          ? colors.primary
                          : colors.mutedForeground,
                      title: item.kind,
                      subtitle:
                          item.subtitle ?? (item.installed ? null : t.missing),
                      trailing: _InstallComponentButton(
                        semanticsLabel: '${t.replaceComponent}: ${item.kind}',
                        installing: _installingKind == item.kind,
                        disabled:
                            _installingKind != null &&
                            _installingKind != item.kind,
                        onPress: () => _installComponent(item.kind),
                      ),
                    ),
                  );
                }
                return Padding(
                  padding: const EdgeInsets.fromLTRB(6, 8, 6, 8),
                  child: Text(
                    t.installComponentHint,
                    style: typo.body.xs.copyWith(color: colors.mutedForeground),
                  ),
                );
              },
            );
          }),
        );
      }),
    );
  }
}

class _ArchRow extends StatelessWidget {
  const _ArchRow({
    required this.arch,
    required this.ready,
    required this.missing,
  });

  final String arch;
  final bool ready;
  final List<String> missing;

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    final colors = context.theme.colors;
    return SettingRow(
      icon: ready ? FLucideIcons.circleCheck : FLucideIcons.circleAlert,
      iconColor: ready ? colors.primary : colors.mutedForeground,
      title: arch,
      subtitle: ready ? t.ready : '${t.missing} · ${missing.join(', ')}',
      trailing: FBadge(
        variant: ready ? .secondary : .outline,
        child: Text(ready ? t.ready : t.missing),
      ),
    );
  }
}

class _FramedRow extends StatelessWidget {
  const _FramedRow({
    required this.surface,
    required this.border,
    required this.divider,
    required this.index,
    required this.count,
    required this.child,
  });

  final Color surface;
  final Color border;
  final Color divider;
  final int index;
  final int count;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    const r = Radius.circular(14);
    final isFirst = index == 0;
    final isLast = index == count - 1;
    final side = BorderSide(color: border, width: 0.75);
    final div = BorderSide(color: divider, width: 0.75);

    if (isFirst && isLast) {
      return DecoratedBox(
        decoration: BoxDecoration(
          color: surface,
          borderRadius: const BorderRadius.all(r),
          border: Border.fromBorderSide(side),
        ),
        child: child,
      );
    }
    if (isFirst) {
      return DecoratedBox(
        decoration: BoxDecoration(
          color: surface,
          borderRadius: const BorderRadius.vertical(top: r),
          border: Border.fromBorderSide(side),
        ),
        child: child,
      );
    }
    if (isLast) {
      return DecoratedBox(
        decoration: BoxDecoration(
          color: surface,
          borderRadius: const BorderRadius.vertical(bottom: r),
          border: Border.fromBorderSide(side),
        ),
        child: child,
      );
    }
    final isBeforeLast = index == count - 2;
    return DecoratedBox(
      decoration: BoxDecoration(
        color: surface,
        border: Border(
          left: side,
          right: side,
          bottom: isBeforeLast ? BorderSide.none : div,
        ),
      ),
      child: child,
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
