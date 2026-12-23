import 'dart:math' as math;

import 'package:fl_chart/fl_chart.dart';
import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';
import 'package:intl/intl.dart';

import '../../../l10n/l10n.dart';
import '../../../theme/theme.dart';
import '../domain/stats_models.dart';

class DailyChart extends StatelessWidget {
  const DailyChart(this.series, {super.key});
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
