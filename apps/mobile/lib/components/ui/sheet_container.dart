import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

/// Shared bottom-sheet container styled after Umi UI's TablePanel / CodeBlock:
/// a subtle recessed outer frame with a fine hairline border and optional header
/// band, housing crisp inner content or option panels.
class SheetContainer extends StatelessWidget {
  const SheetContainer({
    required this.child,
    this.title,
    this.trailing,
    this.padding = const EdgeInsets.fromLTRB(10, 10, 10, 12),
    super.key,
  });

  final Widget child;
  final String? title;
  final Widget? trailing;
  final EdgeInsetsGeometry padding;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final typo = context.theme.typography;
    final dark = colors.brightness == Brightness.dark;
    final trayColor = dark ? const Color(0xff161616) : const Color(0xfff4f4f5);
    final hairline = dark ? const Color(0x24ffffff) : const Color(0xffe4e4e7);

    return DecoratedBox(
      decoration: BoxDecoration(
        color: trayColor,
        borderRadius: const BorderRadius.vertical(top: Radius.circular(20)),
        border: Border(top: BorderSide(color: hairline, width: 0.75)),
      ),
      child: SafeArea(
        top: false,
        child: Padding(
          padding: padding,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Center(
                child: Container(
                  width: 34,
                  height: 3.5,
                  margin: EdgeInsets.only(bottom: title != null ? 10 : 12),
                  decoration: BoxDecoration(
                    color: dark
                        ? const Color(0x38ffffff)
                        : const Color(0x2e000000),
                    borderRadius: BorderRadius.circular(999),
                  ),
                ),
              ),
              if (title != null || trailing != null)
                Padding(
                  padding: const EdgeInsets.fromLTRB(6, 0, 2, 10),
                  child: Row(
                    children: [
                      if (title case final label?)
                        Expanded(
                          child: Text(
                            label,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: typo.body.sm.copyWith(
                              fontWeight: FontWeight.w600,
                              color: colors.mutedForeground,
                            ),
                          ),
                        )
                      else
                        const Spacer(),
                      ?trailing,
                    ],
                  ),
                ),
              Flexible(child: child),
            ],
          ),
        ),
      ),
    );
  }
}

/// Inner content surface inside a [SheetContainer] with a fine hairline border
/// and crisp background contrast (matching Umi UI's TablePanel / CodeBlock body).
class SheetPanel extends StatelessWidget {
  const SheetPanel({required this.child, this.padding, super.key});

  final Widget child;
  final EdgeInsetsGeometry? padding;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final dark = colors.brightness == Brightness.dark;
    final surface = dark ? const Color(0xff0d0d0d) : const Color(0xffffffff);
    final border = dark ? const Color(0x1fffffff) : const Color(0xffe4e4e7);
    const radius = BorderRadius.all(Radius.circular(14));

    return DecoratedBox(
      decoration: BoxDecoration(
        color: surface,
        borderRadius: radius,
        border: Border.all(color: border, width: 0.75),
      ),
      child: ClipRRect(
        borderRadius: radius,
        child: padding != null
            ? Padding(padding: padding!, child: child)
            : child,
      ),
    );
  }
}

class SheetOptionItem {
  const SheetOptionItem({
    required this.title,
    required this.onPress,
    this.icon,
    this.subtitle,
    this.selected = false,
    this.destructive = false,
    this.showChevron = false,
  });

  final String title;
  final VoidCallback? onPress;
  final IconData? icon;
  final String? subtitle;
  final bool selected;
  final bool destructive;
  final bool showChevron;
}

/// Fine-bordered option list rendered inside a [SheetPanel] with full-bleed hairline dividers.
class SheetOptionList extends StatelessWidget {
  const SheetOptionList({required this.items, super.key});

  final List<SheetOptionItem> items;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final dark = colors.brightness == Brightness.dark;
    final dividerColor = dark
        ? const Color(0x1affffff)
        : const Color(0xffe4e4e7);

    return SheetPanel(
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (final (index, item) in items.indexed) ...[
            if (index > 0) Container(height: 0.75, color: dividerColor),
            _SheetOptionRow(item: item, colors: colors),
          ],
        ],
      ),
    );
  }
}

class _SheetOptionRow extends StatelessWidget {
  const _SheetOptionRow({required this.item, required this.colors});

  final SheetOptionItem item;
  final FColors colors;

  @override
  Widget build(BuildContext context) {
    final typo = context.theme.typography;
    final fg = item.destructive ? colors.destructive : colors.foreground;
    final iconColor = item.destructive
        ? colors.destructive
        : item.selected
        ? colors.primary
        : colors.mutedForeground;

    return Semantics(
      selected: item.selected,
      button: true,
      child: FTappable(
        onPress: item.onPress,
        builder: (context, variants, child) {
          final active =
              variants.contains(FTappableVariant.pressed) ||
              variants.contains(FTappableVariant.hovered);
          return ColoredBox(
            color: active ? colors.muted : const Color(0x00000000),
            child: child,
          );
        },
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 13),
          child: Row(
            children: [
              if (item.icon case final icon?) ...[
                Icon(icon, size: 18, color: iconColor),
                const SizedBox(width: 12),
              ],
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Text(
                      item.title,
                      style: typo.body.sm.copyWith(
                        fontWeight: FontWeight.w500,
                        color: fg,
                      ),
                    ),
                    if (item.subtitle case final sub?) ...[
                      const SizedBox(height: 2),
                      Text(
                        sub,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: typo.body.xs.copyWith(
                          color: colors.mutedForeground,
                        ),
                      ),
                    ],
                  ],
                ),
              ),
              if (item.selected)
                Icon(FLucideIcons.check, size: 16, color: colors.primary)
              else if (item.showChevron)
                Icon(
                  FLucideIcons.chevronRight,
                  size: 16,
                  color: colors.mutedForeground,
                ),
            ],
          ),
        ),
      ),
    );
  }
}
