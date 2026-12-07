import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../app/providers.dart';
import '../../app/widgets.dart';
import '../../data/db/database.dart';
import '../../metadata/clients.dart';
import '../../metadata/cover_cache.dart';

class MetadataSheet extends ConsumerStatefulWidget {
  const MetadataSheet(this.game, {super.key});
  final Game game;
  @override
  ConsumerState<MetadataSheet> createState() => _MetadataState();
}

class _MetadataState extends ConsumerState<MetadataSheet>
    with SingleTickerProviderStateMixin {
  late final query = TextEditingController(text: widget.game.name);
  late final tabs = TabController(length: 2, vsync: this);
  late Future<List<Metadata>> results;
  int source = 0;
  bool binding = false;
  @override
  void initState() {
    super.initState();
    results = _results();
    tabs.addListener(() {
      if (source != tabs.index) {
        setState(() {
          source = tabs.index;
          results = _results();
        });
      }
    });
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
    tabs.dispose();
    query.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => SafeArea(
    child: Padding(
      padding: EdgeInsets.fromLTRB(
        16,
        8,
        16,
        MediaQuery.viewInsetsOf(context).bottom,
      ),
      child: Column(
        children: [
          Text(
            context.strings.metadata,
            style: Theme.of(context).textTheme.titleLarge,
          ),
          TabBar(
            controller: tabs,
            tabs: const [
              Tab(text: 'VNDB'),
              Tab(text: 'Bangumi'),
            ],
          ),
          TextField(
            controller: query,
            textInputAction: TextInputAction.search,
            onSubmitted: (_) => setState(() => results = _results()),
            decoration: InputDecoration(
              hintText: context.strings.searchMeta,
              suffixIcon: IconButton(
                tooltip: context.strings.searchAction,
                icon: const Icon(Icons.search),
                onPressed: () => setState(() => results = _results()),
              ),
            ),
          ),
          if (binding) const LinearProgressIndicator(),
          Expanded(
            child: FutureBuilder<List<Metadata>>(
              future: results,
              builder: (context, snapshot) {
                if (snapshot.connectionState != ConnectionState.done) {
                  return const Center(child: CircularProgressIndicator());
                }
                if (snapshot.hasError) {
                  return Center(child: Text(snapshot.error.toString()));
                }
                final matches = snapshot.data ?? [];
                if (matches.isEmpty) {
                  return Center(child: Text(context.strings.noResults));
                }
                return ListView(
                  children: [
                    for (final match in matches)
                      ListTile(
                        title: Text(match.name),
                        subtitle: Text(
                          [
                            match.id,
                            match.released,
                            match.company,
                          ].where((s) => s.isNotEmpty).join(' · '),
                        ),
                        onTap: binding ? null : () => _bind(match),
                      ),
                  ],
                );
              },
            ),
          ),
        ],
      ),
    ),
  );
}
