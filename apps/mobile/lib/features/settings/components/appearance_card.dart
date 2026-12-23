import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';

import '../../../components/ui/ui.dart';
import '../../../l10n/l10n.dart';
import '../../../stores/stores.dart';
import '../../../theme/theme.dart';

class AppearanceCard extends ConsumerStatefulWidget {
  const AppearanceCard({super.key});

  @override
  ConsumerState<AppearanceCard> createState() => _AppearanceCardState();
}

class _AppearanceCardState extends ConsumerState<AppearanceCard> {
  int? _previewRadius;

  Future<void> _apply({ThemeMode? mode, Accent? accent, int? radius}) async {
    try {
      await ref
          .read(appearanceProvider.notifier)
          .update(mode: mode, accent: accent, radius: radius);
    } catch (error) {
      if (mounted) notify(context, error);
    }
  }

  int _radius(double fraction) => 4 + (fraction * 20).round();

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    final appearance = ref.watch(appearanceProvider);
    final colors = context.theme.colors;
    final typography = context.theme.typography;
    final label = typography.body.sm.copyWith(color: colors.mutedForeground);
    final radius = _previewRadius ?? appearance.radius;
    return FCard(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(16, 8, 16, 16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    t.appearance,
                    style: typography.display.md.copyWith(
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
                FButton.icon(
                  variant: .ghost,
                  size: .sm,
                  semanticsLabel: t.resetAppearance,
                  onPress: () => _apply(
                    mode: defaultAppearance.mode,
                    accent: defaultAppearance.accent,
                    radius: defaultAppearance.radius,
                  ),
                  child: const Icon(FLucideIcons.rotateCcw),
                ),
              ],
            ),
            const SizedBox(height: 6),
            Segments(
              labels: [t.systemMode, t.lightMode, t.darkMode],
              selected: appearance.mode.index,
              onChange: (i) => _apply(mode: ThemeMode.values[i]),
            ),
            const SizedBox(height: 16),
            Text('${t.accent} · ${appearance.accent.label(t)}', style: label),
            Row(
              mainAxisAlignment: MainAxisAlignment.spaceBetween,
              children: [
                for (final accent in Accent.values)
                  FTappable(
                    semanticsLabel: accent.label(t),
                    semanticsChecked: appearance.accent == accent,
                    semanticsInMutuallyExclusiveGroup: true,
                    onPress: () => _apply(accent: accent),
                    child: SizedBox.square(
                      dimension: 46,
                      child: Center(
                        child: AnimatedContainer(
                          duration: motionDuration(context, feedbackDuration),
                          padding: const EdgeInsets.all(3),
                          decoration: BoxDecoration(
                            shape: BoxShape.circle,
                            border: Border.all(
                              width: 2,
                              color: appearance.accent == accent
                                  ? colors.primary
                                  : const Color(0x00000000),
                            ),
                          ),
                          child: _Swatch(
                            accent: accent,
                            selected: appearance.accent == accent,
                          ),
                        ),
                      ),
                    ),
                  ),
              ],
            ),
            const SizedBox(height: 10),
            Text('${t.cornerRadius} · $radius px', style: label),
            FSlider(
              control: .liftedContinuous(
                value: FSliderValue(max: (radius - 4) / 20),
                stepPercentage: .05,
                onChange: (value) =>
                    setState(() => _previewRadius = _radius(value.max)),
              ),
              onEnd: (value) {
                // A tap can end before the lifted controller rebuilds.
                final selected = _previewRadius ?? _radius(value.max);
                setState(() => _previewRadius = null);
                _apply(radius: selected);
              },
              tooltipBuilder: (_, value) => Text('${_radius(value)} px'),
              semanticFormatterCallback: (value) =>
                  '${t.cornerRadius} ${_radius(value.max)} px',
            ),
          ],
        ),
      ),
    );
  }
}

class _Swatch extends StatelessWidget {
  const _Swatch({required this.accent, required this.selected});
  final Accent accent;
  final bool selected;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    return Container(
      width: 30,
      height: 30,
      decoration: BoxDecoration(
        color: accent.primary(colors.brightness),
        shape: BoxShape.circle,
      ),
      child: selected
          ? Icon(FLucideIcons.check, color: colors.primaryForeground, size: 18)
          : null,
    );
  }
}
