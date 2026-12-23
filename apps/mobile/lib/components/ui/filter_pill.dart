import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

import '../../theme/theme.dart';

class FilterPill extends StatelessWidget {
  const FilterPill({
    required this.selected,
    required this.label,
    required this.onPress,
    super.key,
  });
  final bool selected;
  final String label;
  final VoidCallback onPress;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final duration = motionDuration(context, feedbackDuration);
    return Semantics(
      selected: selected,
      child: FTappable(
        onPress: onPress,
        child: Center(
          child: AnimatedContainer(
            duration: duration,
            curve: Curves.easeOut,
            decoration: BoxDecoration(
              color: selected ? colors.primary : colors.background,
              border: Border.all(
                color: selected ? colors.primary : colors.border,
              ),
              borderRadius: context.theme.style.borderRadius.lg,
            ),
            padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 6),
            child: AnimatedDefaultTextStyle(
              duration: duration,
              style: context.theme.typography.body.sm.copyWith(
                color: selected ? colors.primaryForeground : colors.foreground,
                fontWeight: FontWeight.w500,
              ),
              child: Text(label),
            ),
          ),
        ),
      ),
    );
  }
}
