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
    final dark = colors.brightness == Brightness.dark;
    final dividerColor = dark
        ? const Color(0x1affffff)
        : const Color(0xffe4e4e7);

    return SheetContainer(
      title: t.metadata,
      trailing: FButton.icon(
        variant: .ghost,
        size: .xs,
        onPress: () => Navigator.pop(context),
        child: const Icon(FLucideIcons.x),
      ),
      padding: const EdgeInsets.fromLTRB(10, 10, 10, 12),
      child: SizedBox(
        height: MediaQuery.sizeOf(context).height * 0.72,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Segments(
              labels: const ['VNDB', 'Bangumi'],
              selected: source,
              onChange: _selectSource,
            ),
            const SizedBox(height: 10),
            Expanded(
              child: SheetPanel(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Padding(
                      padding: const EdgeInsets.all(10),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          Row(
                            children: [
                              Expanded(
                                child: FTextField(
                                  control: .managed(controller: query),
                                  hint: t.searchMeta,
                                  textInputAction: .search,
                                  onSubmit: (_) =>
                                      setState(() => results = _results()),
                                ),
                              ),
                              const SizedBox(width: 8),
                              FButton.icon(
                                semanticsLabel: t.searchAction,
                                onPress: () =>
                                    setState(() => results = _results()),
                                child: const Icon(FLucideIcons.search),
                              ),
                            ],
                          ),
                          if (binding) ...[
                            const SizedBox(height: 10),
                            const FProgress(),
                          ],
                        ],
                      ),
                    ),
                    Container(height: 0.75, color: dividerColor),
                    Expanded(
                      child: FutureBuilder<List<Metadata>>(
                        future: results,
                        builder: (context, snapshot) {
                          if (snapshot.connectionState !=
                              ConnectionState.done) {
                            return const Center(child: LoadingIndicator());
                          }
                          if (snapshot.hasError) {
                            return Padding(
                              padding: const EdgeInsets.all(16),
                              child: Center(
                                child: Text(
                                  snapshot.error.toString(),
                                  style: typo.body.sm.copyWith(
                                    color: colors.destructive,
                                  ),
                                ),
                              ),
                            );
                          }
                          final matches = snapshot.data ?? [];
                          if (matches.isEmpty) {
                            return Padding(
                              padding: const EdgeInsets.all(16),
                              child: Center(
                                child: Text(
                                  t.noResults,
                                  style: typo.body.sm.copyWith(
                                    color: colors.mutedForeground,
                                  ),
                                ),
                              ),
                            );
                          }
                          return ListView.separated(
                            padding: EdgeInsets.zero,
                            keyboardDismissBehavior:
                                ScrollViewKeyboardDismissBehavior.onDrag,
                            itemCount: matches.length + 1,
                            separatorBuilder: (_, index) =>
                                index < matches.length - 1
                                ? Container(height: 0.75, color: dividerColor)
                                : const SizedBox.shrink(),
                            itemBuilder: (context, index) {
                              if (index == matches.length) {
                                return const KeyboardBottomSpacer();
                              }
                              final match = matches[index];
                              return SheetOptionRow(
                                item: SheetOptionItem(
                                  title: match.name,
                                  subtitle: [
                                    match.id,
                                    match.released,
                                    match.company,
                                  ].where((s) => s.isNotEmpty).join(' · '),
                                  showChevron: true,
                                  onPress: binding ? null : () => _bind(match),
                                ),
                              );
                            },
                          );
                        },
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
