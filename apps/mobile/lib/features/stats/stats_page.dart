import 'dart:math' as math;

import 'package:fl_chart/fl_chart.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';

import '../../app/providers.dart';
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
    final theme = Theme.of(context);
    return Scaffold(
      appBar: AppBar(title: Text(t.stats)),
      body: ListView(
        padding: const EdgeInsets.fromLTRB(18, 4, 18, 32),
        children: [
          AsyncBody(
            ref.watch(totalsProvider),
            (totals) => Card(
              color: theme.colorScheme.secondaryContainer,
              child: Padding(
                padding: const EdgeInsets.all(20),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(t.total),
                    Text(
                      elapsed(totals.seconds, t),
                      style: theme.textTheme.headlineMedium,
                    ),
                    const SizedBox(height: 12),
                    Wrap(
                      spacing: 20,
                      children: [
                        Text('${t.gamesPlayed}  ${totals.games}'),
                        Text('${t.sessions}  ${totals.sessions}'),
                      ],
                    ),
                  ],
                ),
              ),
            ),
          ),
          const SizedBox(height: 20),
          Text(t.activity, style: theme.textTheme.titleLarge),
          const SizedBox(height: 8),
          Align(
            alignment: Alignment.centerLeft,
            child: SegmentedButton<int>(
              segments: [
                ButtonSegment(value: 7, label: Text(t.day7)),
                ButtonSegment(value: 30, label: Text(t.day30)),
              ],
              selected: {days},
              onSelectionChanged: (s) => setState(() => days = s.single),
            ),
          ),
          const SizedBox(height: 20),
          SizedBox(
            height: 180,
            child: AsyncBody(
              ref.watch(dailyProvider(days)),
              (series) => _DailyChart(series),
            ),
          ),
          const SizedBox(height: 20),
          Text(t.top, style: theme.textTheme.titleLarge),
          AsyncBody(
            ref.watch(rankingProvider),
            (rows) => rows.isEmpty
                ? Padding(
                    padding: const EdgeInsets.symmetric(vertical: 16),
                    child: Text(t.noSessions),
                  )
                : Column(
                    children: [
                      for (final row in rows)
                        ListTile(
                          contentPadding: EdgeInsets.zero,
                          title: Text(row.name),
                          trailing: Text(elapsed(row.seconds, t)),
                          onTap: () => context.push('/game/${row.id}'),
                        ),
                    ],
                  ),
          ),
        ],
      ),
    );
  }
}

class _DailyChart extends StatelessWidget {
  const _DailyChart(this.series);
  final List<DayTime> series;
  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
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
          gridData: const FlGridData(drawVerticalLine: false),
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
              axisNameWidget: Text(context.strings.hour),
              sideTitles: SideTitles(
                showTitles: true,
                reservedSize: 28,
                interval: math.max(1, (ceiling / 4).ceil()).toDouble(),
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
                  return Text(
                    fmt.format(series[i].day),
                    style: theme.textTheme.labelSmall,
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
                    color: theme.colorScheme.primary,
                  ),
                ],
              ),
          ],
        ),
      ),
    );
  }
}
