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
import '../components/game_overview_tab.dart';
import '../components/play_history_section.dart';

class DetailPage extends ConsumerStatefulWidget {
  const DetailPage(this.id, {super.key});
  final String id;

  @override
  ConsumerState<DetailPage> createState() => _DetailState();
}

class _DetailState extends ConsumerState<DetailPage> {
  final _scrollController = ScrollController();
  bool running = false;
  int _tab = 0;

  @override
  void dispose() {
    _scrollController.dispose();
    super.dispose();
  }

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

  Future<void> _remove(Game game) async {
    final t = context.strings;
    final confirmed = await showConfirmDialog(
      context: context,
      title: t.remove,
      body: '${game.name}\n\n${t.removeHint}',
      cancelLabel: t.cancel,
      confirmLabel: t.remove,
      destructive: true,
    );
    if (!confirmed || !mounted) return;
    await ref.read(gamesProvider).remove(game.id);
    if (mounted) {
      context.pop();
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

    return IgnoreKeyboardInsets(
      child: FScaffold(
        resizeToAvoidBottomInset: false,
        childPad: false,
        header: FHeader.nested(
          titleAlignment: AlignmentDirectional.centerStart,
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
          final supported = available.asData?.value == true;

          return KeyboardScrollReveal(
            controller: _scrollController,
            child: ListView(
              controller: _scrollController,
              keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
              padding: const EdgeInsets.only(bottom: 32),
              children: [
                GameHeroHeader(
                  game: game,
                  running: running,
                  canLaunch: supported,
                  unavailableReason: available.asData?.value == false
                      ? t.unavailable
                      : null,
                  errorText: available.hasError
                      ? available.error.toString()
                      : null,
                  onLaunch: () => _launch(game),
                  onChangeStatus: () => chooseStatus(context, ref, game),
                  onOpenMetadata: () => showAppSheet<void>(
                    context: context,
                    maxHeightRatio: 0.86,
                    builder: (_) => MetadataSheet(game),
                  ),
                  onRemove: () => _remove(game),
                ),
                UnderlineTabs(
                  labels: [t.tabOverview, t.tabLaunchConfig, t.tabPlayData],
                  selected: _tab,
                  onChange: (index) => setState(() => _tab = index),
                ),
                Padding(
                  padding: const EdgeInsets.fromLTRB(16, 16, 16, 0),
                  child: switch (_tab) {
                    0 => GameOverviewTab(game: game),
                    1 =>
                      supported
                          ? LaunchSettingsPanel(game, autoSave: true)
                          : SheetPanel(
                              padding: const EdgeInsets.all(16),
                              child: Row(
                                children: [
                                  Icon(
                                    FLucideIcons.cpu,
                                    size: 18,
                                    color: colors.mutedForeground,
                                  ),
                                  const SizedBox(width: 12),
                                  Expanded(
                                    child: Text(
                                      t.unavailable,
                                      style: typo.body.sm.copyWith(
                                        color: colors.mutedForeground,
                                      ),
                                    ),
                                  ),
                                ],
                              ),
                            ),
                    _ => PlayHistorySection(
                      totalSeconds: time,
                      sessions: recent,
                    ),
                  },
                ),
                const KeyboardBottomSpacer(),
              ],
            ),
          );
        }),
      ),
    );
  }
}
