import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

class SettingSection extends StatelessWidget {
  const SettingSection({
    required this.children,
    this.title,
    this.description,
    super.key,
  });

  final String? title;
  final String? description;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final typo = context.theme.typography;
    final dark = colors.brightness == Brightness.dark;
    final surface = dark ? const Color(0xff141414) : colors.card;
    final border = dark ? const Color(0x1affffff) : colors.border;
    const radius = BorderRadius.all(Radius.circular(20));

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (title case final label?)
          Padding(
            padding: const EdgeInsets.fromLTRB(12, 0, 12, 8),
            child: Text(
              label,
              style: typo.body.xs.copyWith(
                fontSize: 13,
                fontWeight: FontWeight.w500,
                color: colors.mutedForeground,
              ),
            ),
          ),
        DecoratedBox(
          decoration: BoxDecoration(
            color: surface,
            borderRadius: radius,
            border: Border.all(color: border, width: 0.75),
          ),
          child: ClipRRect(
            borderRadius: radius,
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (final (index, child) in children.indexed) ...[
                  if (index > 0)
                    Padding(
                      padding: const EdgeInsets.symmetric(horizontal: 18),
                      child: Container(height: 0.75, color: border),
                    ),
                  child,
                ],
              ],
            ),
          ),
        ),
        if (description case final hint?)
          Padding(
            padding: const EdgeInsets.fromLTRB(12, 8, 12, 0),
            child: Text(
              hint,
              style: typo.body.xs.copyWith(color: colors.mutedForeground),
            ),
          ),
      ],
    );
  }
}
