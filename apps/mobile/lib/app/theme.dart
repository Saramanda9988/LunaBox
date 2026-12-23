import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

import '../l10n/generated/strings.dart';

// ignore: deprecated_member_use
export 'package:flutter/material.dart' show ThemeMode;

/// sRGB equivalents of Umi UI's brand-600/400/950 and custom OKLCH hues.
enum Accent {
  iceBlue(0xff007ca3, 0xff2cb3d9, 0xff011f2b),
  indigo(0xff4860be, 0xff8ea9ff, 0xff0f1528),
  violet(0xff7d4dad, 0xffc198f0, 0xff1a1124),
  pine(0xff008149, 0xff57c791, 0xff031b10),
  rose(0xffab3a5d, 0xfff289a3, 0xff250e14);

  const Accent(this.light, this.dark, this.onDark);
  final int light, dark, onDark;

  Color primary(Brightness brightness) =>
      Color(brightness == Brightness.dark ? dark : light);

  String label(Strings t) => switch (this) {
    iceBlue => t.iceBlue,
    indigo => t.indigo,
    violet => t.violet,
    pine => t.pine,
    rose => t.rose,
  };
}

const feedbackDuration = Duration(milliseconds: 150);
const transitionDuration = Duration(milliseconds: 200);

Duration motionDuration(
  BuildContext context, [
  Duration duration = transitionDuration,
]) => MediaQuery.disableAnimationsOf(context) ? Duration.zero : duration;

FThemeData lunaThemeFor(
  Brightness brightness, {
  Accent accent = Accent.iceBlue,
  int radius = 16,
  bool reducedMotion = false,
}) {
  final dark = brightness == Brightness.dark;
  final neutral = dark ? FColors.neutralDark : FColors.neutralLight;
  final muted = Color(dark ? 0xff191919 : 0xfff9f9f9);
  final colors = neutral.copyWith(
    background: Color(dark ? 0xff0a0a0a : 0xffffffff),
    foreground: Color(dark ? 0xfffafafa : 0xff0a0a0a),
    card: Color(dark ? 0xff121212 : 0xffffffff),
    muted: muted,
    mutedForeground: Color(dark ? 0xffa1a1a1 : 0xff737373),
    secondary: muted,
    secondaryForeground: Color(dark ? 0xfffafafa : 0xff171717),
    border: Color(dark ? 0x1affffff : 0xffe5e5e5),
    primary: accent.primary(brightness),
    primaryForeground: Color(dark ? accent.onDark : 0xfffcfcfc),
  );
  final typography = FTypography.inherit(colors: colors, touch: true);
  final panel = BorderRadius.circular(radius * 1.5);
  final radii = FBorderRadius(
    xs2: BorderRadius.circular(radius * .25),
    xs: BorderRadius.circular(radius * .375),
    sm: BorderRadius.circular(radius * .5),
    md: BorderRadius.circular(radius * .75),
    lg: panel,
    xl: panel,
    xl2: panel,
  );
  final style = FStyle.inherit(
    colors: colors,
    typography: typography,
    touch: true,
  ).copyWith(borderRadius: radii);
  // Forui uses md for both fields and buttons. Umi gives buttons the panel radius.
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

final lunaLightTheme = lunaThemeFor(Brightness.light);
