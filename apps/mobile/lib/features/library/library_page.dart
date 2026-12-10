import 'package:file_picker/file_picker.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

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
  String search = '';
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
    final colors = context.theme.colors;
    final typo = context.theme.typography;

    return FScaffold(
      childPad: false,
      header: FHeader(
        title: Text(t.library),
        suffixes: [
          FHeaderAction(
            icon: const Icon(FLucideIcons.folderPlus),
            semanticsLabel: t.importFolder,
            onPress: importing ? null : _import,
          ),
        ],
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (importing)
            const Padding(
              padding: EdgeInsets.fromLTRB(16, 0, 16, 10),
              child: FProgress(),
            ),
          Padding(
            padding: const EdgeInsets.fromLTRB(16, 4, 16, 0),
            child: FTextField(
              hint: t.search,
              prefixBuilder: (context, style, variants) =>
                  FTextField.prefixIconBuilder(
                    context,
                    style,
                    variants,
                    const Icon(FLucideIcons.search),
                  ),
              clearable: (value) => value.text.isNotEmpty,
              control: .managed(
                onChange: (value) =>
                    setState(() => search = value.text.trim().toLowerCase()),
              ),
            ),
          ),
          SizedBox(
            height: 56,
            child: ListView(
              scrollDirection: Axis.horizontal,
              padding: const EdgeInsets.symmetric(horizontal: 16),
              children: [
                for (final status in <String?>[null, ...statuses])
                  Padding(
                    padding: const EdgeInsets.only(right: 8),
                    child: Center(
                      child: FButton(
                        variant: filter == status ? .primary : .outline,
                        size: .xs,
                        mainAxisSize: .min,
                        onPress: () => setState(
                          () => filter = filter == status ? null : status,
                        ),
                        child: Text(
                          status == null ? t.all : statusName(status, t),
                        ),
                      ),
                    ),
                  ),
              ],
            ),
          ),
          Expanded(
            child: AsyncBody(ref.watch(libraryProvider), (items) {
              if (items.isEmpty) {
                return Center(
                  child: Padding(
                    padding: const EdgeInsets.symmetric(horizontal: 32),
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        Container(
                          width: 64,
                          height: 64,
                          decoration: BoxDecoration(
                            color: colors.secondary,
                            borderRadius: BorderRadius.circular(18),
                            border: Border.all(color: colors.border),
                          ),
                          child: Icon(
                            FLucideIcons.bookOpen,
                            size: 28,
                            color: colors.foreground,
                          ),
                        ),
                        const SizedBox(height: 16),
                        Text(
                          t.empty,
                          style: typo.display.lg.copyWith(
                            fontWeight: FontWeight.w600,
                            color: colors.foreground,
                          ),
                        ),
                        const SizedBox(height: 6),
                        Text(
                          t.emptyHint,
                          textAlign: TextAlign.center,
                          style: typo.body.sm.copyWith(
                            color: colors.mutedForeground,
                          ),
                        ),
                        const SizedBox(height: 20),
                        FButton(
                          mainAxisSize: .min,
                          prefix: const Icon(FLucideIcons.folderPlus),
                          onPress: importing ? null : _import,
                          child: Text(t.importFolder),
                        ),
                      ],
                    ),
                  ),
                );
              }
              final games = items
                  .where(
                    (g) =>
                        (filter == null || g.status == filter) &&
                        (g.name.toLowerCase().contains(search) ||
                            g.aliases.toLowerCase().contains(search)),
                  )
                  .toList();
              if (games.isEmpty) {
                return Center(
                  child: Text(
                    t.noMatches,
                    style: typo.body.sm.copyWith(color: colors.mutedForeground),
                  ),
                );
              }
              return GridView.builder(
                padding: const EdgeInsets.fromLTRB(16, 4, 16, 24),
                gridDelegate: const SliverGridDelegateWithMaxCrossAxisExtent(
                  maxCrossAxisExtent: 200,
                  childAspectRatio: .62,
                  mainAxisSpacing: 14,
                  crossAxisSpacing: 12,
                ),
                itemCount: games.length,
                itemBuilder: (context, index) {
                  final game = games[index];
                  return _GameGridCard(
                    game: game,
                    statusLabel: statusName(game.status, t),
                    onPress: () => context.push('/game/${game.id}'),
                    onLongPress: () => actions(game),
                  );
                },
              );
            }),
          ),
        ],
      ),
    );
  }
}

class _GameGridCard extends StatelessWidget {
  const _GameGridCard({
    required this.game,
    required this.statusLabel,
    required this.onPress,
    required this.onLongPress,
  });

  final Game game;
  final String statusLabel;
  final VoidCallback onPress;
  final VoidCallback onLongPress;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final typo = context.theme.typography;

    return FTappable(
      onPress: onPress,
      onLongPress: onLongPress,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            child: DecoratedBox(
              decoration: BoxDecoration(
                color: colors.card,
                borderRadius: BorderRadius.circular(12),
                border: Border.all(color: colors.border),
              ),
              child: ClipRRect(
                borderRadius: BorderRadius.circular(11),
                child: SizedBox.expand(child: Cover(game)),
              ),
            ),
          ),
          const SizedBox(height: 8),
          Text(
            game.name,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: typo.body.sm.copyWith(
              fontWeight: FontWeight.w600,
              color: colors.foreground,
            ),
          ),
          const SizedBox(height: 2),
          Text(
            statusLabel,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: typo.body.xs.copyWith(color: colors.mutedForeground),
          ),
        ],
      ),
    );
  }
}
