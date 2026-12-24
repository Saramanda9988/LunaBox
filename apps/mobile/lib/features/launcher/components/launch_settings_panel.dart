import 'dart:async';

import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';

import '../../../components/ui/ui.dart';
import '../../../db/db.dart';
import '../../../l10n/l10n.dart';
import '../../../stores/stores.dart';
import '../../library/library.dart';
import '../domain/launch_options.dart';

const _autoValue = '__auto__';

/// Reusable per-game launch settings editor that can render either inline
/// inside a tab (with debounced auto-save) or inside a modal bottom sheet.
class LaunchSettingsPanel extends ConsumerStatefulWidget {
  const LaunchSettingsPanel(
    this.game, {
    this.scrollable = false,
    this.autoSave = false,
    this.debounceDuration = const Duration(milliseconds: 500),
    this.onSaved,
    this.onBusyChanged,
    super.key,
  });

  final Game game;
  final bool scrollable;
  final bool autoSave;
  final Duration debounceDuration;
  final VoidCallback? onSaved;
  final ValueChanged<bool>? onBusyChanged;

  @override
  ConsumerState<LaunchSettingsPanel> createState() =>
      _LaunchSettingsPanelState();
}

class _LaunchSettingsPanelState extends ConsumerState<LaunchSettingsPanel> {
  late final GamesRepository _gamesRepo = ref.read(gamesProvider);
  Timer? _debounceTimer;
  bool _dirty = false;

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

  bool get _busy => saving || resetting || redetecting;

  @override
  void initState() {
    super.initState();
    _applyOptions(const GameLaunchOptions());
    _load();
  }

  @override
  void didUpdateWidget(covariant LaunchSettingsPanel oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.game.id != widget.game.id) {
      _debounceTimer?.cancel();
      if (oldWidget.autoSave && _dirty) {
        _dirty = false;
        unawaited(
          _gamesRepo.saveSettings(
            oldWidget.game.id,
            _currentOptions().toProfileJson(),
          ),
        );
      }
      setState(() {
        loading = true;
        _applyOptions(const GameLaunchOptions());
      });
      _load();
    }
  }

  @override
  void dispose() {
    _debounceTimer?.cancel();
    if (widget.autoSave && _dirty) {
      _dirty = false;
      unawaited(
        _gamesRepo.saveSettings(
          widget.game.id,
          _currentOptions().toProfileJson(),
        ),
      );
    }
    super.dispose();
  }

  void _setBusyState(VoidCallback update) {
    final before = _busy;
    setState(update);
    if (before != _busy) {
      widget.onBusyChanged?.call(_busy);
    }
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

  void _updateOption(VoidCallback mutate) {
    setState(mutate);
    if (!widget.autoSave) return;
    _dirty = true;
    _debounceTimer?.cancel();
    _debounceTimer = Timer(widget.debounceDuration, _flushAutoSave);
  }

  Future<void> _flushAutoSave() async {
    _debounceTimer?.cancel();
    _debounceTimer = null;
    if (!_dirty) return;
    _dirty = false;
    try {
      final json = _currentOptions().toProfileJson();
      await _gamesRepo.saveSettings(widget.game.id, json);
      if (mounted) {
        widget.onSaved?.call();
      }
    } catch (e) {
      if (mounted) {
        notify(context, e);
      }
    }
  }

  Future<void> _load() async {
    try {
      final profile = await _gamesRepo.profile(widget.game.id);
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
    _debounceTimer?.cancel();
    _dirty = false;
    _setBusyState(() => saving = true);
    try {
      final json = _currentOptions().toProfileJson();
      await _gamesRepo.saveSettings(widget.game.id, json);
      if (mounted) {
        notify(context, context.strings.saved);
        widget.onSaved?.call();
      }
    } catch (e) {
      if (mounted) {
        notify(context, e);
      }
    } finally {
      if (mounted) {
        _setBusyState(() => saving = false);
      }
    }
  }

  Future<void> _redetect() async {
    final t = context.strings;
    _setBusyState(() => redetecting = true);
    try {
      final detected = await ref
          .read(runtimeProvider)
          .detect(widget.game.gameDirectory);
      await _gamesRepo.saveFacts(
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
        _setBusyState(() => redetecting = false);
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
    _setBusyState(() => resetting = true);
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
        _setBusyState(() => resetting = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    final colors = context.theme.colors;
    final dark = colors.brightness == Brightness.dark;
    final divider = dark ? const Color(0x1affffff) : const Color(0xffe4e4e7);
    final busy = _busy;

    final unifiedSections = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _InputAndOverlaySection(
          busy: busy,
          showOverlay: showOverlay,
          touchMode: touchMode,
          fastForwardMode: fastForwardMode,
          onShowOverlayChanged: (v) => _updateOption(() => showOverlay = v),
          onTouchModeChanged: (v) => _updateOption(() => touchMode = v),
          onFastForwardModeChanged: (v) =>
              _updateOption(() => fastForwardMode = v),
        ),
        Container(height: 0.75, color: divider),
        _DisplayAndCompatSection(
          busy: busy,
          scaling: scaling,
          frameRateCap: frameRateCap,
          graphicsOverride: graphicsOverride,
          textLocale: textLocale,
          fexTso: fexTso,
          onScalingChanged: (v) => _updateOption(() => scaling = v),
          onFrameRateCapChanged: (v) => _updateOption(() => frameRateCap = v),
          onGraphicsOverrideChanged: (v) =>
              _updateOption(() => graphicsOverride = v),
          onTextLocaleChanged: (v) => _updateOption(() => textLocale = v),
          onFexTsoChanged: (v) => _updateOption(() => fexTso = v),
        ),
        Container(height: 0.75, color: divider),
        _PrefixMaintenanceSection(
          busy: busy,
          redetecting: redetecting,
          resetting: resetting,
          dividerColor: divider,
          onRedetect: _redetect,
          onResetPrefix: _resetPrefix,
        ),
      ],
    );

    final restoreButton = FButton(
      variant: .outline,
      onPress: busy || loading
          ? null
          : () => _updateOption(() => _applyOptions(const GameLaunchOptions())),
      child: Text(t.restoreDefaults),
    );

    final footer = widget.autoSave
        ? restoreButton
        : Row(
            children: [
              Expanded(child: restoreButton),
              const SizedBox(width: 10),
              Expanded(
                child: FButton(
                  onPress: busy || loading ? null : _save,
                  child: Text(t.save),
                ),
              ),
            ],
          );

    if (widget.scrollable) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Expanded(
            child: SheetPanel(
              child: loading
                  ? const Center(child: LoadingIndicator())
                  : SingleChildScrollView(child: unifiedSections),
            ),
          ),
          const SizedBox(height: 10),
          footer,
        ],
      );
    }

    if (loading) {
      return const Padding(
        padding: EdgeInsets.symmetric(vertical: 40),
        child: Center(child: LoadingIndicator()),
      );
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SheetPanel(child: unifiedSections),
        const SizedBox(height: 12),
        footer,
      ],
    );
  }
}

class _SectionHeader extends StatelessWidget {
  const _SectionHeader(this.title);
  final String title;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final typo = context.theme.typography;
    return Text(
      title,
      style: typo.body.xs.copyWith(
        fontSize: 12.5,
        fontWeight: FontWeight.w600,
        color: colors.mutedForeground,
      ),
    );
  }
}

class _InputAndOverlaySection extends StatelessWidget {
  const _InputAndOverlaySection({
    required this.busy,
    required this.showOverlay,
    required this.touchMode,
    required this.fastForwardMode,
    required this.onShowOverlayChanged,
    required this.onTouchModeChanged,
    required this.onFastForwardModeChanged,
  });

  final bool busy;
  final bool showOverlay;
  final String touchMode;
  final String fastForwardMode;
  final ValueChanged<bool> onShowOverlayChanged;
  final ValueChanged<String> onTouchModeChanged;
  final ValueChanged<String> onFastForwardModeChanged;

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    final colors = context.theme.colors;
    final typo = context.theme.typography;

    return Padding(
      padding: const EdgeInsets.all(16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          _SectionHeader(t.inputAndOverlay),
          const SizedBox(height: 12),
          GestureDetector(
            behavior: HitTestBehavior.opaque,
            onTap: busy ? null : () => onShowOverlayChanged(!showOverlay),
            child: Padding(
              padding: const EdgeInsets.symmetric(vertical: 4),
              child: Row(
                children: [
                  Icon(
                    FLucideIcons.panelTop,
                    size: 18,
                    color: colors.mutedForeground,
                  ),
                  const SizedBox(width: 10),
                  Expanded(
                    child: Text(
                      t.showOverlay,
                      style: typo.body.sm.copyWith(
                        fontSize: 14.5,
                        fontWeight: FontWeight.w500,
                        color: colors.foreground,
                      ),
                    ),
                  ),
                  const SizedBox(width: 10),
                  SizedBox(
                    height: 28,
                    child: FittedBox(
                      child: FSwitch(
                        value: showOverlay,
                        enabled: !busy,
                        onChange: onShowOverlayChanged,
                      ),
                    ),
                  ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 14),
          FSelect<String>(
            label: Text(t.touchMode),
            enabled: !busy,
            control: .lifted(
              value: touchMode,
              onChange: (value) {
                if (value != null) onTouchModeChanged(value);
              },
            ),
            items: {t.touchDirect: 'direct', t.touchTrackpad: 'trackpad'},
          ),
          const SizedBox(height: 12),
          FSelect<String>(
            label: Text(t.fastForwardMode),
            enabled: !busy,
            control: .lifted(
              value: fastForwardMode,
              onChange: (value) {
                if (value != null) onFastForwardModeChanged(value);
              },
            ),
            items: {t.ffHold: 'hold', t.ffToggle: 'toggle'},
          ),
        ],
      ),
    );
  }
}

class _DisplayAndCompatSection extends StatelessWidget {
  const _DisplayAndCompatSection({
    required this.busy,
    required this.scaling,
    required this.frameRateCap,
    required this.graphicsOverride,
    required this.textLocale,
    required this.fexTso,
    required this.onScalingChanged,
    required this.onFrameRateCapChanged,
    required this.onGraphicsOverrideChanged,
    required this.onTextLocaleChanged,
    required this.onFexTsoChanged,
  });

  final bool busy;
  final String scaling;
  final String frameRateCap;
  final String graphicsOverride;
  final String textLocale;
  final String fexTso;
  final ValueChanged<String> onScalingChanged;
  final ValueChanged<String> onFrameRateCapChanged;
  final ValueChanged<String> onGraphicsOverrideChanged;
  final ValueChanged<String> onTextLocaleChanged;
  final ValueChanged<String> onFexTsoChanged;

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    return Padding(
      padding: const EdgeInsets.all(16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          _SectionHeader(t.displayAndCompat),
          const SizedBox(height: 12),
          FSelect<String>(
            label: Text(t.scalingMode),
            enabled: !busy,
            control: .lifted(
              value: scaling,
              onChange: (value) {
                if (value != null) onScalingChanged(value);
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
                if (value != null) onFrameRateCapChanged(value);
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
                if (value != null) onGraphicsOverrideChanged(value);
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
                if (value != null) onTextLocaleChanged(value);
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
                if (value != null) onFexTsoChanged(value);
              },
            ),
            items: {t.auto: 'auto', t.fexTsoOn: 'on', t.fexTsoOff: 'off'},
          ),
        ],
      ),
    );
  }
}

class _PrefixMaintenanceSection extends StatelessWidget {
  const _PrefixMaintenanceSection({
    required this.busy,
    required this.redetecting,
    required this.resetting,
    required this.dividerColor,
    required this.onRedetect,
    required this.onResetPrefix,
  });

  final bool busy;
  final bool redetecting;
  final bool resetting;
  final Color dividerColor;
  final VoidCallback onRedetect;
  final VoidCallback onResetPrefix;

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    final colors = context.theme.colors;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 14, 16, 4),
          child: _SectionHeader(t.prefixMaintenance),
        ),
        _MaintenanceRow(
          icon: FLucideIcons.refreshCw,
          iconColor: colors.mutedForeground,
          title: t.redetectGame,
          loading: redetecting,
          onTap: busy ? null : onRedetect,
        ),
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 16),
          child: Container(height: 0.75, color: dividerColor),
        ),
        _MaintenanceRow(
          icon: FLucideIcons.rotateCcw,
          iconColor: colors.destructive,
          title: t.resetPrefix,
          titleColor: colors.destructive,
          loading: resetting,
          onTap: busy ? null : onResetPrefix,
        ),
      ],
    );
  }
}

class _MaintenanceRow extends StatelessWidget {
  const _MaintenanceRow({
    required this.icon,
    required this.iconColor,
    required this.title,
    required this.loading,
    required this.onTap,
    this.titleColor,
  });

  final IconData icon;
  final Color iconColor;
  final String title;
  final Color? titleColor;
  final bool loading;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final typo = context.theme.typography;
    return Semantics(
      button: true,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 14),
          child: Row(
            children: [
              Icon(icon, size: 17, color: iconColor),
              const SizedBox(width: 10),
              Expanded(
                child: Text(
                  title,
                  style: typo.body.sm.copyWith(
                    fontSize: 14.5,
                    fontWeight: FontWeight.w500,
                    color: titleColor ?? colors.foreground,
                  ),
                ),
              ),
              if (loading)
                const SizedBox(
                  width: 16,
                  height: 16,
                  child: FCircularProgress(),
                )
              else
                Icon(
                  FLucideIcons.chevronRight,
                  size: 16,
                  color: colors.mutedForeground,
                ),
            ],
          ),
        ),
      ),
    );
  }
}
