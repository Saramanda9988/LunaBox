# Manifest and build

## Create a project

```sh
npx -p lunabox lunabox-plugin init my-plugin --template=basic --no-skills
cd my-plugin
npm install
npm run typecheck
npm run build
```

Use `--no-skills` when the agent already has this skill. Omit `--template` for the English menu or use `--source=<directory>` for a local template repository. `--yes` accepts defaults, including skill installation unless disabled. After installing or upgrading `lunabox` in a plugin project, run `npx skills sync` (or `lunabox-plugin skills`) to link the project skill bundled with the installed SDK, or `npx skills update lunabox-plugin -g` to update a global copy.

The TypeScript compiler should use `jsx: "react-jsx"` and `jsxImportSource: "lunabox"`. The CLI bundles ES2022 modules with esbuild and keeps `lunabox`, `lunabox/jsx-runtime` and `node:buffer` external. The default browser target selects web-compatible dependencies. Check packages for DOM or Node assumptions.

## Describe the plugin

Inspect `lunabox-plugin info PluginManifest`. Use a lowercase ID beginning with a letter, followed by lowercase letters, digits or hyphens, up to 64 characters total. Preserve the ID across updates because the host associates plugin data with it. Use a semantic version, `apiVersion: 1` and a localized name. The default entry is `main.js`.

Set `engines.lunabox` to the minimum host version required by the features in use (for example, `">=2.3.0 <3"` when relying on SDK 1.2.0 components, transitions, drag-and-drop or host APIs without fallbacks). Omit `platforms` for universal plugins. For a restricted build, use a nonempty array of unique OS and CPU pairs such as `["darwin-arm64"]`. Combine `darwin`, `linux` or `windows` with `amd64` or `arm64`.

Use the exact `exclusive` category shown by the slot query for page replacements. A complete theme declares `theme`. Activating an exclusive plugin disables other plugins using the same category.

Keep names and descriptions localized. Template authors should supply a short `description.en-US` for the CLI menu. Put view strings in `locales/en-US.json` and the other supported locales. Use nested keys and placeholders such as `ctx.i18n.t('notes.saved', { name })`. Missing translations fall back to the same language, then English, then the key.

## Test the bundle

For visual tests use the [native preview](preview.md). For a persistent registration, open Plugins → Add dev directory and choose the folder containing `plugin.json`. Rebuild after source edits. Check the plugin page for load errors and the app log for `ctx.logger` output.

```sh
npm run typecheck
npm run build
npm exec --offline -- lunabox-plugin doctor --strict --host=2.3.0 --market
npm exec --offline -- lunabox-plugin pack --dry-run --json
```

Substitute the intended desktop version for the example. Before building, use `doctor --source` with the project's TypeScript installation. It follows local imports from the entry and checks types, deprecated SDK APIs and props (`Stack`, `Card`, `HeroBanner`, `Box` `modal`/`onClose`), `fetch` `FormData` / `Blob` usage, icons, slots, runtime restrictions and translations. Inspect each diagnostic's code and location. Use `search` to check icon suggestions and `info` to verify a slot's required manifest category. Inspect computed strings and runtime registrations manually.

After building, `--strict` includes source checks and treats warnings as failures, including local platform mismatches during cross-platform packaging. `--market` requires the built entry and treats a host-only icon as a failure. Umbra accepts an omitted icon or a bundled SVG, PNG or WebP file up to 512 KiB. A relative path such as `assets/icon.svg` works in both the desktop app and the marketplace.

`npm run release` in the official templates builds a minified bundle and creates a ZIP. It includes the manifest, entry, locales, assets and any separately referenced icon. Inspect the file list and test a clean ZIP installation before distribution. Marketplace validation also needs the correct Umbra project binding. Publishing requires separate authorization.
