import 'package:file_picker/file_picker.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../app/controls.dart';
import '../../app/providers.dart';
import '../../app/widgets.dart';
import '../../data/db/database.dart';
import '../../data/repositories/games.dart';
import '../../import/folder_import.dart';
import '../../import/storage_access.dart';

class LibraryPage extends ConsumerStatefulWidget {
  const LibraryPage({super.key});
  @override
  ConsumerState<LibraryPage> createState() => _LibraryState();
}

class _LibraryState extends ConsumerState<LibraryPage> {
  final query = TextEditingController();

  @override
  void dispose() {
    query.dispose();
    super.dispose();
  }

  String? filter;
  bool importing = false;

  Future<void> _import() async {
    setState(() => importing = true);
    try {
      final mode = await showFSheet<ImportMode>(
        context: context,
        side: FLayout.btt,
        builder: (sheet) => SheetContainer(
          child: FTileGroup(
            physics: const NeverScrollableScrollPhysics(),
            children: [
              FTile(
                prefix: const Icon(FLucideIcons.folder),
                title: Text(sheet.strings.single),
                onPress: () => Navigator.pop(sheet, ImportMode.single),
              ),
              FTile(
                prefix: const Icon(FLucideIcons.folderPlus),
                title: Text(sheet.strings.batch),
                onPress: () => Navigator.pop(sheet, ImportMode.batch),
              ),
            ],
          ),
        ),
      );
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

  Future<void> actions(Game game) async {
    final action = await showFSheet<String>(
      context: context,
      side: FLayout.btt,
      builder: (sheet) => SheetContainer(
        child: FTileGroup(
          physics: const NeverScrollableScrollPhysics(),
          children: [
            FTile(
              prefix: const Icon(FLucideIcons.tag),
              title: Text(sheet.strings.status),
              onPress: () => Navigator.pop(sheet, 'status'),
            ),
            FTile(
              variant: .destructive,
              prefix: const Icon(FLucideIcons.trash2),
              title: Text(sheet.strings.remove),
              onPress: () => Navigator.pop(sheet, 'remove'),
            ),
          ],
        ),
      ),
    );
    if (!mounted || action == null) {
      return;
    }
    if (action == 'status') {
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
    final t = context.strings;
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
      final empty = items.isEmpty;
      final colors = context.theme.colors;
      final typo = context.theme.typography;
      return SliverFillRemaining(
        hasScrollBody: false,
        child: Center(
          child: Padding(
            padding: const EdgeInsets.all(24),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                Container(
                  width: 64,
                  height: 64,
                  decoration: BoxDecoration(
                    color: colors.primary.withValues(alpha: .12),
                    borderRadius: context.theme.style.borderRadius.lg,
                  ),
                  child: Icon(
                    empty ? FLucideIcons.bookOpen : FLucideIcons.search,
                    size: 28,
                    color: colors.primary,
                  ),
                ),
                const SizedBox(height: 16),
                Text(
                  empty ? t.empty : t.noMatches,
                  textAlign: TextAlign.center,
                  style: typo.display.lg.copyWith(fontWeight: FontWeight.w600),
                ),
                if (empty) ...[
                  const SizedBox(height: 6),
                  Text(
                    t.emptyHint,
                    textAlign: TextAlign.center,
                    style: typo.body.sm.copyWith(color: colors.mutedForeground),
                  ),
                ],
                const SizedBox(height: 20),
                if (empty)
                  FButton(
                    mainAxisSize: .min,
                    prefix: const Icon(FLucideIcons.folderPlus),
                    onPress: importing ? null : _import,
                    child: Text(t.importFolder),
                  )
                else
                  FButton(
                    variant: .outline,
                    mainAxisSize: .min,
                    onPress: () => setState(() {
                      query.clear();
                      filter = null;
                    }),
                    child: Text(t.clearFilters),
                  ),
              ],
            ),
          ),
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
              return _GameGridCard(
                key: ValueKey(game.id),
                game: game,
                coverHeight: coverHeight,
                onPress: () => context.push('/game/${game.id}'),
                onLongPress: () => actions(game),
              );
            },
          );
        },
      ),
    );
  }
}

class _GameGridCard extends StatelessWidget {
  const _GameGridCard({
    required this.game,
    required this.coverHeight,
    required this.onPress,
    required this.onLongPress,
    super.key,
  });

  final Game game;
  final double coverHeight;
  final VoidCallback onPress;
  final VoidCallback onLongPress;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final typo = context.theme.typography;
    final company = game.company.trim();
    return FTappable(
      onPress: onPress,
      onLongPress: onLongPress,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          SizedBox(
            height: coverHeight,
            child: Stack(
              fit: StackFit.expand,
              children: [
                Cover(game),
                PositionedDirectional(
                  bottom: 6,
                  end: 6,
                  start: 6,
                  child: Align(
                    alignment: AlignmentDirectional.bottomEnd,
                    child: DecoratedBox(
                      decoration: BoxDecoration(
                        color: const Color(0xd9ffffff),
                        borderRadius: context.theme.style.borderRadius.pill,
                      ),
                      child: Padding(
                        padding: const EdgeInsets.symmetric(
                          horizontal: 7,
                          vertical: 2,
                        ),
                        child: Text(
                          statusName(game.status, context.strings),
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: typo.body.xs.copyWith(
                            fontSize: 10,
                            height: 1.4,
                            color: const Color(0xff171717),
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(height: 8),
          Text(
            game.name,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: typo.body.sm.copyWith(
              fontSize: 14,
              height: 1.35,
              fontWeight: FontWeight.w600,
              color: colors.foreground,
            ),
          ),
          const SizedBox(height: 2),
          Text(
            company.isEmpty ? context.strings.localGame : company,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: typo.body.xs.copyWith(
              fontSize: 12,
              height: 1.35,
              color: colors.mutedForeground,
            ),
          ),
        ],
      ),
    );
  }
}
