import 'package:file_picker/file_picker.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';
import 'package:go_router/go_router.dart';

import '../../../components/ui/ui.dart';
import '../../../db/db.dart';
import '../../../l10n/l10n.dart';
import '../../../stores/stores.dart';
import '../../remote_pc/remote_pc_sheet.dart';
import '../components/game_actions_sheet.dart';
import '../components/game_grid_card.dart';
import '../components/import_mode_sheet.dart';
import '../components/library_empty_state.dart';
import '../components/library_top_bar.dart';
import '../components/status_picker_sheet.dart';
import '../domain/library_sort.dart';
import '../infrastructure/storage_access.dart';
import '../providers/library_providers.dart';
import '../services/folder_importer.dart';

class LibraryPage extends ConsumerStatefulWidget {
  const LibraryPage({super.key});

  @override
  ConsumerState<LibraryPage> createState() => _LibraryState();
}

class _LibraryState extends ConsumerState<LibraryPage> {
  final query = TextEditingController();
  final scrollController = ScrollController();
  bool importing = false;
  bool _picking = false;

  @override
  void dispose() {
    query.dispose();
    scrollController.dispose();
    super.dispose();
  }

  void _scrollToTop() {
    if (scrollController.hasClients) {
      scrollController.jumpTo(0);
    }
  }

  Future<void> _import() async {
    if (_picking || importing) return;
    _picking = true;
    try {
      final mode = await showImportModeSheet(context);
      if (mode == null || !mounted || !await ensureStorageAccess(context)) {
        return;
      }
      final folder = await FilePicker.platform.getDirectoryPath();
      if (folder == null || !mounted) {
        return;
      }
      setState(() => importing = true);
      final count = await FolderImporter(
        ref.read(gamesProvider),
        ref.read(runtimeProvider),
      ).import(folder, mode);
      if (mounted) {
        notify(context, '${context.strings.imported} · $count');
      }
    } catch (e) {
      if (mounted) {
        notify(context, e);
      }
    } finally {
      _picking = false;
      if (mounted && importing) {
        setState(() => importing = false);
      }
    }
  }

  Future<void> _actions(Game game) async {
    final action = await showGameActionsSheet(context, title: game.name);
    if (!mounted || action == null) {
      return;
    }
    if (action == GameAction.status) {
      return chooseStatus(context, ref, game);
    }
    final t = context.strings;
    final confirm = await showConfirmDialog(
      context: context,
      title: t.remove,
      body: '${game.name}\n\n${t.removeHint}',
      cancelLabel: t.cancel,
      confirmLabel: t.remove,
      destructive: true,
    );
    if (confirm && mounted) {
      await ref.read(gamesProvider).remove(game.id);
    }
  }

  @override
  Widget build(BuildContext context) {
    final library = ref.watch(libraryProvider);
    final sort = ref.watch(librarySortProvider);
    final lastPlayed =
        ref.watch(lastPlayedProvider).asData?.value ??
        const <String, DateTime>{};
    final search = query.text.trim().toLowerCase();

    return IgnoreKeyboardInsets(
      child: FScaffold(
        resizeToAvoidBottomInset: false,
        childPad: false,
        child: SafeArea(
          bottom: false,
          child: Column(
            children: [
              LibraryTopBar(
                query: query,
                importing: importing,
                sort: sort,
                onQueryChanged: (_) => setState(() {}),
                onOpenRemotePc: () => showRemotePcLibrarySheet(context),
                onImport: _import,
                onSortFieldChanged: (field) {
                  ref.read(librarySortProvider.notifier).setField(field);
                  _scrollToTop();
                },
                onSortDirectionChanged: (direction) {
                  ref
                      .read(librarySortProvider.notifier)
                      .setDirection(direction);
                  _scrollToTop();
                },
              ),
              Expanded(
                child: CustomScrollView(
                  controller: scrollController,
                  keyboardDismissBehavior:
                      ScrollViewKeyboardDismissBehavior.onDrag,
                  slivers: [
                    if (library.asData case final data?)
                      _results(data.value, search, sort, lastPlayed)
                    else
                      SliverFillRemaining(
                        hasScrollBody: false,
                        child: AsyncBody(
                          library,
                          (_) => const SizedBox.shrink(),
                        ),
                      ),
                    const SliverToBoxAdapter(child: KeyboardBottomSpacer()),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _results(
    List<Game> items,
    String search,
    LibrarySort sort,
    Map<String, DateTime> lastPlayed,
  ) {
    final filtered = search.isEmpty
        ? items
        : items
              .where(
                (game) =>
                    game.name.toLowerCase().contains(search) ||
                    game.company.toLowerCase().contains(search) ||
                    game.aliases.toLowerCase().contains(search),
              )
              .toList();
    final games = sortLibraryGames(filtered, sort, lastPlayed: lastPlayed);

    if (games.isEmpty) {
      return SliverFillRemaining(
        hasScrollBody: false,
        child: LibraryEmptyState(
          isLibraryEmpty: items.isEmpty,
          importing: importing,
          onImport: _import,
          onClearFilters: () => setState(() => query.clear()),
        ),
      );
    }
    return SliverPadding(
      padding: const EdgeInsets.fromLTRB(12, 2, 12, 24),
      sliver: SliverLayoutBuilder(
        builder: (context, constraints) {
          const gap = 12.0;
          final width = constraints.crossAxisExtent;
          final scaler = MediaQuery.textScalerOf(context);
          final columns = width < 288 ? 2 : (width / 180).ceil().clamp(3, 12);
          final coverHeight = (width - gap * (columns - 1)) / columns * 1.5;
          final captionHeight =
              12 +
              (scaler.scale(14) * 1.35).ceil() +
              (scaler.scale(12) * 1.35).ceil();
          return SliverGrid.builder(
            gridDelegate: SliverGridDelegateWithFixedCrossAxisCount(
              crossAxisCount: columns,
              mainAxisExtent: coverHeight + captionHeight,
              crossAxisSpacing: gap,
              mainAxisSpacing: 20,
            ),
            itemCount: games.length,
            itemBuilder: (context, index) {
              final game = games[index];
              return GameGridCard(
                key: ValueKey(game.id),
                game: game,
                coverHeight: coverHeight,
                onPress: () => context.push('/game/${game.id}'),
                onLongPress: () => _actions(game),
              );
            },
          );
        },
      ),
    );
  }
}
