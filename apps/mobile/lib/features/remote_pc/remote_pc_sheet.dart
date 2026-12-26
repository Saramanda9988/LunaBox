import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';
import 'package:go_router/go_router.dart';

import '../../components/ui/ui.dart';
import '../../l10n/l10n.dart';
import '../../stores/stores.dart';
import '../library/providers/library_providers.dart';
import 'remote_pc_service.dart';

Future<void> showRemotePcLibrarySheet(BuildContext context) =>
    showAppSheet<void>(
      context: context,
      maxHeightRatio: 0.88,
      builder: (_) => const _RemotePcLibrarySheet(),
    );

class _RemotePcLibrarySheet extends ConsumerStatefulWidget {
  const _RemotePcLibrarySheet();

  @override
  ConsumerState<_RemotePcLibrarySheet> createState() =>
      _RemotePcLibrarySheetState();
}

class _RemotePcLibrarySheetState extends ConsumerState<_RemotePcLibrarySheet> {
  late final RemotePcService _service = RemotePcService(
    runtime: ref.read(runtimeProvider),
  );
  final _urlCtrl = TextEditingController(text: defaultUsbBridgeUrl);

  bool _loading = true;
  String? _importingId;
  String? _error;
  RemoteBridgeHealth? _health;
  List<RemotePcGame> _games = const [];
  RemoteCacheStats _cache = const RemoteCacheStats();

  @override
  void initState() {
    super.initState();
    _init();
  }

  @override
  void dispose() {
    _urlCtrl.dispose();
    super.dispose();
  }

  Future<void> _init() async {
    final saved = await RemotePcService.loadSavedUrl();
    if (!mounted) return;
    _urlCtrl.text = saved;
    await _refreshCacheStats();
    await _connect();
  }

  Future<void> _refreshCacheStats() async {
    final stats = await _service.cacheStats();
    if (mounted) {
      setState(() => _cache = stats);
    }
  }

  Future<void> _connect() async {
    final url = RemotePcService.normalizeUrl(_urlCtrl.text);
    _urlCtrl.text = url;
    await RemotePcService.saveUrl(url);
    if (!mounted) return;
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final (health, games) = await _service.fetchLibrary(url);
      if (!mounted) return;
      setState(() {
        _health = health;
        _games = games;
        _loading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _health = null;
        _games = const [];
        _error = e.toString();
        _loading = false;
      });
    }
  }

  Future<void> _importGame(RemotePcGame game) async {
    if (_importingId != null) return;
    setState(() => _importingId = game.id);
    try {
      await _service.importRemoteGame(
        serverUrl: _urlCtrl.text,
        game: game,
        gamesRepo: ref.read(gamesProvider),
      );
      await _refreshCacheStats();
      if (mounted) {
        notify(context, context.strings.pcRemoteImported(game.name));
      }
    } catch (e) {
      if (mounted) {
        notify(context, e);
      }
    } finally {
      if (mounted) {
        setState(() => _importingId = null);
      }
    }
  }

  void _openDetail(String localGameId) {
    final router = GoRouter.of(context);
    Navigator.pop(context);
    router.push('/game/$localGameId');
  }

  Future<void> _clearCache() async {
    try {
      await _service.clearCache();
      await _refreshCacheStats();
      if (mounted) {
        notify(context, context.strings.pcRemoteCacheCleared);
      }
    } catch (e) {
      if (mounted) {
        notify(context, e);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    final colors = context.theme.colors;
    final typo = context.theme.typography;
    final dark = colors.brightness == Brightness.dark;
    final divider = dark ? const Color(0x1affffff) : const Color(0xffe4e4e7);
    final busy = _loading || _importingId != null;

    // Map remote gameId -> local LunaBox Game.id for already-imported entries.
    final libraryGames = ref.watch(libraryProvider).asData?.value ?? const [];
    final importedByRemoteId = <String, String>{};
    for (final g in libraryGames) {
      const marker = '/umeshu/remote_cache/';
      final idx = g.gameDirectory.indexOf(marker);
      if (idx >= 0) {
        final remoteId = g.gameDirectory
            .substring(idx + marker.length)
            .split('/')
            .first;
        if (remoteId.isNotEmpty) {
          importedByRemoteId[remoteId] = g.id;
        }
      }
    }

    return SheetContainer(
      title: t.pcRemoteLibrary,
      trailing: FButton.icon(
        variant: .ghost,
        size: .xs,
        onPress: _importingId != null ? null : () => Navigator.pop(context),
        child: const Icon(FLucideIcons.x),
      ),
      padding: const EdgeInsets.fromLTRB(10, 10, 10, 12),
      child: SizedBox(
        height: MediaQuery.sizeOf(context).height * 0.76,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Expanded(
              child: SheetPanel(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Padding(
                      padding: const EdgeInsets.all(12),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          Row(
                            children: [
                              FButton(
                                variant: _urlCtrl.text.contains('127.0.0.1')
                                    ? .primary
                                    : .outline,
                                size: .xs,
                                onPress: busy
                                    ? null
                                    : () {
                                        _urlCtrl.text = defaultUsbBridgeUrl;
                                        _connect();
                                      },
                                child: Text(t.pcRemoteUsbPreset),
                              ),
                              const SizedBox(width: 8),
                              Expanded(
                                child: Text(
                                  _health != null
                                      ? '${_health!.host} · ${_health!.gameCount}'
                                      : t.pcRemoteLanPreset,
                                  maxLines: 1,
                                  overflow: TextOverflow.ellipsis,
                                  style: typo.body.xs.copyWith(
                                    color: _health != null
                                        ? colors.primary
                                        : colors.mutedForeground,
                                  ),
                                ),
                              ),
                            ],
                          ),
                          const SizedBox(height: 10),
                          Row(
                            children: [
                              Expanded(
                                child: FTextField(
                                  hint: t.pcRemoteServerHint,
                                  enabled: !busy,
                                  textInputAction: .go,
                                  onSubmit: (_) => _connect(),
                                  control: .managed(controller: _urlCtrl),
                                ),
                              ),
                              const SizedBox(width: 8),
                              FButton(
                                onPress: busy ? null : _connect,
                                child: Text(t.pcRemoteConnect),
                              ),
                            ],
                          ),
                          if (_cache.physicalBytes > 0) ...[
                            const SizedBox(height: 10),
                            Row(
                              children: [
                                Expanded(
                                  child: Text(
                                    t.pcRemoteCacheUsage(
                                      RemotePcService.formatBytes(
                                        _cache.physicalBytes,
                                      ),
                                      RemotePcService.formatBytes(
                                        _cache.virtualBytes,
                                      ),
                                    ),
                                    style: typo.body.xs.copyWith(
                                      color: colors.mutedForeground,
                                    ),
                                  ),
                                ),
                                FButton(
                                  variant: .ghost,
                                  size: .xs,
                                  onPress: busy ? null : _clearCache,
                                  child: Text(t.pcRemoteClearCache),
                                ),
                              ],
                            ),
                          ],
                        ],
                      ),
                    ),
                    Container(height: 0.75, color: divider),
                    Expanded(
                      child: _loading
                          ? const Center(child: LoadingIndicator())
                          : _games.isEmpty
                          ? SingleChildScrollView(
                              padding: const EdgeInsets.all(16),
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.stretch,
                                children: [
                                  if (_error != null) ...[
                                    Text(
                                      _error!,
                                      style: typo.body.xs.copyWith(
                                        color: colors.destructive,
                                      ),
                                    ),
                                    const SizedBox(height: 10),
                                  ],
                                  Text(
                                    t.pcRemoteEmptyHint,
                                    style: typo.body.xs.copyWith(
                                      color: colors.mutedForeground,
                                    ),
                                  ),
                                ],
                              ),
                            )
                          : ListView.separated(
                              padding: EdgeInsets.zero,
                              keyboardDismissBehavior:
                                  ScrollViewKeyboardDismissBehavior.onDrag,
                              itemCount: _games.length + 1,
                              separatorBuilder: (_, index) =>
                                  index < _games.length - 1
                                  ? Container(height: 0.75, color: divider)
                                  : const SizedBox.shrink(),
                              itemBuilder: (context, index) {
                                if (index == _games.length) {
                                  return const KeyboardBottomSpacer();
                                }
                                final game = _games[index];
                                final localId = importedByRemoteId[game.id];
                                final importingThis = _importingId == game.id;
                                final meta =
                                    '${game.primaryExecutable} · '
                                    '${RemotePcService.formatBytes(game.totalBytes)} '
                                    '(~${RemotePcService.formatBytes(game.smallBytes)})';
                                return Padding(
                                  padding: const EdgeInsets.symmetric(
                                    horizontal: 14,
                                    vertical: 12,
                                  ),
                                  child: Row(
                                    children: [
                                      Expanded(
                                        child: Column(
                                          crossAxisAlignment:
                                              CrossAxisAlignment.start,
                                          children: [
                                            Text(
                                              game.name,
                                              maxLines: 1,
                                              overflow: TextOverflow.ellipsis,
                                              style: typo.body.sm.copyWith(
                                                fontWeight: FontWeight.w600,
                                                color: colors.foreground,
                                              ),
                                            ),
                                            const SizedBox(height: 3),
                                            Text(
                                              meta,
                                              maxLines: 1,
                                              overflow: TextOverflow.ellipsis,
                                              style: typo.body.xs.copyWith(
                                                color: colors.mutedForeground,
                                              ),
                                            ),
                                          ],
                                        ),
                                      ),
                                      const SizedBox(width: 10),
                                      if (localId != null)
                                        FButton(
                                          variant: .outline,
                                          size: .xs,
                                          onPress: busy
                                              ? null
                                              : () => _openDetail(localId),
                                          child: Text(t.pcRemoteOpenDetail),
                                        )
                                      else
                                        FButton(
                                          size: .xs,
                                          onPress: busy
                                              ? null
                                              : () => _importGame(game),
                                          child: Text(
                                            importingThis
                                                ? t.pcRemoteImporting
                                                : t.pcRemoteImport,
                                          ),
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
            ),
          ],
        ),
      ),
    );
  }
}
