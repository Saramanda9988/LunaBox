import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

class SettingRow extends StatelessWidget {
  const SettingRow({
    required this.title,
    this.subtitle,
    this.icon,
    this.iconColor,
    this.value,
    this.trailing,
    this.showChevron,
    this.onPress,
    super.key,
  });

  final String title;
  final String? subtitle;
  final IconData? icon;
  final Color? iconColor;
  final String? value;
  final Widget? trailing;
  final bool? showChevron;
  final VoidCallback? onPress;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final typo = context.theme.typography;
    final hasChevron = showChevron ?? (onPress != null && trailing == null);

    final content = ConstrainedBox(
      constraints: const BoxConstraints(minHeight: 56),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 12),
        child: Row(
          children: [
            if (icon case final leadingIcon?) ...[
              Icon(
                leadingIcon,
                size: 18,
                color: iconColor ?? colors.mutedForeground,
              ),
              const SizedBox(width: 12),
            ],
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                mainAxisSize: MainAxisSize.min,
                children: [
                  Text(
                    title,
                    style: typo.body.sm.copyWith(
                      fontSize: 15,
                      height: 1.35,
                      fontWeight: FontWeight.w500,
                      color: colors.foreground,
                    ),
                  ),
                  if (subtitle case final sub?) ...[
                    const SizedBox(height: 2),
                    Text(
                      sub,
                      style: typo.body.xs.copyWith(
                        fontSize: 12.5,
                        height: 1.35,
                        color: colors.mutedForeground,
                      ),
                    ),
                  ],
                ],
              ),
            ),
            if (value case final text?) ...[
              const SizedBox(width: 12),
              ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 160),
                child: Text(
                  text,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  textAlign: TextAlign.end,
                  style: typo.body.sm.copyWith(
                    fontSize: 13.5,
                    color: colors.mutedForeground,
                  ),
                ),
              ),
            ],
            if (trailing case final suffix?) ...[
              const SizedBox(width: 10),
              suffix,
            ] else if (hasChevron) ...[
              const SizedBox(width: 6),
              Icon(
                FLucideIcons.chevronRight,
                size: 16,
                color: colors.mutedForeground,
              ),
            ],
          ],
        ),
      ),
    );

    if (onPress == null) {
      return content;
    }

    return FTappable(
      onPress: onPress,
      builder: (context, variants, child) {
        final active =
            variants.contains(FTappableVariant.pressed) ||
            variants.contains(FTappableVariant.hovered);
        return ColoredBox(
          color: active ? colors.muted : const Color(0x00000000),
          child: child,
        );
      },
      child: content,
    );
  }
}
