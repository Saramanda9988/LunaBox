# Native preview

Attach to a running LunaBox desktop with **Plugins → Developer mode** enabled. This session uses the current game library, plugin storage and host services. Load trusted code and use test data for edits. Screenshots can include personal information from the entire selected window. Keep them local unless the user authorizes sharing.

## Connect the project

Run `lunabox-plugin dev` in a persistent terminal in the plugin root. Wait for "Preview ready". Use another terminal in that directory for UI commands, or pass `--dir=<project>` to each UI command. Check `lunabox-plugin ui --help` for installed options. If the running desktop or Developer mode is unavailable, report the missing visual check and continue with static verification.

Only one CLI project can attach at a time. Preserve other sessions and existing plugin registrations. The first registered sidebar page opens automatically. Otherwise the current page stays open. Use `dev --route=/plugin/<pluginId>/<pageId>`, `--route=/library` or `--route=/settings` to select a page. For game extensions use a real game ID from the current library with `--route=/game/<id>`.

## Inspect the running window

```sh
lunabox-plugin ui windows --json
lunabox-plugin ui snapshot --json
lunabox-plugin ui screenshot --json
```

Open the PNG at the returned `file` with the image viewer. Inspect clipping, alignment, contrast and text wrapping. The snapshot describes the attached plugin's rendered controls, including top bar actions and game tabs. Use the listed actions. Pass `--window=<id>` to select a plugin window.

Select an enabled control by exact label or placeholder. Resolve duplicate labels using `key:<key>` or `id:<id>` from a fresh snapshot. Keep IDs as strings. Refresh after navigation or reload. For the English basic template with the counter at zero, try the following.

```sh
lunabox-plugin ui click "+1"
lunabox-plugin ui wait "Count: 1"
lunabox-plugin ui screenshot --wait-for="Count: 1" --json
```

Use `ui fill key:<key> "Preview text"` on a test field and `ui scroll --down --amount=360 --x=520 --y=480` inside a plugin ScrollArea. Coordinates are window-relative DIPs. `ui wait` compares consecutive snapshots. For asynchronous work prefer `ui wait "Expected text" --timeout=8000`.

## Verify edits and detach

The CLI rebuilds TypeScript and the desktop reloads the bundle. Wait for the expected change and inspect a new PNG. Keep screenshots outside the watched project.

A plain screenshot captures the current state. Overrides temporarily change the live main window. Language changes reload the plugin and can reset transient state or recreate child windows. Capture the current interaction before changing languages.

```sh
lunabox-plugin ui screenshot --theme=dark --lang=ja-JP --width=1024 --height=720 --json
lunabox-plugin ui stop
```

Check both themes and representative locales. Report exactly what was inspected. Detach sessions you started. LunaBox stays open, manually registered directories remain active, and edits to stored data persist. Closing Developer mode revokes CLI access.
