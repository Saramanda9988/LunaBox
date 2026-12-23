import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

import '../../../l10n/l10n.dart';
import '../domain/stats_models.dart';

class StatsSummaryCard extends StatelessWidget {
  const StatsSummaryCard(this.totals, {super.key});
  final Totals totals;

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    final colors = context.theme.colors;
    final typo = context.theme.typography;

    return FCard(
      child: Padding(
        padding: const EdgeInsets.all(20),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              t.total,
              style: typo.body.sm.copyWith(color: colors.mutedForeground),
            ),
            const SizedBox(height: 6),
            Text(
              elapsed(totals.seconds, t),
              style: typo.display.xl2.copyWith(
                fontWeight: FontWeight.w700,
                color: colors.primary,
              ),
            ),
            const SizedBox(height: 16),
            const FDivider(style: .delta(padding: .value(EdgeInsets.zero))),
            const SizedBox(height: 14),
            Row(
              children: [
                Expanded(
                  child: _MetricStat(
                    label: t.gamesPlayed,
                    value: '${totals.games}',
                  ),
                ),
                Expanded(
                  child: _MetricStat(
                    label: t.sessions,
                    value: '${totals.sessions}',
                  ),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

class _MetricStat extends StatelessWidget {
  const _MetricStat({required this.label, required this.value});
  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final typo = context.theme.typography;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          label,
          style: typo.body.xs.copyWith(color: colors.mutedForeground),
        ),
        const SizedBox(height: 2),
        Text(
          value,
          style: typo.display.md.copyWith(
            fontWeight: FontWeight.w600,
            color: colors.foreground,
          ),
        ),
      ],
    );
  }
}
