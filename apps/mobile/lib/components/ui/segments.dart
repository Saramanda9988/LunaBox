import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

import '../../theme/theme.dart';

/// Equal-width tabs with a sliding selection surface.
class Segments extends StatelessWidget {
  const Segments({
    required this.labels,
    required this.selected,
    required this.onChange,
    super.key,
  }) : assert(labels.length > 1),
       assert(selected >= 0 && selected < labels.length);
  final List<String> labels;
  final int selected;
  final ValueChanged<int> onChange;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final radius = context.theme.style.borderRadius;
    return Container(
      decoration: BoxDecoration(color: colors.muted, borderRadius: radius.md),
      padding: const EdgeInsets.all(4),
      child: Stack(
        children: [
          Positioned.fill(
            child: AnimatedAlign(
              duration: motionDuration(context),
              curve: Curves.easeOut,
              alignment: AlignmentDirectional(
                -1 + 2 * selected / (labels.length - 1),
                0,
              ),
              child: FractionallySizedBox(
                widthFactor: 1 / labels.length,
                heightFactor: 1,
                child: DecoratedBox(
                  decoration: BoxDecoration(
                    borderRadius: radius.sm,
                    color: colors.background,
                    border: Border.all(color: colors.border),
                    boxShadow: context.theme.style.shadow,
                  ),
                ),
              ),
            ),
          ),
          Row(
            children: [
              for (final (i, label) in labels.indexed)
                Expanded(
                  child: Semantics(
                    selected: i == selected,
                    child: FTappable(
                      onPress: () => onChange(i),
                      child: Container(
                        constraints: const BoxConstraints(minHeight: 36),
                        alignment: Alignment.center,
                        padding: const EdgeInsets.symmetric(horizontal: 4),
                        child: Text(
                          label,
                          textAlign: TextAlign.center,
                          style: context.theme.typography.body.sm.copyWith(
                            fontWeight: FontWeight.w600,
                            color: i == selected
                                ? colors.foreground
                                : colors.mutedForeground,
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
            ],
          ),
        ],
      ),
    );
  }
}
