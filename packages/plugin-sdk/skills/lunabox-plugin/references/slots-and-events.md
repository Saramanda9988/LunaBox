# Slots and events

## Choose the smallest extension

Run `lunabox-plugin list slots`, then `info <slot>` for the registration type, callback arguments and any required `exclusive` value. Register with `ctx.ui.slot(name, definition)` in `apply`. Use a distinct ID within the plugin for each registration.

| Intent | Extension |
| --- | --- |
| Add navigation | `sidebar.page` |
| Show a drawer from a toolbar action | `workspace.drawer` and `topbar.item` with `ctx.ui.openDrawer` |
| Add notes to a game | `game.detail.tab` or `game.detail.aside` |
| Add a button or control to the game detail action bar | `game.detail.toolbar` |
| Change the game header while keeping native tabs | `game.detail.hero` |
| Add a context action | `game.actions` with `when(game)` and `run(game)` |
| Act on selected games | `library.toolbar` with `mode: 'batch'` |
| Extend plugin settings | `ctx.config.define` for fields, `settings.section` for a custom view |

## Replace a whole page

`page.*` replaces the main body and suppresses that page's local extensions. Navigation, sidebar and window controls stay with the host. Declare the category returned by `info` in the manifest's `exclusive` array and register the slot once. Both `page.category` and `page.categories` require `categories`. Both `page.game` and `game.detail.hero` require `game`.

See `lunabox-plugin demo page.game`. Use `params.id` for game and category detail pages. Each `query` value is an array. When `hideTopBar` is enabled, reserve `safeTop` for dragging and window controls. Render a loading state immediately during asynchronous work. An empty result, render error or first render exceeding ten seconds restores the native page for that visit.

## Events and interception

Run `lunabox-plugin list events` and `info game/launched` for exact payloads. `ctx.on` listeners for notifications receive snapshots. Persist edits through the appropriate service.

Use `launch/prepare` to adjust options, then `launch/plan` for the resolved process. Return a partial result or `{ cancel: true, reason }`. The host merges results in plugin order and replaces arrays. Supply `{ timeout: 30000 }` as the third argument when waiting for a decision. The default is three seconds and the ceiling is ten minutes. Windows launches through ShellExecuteEx ignore custom environment variables.

`game/launched` signals a started session. `game/running` reports the detected process. `session/ended` includes duration in seconds. Match the session ID when tracking overlapping sessions. For a floating window, see `demo overlay` and `info PluginWindowHandle`. Clear the saved handle on close so the next launch can open a fresh window.
