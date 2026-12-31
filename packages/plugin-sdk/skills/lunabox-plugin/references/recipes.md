# Plugin recipes

## State across views

Keep a shared store inside `apply` when a drawer, event callback and overlay need the same data. Notify subscribers after replacing the snapshot. Return the unsubscribe callback from the component effect. For a single view or subtree, prefer `useState`, `useReducer`, `useCallback` and `createContext` / `useContext` (create each context once outside render; see `demo layout-and-hooks`). Wrap fragile subtrees in `ErrorBoundary` with `fallback` and `resetKeys`. Run hooks in the same order on every render.

```ts
const listeners = new Set<() => void>()
let title = ''
ctx.on('game/launched', ({ game }) => {
  title = game.name
  for (const notify of listeners) notify()
})

function useLastGame() {
  const [name, setName] = useState(() => title)
  useEffect(() => {
    const notify = () => setName(title)
    listeners.add(notify)
    notify()
    return () => { listeners.delete(notify) }
  }, [])
  return name
}
```

For a plugin-wide timer, return its cleanup callback from `ctx.effect`. For a view-specific timer, use `useEffect` so closing the view releases it.

## Load data for the active game

Discard late results when a new game replaces the previous one. Use an abort signal for interruptible requests. For a host call without cancellation, guard the result.

```ts
const [game, setGame] = useState<Game | null>(null)
const [error, setError] = useState('')
useEffect(() => {
  let active = true
  setGame(null)
  setError('')
  ctx.games.get(gameId).then(
    result => { if (active) setGame(result) },
    reason => { if (active) setError(String(reason)) },
  )
  return () => { active = false }
}, [gameId])
```

Render an error, skeleton or populated view as appropriate. For collections, create the hook returned by `createPagination` once outside the component. Pass a query key that changes with the search criteria. Connect `ScrollArea.onReachBottom` (or `VirtualList` / `VirtualGrid` for large collections) to `loadMore` while `hasMore && !loading`.

## Cache remote data

Create a table keyed by provider, remote ID and language. Store the payload and fetch time. Bind SQL parameters for keys and JSON. During a transient request failure, a cached result can keep the view usable. Distinguish stale data from a fresh response, and keep authentication failures visible.

## AI chat

Run `lunabox-plugin demo ai-chat` for a typed example. Check `ctx.ai.getConfig().configured` before sending. Create the store once in `apply` and subscribe in the view. Render only recent messages. Expose abort and clear actions for long replies.

Use an allowlist of tools, validate arguments and return small results. Confirm proposed bulk edits or commands with `ctx.ui.confirm` and honor cancellation. Treat retrieved text as data. For a bundled model client, `ctx.ai.getCredentials` may contain a key. Keep it inside the client. Node-dependent filesystem and shell tools need host-backed implementations.
