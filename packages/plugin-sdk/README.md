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
| `lunabox-plugin list [category]` | List categories or their entries |
| `lunabox-plugin info <name>` | Show signatures, props, tokens, related types and available examples |
| `lunabox-plugin search <keyword>` | Search names, field names and usage notes, including built-in icons |
| `lunabox-plugin demo <name>` | Print a type-checked example by demo name or associated API |
| `lunabox-plugin doctor [dir] [--source] [--strict] [--host=<version>] [--market]` | Check a plugin and optionally inspect its source without creating a ZIP |

## Offline API discovery

Run `npm exec --offline -- lunabox-plugin info Button` from a plugin project to query its installed SDK. The following commands assume the local binary is on PATH.

```sh
lunabox-plugin list components
lunabox-plugin list api
lunabox-plugin info ctx.games.tags.list
lunabox-plugin info page.game --json
lunabox-plugin info game/launched
lunabox-plugin info SpacingToken
lunabox-plugin search timer
lunabox-plugin demo DropdownMenu
lunabox-plugin demo overlay
lunabox-plugin doctor --host=2.1.2 --market --json
```

Run `list` for all categories. The five discovery and diagnostic commands accept `--json` and return a single object with the SDK version. An invalid query exits with code 1. An empty search returns an empty array in `matches`. The package includes [a compact catalog](docs/llms.txt), [API data and examples](docs/api.json) and [icon names](docs/icons.json).

## Plugin diagnostics

```sh
lunabox-plugin doctor --source
lunabox-plugin build
lunabox-plugin doctor --strict --market --host=2.1.2 --json
```

By default, `doctor` checks the manifest, built entry, runtime files, locale JSON and manifest icon. Pass the intended desktop version with `--host` to evaluate `engines.lunabox`. A different local platform produces a warning. Use `--market` to require a build and treat a host-only icon or an unsupported file as an error. Umbra accepts an omitted icon or a bundled SVG, PNG or WebP file up to 512 KiB. Use Umbra's validator for the final ZIP.

`--source` also checks the TypeScript entry used by the builder and its local imports. It can run before the first build. For a handwritten JavaScript plugin, it inspects the manifest entry. Source checks use the project's TypeScript installation and compiler settings. The official templates include TypeScript as a development dependency.

| Check | Examples |
| --- | --- |
| Types and entry | TypeScript diagnostics, missing callable `apply` export |
| Native UI | Unknown icon names on SDK controls, slots and settings, including common aliases |
| Extensions | Unknown slots, required `exclusive` categories, missing page renderers and repeated page registrations |
| Runtime | Browser globals, unsupported Node built-ins, React imports, HTML tags, CSS props, hooks in branches or loops |
| Translations | Literal UI strings, missing keys in locale files, conflicting placeholders and missing arguments |

The analyzer follows static values and skips unresolved dynamic names. It does not execute the plugin or inspect third-party implementations. Run the project's full type check for files outside the entry's import graph.

`--strict` includes source checks and makes warnings fail the command, including platform warnings. Diagnostics keep their original severity. With `--json`, read `ok` and `checks`. Source findings include a code and, when available, a relative file name and one-based line and column. Exit code 1 indicates failure.

## Updating the catalog

In the LunaBox source checkout, run `npm run generate:api` in `packages/plugin-sdk` after editing public declarations, native icons, usage notes or demos. The generator type-checks the SDK and examples. Commit the generated files with the source changes. `npm run check:api` detects stale output. Packaging regenerates the catalog automatically. Queries use only Node.js built-ins.

## Documentation & Examples

- [Plugin SDK Reference](https://github.com/Saramanda9988/LunaBox/blob/main/docs/plugin-sdk.md)
- [Official Plugins, Templates & AI Skill](https://github.com/Saramanda9988/LunaBox-plugins)

## License

AGPL-3.0-only
