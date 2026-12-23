import 'dart:math' as math;

import 'package:fl_chart/fl_chart.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';

import '../../app/controls.dart';
import '../../app/providers.dart';
import '../../app/theme.dart';
import '../../app/widgets.dart';
import '../../data/repositories/stats.dart';

class StatsPage extends ConsumerStatefulWidget {
  const StatsPage({super.key});
  @override
  ConsumerState<StatsPage> createState() => _StatsState();
}

class _StatsState extends ConsumerState<StatsPage> {
  int days = 7;

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    final colors = context.theme.colors;
    final typo = context.theme.typography;

    return FScaffold(
      childPad: false,
      header: FHeader(title: Text(t.stats)),
      child: ListView(
        padding: const EdgeInsets.fromLTRB(16, 6, 16, 32),
        children: [
          AsyncBody(
            ref.watch(totalsProvider),
            (totals) => FCard(
              child: Padding(
                padding: const EdgeInsets.all(20),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      t.total,
                      style: typo.body.sm.copyWith(
                        color: colors.mutedForeground,
                      ),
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
                    const FDivider(
                      style: .delta(padding: .value(EdgeInsets.zero)),
                    ),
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
            ),
          ),
          const SizedBox(height: 22),
          Wrap(
            alignment: WrapAlignment.spaceBetween,
            crossAxisAlignment: WrapCrossAlignment.center,
            spacing: 8,
            runSpacing: 8,
            children: [
              Text(
                t.activity,
                style: typo.display.md.copyWith(
                  fontWeight: FontWeight.w600,
                  color: colors.foreground,
                ),
              ),
              SizedBox(
                width: 184,
                child: Segments(
                  labels: [t.day7, t.day30],
                  selected: days == 7 ? 0 : 1,
                  onChange: (index) =>
                      setState(() => days = index == 0 ? 7 : 30),
                ),
              ),
            ],
          ),
          const SizedBox(height: 12),
          FCard(
            child: Padding(
              padding: const EdgeInsets.fromLTRB(12, 16, 16, 12),
              child: SizedBox(
                height: 184,
                child: AsyncBody(
                  ref.watch(dailyProvider(days)),
                  (series) => _DailyChart(series),
                ),
              ),
            ),
          ),
          const SizedBox(height: 22),
          AsyncBody(
            ref.watch(rankingProvider),
            (rows) => rows.isEmpty
                ? FTileGroup(
                    physics: const NeverScrollableScrollPhysics(),
                    label: Text(t.top),
                    children: [
                      FTile(
                        prefix: const Icon(FLucideIcons.clock),
                        title: Text(t.noSessions),
                      ),
                    ],
                  )
                : FTileGroup(
                    physics: const NeverScrollableScrollPhysics(),
                    label: Text(t.top),
                    children: [
                      for (final row in rows)
                        FTile(
                          title: Text(row.name),
                          details: Text(elapsed(row.seconds, t)),
                          suffix: const Icon(FLucideIcons.chevronRight),
                          onPress: () => context.push('/game/${row.id}'),
                        ),
                    ],
                  ),
          ),
        ],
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

class _DailyChart extends StatelessWidget {
  const _DailyChart(this.series);
  final List<DayTime> series;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final typo = context.theme.typography;
    final axisStyle = typo.body.xs2.copyWith(color: colors.mutedForeground);
    final fmt = DateFormat.Md(Localizations.localeOf(context).toLanguageTag());
    final values = series.map((d) => d.seconds / 3600).toList();
    final ceiling = values.fold<double>(1, math.max).ceilToDouble();

    return Semantics(
      label: series
          .map(
            (d) =>
                '${fmt.format(d.day)} ${elapsed(d.seconds, context.strings)}',
          )
          .join(', '),
      child: BarChart(
        BarChartData(
          maxY: ceiling,
          minY: 0,
          gridData: FlGridData(
            drawVerticalLine: false,
            getDrawingHorizontalLine: (_) =>
                FlLine(color: colors.border, strokeWidth: 1),
          ),
          borderData: FlBorderData(show: false),
          alignment: BarChartAlignment.spaceAround,
          titlesData: FlTitlesData(
            topTitles: const AxisTitles(
              sideTitles: SideTitles(showTitles: false),
            ),
            rightTitles: const AxisTitles(
              sideTitles: SideTitles(showTitles: false),
            ),
            leftTitles: AxisTitles(
              axisNameWidget: Text(context.strings.hour, style: axisStyle),
              sideTitles: SideTitles(
                showTitles: true,
                reservedSize: 28,
                interval: math.max(1, (ceiling / 4).ceil()).toDouble(),
                getTitlesWidget: (value, _) =>
                    Text(value.toInt().toString(), style: axisStyle),
              ),
            ),
            bottomTitles: AxisTitles(
              sideTitles: SideTitles(
                showTitles: true,
                reservedSize: 24,
                getTitlesWidget: (value, meta) {
                  final i = value.toInt();
                  if (i < 0 ||
                      i >= series.length ||
                      (series.length > 7 && i % 7 != 0)) {
                    return const SizedBox.shrink();
                  }
                  return Padding(
                    padding: const EdgeInsets.only(top: 6),
                    child: Text(fmt.format(series[i].day), style: axisStyle),
                  );
                },
              ),
            ),
          ),
          barGroups: [
            for (var i = 0; i < values.length; i++)
              BarChartGroupData(
                x: i,
                barRods: [
                  BarChartRodData(
                    toY: values[i],
                    width: series.length == 7 ? 16 : 5,
                    borderRadius: const BorderRadius.vertical(
                      top: Radius.circular(4),
                    ),
                    color: colors.primary,
                  ),
                ],
              ),
          ],
        ),
        duration: motionDuration(context),
        curve: Curves.easeOut,
      ),
    );
  }
}
