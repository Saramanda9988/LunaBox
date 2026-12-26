import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

import '../../../components/ui/ui.dart';
import '../../../l10n/l10n.dart';
import '../domain/launch_options.dart';

class AdvancedLaunchValues {
  const AdvancedLaunchValues({
    this.graphicsOverride = 'auto',
    this.windowsVersion = 'auto',
    this.turnip = 'auto',
    this.fexTso = 'auto',
    this.fexX87ReducedPrecision = 'auto',
    this.virtualDesktop,
    this.gameResolution,
    this.workingDir,
    this.prefixId,
    this.turnipDebug,
    this.wineDebug,
    this.extraArgs = const [],
    this.discImages = const [],
    this.dllOverrides = const {},
    this.fontMap = const {},
    this.dxvkConfOverrides = const {},
    this.envOverrides = const {},
  });

  factory AdvancedLaunchValues.fromOptions(GameLaunchOptions options) =>
      AdvancedLaunchValues(
        graphicsOverride: options.graphicsOverride,
        windowsVersion: options.windowsVersion ?? 'auto',
        turnip: options.turnip,
        fexTso: options.fexTso,
        fexX87ReducedPrecision: options.fexX87ReducedPrecision,
        virtualDesktop: options.virtualDesktop,
        gameResolution: options.gameResolution,
        workingDir: options.workingDir,
        prefixId: options.prefixId,
        turnipDebug: options.turnipDebug,
        wineDebug: options.wineDebug,
        extraArgs: options.extraArgs,
        discImages: options.discImages,
        dllOverrides: options.dllOverrides,
        fontMap: options.fontMap,
        dxvkConfOverrides: options.dxvkConfOverrides,
        envOverrides: options.envOverrides,
      );

  final String graphicsOverride;
  final String windowsVersion;
  final String turnip;
  final String fexTso;
  final String fexX87ReducedPrecision;
  final LaunchResolution? virtualDesktop;
  final LaunchResolution? gameResolution;
  final String? workingDir;
  final String? prefixId;
  final String? turnipDebug;
  final String? wineDebug;
  final List<String> extraArgs;
  final List<String> discImages;
  final Map<String, String> dllOverrides;
  final Map<String, String> fontMap;
  final Map<String, String> dxvkConfOverrides;
  final Map<String, String> envOverrides;
}

Future<AdvancedLaunchValues?> showAdvancedLaunchSettingsSheet(
  BuildContext context, {
  required AdvancedLaunchValues initial,
}) => showAppSheet<AdvancedLaunchValues>(
  context: context,
  maxHeightRatio: 0.88,
  builder: (_) => _AdvancedLaunchSettingsSheet(initial: initial),
);

class _AdvancedLaunchSettingsSheet extends StatefulWidget {
  const _AdvancedLaunchSettingsSheet({required this.initial});

  final AdvancedLaunchValues initial;

  @override
  State<_AdvancedLaunchSettingsSheet> createState() =>
      _AdvancedLaunchSettingsSheetState();
}

class _AdvancedLaunchSettingsSheetState
    extends State<_AdvancedLaunchSettingsSheet> {
  final _scrollController = ScrollController();

  late String graphicsOverride;
  late String windowsVersion;
  late String turnip;
  late String fexTso;
  late String fexX87ReducedPrecision;

  final _virtualDesktopCtrl = TextEditingController();
  final _gameResolutionCtrl = TextEditingController();
  final _workingDirCtrl = TextEditingController();
  final _prefixIdCtrl = TextEditingController();
  final _turnipDebugCtrl = TextEditingController();
  final _wineDebugCtrl = TextEditingController();
  final _extraArgsCtrl = TextEditingController();
  final _discImagesCtrl = TextEditingController();
  final _dllOverridesCtrl = TextEditingController();
  final _fontMapCtrl = TextEditingController();
  final _dxvkConfCtrl = TextEditingController();
  final _envOverridesCtrl = TextEditingController();

  @override
  void initState() {
    super.initState();
    _apply(widget.initial);
  }

  @override
  void dispose() {
    _scrollController.dispose();
    _virtualDesktopCtrl.dispose();
    _gameResolutionCtrl.dispose();
    _workingDirCtrl.dispose();
    _prefixIdCtrl.dispose();
    _turnipDebugCtrl.dispose();
    _wineDebugCtrl.dispose();
    _extraArgsCtrl.dispose();
    _discImagesCtrl.dispose();
    _dllOverridesCtrl.dispose();
    _fontMapCtrl.dispose();
    _dxvkConfCtrl.dispose();
    _envOverridesCtrl.dispose();
    super.dispose();
  }

  void _apply(AdvancedLaunchValues values) {
    graphicsOverride = values.graphicsOverride;
    windowsVersion = values.windowsVersion;
    turnip = values.turnip;
    fexTso = values.fexTso;
    fexX87ReducedPrecision = values.fexX87ReducedPrecision;
    _virtualDesktopCtrl.text = values.virtualDesktop?.format() ?? '';
    _gameResolutionCtrl.text = values.gameResolution?.format() ?? '';
    _workingDirCtrl.text = values.workingDir ?? '';
    _prefixIdCtrl.text = values.prefixId ?? '';
    _turnipDebugCtrl.text = values.turnipDebug ?? '';
    _wineDebugCtrl.text = values.wineDebug ?? '';
    _extraArgsCtrl.text = GameLaunchOptions.formatMultilineList(
      values.extraArgs,
    );
    _discImagesCtrl.text = GameLaunchOptions.formatMultilineList(
      values.discImages,
    );
    _dllOverridesCtrl.text = GameLaunchOptions.formatKeyValueLines(
      values.dllOverrides,
    );
    _fontMapCtrl.text = GameLaunchOptions.formatKeyValueLines(values.fontMap);
    _dxvkConfCtrl.text = GameLaunchOptions.formatKeyValueLines(
      values.dxvkConfOverrides,
    );
    _envOverridesCtrl.text = GameLaunchOptions.formatKeyValueLines(
      values.envOverrides,
    );
  }

  AdvancedLaunchValues _currentValues() => AdvancedLaunchValues(
    graphicsOverride: graphicsOverride,
    windowsVersion: windowsVersion,
    turnip: turnip,
    fexTso: fexTso,
    fexX87ReducedPrecision: fexX87ReducedPrecision,
    virtualDesktop: LaunchResolution.tryParse(_virtualDesktopCtrl.text),
    gameResolution: LaunchResolution.tryParse(_gameResolutionCtrl.text),
    workingDir: GameLaunchOptions.normalizeOptionalString(_workingDirCtrl.text),
    prefixId: GameLaunchOptions.normalizeOptionalString(_prefixIdCtrl.text),
    turnipDebug: GameLaunchOptions.normalizeOptionalString(
      _turnipDebugCtrl.text,
    ),
    wineDebug: GameLaunchOptions.normalizeOptionalString(_wineDebugCtrl.text),
    extraArgs: GameLaunchOptions.parseMultilineList(_extraArgsCtrl.text),
    discImages: GameLaunchOptions.parseMultilineList(_discImagesCtrl.text),
    dllOverrides: GameLaunchOptions.parseKeyValueLines(_dllOverridesCtrl.text),
    fontMap: GameLaunchOptions.parseKeyValueLines(_fontMapCtrl.text),
    dxvkConfOverrides: GameLaunchOptions.parseKeyValueLines(_dxvkConfCtrl.text),
    envOverrides: GameLaunchOptions.parseKeyValueLines(_envOverridesCtrl.text),
  );

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    final colors = context.theme.colors;
    final dark = colors.brightness == Brightness.dark;
    final divider = dark ? const Color(0x1affffff) : const Color(0xffe4e4e7);

    // Build flat lazy list entries so offscreen FTextField controls are not
    // eagerly laid out or repainted, and keep SheetContainer fixed-size during
    // IME animations so zero full-sheet rebuilds or RepaintBoundary resizes
    // occur when opening/closing the onscreen keyboard.
    final items = <Widget>[
      Padding(
        padding: const EdgeInsets.fromLTRB(16, 16, 16, 12),
        child: _SheetSectionHeader(t.graphicsAndDriver),
      ),
      Padding(
        padding: const EdgeInsets.fromLTRB(16, 0, 16, 12),
        child: FSelect<String>(
          label: Text(t.graphicsPath),
          control: .lifted(
            value: graphicsOverride,
            onChange: (value) {
              if (value != null) {
                setState(() => graphicsOverride = value);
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
      ),
      Padding(
        padding: const EdgeInsets.fromLTRB(16, 0, 16, 12),
        child: FSelect<String>(
          label: Text(t.windowsVersion),
          control: .lifted(
            value: windowsVersion,
            onChange: (value) {
              if (value != null) {
                setState(() => windowsVersion = value);
              }
            },
          ),
          items: {
            t.auto: 'auto',
            'Windows 10': 'win10',
            'Windows 8.1': 'win81',
            'Windows 7': 'win7',
            'Windows XP': 'winxp',
            'Windows 98': 'win98',
          },
        ),
      ),
      Padding(
        padding: const EdgeInsets.fromLTRB(16, 0, 16, 12),
        child: FSelect<String>(
          label: Text(t.turnipDriver),
          control: .lifted(
            value: turnip,
            onChange: (value) {
              if (value != null) {
                setState(() => turnip = value);
              }
            },
          ),
          items: {t.auto: 'auto', t.triStateOn: 'on', t.triStateOff: 'off'},
        ),
      ),
      Padding(
        padding: const EdgeInsets.fromLTRB(16, 0, 16, 12),
        child: FSelect<String>(
          label: Text(t.fexTso),
          control: .lifted(
            value: fexTso,
            onChange: (value) {
              if (value != null) {
                setState(() => fexTso = value);
              }
            },
          ),
          items: {t.auto: 'auto', t.fexTsoOn: 'on', t.fexTsoOff: 'off'},
        ),
      ),
      Padding(
        padding: const EdgeInsets.fromLTRB(16, 0, 16, 16),
        child: FSelect<String>(
          label: Text(t.fexX87ReducedPrecision),
          control: .lifted(
            value: fexX87ReducedPrecision,
            onChange: (value) {
              if (value != null) {
                setState(() => fexX87ReducedPrecision = value);
              }
            },
          ),
          items: {t.auto: 'auto', t.triStateOn: 'on', t.triStateOff: 'off'},
        ),
      ),
      Container(height: 0.75, color: divider),
      Padding(
        padding: const EdgeInsets.fromLTRB(16, 16, 16, 12),
        child: _SheetSectionHeader(t.resolutionAndPaths),
      ),
      _AdvancedTextField(
        label: t.virtualDesktop,
        hint: t.resolutionHint,
        controller: _virtualDesktopCtrl,
      ),
      _AdvancedTextField(
        label: t.gameResolution,
        hint: t.resolutionHint,
        controller: _gameResolutionCtrl,
      ),
      _AdvancedTextField(
        label: t.workingDir,
        hint: t.workingDirHint,
        controller: _workingDirCtrl,
      ),
      _AdvancedTextField(
        label: t.prefixId,
        hint: t.prefixIdHint,
        controller: _prefixIdCtrl,
        bottomPadding: 16,
      ),
      Container(height: 0.75, color: divider),
      Padding(
        padding: const EdgeInsets.fromLTRB(16, 16, 16, 12),
        child: _SheetSectionHeader(t.advancedOverrides),
      ),
      _AdvancedTextField(
        label: t.turnipDebug,
        hint: t.turnipDebugHint,
        controller: _turnipDebugCtrl,
      ),
      _AdvancedTextField(
        label: t.wineDebug,
        hint: t.wineDebugHint,
        controller: _wineDebugCtrl,
      ),
      _AdvancedTextField(
        label: t.extraArgs,
        hint: t.extraArgsHint,
        controller: _extraArgsCtrl,
        multiline: true,
      ),
      _AdvancedTextField(
        label: t.discImages,
        hint: t.discImagesHint,
        controller: _discImagesCtrl,
        multiline: true,
      ),
      _AdvancedTextField(
        label: t.dllOverrides,
        hint: t.dllOverridesHint,
        controller: _dllOverridesCtrl,
        multiline: true,
      ),
      _AdvancedTextField(
        label: t.fontMap,
        hint: t.fontMapHint,
        controller: _fontMapCtrl,
        multiline: true,
      ),
      _AdvancedTextField(
        label: t.dxvkConfOverrides,
        hint: t.dxvkConfHint,
        controller: _dxvkConfCtrl,
        multiline: true,
      ),
      _AdvancedTextField(
        label: t.envOverrides,
        hint: t.envOverridesHint,
        controller: _envOverridesCtrl,
        multiline: true,
        bottomPadding: 16,
      ),
      const KeyboardBottomSpacer(),
    ];

    return SheetContainer(
      title: t.advancedSettings,
      trailing: FButton.icon(
        variant: .ghost,
        size: .xs,
        onPress: () => Navigator.pop(context),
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
                child: KeyboardScrollReveal(
                  controller: _scrollController,
                  child: ListView.builder(
                    controller: _scrollController,
                    padding: EdgeInsets.zero,
                    keyboardDismissBehavior:
                        ScrollViewKeyboardDismissBehavior.onDrag,
                    itemCount: items.length,
                    itemBuilder: (_, index) => items[index],
                  ),
                ),
              ),
            ),
            const SizedBox(height: 10),
            Row(
              children: [
                Expanded(
                  child: FButton(
                    variant: .outline,
                    onPress: () =>
                        setState(() => _apply(const AdvancedLaunchValues())),
                    child: Text(t.restoreDefaults),
                  ),
                ),
                const SizedBox(width: 10),
                Expanded(
                  child: FButton(
                    onPress: () => Navigator.pop(context, _currentValues()),
                    child: Text(t.done),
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

class _SheetSectionHeader extends StatelessWidget {
  const _SheetSectionHeader(this.title);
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

class _AdvancedTextField extends StatelessWidget {
  const _AdvancedTextField({
    required this.label,
    required this.hint,
    required this.controller,
    this.multiline = false,
    this.bottomPadding = 12,
  });

  final String label;
  final String hint;
  final TextEditingController controller;
  final bool multiline;
  final double bottomPadding;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: EdgeInsets.fromLTRB(16, 0, 16, bottomPadding),
      child: FTextField(
        label: Text(label),
        hint: hint,
        minLines: multiline ? 2 : 1,
        maxLines: multiline ? 4 : 1,
        textInputAction: multiline ? .newline : .done,
        keyboardType: multiline ? TextInputType.multiline : TextInputType.text,
        control: .managed(controller: controller),
      ),
    );
  }
}
