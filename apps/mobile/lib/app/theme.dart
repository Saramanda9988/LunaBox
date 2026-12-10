import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

/// LunaBox Forui themes built on crisp neutral surfaces with a calm sage accent.
///
/// Individual components can later be overridden here or replaced with custom
/// widgets (e.g. via `mix`) without touching page layouts.
final lunaLightTheme = FThemeData(
  touch: true,
  debugLabel: 'LunaBox Light',
  colors: FColors.neutralLight.copyWith(
    primary: const Color(0xFF3E5C50),
    primaryForeground: const Color(0xFFFAFAFA),
  ),
);

final lunaDarkTheme = FThemeData(
  touch: true,
  debugLabel: 'LunaBox Dark',
  colors: FColors.neutralDark.copyWith(
    primary: const Color(0xFF8EBAA7),
    primaryForeground: const Color(0xFF0E1613),
  ),
);

FThemeData lunaThemeFor(Brightness brightness) =>
    brightness == Brightness.dark ? lunaDarkTheme : lunaLightTheme;
