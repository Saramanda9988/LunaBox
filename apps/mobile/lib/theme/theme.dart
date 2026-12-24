// ignore: deprecated_member_use
import 'package:flutter/material.dart'
    show
        ColorScheme,
        NoSplash,
        PageTransitionsBuilder,
        PageTransitionsTheme,
        ThemeData;
import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

// ignore: deprecated_member_use
export 'package:flutter/material.dart' show ThemeMode;

/// Lightweight horizontal slide transition without whole-screen shrinking
/// (replaces Android's PredictiveBackPageTransitionsBuilder zoom-card effect).
class _SlidePageTransitionsBuilder extends PageTransitionsBuilder {
  const _SlidePageTransitionsBuilder();

  static const _enterCurve = Cubic(0.16, 1.0, 0.3, 1.0);
  static final _primaryTween = Tween<Offset>(
    begin: const Offset(1.0, 0.0),
    end: Offset.zero,
  );
  static final _secondaryTween = Tween<Offset>(
    begin: Offset.zero,
    end: const Offset(-0.16, 0.0),
  );

  @override
  Widget buildTransitions<T>(
    PageRoute<T> route,
    BuildContext context,
    Animation<double> animation,
    Animation<double> secondaryAnimation,
    Widget child,
  ) {
    if (MediaQuery.disableAnimationsOf(context)) {
      return child;
    }
    final primary = CurvedAnimation(
      parent: animation,
      curve: _enterCurve,
      reverseCurve: Curves.easeInCubic,
    );
    final secondary = CurvedAnimation(
      parent: secondaryAnimation,
      curve: _enterCurve,
      reverseCurve: Curves.easeInCubic,
    );
    return SlideTransition(
      position: _secondaryTween.animate(secondary),
      child: SlideTransition(
        position: _primaryTween.animate(primary),
        child: child,
      ),
    );
  }
}

const _pageTransitionsTheme = PageTransitionsTheme(
  builders: {
    TargetPlatform.android: _SlidePageTransitionsBuilder(),
    TargetPlatform.iOS: _SlidePageTransitionsBuilder(),
    TargetPlatform.macOS: _SlidePageTransitionsBuilder(),
    TargetPlatform.linux: _SlidePageTransitionsBuilder(),
    TargetPlatform.windows: _SlidePageTransitionsBuilder(),
    TargetPlatform.fuchsia: _SlidePageTransitionsBuilder(),
  },
);

const _brandLight = 0xff007ca3;
const _brandDark = 0xff2cb3d9;
const _brandOnDark = 0xff011f2b;
const _baseRadius = 16;

const feedbackDuration = Duration(milliseconds: 150);
const transitionDuration = Duration(milliseconds: 200);

Duration motionDuration(
  BuildContext context, [
  Duration duration = transitionDuration,
]) => MediaQuery.disableAnimationsOf(context) ? Duration.zero : duration;

FThemeData _buildLunaTheme(
  Brightness brightness, {
  bool reducedMotion = false,
}) {
  final dark = brightness == Brightness.dark;
  final neutral = dark ? FColors.neutralDark : FColors.neutralLight;
  final muted = Color(dark ? 0xff191919 : 0xfff4f4f5);
  final colors = neutral.copyWith(
    background: Color(dark ? 0xff0a0a0a : 0xffffffff),
    foreground: Color(dark ? 0xfffafafa : 0xff0a0a0a),
    card: Color(dark ? 0xff141414 : 0xffffffff),
    muted: muted,
    mutedForeground: Color(dark ? 0xffa1a1a1 : 0xff737373),
    secondary: muted,
    secondaryForeground: Color(dark ? 0xfffafafa : 0xff171717),
    border: Color(dark ? 0x1affffff : 0xffe5e5e5),
    primary: Color(dark ? _brandDark : _brandLight),
    primaryForeground: Color(dark ? _brandOnDark : 0xfffcfcfc),
  );
  final typography = FTypography.inherit(colors: colors, touch: true);
  final panel = BorderRadius.circular(_baseRadius * 1.5);
  final radii = FBorderRadius(
    xs2: BorderRadius.circular(_baseRadius * .25),
    xs: BorderRadius.circular(_baseRadius * .375),
    sm: BorderRadius.circular(_baseRadius * .5),
    md: BorderRadius.circular(_baseRadius * .75),
    lg: panel,
    xl: panel,
    xl2: panel,
  );
  final style = FStyle.inherit(
    colors: colors,
    typography: typography,
    touch: true,
  ).copyWith(borderRadius: radii);
  final rounded = style.copyWith(
    borderRadius: radii.copyWith(sm: panel, md: panel),
  );
  final dialogDuration = reducedMotion ? Duration.zero : transitionDuration;
  return FThemeData(
    touch: true,
    debugLabel: 'LunaBox ${brightness.name}',
    colors: colors,
    typography: typography,
    style: style,
    buttonStyles: FButtonStyles.inherit(
      colors: colors,
      typography: typography,
      style: rounded,
      touch: true,
    ),
    tileGroupStyle: FTileGroupStyle.inherit(
      colors: colors,
      typography: typography,
      style: rounded,
      hapticFeedback: const FHapticFeedback(),
    ),
    dialogStyle: FDialogStyle.inherit(
      colors: colors,
      typography: typography,
      style: rounded,
      hapticFeedback: const FHapticFeedback(),
      touch: true,
    ),
    switchStyle: FSwitchStyle.inherit(colors: colors, style: style).copyWith(
      trackColor: FVariants(
        Color(dark ? 0xff2e2e32 : 0xffe4e4e7),
        variants: {
          [.disabled]: colors.disable(Color(dark ? 0xff2e2e32 : 0xffe4e4e7)),
          [.selected]: colors.primary,
          [.selected.and(.disabled)]: colors.disable(colors.primary),
        },
      ),
      thumbColor: const FVariants.all(Color(0xffffffff)),
    ),
    dialogRouteStyle: FDialogRouteStyle(
      barrierFilter: FDialogRouteStyle.defaultBarrierFilter,
      motion: FDialogRouteMotion(
        entranceDuration: dialogDuration,
        exitDuration: dialogDuration,
      ),
    ),
    modalSheetStyle: FModalSheetStyle(
      barrierFilter: FModalSheetStyle.defaultBarrierFilter,
      motion: FModalSheetMotion(
        expandDuration: reducedMotion
            ? Duration.zero
            : const Duration(milliseconds: 500),
        collapseDuration: reducedMotion
            ? Duration.zero
            : const Duration(milliseconds: 300),
        curve: Curves.easeOutCubic,
      ),
    ),
  );
}

ThemeData _buildMaterialFallback(FThemeData theme) {
  final c = theme.colors;
  return ThemeData(
    brightness: c.brightness,
    scaffoldBackgroundColor: c.background,
    splashFactory: NoSplash.splashFactory,
    pageTransitionsTheme: _pageTransitionsTheme,
    colorScheme: ColorScheme(
      brightness: c.brightness,
      primary: c.primary,
      onPrimary: c.primaryForeground,
      secondary: c.secondary,
      onSecondary: c.secondaryForeground,
      error: c.error,
      onError: c.errorForeground,
      surface: c.background,
      onSurface: c.foreground,
    ),
  );
}

final lunaLightTheme = _buildLunaTheme(Brightness.light);
final lunaDarkTheme = _buildLunaTheme(Brightness.dark);
final _lunaLightThemeReduced = _buildLunaTheme(
  Brightness.light,
  reducedMotion: true,
);
final _lunaDarkThemeReduced = _buildLunaTheme(
  Brightness.dark,
  reducedMotion: true,
);

final lunaMaterialLightTheme = _buildMaterialFallback(lunaLightTheme);
final lunaMaterialDarkTheme = _buildMaterialFallback(lunaDarkTheme);

FTextFieldStyle _buildPillSearchFieldStyle(FThemeData theme) =>
    FTextFieldSizeStyles.inherit(
      colors: theme.colors.copyWith(card: theme.colors.muted),
      typography: theme.typography,
      style: theme.style.copyWith(
        borderRadius: theme.style.borderRadius.copyWith(
          md: BorderRadius.circular(999),
        ),
      ),
      touch: true,
    ).resolve({FTextFieldSizeVariant.sm});

final _lunaLightSearchFieldStyle = _buildPillSearchFieldStyle(lunaLightTheme);
final _lunaDarkSearchFieldStyle = _buildPillSearchFieldStyle(lunaDarkTheme);

FTextFieldStyle lunaSearchFieldStyle(Brightness brightness) =>
    brightness == Brightness.dark
    ? _lunaDarkSearchFieldStyle
    : _lunaLightSearchFieldStyle;

FThemeData lunaThemeFor(Brightness brightness, {bool reducedMotion = false}) =>
    switch ((brightness, reducedMotion)) {
      (Brightness.light, false) => lunaLightTheme,
      (Brightness.dark, false) => lunaDarkTheme,
      (Brightness.light, true) => _lunaLightThemeReduced,
      (Brightness.dark, true) => _lunaDarkThemeReduced,
    };
