import 'package:file_picker/file_picker.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';
import 'package:go_router/go_router.dart';

import '../../../components/ui/ui.dart';
import '../../../db/db.dart';
import '../../../l10n/l10n.dart';
import '../../../stores/stores.dart';
import '../components/game_actions_sheet.dart';
import '../components/game_grid_card.dart';
import '../components/import_mode_sheet.dart';
import '../components/library_empty_state.dart';
import '../components/status_picker_sheet.dart';
import '../domain/game_status.dart';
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
  String? filter;
  bool importing = false;

  @override
  void dispose() {
    query.dispose();
    super.dispose();
  }

  Future<void> _import() async {
    setState(() => importing = true);
    try {
      final mode = await showImportModeSheet(context);
      if (mode == null || !mounted || !await ensureStorageAccess(context)) {
        return;
      }
      final folder = await FilePicker.platform.getDirectoryPath();
      if (folder == null || !mounted) {
        return;
      }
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
      if (mounted) {
        setState(() => importing = false);
      }
    }
  }

  Future<void> _actions(Game game) async {
    final action = await showGameActionsSheet(context);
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
    final t = context.strings;
    final library = ref.watch(libraryProvider);
    final search = query.text.trim().toLowerCase();
    return FScaffold(
      childPad: false,
      header: FHeader(
        title: Text(t.library),
        suffixes: [
          FButton.icon(
            size: .sm,
            semanticsLabel: t.importFolder,
            onPress: importing ? null : _import,
            child: const Icon(FLucideIcons.plus),
          ),
        ],
      ),
      child: CustomScrollView(
        keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
        slivers: [
          SliverToBoxAdapter(
            child: Padding(
              padding: const EdgeInsets.fromLTRB(12, 4, 12, 0),
              child: Column(
                children: [
                  if (importing)
                    const Padding(
                      padding: EdgeInsets.only(bottom: 10),
                      child: FProgress(),
                    ),
                  FTextField(
                    hint: t.search,
                    textInputAction: .search,
                    prefixBuilder: (context, style, variants) =>
                        FTextField.prefixIconBuilder(
                          context,
                          style,
                          variants,
                          const Icon(FLucideIcons.search),
                        ),
                    clearable: (value) => value.text.isNotEmpty,
                    control: .managed(
                      controller: query,
                      onChange: (_) => setState(() {}),
                    ),
                  ),
                ],
              ),
            ),
          ),
          SliverToBoxAdapter(
            child: SingleChildScrollView(
              scrollDirection: Axis.horizontal,
              padding: const EdgeInsets.fromLTRB(12, 6, 4, 8),
              child: Row(
                children: [
                  for (final status in <String?>[null, ...statuses])
                    Padding(
                      padding: const EdgeInsets.only(right: 8),
                      child: ConstrainedBox(
                        constraints: const BoxConstraints(minHeight: 46),
                        child: FilterPill(
                          selected: filter == status,
                          label: status == null ? t.all : statusName(status, t),
                          onPress: () => setState(
                            () => filter = filter == status ? null : status,
                          ),
                        ),
                      ),
                    ),
                ],
              ),
            ),
          ),
          if (library.asData case final data?)
            _results(data.value, search)
          else
            SliverFillRemaining(
              hasScrollBody: false,
              child: AsyncBody(library, (_) => const SizedBox.shrink()),
            ),
        ],
      ),
    );
  }

  Widget _results(List<Game> items, String search) {
    final games = items
        .where(
          (game) =>
              (filter == null || game.status == filter) &&
              (game.name.toLowerCase().contains(search) ||
                  game.company.toLowerCase().contains(search) ||
                  game.aliases.toLowerCase().contains(search)),
        )
        .toList();
    if (games.isEmpty) {
      return SliverFillRemaining(
        hasScrollBody: false,
        child: LibraryEmptyState(
          isLibraryEmpty: items.isEmpty,
          importing: importing,
          onImport: _import,
          onClearFilters: () => setState(() {
            query.clear();
            filter = null;
          }),
        ),
      );
    }
    return SliverPadding(
      padding: const EdgeInsets.fromLTRB(12, 0, 12, 24),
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
