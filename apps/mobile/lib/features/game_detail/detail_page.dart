import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:intl/intl.dart';

import '../../app/providers.dart';
import '../../app/widgets.dart';
import '../../data/db/database.dart';
import '../../launch/game_launcher.dart';
import 'metadata_sheet.dart';

class DetailPage extends ConsumerStatefulWidget {
  const DetailPage(this.id, {super.key});
  final String id;
  @override
  ConsumerState<DetailPage> createState() => _DetailState();
}

class _DetailState extends ConsumerState<DetailPage> {
  bool running = false;
  Future<void> _launch(Game game) async {
    setState(() => running = true);
    try {
      final launcher = ref.read(launcherProvider);
      final profile = await ref.read(gamesProvider).profile(game.id);
      final outcome = await launcher.launch(game, profile);
      if (mounted && outcome.message.isNotEmpty) {
        notify(
          context,
          outcome.state == LaunchState.unavailable
              ? context.strings.unavailable
              : outcome.message,
        );
      }
    } catch (e) {
      if (mounted) {
        notify(context, e);
      }
    } finally {
      if (mounted) {
        setState(() => running = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    final available = ref.watch(availableProvider);
    final time = ref.watch(timeProvider(widget.id));
    final recent = ref.watch(recentProvider(widget.id));
    return Scaffold(
      appBar: AppBar(title: Text(t.detail)),
      body: AsyncBody(ref.watch(gameProvider(widget.id)), (game) {
        if (game == null) {
          return Center(child: Text(t.missingGame));
        }
        return ListView(
          padding: const EdgeInsets.fromLTRB(20, 4, 20, 32),
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                ClipRRect(
                  borderRadius: BorderRadius.circular(12),
                  child: SizedBox(width: 112, height: 158, child: Cover(game)),
                ),
                const SizedBox(width: 16),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        game.name,
                        style: Theme.of(context).textTheme.headlineSmall,
                      ),
                      if (game.company.isNotEmpty) Text(game.company),
                      if (game.releaseDate.isNotEmpty) Text(game.releaseDate),
                      if (game.rating != null)
                        Text(
                          '${t.rating}  ${game.rating!.toStringAsFixed(1)} / 10',
                        ),
                      ActionChip(
                        avatar: const Icon(Icons.bookmark_outline, size: 16),
                        label: Text(statusName(game.status, t)),
                        onPressed: () => chooseStatus(context, ref, game),
                      ),
                    ],
                  ),
                ),
              ],
            ),
            const SizedBox(height: 16),
            FilledButton.icon(
              icon: Icon(running ? Icons.timelapse : Icons.play_arrow),
              label: Text(running ? t.running : t.play),
              onPressed: running || available.asData?.value != true
                  ? null
                  : () => _launch(game),
            ),
            if (available.asData?.value == false) Text(t.unavailable),
            if (available.hasError) Text(available.error.toString()),
            OutlinedButton.icon(
              icon: const Icon(Icons.link),
              label: Text(t.metadata),
              onPressed: () => showModalBottomSheet<void>(
                context: context,
                isScrollControlled: true,
                showDragHandle: true,
                builder: (_) => FractionallySizedBox(
                  heightFactor: .82,
                  child: MetadataSheet(game),
                ),
              ),
            ),
            if (game.summary.isNotEmpty)
              Padding(
                padding: const EdgeInsets.symmetric(vertical: 12),
                child: Text(game.summary),
              ),
            ListTile(
              contentPadding: EdgeInsets.zero,
              title: Text(t.directory),
              subtitle: Text(game.gameDirectory),
            ),
            const Divider(),
            ListTile(
              contentPadding: EdgeInsets.zero,
              title: Text(t.total),
              trailing: AsyncBody(time, (sec) => Text(elapsed(sec, t))),
            ),
            Text(t.recent, style: Theme.of(context).textTheme.titleMedium),
            AsyncBody(
              recent,
              (rows) => rows.isEmpty
                  ? Text(t.noSessions)
                  : Column(
                      children: [
                        for (final s in rows)
                          ListTile(
                            contentPadding: EdgeInsets.zero,
                            title: Text(
                              DateFormat.yMMMd(
                                Localizations.localeOf(context).toLanguageTag(),
                              ).add_Hm().format(s.startTime.toLocal()),
                            ),
                            trailing: Text(
                              s.duration == null
                                  ? t.running
                                  : elapsed(s.duration!, t),
                            ),
                          ),
                      ],
                    ),
            ),
          ],
        );
      }),
    );
  }
}
