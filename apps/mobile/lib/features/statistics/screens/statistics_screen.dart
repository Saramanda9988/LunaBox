import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';

import '../../../components/ui/ui.dart';
import '../../../l10n/l10n.dart';
import '../components/daily_chart.dart';
import '../components/stats_summary_card.dart';
import '../components/top_games_section.dart';
import '../providers/stats_providers.dart';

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
          AsyncBody(ref.watch(totalsProvider), StatsSummaryCard.new),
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
                  DailyChart.new,
                ),
              ),
            ),
          ),
          const SizedBox(height: 22),
          AsyncBody(ref.watch(rankingProvider), TopGamesSection.new),
        ],
      ),
    );
  }
}
