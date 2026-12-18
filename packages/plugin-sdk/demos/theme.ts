// Demo: ctx.theme.extend, defineThemePreset, ThemeTokens, ThemePaletteTokens
import { defineThemePreset, type Context } from 'lunabox'

export function apply(ctx: Context) {
  ctx.theme.extend(defineThemePreset({
    id: 'teal',
    light: { accent: '#087E75', accentText: '#FFFFFF' },
    dark: { accent: '#5EEAD4', accentText: '#102E2B' },
    shape: { control: 8, panel: 12 },
  }))
}
