import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';
import 'package:go_router/go_router.dart';

import '../../../components/ui/ui.dart';
import '../../../db/db.dart';
import '../../../l10n/l10n.dart';
import '../../launcher/launcher.dart';
import '../../library/library.dart';
import '../components/game_hero_header.dart';
import '../components/play_history_section.dart';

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
    final colors = context.theme.colors;
    final typo = context.theme.typography;
    final available = ref.watch(availableProvider);
    final time = ref.watch(timeProvider(widget.id));
    final recent = ref.watch(recentProvider(widget.id));

    return FScaffold(
      childPad: false,
      header: FHeader.nested(
        title: Text(t.detail),
        prefixes: [FHeaderAction.back(onPress: () => context.pop())],
      ),
      child: AsyncBody(ref.watch(gameProvider(widget.id)), (game) {
        if (game == null) {
          return Center(
            child: Text(
              t.missingGame,
              style: typo.body.sm.copyWith(color: colors.mutedForeground),
            ),
          );
        }
        return ListView(
          padding: const EdgeInsets.fromLTRB(16, 8, 16, 32),
          children: [
            GameHeroHeader(
              game: game,
              onChangeStatus: () => chooseStatus(context, ref, game),
            ),
            const SizedBox(height: 20),
            FButton(
              prefix: Icon(running ? FLucideIcons.clock : FLucideIcons.play),
              onPress: running || available.asData?.value != true
                  ? null
                  : () => _launch(game),
              child: Text(running ? t.running : t.play),
            ),
            if (available.asData?.value == false) ...[
              const SizedBox(height: 8),
              Text(
                t.unavailable,
                style: typo.body.xs.copyWith(color: colors.mutedForeground),
              ),
            ],
            if (available.hasError) ...[
              const SizedBox(height: 8),
              Text(
                available.error.toString(),
                style: typo.body.xs.copyWith(color: colors.destructive),
              ),
            ],
            const SizedBox(height: 10),
            Row(
              children: [
                if (available.asData?.value == true) ...[
                  Expanded(
                    child: FButton(
                      variant: .outline,
                      prefix: const Icon(FLucideIcons.slidersHorizontal),
                      onPress: running
                          ? null
                          : () => showFSheet<void>(
                              context: context,
                              side: FLayout.btt,
                              useRootNavigator: true,
                              mainAxisMaxRatio: 0.88,
                              builder: (_) => LaunchSettingsSheet(game),
                            ),
                      child: Text(t.launchSettings),
                    ),
                  ),
                  const SizedBox(width: 10),
                ],
                Expanded(
                  child: FButton(
                    variant: .outline,
                    prefix: const Icon(FLucideIcons.sparkles),
                    onPress: () => showFSheet<void>(
                      context: context,
                      side: FLayout.btt,
                      useRootNavigator: true,
                      mainAxisMaxRatio: 0.86,
                      builder: (_) => MetadataSheet(game),
                    ),
                    child: Text(t.metadata),
                  ),
                ),
              ],
            ),
            if (game.summary.isNotEmpty) ...[
              const SizedBox(height: 16),
              FCard(
                child: Padding(
                  padding: const EdgeInsets.all(16),
                  child: Text(
                    game.summary,
                    style: typo.body.sm.copyWith(color: colors.foreground),
                  ),
                ),
              ),
            ],
            const SizedBox(height: 16),
            FTileGroup(
              physics: const NeverScrollableScrollPhysics(),
              children: [
                FTile(
                  prefix: const Icon(FLucideIcons.folder),
                  title: Text(t.directory),
                  subtitle: Text(game.gameDirectory),
                ),
                FTile(
                  prefix: const Icon(FLucideIcons.clock),
                  title: Text(t.total),
                  details: AsyncBody(time, (sec) => Text(elapsed(sec, t))),
                ),
              ],
            ),
            const SizedBox(height: 20),
            PlayHistorySection(sessions: recent),
          ],
        );
      }),
    );
  }
}
