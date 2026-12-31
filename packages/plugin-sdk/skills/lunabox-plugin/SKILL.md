---
name: lunabox-plugin
description: Build, extend, debug and package LunaBox desktop plugins with the lunabox TypeScript SDK. Use for lunabox-plugin CLI tasks, projects with plugin.json and imports from 'lunabox', native TSX views, visual previews, screenshots, plugin themes, game events, metadata sources, cloud providers and launch runners.
metadata:
  sdk-version: "1.2.0"
---

# LunaBox plugin development

## Find the installed API

This skill targets `lunabox` SDK `1.2.0`. Check the project's installed version in `node_modules/lunabox/package.json`. If the installed SDK is newer, prefer `node_modules/lunabox/skills/lunabox-plugin/SKILL.md` when present, and suggest syncing (`npx skills sync`) or updating a global install (`npx skills update lunabox-plugin -g`) rather than overwriting skills silently.

Use the plugin project's local CLI. The examples assume the project's npm binaries are on PATH. From the project root, `npm exec --offline -- lunabox-plugin info Button` runs the installed binary. With pnpm, use `pnpm exec lunabox-plugin info Button`. An npm package version identifies the SDK snapshot. The desktop version and manifest `apiVersion` are separate.

Query the smallest relevant entry before using an unfamiliar API. Pass `--json` for structured output. `list` shows categories and `list demos` shows the available example names.

| Task | Useful query | Guide |
| --- | --- | --- |
| Add a view, menu or dialog | `info Button`, `demo DropdownMenu`, `demo layout-and-hooks`, `search timer` | [Native components](references/components.md) |
| Extend or replace a host page | `list slots`, `info page.game`, `info game.detail.toolbar` | [Slots and events](references/slots-and-events.md) |
| React to a launch or session ending | `list events`, `info launch/prepare`, `demo overlay` | [Slots and events](references/slots-and-events.md) |
| Use a host service | `info ctx.games`, `info ctx.accounts`, `info ctx.fs`, `info Game` | [Host services](references/context-api.md) |
| Style a plugin or theme | `list tokens`, `info ThemePaletteTokens`, `demo theme` | [Themes](references/theme.md) |
| Share state, load data or use AI tools | `list hooks`, `info createContext`, `info createPagination`, `demo ai-chat` | [Recipes](references/recipes.md) |
| Preview and test a native view | `dev`, `ui snapshot`, `ui screenshot --json` | [Native preview](references/preview.md) |
| Scaffold, check or distribute a plugin | `info PluginManifest`, `doctor --market` | [Manifest and build](references/manifest-and-build.md) |

For older SDKs without discovery commands, inspect `node_modules/lunabox/src/index.ts` for exports and `src/types.ts` in the same package for signatures. Prefer that version over a global CLI. When shell access is unavailable, read `node_modules/lunabox/docs/llms.txt` and the relevant entries in `docs/api.json` if present.

## Work within the host

Export a named `apply(ctx: Context)`. Register extensions there and finish startup within ten seconds. Put long requests in event handlers or component effects. The desktop app runs bundled ES modules in moejs. Use SDK components and hooks from `lunabox` with `jsxImportSource: "lunabox"`. The native renderer consumes a description tree and has no DOM, CSS or React runtime.

Use the host's `fetch` (including `FormData` and `Blob`) for HTTP, `ctx.fs` and `ctx.archive` for files and archives, `ctx.accounts` for managed site tokens, and `ctx.process` for programs. Browser globals such as `document` and Node modules such as `fs` and `child_process` are unavailable. Check third-party dependencies for assumptions about the runtime.

Subscriptions and registrations that return a `Disposer` are released on unload. Dispose early when replacing a registration. `ctx.window.open` returns a `PluginWindowHandle`. Use `handle.close()` to end the window early.

Keep user-facing strings in the project's locale files. Use `ctx.i18n.t` in views and localized manifest fields. Examples use short English strings to show the API. Protect credentials and request confirmation in the UI before destructive actions or commands proposed by an AI tool.

## Verify the result

Use `lunabox-plugin doctor --source --json` during development to locate type errors, deprecated SDK APIs or props, unknown icons, slot requirements, unsupported runtime features and missing translations. Check dynamic names separately. Run the project's type check and build. For distribution, run `doctor --strict --market` and inspect `pack --dry-run --json`. Strict mode includes source checks and fails on warnings. For UI changes, follow [Native preview](references/preview.md). With Developer mode enabled, attach to the running desktop using `lunabox-plugin dev`. This session shares the user’s library and plugin storage. Inspect the controls with `ui snapshot`, and open the PNG returned by `ui screenshot --json`. Exercise the main interaction, check the updated view after a rebuild, and inspect light and dark themes with representative locales. Use `ui stop` to detach a project you started. Leave the desktop open. Report the checks performed and any missing visual verification.
