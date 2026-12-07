# lunabox

Official Plugin SDK, TypeScript definitions, JSX runtime types, and CLI for [LunaBox](https://github.com/Saramanda9988/LunaBox).

## Quick Start

Create a new plugin project from the official templates:

```bash
npx -p lunabox lunabox-plugin init my-plugin
cd my-plugin
npm install
npm run build
```

Then open **Plugins → Add Dev Directory** in LunaBox and select `my-plugin`.

## CLI Commands

| Command | Description |
| --- | --- |
| `lunabox-plugin init [dir]` | Scaffold a new plugin from [LunaBox-plugins](https://github.com/Saramanda9988/LunaBox-plugins) templates |
| `lunabox-plugin build [dir] [--minify]` | Bundle `src/index.tsx` / `src/index.ts` into `main.js` (keeps `lunabox` external) |
| `lunabox-plugin pack [dir] [--out=file.zip]` | Validate `plugin.json` and package a distributable `<id>-<version>.zip` |
| `lunabox-plugin skills` | Install the `lunabox-plugin` AI coding skill |

## Documentation & Examples

- [Plugin SDK Reference](https://github.com/Saramanda9988/LunaBox/blob/main/docs/plugin-sdk.md)
- [Official Plugins, Templates & AI Skill](https://github.com/Saramanda9988/LunaBox-plugins)

## License

AGPL-3.0-only
