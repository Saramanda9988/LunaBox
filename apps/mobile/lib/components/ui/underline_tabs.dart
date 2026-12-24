import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

import '../../theme/theme.dart';

/// Secondary underline tab bar styled after Umi UI's Tabs (secondary variant).
class UnderlineTabs extends StatelessWidget {
  const UnderlineTabs({
    required this.labels,
    required this.selected,
    required this.onChange,
    this.padding = const EdgeInsets.symmetric(horizontal: 16),
    super.key,
  }) : assert(labels.length > 0),
       assert(selected >= 0 && selected < labels.length);

  final List<String> labels;
  final int selected;
  final ValueChanged<int> onChange;
  final EdgeInsetsGeometry padding;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final typo = context.theme.typography;
    final duration = motionDuration(context, feedbackDuration);

    return DecoratedBox(
      decoration: BoxDecoration(
        border: Border(bottom: BorderSide(color: colors.border, width: 0.75)),
      ),
      child: SingleChildScrollView(
        scrollDirection: Axis.horizontal,
        padding: padding,
        child: Row(
          children: [
            for (final (index, label) in labels.indexed) ...[
              if (index > 0) const SizedBox(width: 24),
              Semantics(
                selected: index == selected,
                button: true,
                child: GestureDetector(
                  behavior: HitTestBehavior.opaque,
                  onTap: () => onChange(index),
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Padding(
                        padding: const EdgeInsets.symmetric(vertical: 11),
                        child: AnimatedDefaultTextStyle(
                          duration: duration,
                          style: typo.body.sm.copyWith(
                            fontSize: 14.5,
                            fontWeight: index == selected
                                ? FontWeight.w600
                                : FontWeight.w500,
                            color: index == selected
                                ? colors.primary
                                : colors.mutedForeground,
                          ),
                          child: Text(label),
                        ),
                      ),
                      AnimatedContainer(
                        duration: duration,
                        curve: Curves.easeOut,
                        height: 2,
                        width: index == selected ? 28 : 0,
                        decoration: BoxDecoration(
                          color: index == selected
                              ? colors.primary
                              : const Color(0x00000000),
                          borderRadius: BorderRadius.circular(999),
                        ),
                      ),
                    ],
                  ),
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}
