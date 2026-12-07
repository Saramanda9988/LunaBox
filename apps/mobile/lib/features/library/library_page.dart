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
      final mode = await showModalBottomSheet<ImportMode>(
        context: context,
        showDragHandle: true,
        builder: (sheet) => SafeArea(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              ListTile(
                leading: const Icon(Icons.folder_outlined),
                title: Text(sheet.strings.single),
                onTap: () => Navigator.pop(sheet, ImportMode.single),
              ),
              ListTile(
                leading: const Icon(Icons.folder_copy_outlined),
                title: Text(sheet.strings.batch),
                onTap: () => Navigator.pop(sheet, ImportMode.batch),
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
    final action = await showModalBottomSheet<String>(
      context: context,
      showDragHandle: true,
      builder: (sheet) => SafeArea(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            ListTile(
              leading: const Icon(Icons.bookmark_outline),
              title: Text(sheet.strings.status),
              onTap: () => Navigator.pop(sheet, 'status'),
            ),
            ListTile(
              leading: const Icon(Icons.remove_circle_outline),
              title: Text(sheet.strings.remove),
              onTap: () => Navigator.pop(sheet, 'remove'),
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
    final confirm = await showDialog<bool>(
      context: context,
      builder: (dialog) => AlertDialog(
        title: Text(dialog.strings.remove),
        content: Text('${game.name}\n\n${dialog.strings.removeHint}'),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(dialog, false),
            child: Text(dialog.strings.cancel),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(dialog, true),
            child: Text(dialog.strings.remove),
          ),
        ],
      ),
    );
    if (confirm == true && mounted) {
      await ref.read(gamesProvider).remove(game.id);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    return Scaffold(
      appBar: AppBar(
        title: Text(t.library),
        actions: [
          IconButton(
            tooltip: t.importFolder,
            icon: const Icon(Icons.create_new_folder_outlined),
            onPressed: importing ? null : _import,
          ),
        ],
      ),
      body: SafeArea(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            if (importing) const LinearProgressIndicator(),
            Padding(
              padding: const EdgeInsets.symmetric(horizontal: 16),
              child: TextField(
                decoration: InputDecoration(
                  prefixIcon: const Icon(Icons.search),
                  hintText: t.search,
                  border: const OutlineInputBorder(),
                ),
                onChanged: (value) =>
                    setState(() => search = value.trim().toLowerCase()),
              ),
            ),
            SizedBox(
              height: 64,
              child: ListView(
                scrollDirection: Axis.horizontal,
                padding: const EdgeInsets.symmetric(horizontal: 16),
                children: [
                  for (final status in <String?>[null, ...statuses])
                    Padding(
                      padding: const EdgeInsets.only(right: 8),
                      child: Center(
                        child: FilterChip(
                          label: Text(
                            status == null ? t.all : statusName(status, t),
                          ),
                          selected: filter == status,
                          onSelected: (selected) =>
                              setState(() => filter = selected ? status : null),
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
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        const Icon(Icons.auto_stories_outlined, size: 52),
                        const SizedBox(height: 16),
                        Text(
                          t.empty,
                          style: Theme.of(context).textTheme.titleLarge,
                        ),
                        Text(t.emptyHint),
                        const SizedBox(height: 16),
                        FilledButton.icon(
                          icon: const Icon(Icons.folder_open),
                          onPressed: importing ? null : _import,
                          label: Text(t.importFolder),
                        ),
                      ],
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
                  return Center(child: Text(t.noMatches));
                }
                return GridView.builder(
                  padding: const EdgeInsets.fromLTRB(16, 0, 16, 24),
                  gridDelegate: const SliverGridDelegateWithMaxCrossAxisExtent(
                    maxCrossAxisExtent: 200,
                    childAspectRatio: .63,
                    mainAxisSpacing: 16,
                    crossAxisSpacing: 12,
                  ),
                  itemCount: games.length,
                  itemBuilder: (context, index) {
                    final game = games[index];
                    return InkWell(
                      onTap: () => context.push('/game/${game.id}'),
                      onLongPress: () => actions(game),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Expanded(
                            child: ClipRRect(
                              borderRadius: BorderRadius.circular(12),
                              child: SizedBox.expand(child: Cover(game)),
                            ),
                          ),
                          const SizedBox(height: 6),
                          Text(
                            game.name,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: Theme.of(context).textTheme.titleSmall,
                          ),
                          Text(
                            statusName(game.status, t),
                            style: Theme.of(context).textTheme.bodySmall,
                          ),
                        ],
                      ),
                    );
                  },
                );
              }),
            ),
          ],
        ),
      ),
    );
  }
}
