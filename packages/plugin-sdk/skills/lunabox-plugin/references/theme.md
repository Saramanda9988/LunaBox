# Themes and decorations

Start with `lunabox-plugin demo theme`. Inspect `info ThemeTokens` for the top-level options, `info ThemePaletteTokens` for palette fields and `info ColorToken` for semantic colors available in views.

## Pick the scope

Use `tone`, `surface` and semantic colors to style a plugin view. For a global accent or corner-radius change, register a small preset with `ctx.theme.extend(defineThemePreset(...))`. Override only the relevant fields. A full replacement theme needs `"exclusive": ["theme"]` in the manifest. Small overrides can coexist with it.

Specify both light and dark colors and check foreground contrast on selected, hovered and disabled controls. Pair `accent` with `accentText` and `accentSoft` with `accentSoftText`. The primary action palette uses `primaryBtn` and its related fields. `shape.control` affects controls and `shape.panel` affects floating panels.

When configuration changes, invoke the previous preset's disposer before extending again. The last registration wins for overlapping brand, material and glass settings. Use `ctx.theme.getMode()` and `ctx.theme.setMode()` to read or switch the host theme mode; `ctx.theme.onChange` callbacks include `mode`.

## Assets and window effects

Use local SVG, PNG or WebP files for `brand` assets and supply the dark variants when needed. Register bundled fonts through `ctx.theme.registerFont` with target `ui` or `mono`.

Sidebar material depends on the operating system. macOS uses native sidebar material. Windows 11 22H2 and newer support Acrylic or Mica and may require a restart on first use. Provide a readable sidebar background for Linux and other fallback cases. Custom backgrounds cover the material. Preserve the user's glass settings unless the requested design needs to override them.

For a watermark or character in the main window, inspect `info app.decoration` and register `ctx.theme.registerDecoration`. Choose a layer and anchor, restrict routes when appropriate, and use `pointerEvents: 'auto'` only for interactive regions. For an independent window, use `demo overlay`.
