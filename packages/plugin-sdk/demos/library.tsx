// Demo: ctx.games.list, ctx.games, createPagination, ScrollArea, Game
import { Column, ScrollArea, Text, createPagination, type Context } from 'lunabox'

export function apply(ctx: Context) {
  const useGames = createPagination(async ({ page, pageSize, query }) => {
    const offset = (page - 1) * pageSize
    const { games, total } = await ctx.games.list({ query, limit: pageSize, offset })
    return { items: games, hasMore: offset + games.length < total }
  })
  function Library() {
    const { items, error, hasMore, loading, loadMore } = useGames('')
    return (
      <Column height="full" padding="lg">
        <ScrollArea grow={1} gap="sm" onReachBottom={() => {
          if (hasMore && !loading && !error) loadMore()
        }}>
          {items.map(game => <Text key={game.id} text={game.name} />)}
          {loading && <Text text="Loading…" tone="muted" />}
          {error && <Text text={error} tone="danger" />}
        </ScrollArea>
      </Column>
    )
  }
  ctx.ui.slot('sidebar.page', { id: 'games', title: 'Games', render: Library })
}
