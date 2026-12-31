# Host services

Query `lunabox-plugin info ctx` to find a service, then inspect a namespace, method or returned type. For example, `info ctx.games` shows its child namespaces, `info ctx.games.tags.list` gives the signature and `info GameTag` gives the result fields.

## Settings, storage and files

Register a settings schema with `ctx.config.define` and supply labels through `ctx.i18n.t`. Besides standard string, number, boolean and enum fields, `ConfigFieldSchema.type` supports `'secret'` (masked input), `'file'`, `'directory'`, `'textarea'`, `'color'` and `'multi-enum'` (with `filters`, `rows` and `presets`). Read defaults and saved values with `ctx.config.get` and use `ctx.config.onChange` for live updates.

Use `ctx.storage` for small JSON values, `ctx.db` for the plugin's SQLite tables and `ctx.paths.data` for writable files. Keep bundled assets under the plugin directory. Initialize tables once and await that initialization before queries. Use SQL parameters and `ctx.db.transaction` for dependent writes.

`ctx.fs` covers text and binary file operations (`readBytes`, `writeBytes`), `copy`, `rename` and `watch` (returns a `Disposer`; unloading stops all active watches). Use `ctx.archive.extract` (ZIP, 7z, RAR) and `ctx.archive.zip` for archive operations.

## Games, imports and downloads

For paged lists use `ctx.games.list({ query, limit, offset })`. Inspect `info GameListQuery` for rich filters including `search_summary`, `statuses`, `metadata_sources`, `source_id`, `company`, `category_id` / `category_ids`, `min_rating` / `max_rating`, `release_date_from` / `release_date_to` / `release_year`, `is_nsfw`, `has_path` / `has_save_path` / `has_cover`, `played`, `launch_mode` and `tag_match`. `ctx.metadata.search` also accepts single or multiple source filters. Resolve external IDs through `ctx.games.findBySource`. Inspect `GamePatch` for writable fields. Fetch tags with `ctx.games.tags.list`. `setTags` replaces user tags and preserves metadata tags. Check the per-game failures returned by `batchUpdate`.

Use `ctx.import.openModal` for interactive imports, `ctx.import.fromPath` for local files and `ctx.downloads.requestInstall` for a download with installation. Query `ctx.downloads.getImportStates` before offering duplicate downloads.

## Dialogs, navigation, desktop and site accounts

Use `ctx.ui.confirm`, `ctx.ui.select`, `ctx.ui.prompt` and native file pickers (`ctx.ui.openFile`, `ctx.ui.openDirectory`, `ctx.ui.saveFile`), which return `null` on cancellation. Read or subscribe to the active route with `ctx.ui.getRoute` and `ctx.ui.onNavigate`. Use `ctx.clipboard.readText` / `writeText` for clipboard access and `ctx.notifications.send` for system notifications.

Use `ctx.accounts.list`, `ctx.accounts.get` and `ctx.accounts.getToken` to inspect Bangumi, Hikarinagi, KunGal and VNDB authorization state and request managed access tokens. `getToken` refreshes expired OAuth tokens automatically (or on `forceRefresh`) and returns a ready-to-use `Authorization` header without exposing client secrets or refresh tokens. `ctx.metadata.getAuthToken` also supports `'bangumi'` and `'vndb'`. Keep tokens out of logs and UI.

## Providers, launch modes and runners

Keep plugin and provider IDs consistent across upgrades. The global ID includes both identifiers as `plugin:<pluginId>/<localId>`.

**Metadata** — Inspect `MetadataSourceDef` and `demo metadata-source`. Return `game.source_id` for every search hit, honor `limit` and pass the supplied abort signal to network requests. Normalize pasted URLs and provider IDs consistently.

**Cloud storage** — See `CloudProviderDef` and `demo cloud-provider`. Stream large transfers with `ctx.http.uploadFile` and `ctx.http.downloadFile`. Include `404` or `not found` in the error for a missing remote object. Report changes to asynchronous authorization through `ctx.cloud.setConfigured`. Set `requiresBackupPassword` to false only if the service provides its own account isolation.

**Launch modes and compatibility runners** — Use `ctx.launchers.registerMode` (`LaunchModeDefinition`) to register a top-level launch mode shown in the detail split button and launch settings (persisted as `plugin:<pluginId>/<id>` in `game.launch_mode`). For compatibility runners, inspect `LaunchRunnerDefinition` and `game.launch.compat`; on macOS and Linux, return an absolute executable and separate argument array from `plan` and choose a tracking mode matching the process that stays alive. Use `ctx.games.getLaunchPlan` to inspect a game's resolved launch plan without starting it.

## Network and processes

Use `fetch` (including `FormData` and `Blob`) and parse returned HTML with `ctx.html.parse` when static markup is sufficient. Use `ctx.http.sse` for server-sent events. Handle rejected requests and non-success HTTP statuses separately. Use `ctx.process.exec` for finite jobs and `spawn` for long-running programs. Show the proposed executable and arguments before asking for confirmation. Never send secrets to prompts or logs.
