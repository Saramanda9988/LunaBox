import 'dart:ui' show ImageFilter;

import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

ImageFilter _dropdownBarrierFilter(BuildContext context, double animation) =>
    ColorFilter.mode(
      context.theme.colors.barrier.withValues(alpha: animation * 0.15),
      BlendMode.srcOver,
    );

class DropdownMenuItem {
  const DropdownMenuItem({
    required this.label,
    required this.onPress,
    this.selected = false,
    this.closeOnSelect = true,
  });

  final String label;
  final VoidCallback onPress;
  final bool selected;
  final bool closeOnSelect;
}

class DropdownMenuSection {
  const DropdownMenuSection({required this.items, this.label});

  final String? label;
  final List<DropdownMenuItem> items;
}

/// Popover dropdown menu styled after Umi UI's DropdownMenu and Lunar's sort menu.
class DropdownMenu extends StatelessWidget {
  const DropdownMenu({
    required this.sections,
    required this.triggerBuilder,
    this.minWidth = 216,
    this.maxWidth = 248,
    this.alignStart = false,
    super.key,
  });

  final List<DropdownMenuSection> sections;
  final Widget Function(BuildContext context, VoidCallback toggle)
  triggerBuilder;
  final double minWidth;
  final double maxWidth;
  final bool alignStart;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final dark = colors.brightness == Brightness.dark;
    final panelRadius = BorderRadius.circular(16);

    return FPopover(
      popoverAnchor: alignStart ? Alignment.topLeft : Alignment.topRight,
      childAnchor: alignStart ? Alignment.bottomLeft : Alignment.bottomRight,
      spacing: const FPortalSpacing(8),
      constraints: FPortalConstraints(minWidth: minWidth, maxWidth: maxWidth),
      popoverClipBehavior: Clip.antiAlias,
      style: .delta(
        barrierFilter: _dropdownBarrierFilter,
        decoration: .value(
          BoxDecoration(
            color: colors.card,
            borderRadius: panelRadius,
            border: Border.all(color: colors.border),
            boxShadow: [
              BoxShadow(
                color: dark ? const Color(0x73000000) : const Color(0x1f000000),
                blurRadius: 24,
                offset: const Offset(0, 10),
              ),
              BoxShadow(
                color: dark ? const Color(0x40000000) : const Color(0x0d000000),
                blurRadius: 6,
                offset: const Offset(0, 2),
              ),
            ],
          ),
        ),
      ),
      builder: (context, controller, _) =>
          triggerBuilder(context, controller.toggle),
      popoverBuilder: (context, controller) => Padding(
        padding: const EdgeInsets.all(6),
        child: IntrinsicWidth(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              for (final (sectionIndex, section) in sections.indexed) ...[
                if (sectionIndex > 0)
                  Padding(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 8,
                      vertical: 4,
                    ),
                    child: Container(height: 1, color: colors.border),
                  ),
                if (section.label case final sectionLabel?)
                  Padding(
                    padding: const EdgeInsets.fromLTRB(12, 6, 12, 4),
                    child: Text(
                      sectionLabel,
                      style: context.theme.typography.body.xs.copyWith(
                        fontWeight: FontWeight.w500,
                        color: colors.mutedForeground,
                      ),
                    ),
                  ),
                for (final item in section.items)
                  _DropdownMenuRow(
                    item: item,
                    onTap: () {
                      item.onPress();
                      if (item.closeOnSelect) {
                        controller.hide();
                      }
                    },
                  ),
              ],
            ],
          ),
        ),
      ),
    );
  }
}

class _DropdownMenuRow extends StatelessWidget {
  const _DropdownMenuRow({required this.item, required this.onTap});

  final DropdownMenuItem item;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final typo = context.theme.typography;

    return Semantics(
      selected: item.selected,
      button: true,
      child: FTappable(
        onPress: onTap,
        builder: (context, variants, child) {
          final highlighted =
              variants.contains(FTappableVariant.pressed) ||
              variants.contains(FTappableVariant.hovered);
          return DecoratedBox(
            decoration: BoxDecoration(
              color: highlighted ? colors.muted : null,
              borderRadius: BorderRadius.circular(10),
            ),
            child: child,
          );
        },
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 10),
          child: Row(
            children: [
              SizedBox(
                width: 20,
                child: item.selected
                    ? Icon(
                        FLucideIcons.check,
                        size: 16,
                        color: colors.foreground,
                      )
                    : null,
              ),
              const SizedBox(width: 10),
              Expanded(
                child: Text(
                  item.label,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: typo.body.sm.copyWith(
                    fontWeight: FontWeight.w500,
                    color: colors.foreground,
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
