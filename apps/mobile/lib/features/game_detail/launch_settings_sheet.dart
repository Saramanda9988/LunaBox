import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../app/providers.dart';
import '../../app/widgets.dart';
import '../../data/db/database.dart';
import '../../launch/game_launcher.dart';

const _autoValue = '__auto__';

class LaunchSettingsSheet extends ConsumerStatefulWidget {
  const LaunchSettingsSheet(this.game, {super.key});
  final Game game;

  @override
  ConsumerState<LaunchSettingsSheet> createState() => _LaunchSettingsState();
}

class _LaunchSettingsState extends ConsumerState<LaunchSettingsSheet> {
  bool loading = true;
  bool saving = false;
  bool resetting = false;
  bool redetecting = false;

  late bool showOverlay;
  late String touchMode;
  late String fastForwardMode;
  late String scaling;
  late String frameRateCap;
  late String graphicsOverride;
  late String textLocale;
  late String fexTso;
  Map<String, Object?> extra = const {};

  @override
  void initState() {
    super.initState();
    _applyOptions(const GameLaunchOptions());
    _load();
  }

  void _applyOptions(GameLaunchOptions options) {
    showOverlay = options.showOverlay;
    touchMode = options.touchMode;
    fastForwardMode = options.fastForwardMode;
    scaling = options.scaling;
    frameRateCap = options.frameRateCap?.toString() ?? _autoValue;
    graphicsOverride = options.graphicsOverride;
    textLocale = options.textLocale ?? _autoValue;
    fexTso = options.fexTso;
    extra = options.extra;
  }

  Future<void> _load() async {
    try {
      final profile = await ref.read(gamesProvider).profile(widget.game.id);
      if (!mounted) return;
      setState(() {
        _applyOptions(GameLaunchOptions.fromSettingsJson(profile.settingsJson));
        loading = false;
      });
    } catch (e) {
      if (mounted) {
        setState(() => loading = false);
        notify(context, e);
      }
    }
  }

  GameLaunchOptions _currentOptions() => GameLaunchOptions(
    showOverlay: showOverlay,
    touchMode: touchMode,
    fastForwardMode: fastForwardMode,
    scaling: scaling,
    frameRateCap: frameRateCap == _autoValue
        ? null
        : int.tryParse(frameRateCap),
    graphicsOverride: graphicsOverride,
    textLocale: textLocale == _autoValue ? null : textLocale,
    fexTso: fexTso,
    extra: extra,
  );

  Future<void> _save() async {
    setState(() => saving = true);
    try {
      final json = _currentOptions().toProfileJson();
      await ref.read(gamesProvider).saveSettings(widget.game.id, json);
      if (mounted) {
        notify(context, context.strings.saved);
        Navigator.pop(context);
      }
    } catch (e) {
      if (mounted) {
        notify(context, e);
      }
    } finally {
      if (mounted) {
        setState(() => saving = false);
      }
    }
  }

  Future<void> _redetect() async {
    final t = context.strings;
    setState(() => redetecting = true);
    try {
      final detected = await ref
          .read(runtimeProvider)
          .detect(widget.game.gameDirectory);
      await ref
          .read(gamesProvider)
          .saveFacts(
            widget.game.id,
            detected.rawJson,
            detected.primaryExecutable,
          );
      if (mounted) {
        notify(
          context,
          t.redetectGameDone(detected.arch, detected.recommendedGraphics),
        );
      }
    } catch (e) {
      if (mounted) {
        notify(context, e);
      }
    } finally {
      if (mounted) {
        setState(() => redetecting = false);
      }
    }
  }

  Future<void> _resetPrefix() async {
    final t = context.strings;
    final confirmed = await showConfirmDialog(
      context: context,
      title: t.resetPrefix,
      body: t.resetPrefixConfirm,
      cancelLabel: t.cancel,
      confirmLabel: t.resetPrefix,
      destructive: true,
    );
    if (!confirmed || !mounted) return;
    setState(() => resetting = true);
    try {
      await ref.read(runtimeProvider).resetPrefix(widget.game.id);
      if (mounted) {
        notify(context, t.resetPrefixDone);
      }
    } catch (e) {
      if (mounted) {
        notify(context, e);
      }
    } finally {
      if (mounted) {
        setState(() => resetting = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    final colors = context.theme.colors;
    final typo = context.theme.typography;
    final busy = saving || resetting || redetecting;

    return SheetContainer(
      padding: EdgeInsets.fromLTRB(
        16,
        10,
        16,
        16 + MediaQuery.viewInsetsOf(context).bottom,
      ),
      child: SizedBox(
        height: MediaQuery.sizeOf(context).height * 0.78,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    t.launchSettings,
                    style: typo.display.md.copyWith(
                      fontWeight: FontWeight.w600,
                      color: colors.foreground,
                    ),
                  ),
                ),
                FButton.icon(
                  variant: .ghost,
                  size: .sm,
                  onPress: busy ? null : () => Navigator.pop(context),
                  child: const Icon(FLucideIcons.x),
                ),
              ],
            ),
            const SizedBox(height: 12),
            Expanded(
              child: loading
                  ? const Center(child: FCircularProgress())
                  : SingleChildScrollView(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          FTileGroup(
                            physics: const NeverScrollableScrollPhysics(),
                            label: Text(t.inputAndOverlay),
                            description: Text(t.touchGesturesHint),
                            children: [
                              FTile(
                                prefix: const Icon(FLucideIcons.panelTop),
                                title: Text(t.showOverlay),
                                subtitle: Text(t.showOverlayHint),
                                suffix: FSwitch(
                                  value: showOverlay,
                                  enabled: !busy,
                                  onChange: (v) =>
                                      setState(() => showOverlay = v),
                                ),
                              ),
                            ],
                          ),
                          const SizedBox(height: 12),
                          FCard(
                            child: Padding(
                              padding: const EdgeInsets.all(16),
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.stretch,
                                children: [
                                  FSelect<String>(
                                    label: Text(t.touchMode),
                                    enabled: !busy,
                                    control: .lifted(
                                      value: touchMode,
                                      onChange: (value) {
                                        if (value != null) {
                                          setState(() => touchMode = value);
                                        }
                                      },
                                    ),
                                    items: {
                                      t.touchDirect: 'direct',
                                      t.touchTrackpad: 'trackpad',
                                    },
                                  ),
                                  const SizedBox(height: 12),
                                  FSelect<String>(
                                    label: Text(t.fastForwardMode),
                                    enabled: !busy,
                                    control: .lifted(
                                      value: fastForwardMode,
                                      onChange: (value) {
                                        if (value != null) {
                                          setState(
                                            () => fastForwardMode = value,
                                          );
                                        }
                                      },
                                    ),
                                    items: {
                                      t.ffHold: 'hold',
                                      t.ffToggle: 'toggle',
                                    },
                                  ),
                                ],
                              ),
                            ),
                          ),
                          const SizedBox(height: 16),
                          Text(
                            t.displayAndCompat,
                            style: typo.body.sm.copyWith(
                              fontWeight: FontWeight.w600,
                              color: colors.mutedForeground,
                            ),
                          ),
                          const SizedBox(height: 8),
                          FCard(
                            child: Padding(
                              padding: const EdgeInsets.all(16),
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.stretch,
                                children: [
                                  FSelect<String>(
                                    label: Text(t.scalingMode),
                                    enabled: !busy,
                                    control: .lifted(
                                      value: scaling,
                                      onChange: (value) {
                                        if (value != null) {
                                          setState(() => scaling = value);
                                        }
                                      },
                                    ),
                                    items: {
                                      t.scaleFit: 'fit',
                                      t.scaleInteger: 'integer',
                                      t.scaleStretch: 'stretch',
                                    },
                                  ),
                                  const SizedBox(height: 12),
                                  FSelect<String>(
                                    label: Text(t.frameRateCap),
                                    enabled: !busy,
                                    control: .lifted(
                                      value: frameRateCap,
                                      onChange: (value) {
                                        if (value != null) {
                                          setState(() => frameRateCap = value);
                                        }
                                      },
                                    ),
                                    items: {
                                      '${t.auto} (60 FPS)': _autoValue,
                                      '30 FPS': '30',
                                      '45 FPS': '45',
                                      '60 FPS': '60',
                                      t.fpsUnlimited: '0',
                                    },
                                  ),
                                  const SizedBox(height: 12),
                                  FSelect<String>(
                                    label: Text(t.graphicsPath),
                                    enabled: !busy,
                                    control: .lifted(
                                      value: graphicsOverride,
                                      onChange: (value) {
                                        if (value != null) {
                                          setState(
                                            () => graphicsOverride = value,
                                          );
                                        }
                                      },
                                    ),
                                    items: {
                                      t.auto: 'auto',
                                      'DXVK (Vulkan)': 'dxvk',
                                      'OpenGL (Zink / Vulkan)': 'opengl',
                                      'cnc-ddraw': 'cnc_ddraw',
                                      'GDI': 'gdi',
                                    },
                                  ),
                                  const SizedBox(height: 12),
                                  FSelect<String>(
                                    label: Text(t.textLocale),
                                    enabled: !busy,
                                    control: .lifted(
                                      value: textLocale,
                                      onChange: (value) {
                                        if (value != null) {
                                          setState(() => textLocale = value);
                                        }
                                      },
                                    ),
                                    items: {
                                      t.auto: _autoValue,
                                      t.localeJa: 'ja_jp_sjis',
                                      t.localeZhCn: 'zh_cn_gbk',
                                      t.localeZhTw: 'zh_tw_big5',
                                      t.localeUtf8: 'utf8',
                                    },
                                  ),
                                  const SizedBox(height: 12),
                                  FSelect<String>(
                                    label: Text(t.fexTso),
                                    enabled: !busy,
                                    control: .lifted(
                                      value: fexTso,
                                      onChange: (value) {
                                        if (value != null) {
                                          setState(() => fexTso = value);
                                        }
                                      },
                                    ),
                                    items: {
                                      t.auto: 'auto',
                                      t.fexTsoOn: 'on',
                                      t.fexTsoOff: 'off',
                                    },
                                  ),
                                ],
                              ),
                            ),
                          ),
                          const SizedBox(height: 16),
                          FTileGroup(
                            physics: const NeverScrollableScrollPhysics(),
                            label: Text(t.prefixMaintenance),
                            children: [
                              FTile(
                                prefix: const Icon(FLucideIcons.refreshCw),
                                title: Text(t.redetectGame),
                                subtitle: Text(t.redetectGameHint),
                                suffix: redetecting
                                    ? const SizedBox(
                                        width: 16,
                                        height: 16,
                                        child: FCircularProgress(),
                                      )
                                    : const Icon(FLucideIcons.chevronRight),
                                onPress: busy ? null : _redetect,
                              ),
                              FTile(
                                prefix: Icon(
                                  FLucideIcons.rotateCcw,
                                  color: colors.destructive,
                                ),
                                title: Text(t.resetPrefix),
                                suffix: resetting
                                    ? const SizedBox(
                                        width: 16,
                                        height: 16,
                                        child: FCircularProgress(),
                                      )
                                    : const Icon(FLucideIcons.chevronRight),
                                onPress: busy ? null : _resetPrefix,
                              ),
                            ],
                          ),
                          const SizedBox(height: 12),
                        ],
                      ),
                    ),
            ),
            const SizedBox(height: 12),
            Row(
              children: [
                Expanded(
                  child: FButton(
                    variant: .outline,
                    onPress: busy || loading
                        ? null
                        : () => setState(
                            () => _applyOptions(const GameLaunchOptions()),
                          ),
                    child: Text(t.restoreDefaults),
                  ),
                ),
                const SizedBox(width: 10),
                Expanded(
                  child: FButton(
                    onPress: busy || loading ? null : _save,
                    child: Text(t.save),
                  ),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
