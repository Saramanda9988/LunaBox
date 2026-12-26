import 'dart:async';
import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';

import '../../../components/ui/ui.dart';
import '../../../db/db.dart';
import '../../../l10n/l10n.dart';
import '../../../stores/stores.dart';
import '../../library/library.dart';
import '../domain/launch_options.dart';
import 'advanced_launch_settings_sheet.dart';

const _autoValue = '__auto__';
const _customValue = '__custom__';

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
  bool _suppressTextSync = false;

  bool loading = true;
  bool saving = false;
  bool resetting = false;
  bool redetecting = false;

  // Detected executable metadata from GameFacts (for quick selection).
  String? detectedPrimaryExecutable;
  List<String> detectedExecutables = const [];
  bool customExecutableSelected = false;

  // Preserved compatibility options not shown directly on the main page.
  late bool showOverlay;
  String? remoteServerUrl;
  String? remoteGameId;
  late String fastForwardMode;

  // Primary display & interaction options.
  late String touchMode;
  late String upscaler;
  late String scaling;
  late String frameRateCap;
  late String windowMode;
  late String orientation;

  // Runtime & fonts.
  late String textLocale;
  late String audioDriver;
  late String fontSmoothing;
  final _executableCtrl = TextEditingController();
  final _scrollController = ScrollController();

  // Advanced settings edited in modal bottom sheet.
  late AdvancedLaunchValues advanced;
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
        detectedPrimaryExecutable = null;
        detectedExecutables = const [];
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
    _executableCtrl.dispose();
    _scrollController.dispose();
    super.dispose();
  }

  void _setBusyState(VoidCallback update) {
    final before = _busy;
    setState(update);
    if (before != _busy) {
      widget.onBusyChanged?.call(_busy);
    }
  }

  void _parseDetectedExecutables(String? factsJson) {
    detectedPrimaryExecutable = null;
    detectedExecutables = const [];
    if (factsJson == null || factsJson.trim().isEmpty) return;
    try {
      final decoded = jsonDecode(factsJson);
      if (decoded is! Map<String, Object?>) return;
      final primary = GameLaunchOptions.normalizeOptionalString(
        decoded['primary_executable'],
      );
      final candidates = <String>[];
      void addUnique(String? value) {
        final clean = GameLaunchOptions.normalizeOptionalString(value);
        if (clean != null && !candidates.contains(clean)) {
          candidates.add(clean);
        }
      }

      addUnique(primary);
      final rawList = decoded['executables'];
      if (rawList is List) {
        for (final entry in rawList) {
          if (entry is Map) {
            addUnique(entry['rel_path']?.toString());
          } else if (entry is String) {
            addUnique(entry);
          }
        }
      }
      detectedPrimaryExecutable = primary;
      detectedExecutables = candidates;
    } on FormatException {
      // Ignore malformed cached facts.
    }
  }

  void _syncExecutableSelectionFlag() {
    final currentExec = GameLaunchOptions.normalizeOptionalString(
      _executableCtrl.text,
    );
    customExecutableSelected =
        currentExec != null && !detectedExecutables.contains(currentExec);
  }

  void _applyOptions(GameLaunchOptions options) {
    _suppressTextSync = true;
    try {
      showOverlay = options.showOverlay;
      remoteServerUrl = options.remoteServerUrl;
      remoteGameId = options.remoteGameId;
      fastForwardMode = options.fastForwardMode;
      touchMode = options.touchMode;
      upscaler = options.upscaler;
      scaling = options.scaling;
      frameRateCap = options.frameRateCap?.toString() ?? _autoValue;
      windowMode = options.windowMode;
      orientation = options.orientation;
      textLocale = options.textLocale ?? _autoValue;
      audioDriver = options.audioDriver;
      fontSmoothing = options.fontSmoothing;
      advanced = AdvancedLaunchValues.fromOptions(options);
      extra = options.extra;

      _executableCtrl.text = options.executable ?? '';
      _syncExecutableSelectionFlag();
    } finally {
      _suppressTextSync = false;
    }
  }

  void _scheduleAutoSave() {
    if (!widget.autoSave) return;
    _dirty = true;
    _debounceTimer?.cancel();
    _debounceTimer = Timer(widget.debounceDuration, _flushAutoSave);
  }

  void _updateOption(VoidCallback mutate) {
    setState(mutate);
    _scheduleAutoSave();
  }

  void _onExecutableTextChanged() {
    if (_suppressTextSync) return;
    setState(() {});
    _scheduleAutoSave();
  }

  Future<void> _openAdvancedSettings() async {
    if (_busy) return;
    final updated = await showAdvancedLaunchSettingsSheet(
      context,
      initial: advanced,
    );
    if (updated == null || !mounted) return;
    _updateOption(() => advanced = updated);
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
        _parseDetectedExecutables(profile.factsJson);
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
    remoteServerUrl: remoteServerUrl,
    remoteGameId: remoteGameId,
    touchMode: touchMode,
    fastForwardMode: fastForwardMode,
    upscaler: upscaler,
    scaling: scaling,
    frameRateCap: frameRateCap == _autoValue
        ? null
        : int.tryParse(frameRateCap),
    graphicsOverride: advanced.graphicsOverride,
    windowMode: windowMode,
    orientation: orientation,
    virtualDesktop: advanced.virtualDesktop,
    gameResolution: advanced.gameResolution,
    executable: GameLaunchOptions.normalizeOptionalString(_executableCtrl.text),
    workingDir: advanced.workingDir,
    textLocale: textLocale == _autoValue ? null : textLocale,
    windowsVersion: advanced.windowsVersion == 'auto'
        ? null
        : advanced.windowsVersion,
    audioDriver: audioDriver,
    extraArgs: advanced.extraArgs,
    dllOverrides: advanced.dllOverrides,
    prefixId: advanced.prefixId,
    discImages: advanced.discImages,
    fontSmoothing: fontSmoothing,
    fontMap: advanced.fontMap,
    turnip: advanced.turnip,
    turnipDebug: advanced.turnipDebug,
    fexTso: advanced.fexTso,
    fexX87ReducedPrecision: advanced.fexX87ReducedPrecision,
    dxvkConfOverrides: advanced.dxvkConfOverrides,
    wineDebug: advanced.wineDebug,
    envOverrides: advanced.envOverrides,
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
        setState(() {
          _parseDetectedExecutables(detected.rawJson);
          _syncExecutableSelectionFlag();
        });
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
      final effectivePrefixId =
          GameLaunchOptions.normalizeOptionalString(advanced.prefixId) ??
          widget.game.id;
      await ref.read(runtimeProvider).resetPrefix(effectivePrefixId);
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
    final advancedCount = _currentOptions().advancedSettingsCount;

    final unifiedSections = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _DisplayAndControlSection(
          busy: busy,
          touchMode: touchMode,
          upscaler: upscaler,
          scaling: scaling,
          frameRateCap: frameRateCap,
          windowMode: windowMode,
          orientation: orientation,
          onTouchModeChanged: (v) => _updateOption(() => touchMode = v),
          onUpscalerChanged: (v) => _updateOption(() => upscaler = v),
          onScalingChanged: (v) => _updateOption(() => scaling = v),
          onFrameRateCapChanged: (v) => _updateOption(() => frameRateCap = v),
          onWindowModeChanged: (v) => _updateOption(() => windowMode = v),
          onOrientationChanged: (v) => _updateOption(() => orientation = v),
        ),
        Container(height: 0.75, color: divider),
        _RuntimeAndFontsSection(
          busy: busy,
          textLocale: textLocale,
          audioDriver: audioDriver,
          fontSmoothing: fontSmoothing,
          detectedPrimaryExecutable: detectedPrimaryExecutable,
          detectedExecutables: detectedExecutables,
          customExecutableSelected: customExecutableSelected,
          executableController: _executableCtrl,
          onTextLocaleChanged: (v) => _updateOption(() => textLocale = v),
          onAudioDriverChanged: (v) => _updateOption(() => audioDriver = v),
          onFontSmoothingChanged: (v) => _updateOption(() => fontSmoothing = v),
          onExecutablePresetChanged: (value) {
            _updateOption(() {
              _suppressTextSync = true;
              try {
                if (value == _autoValue) {
                  customExecutableSelected = false;
                  _executableCtrl.text = '';
                } else if (value == _customValue) {
                  customExecutableSelected = true;
                } else {
                  customExecutableSelected = false;
                  _executableCtrl.text = value;
                }
              } finally {
                _suppressTextSync = false;
              }
            });
          },
          onExecutableTextChanged: _onExecutableTextChanged,
        ),
        Container(height: 0.75, color: divider),
        _ActionRow(
          icon: FLucideIcons.slidersHorizontal,
          iconColor: colors.mutedForeground,
          title: t.advancedSettings,
          badge: advancedCount > 0
              ? t.advancedOverridesCount(advancedCount)
              : null,
          loading: false,
          onTap: busy ? null : _openAdvancedSettings,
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
          : () => _updateOption(
              () => _applyOptions(
                GameLaunchOptions(
                  remoteServerUrl: remoteServerUrl,
                  remoteGameId: remoteGameId,
                ),
              ),
            ),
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
                  : KeyboardScrollReveal(
                      controller: _scrollController,
                      child: ListView(
                        controller: _scrollController,
                        padding: EdgeInsets.zero,
                        keyboardDismissBehavior:
                            ScrollViewKeyboardDismissBehavior.onDrag,
                        children: [
                          unifiedSections,
                          const KeyboardBottomSpacer(),
                        ],
                      ),
                    ),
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

class _DisplayAndControlSection extends StatelessWidget {
  const _DisplayAndControlSection({
    required this.busy,
    required this.touchMode,
    required this.upscaler,
    required this.scaling,
    required this.frameRateCap,
    required this.windowMode,
    required this.orientation,
    required this.onTouchModeChanged,
    required this.onUpscalerChanged,
    required this.onScalingChanged,
    required this.onFrameRateCapChanged,
    required this.onWindowModeChanged,
    required this.onOrientationChanged,
  });

  final bool busy;
  final String touchMode;
  final String upscaler;
  final String scaling;
  final String frameRateCap;
  final String windowMode;
  final String orientation;
  final ValueChanged<String> onTouchModeChanged;
  final ValueChanged<String> onUpscalerChanged;
  final ValueChanged<String> onScalingChanged;
  final ValueChanged<String> onFrameRateCapChanged;
  final ValueChanged<String> onWindowModeChanged;
  final ValueChanged<String> onOrientationChanged;

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    final fpsItems = <String, String>{
      '${t.auto} (60 FPS)': _autoValue,
      '30 FPS': '30',
      '45 FPS': '45',
      '60 FPS': '60',
      '90 FPS': '90',
      '120 FPS': '120',
      t.fpsUnlimited: '0',
    };
    if (!fpsItems.containsValue(frameRateCap)) {
      fpsItems['$frameRateCap FPS'] = frameRateCap;
    }

    return Padding(
      padding: const EdgeInsets.all(16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          _SectionHeader(t.displayAndCompat),
          const SizedBox(height: 12),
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
            label: Text(t.upscaler),
            enabled: !busy,
            control: .lifted(
              value: upscaler,
              onChange: (value) {
                if (value != null) onUpscalerChanged(value);
              },
            ),
            items: {
              t.upscalerOff: 'off',
              t.upscalerFsr1: 'fsr1',
              t.upscalerAnime4kFast: 'anime4k_fast',
            },
          ),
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
              t.scaleFill: 'fill',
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
            items: fpsItems,
          ),
          const SizedBox(height: 12),
          FSelect<String>(
            label: Text(t.windowMode),
            enabled: !busy,
            control: .lifted(
              value: windowMode,
              onChange: (value) {
                if (value != null) onWindowModeChanged(value);
              },
            ),
            items: {
              t.auto: 'auto',
              t.windowFullscreen: 'fullscreen',
              t.windowWindowed: 'windowed',
            },
          ),
          const SizedBox(height: 12),
          FSelect<String>(
            label: Text(t.orientation),
            enabled: !busy,
            control: .lifted(
              value: orientation,
              onChange: (value) {
                if (value != null) onOrientationChanged(value);
              },
            ),
            items: {
              t.auto: 'auto',
              t.orientationLandscape: 'landscape',
              t.orientationPortrait: 'portrait',
            },
          ),
        ],
      ),
    );
  }
}

class _RuntimeAndFontsSection extends StatelessWidget {
  const _RuntimeAndFontsSection({
    required this.busy,
    required this.textLocale,
    required this.audioDriver,
    required this.fontSmoothing,
    required this.detectedPrimaryExecutable,
    required this.detectedExecutables,
    required this.customExecutableSelected,
    required this.executableController,
    required this.onTextLocaleChanged,
    required this.onAudioDriverChanged,
    required this.onFontSmoothingChanged,
    required this.onExecutablePresetChanged,
    required this.onExecutableTextChanged,
  });

  final bool busy;
  final String textLocale;
  final String audioDriver;
  final String fontSmoothing;
  final String? detectedPrimaryExecutable;
  final List<String> detectedExecutables;
  final bool customExecutableSelected;
  final TextEditingController executableController;
  final ValueChanged<String> onTextLocaleChanged;
  final ValueChanged<String> onAudioDriverChanged;
  final ValueChanged<String> onFontSmoothingChanged;
  final ValueChanged<String> onExecutablePresetChanged;
  final VoidCallback onExecutableTextChanged;

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    final currentExec = GameLaunchOptions.normalizeOptionalString(
      executableController.text,
    );
    final hasCandidates = detectedExecutables.isNotEmpty;
    final selectedExecValue = customExecutableSelected
        ? _customValue
        : (currentExec != null && detectedExecutables.contains(currentExec))
        ? currentExec
        : _autoValue;

    final autoExecLabel = detectedPrimaryExecutable != null
        ? '${t.auto} ($detectedPrimaryExecutable)'
        : t.auto;

    return Padding(
      padding: const EdgeInsets.all(16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          _SectionHeader(t.runtimeAndFonts),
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
            label: Text(t.audioDriver),
            enabled: !busy,
            control: .lifted(
              value: audioDriver,
              onChange: (value) {
                if (value != null) onAudioDriverChanged(value);
              },
            ),
            items: {
              t.auto: 'auto',
              t.audioAaudio: 'aaudio',
              t.audioDisabled: 'disabled',
            },
          ),
          const SizedBox(height: 12),
          FSelect<String>(
            label: Text(t.fontSmoothing),
            enabled: !busy,
            control: .lifted(
              value: fontSmoothing,
              onChange: (value) {
                if (value != null) onFontSmoothingChanged(value);
              },
            ),
            items: {
              t.fontSmoothingGame: 'game',
              t.fontSmoothingOn: 'on',
              t.fontSmoothingOff: 'off',
            },
          ),
          const SizedBox(height: 12),
          if (hasCandidates) ...[
            FSelect<String>(
              label: Text(t.executableOverride),
              enabled: !busy,
              control: .lifted(
                value: selectedExecValue,
                onChange: (value) {
                  if (value != null) onExecutablePresetChanged(value);
                },
              ),
              items: {
                autoExecLabel: _autoValue,
                for (final candidate in detectedExecutables)
                  candidate: candidate,
                t.customValue: _customValue,
              },
            ),
            if (customExecutableSelected) ...[
              const SizedBox(height: 8),
              FTextField(
                hint: t.executableHint,
                enabled: !busy,
                control: .managed(
                  controller: executableController,
                  onChange: (_) => onExecutableTextChanged(),
                ),
              ),
            ],
          ] else
            FTextField(
              label: Text(t.executableOverride),
              hint: t.executableHint,
              enabled: !busy,
              control: .managed(
                controller: executableController,
                onChange: (_) => onExecutableTextChanged(),
              ),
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
        _ActionRow(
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
        _ActionRow(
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

class _ActionRow extends StatelessWidget {
  const _ActionRow({
    required this.icon,
    required this.iconColor,
    required this.title,
    required this.loading,
    required this.onTap,
    this.titleColor,
    this.badge,
  });

  final IconData icon;
  final Color iconColor;
  final String title;
  final Color? titleColor;
  final String? badge;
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
              if (badge != null) ...[
                Text(
                  badge!,
                  style: typo.body.xs.copyWith(
                    fontSize: 12,
                    color: colors.primary,
                  ),
                ),
                const SizedBox(width: 6),
              ],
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
