import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';

import '../../../components/ui/ui.dart';
import '../../../db/db.dart';
import '../../../l10n/l10n.dart';
import '../../../stores/stores.dart';
import '../domain/metadata.dart';
import '../infrastructure/cover_cache.dart';
import '../infrastructure/metadata_clients.dart';
import '../providers/library_providers.dart';

class MetadataSheet extends ConsumerStatefulWidget {
  const MetadataSheet(this.game, {super.key});
  final Game game;

  @override
  ConsumerState<MetadataSheet> createState() => _MetadataState();
}

class _MetadataState extends ConsumerState<MetadataSheet> {
  late final query = TextEditingController(text: widget.game.name);
  late Future<List<Metadata>> results;
  int source = 0;
  bool binding = false;

  @override
  void initState() {
    super.initState();
    results = _results();
  }

  Future<List<Metadata>> _results() {
    final term = query.text.trim();
    if (term.isEmpty) {
      return Future.value([]);
    }
    final client = ref.read(httpProvider);
    return source == 0
        ? VndbClient(client).search(term)
        : BangumiClient(client).search(term);
  }

  void _selectSource(int next) {
    if (source == next) {
      return;
    }
    setState(() {
      source = next;
      results = _results();
    });
  }

  Future<void> _bind(Metadata selected) async {
    setState(() => binding = true);
    try {
      final client = ref.read(httpProvider);
      final repo = ref.read(gamesProvider);
      final gameId = widget.game.id;
      final entry = selected.source == 'bangumi'
          ? await BangumiClient(client).detail(selected.id)
          : selected;
      final cover = await CoverCache(client).download(entry.cover);
      await repo.bind(gameId, entry, cover);
      if (mounted) {
        Navigator.pop(context);
      }
    } catch (e) {
      if (mounted) {
        notify(context, e);
      }
    } finally {
      if (mounted) {
        setState(() => binding = false);
      }
    }
  }

  @override
  void dispose() {
    query.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    final colors = context.theme.colors;
    final typo = context.theme.typography;

    return SheetContainer(
      padding: EdgeInsets.fromLTRB(
        16,
        10,
        16,
        16 + MediaQuery.viewInsetsOf(context).bottom,
      ),
      child: SizedBox(
        height: MediaQuery.sizeOf(context).height * 0.72,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    t.metadata,
                    style: typo.display.md.copyWith(
                      fontWeight: FontWeight.w600,
                      color: colors.foreground,
                    ),
                  ),
                ),
                FButton.icon(
                  variant: .ghost,
                  size: .sm,
                  onPress: () => Navigator.pop(context),
                  child: const Icon(FLucideIcons.x),
                ),
              ],
            ),
            const SizedBox(height: 12),
            Segments(
              labels: const ['VNDB', 'Bangumi'],
              selected: source,
              onChange: _selectSource,
            ),
            const SizedBox(height: 12),
            Row(
              children: [
                Expanded(
                  child: FTextField(
                    control: .managed(controller: query),
                    hint: t.searchMeta,
                    textInputAction: .search,
                    onSubmit: (_) => setState(() => results = _results()),
                  ),
                ),
                const SizedBox(width: 8),
                FButton.icon(
                  semanticsLabel: t.searchAction,
                  onPress: () => setState(() => results = _results()),
                  child: const Icon(FLucideIcons.search),
                ),
              ],
            ),
            if (binding) ...[const SizedBox(height: 10), const FProgress()],
            const SizedBox(height: 12),
            Expanded(
              child: FutureBuilder<List<Metadata>>(
                future: results,
                builder: (context, snapshot) {
                  if (snapshot.connectionState != ConnectionState.done) {
                    return const Center(child: LoadingIndicator());
                  }
                  if (snapshot.hasError) {
                    return Center(
                      child: Text(
                        snapshot.error.toString(),
                        style: typo.body.sm.copyWith(color: colors.destructive),
                      ),
                    );
                  }
                  final matches = snapshot.data ?? [];
                  if (matches.isEmpty) {
                    return Center(
                      child: Text(
                        t.noResults,
                        style: typo.body.sm.copyWith(
                          color: colors.mutedForeground,
                        ),
                      ),
                    );
                  }
                  return SingleChildScrollView(
                    child: FTileGroup(
                      physics: const NeverScrollableScrollPhysics(),
                      children: [
                        for (final match in matches)
                          FTile(
                            title: Text(match.name),
                            subtitle: Text(
                              [
                                match.id,
                                match.released,
                                match.company,
                              ].where((s) => s.isNotEmpty).join(' · '),
                            ),
                            suffix: const Icon(FLucideIcons.chevronRight),
                            onPress: binding ? null : () => _bind(match),
                          ),
                      ],
                    ),
                  );
                },
              ),
            ),
          ],
        ),
      ),
    );
  }
}
