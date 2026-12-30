// Demo: createAIChatStore, workspace.drawer, Markdown, useEffect, Input
import { Column, Input, Markdown, Text, createAIChatStore, useEffect, useState, type Context, type GameListQuery, type GameStatus } from 'lunabox'

export function apply(ctx: Context) {
  const chat = createAIChatStore(ctx, {
    tools: [{
      type: 'function',
      function: {
        name: 'search_games',
        description: 'Filter library games by title, metadata source, tags, status, developer, rating, or release year',
        parameters: {
          type: 'object',
          properties: {
            query: { type: 'string' },
            metadata_source: { type: 'string' },
            tags: { type: 'array', items: { type: 'string' } },
            status: { type: 'string', enum: ['not_started', 'want_to_play', 'playing', 'completed', 'on_hold', 'dropped'] },
            company: { type: 'string' },
            min_rating: { type: 'number' },
            release_year: { type: 'number' },
          },
        },
      },
    }],
    async onToolCall({ name, arguments: args }) {
      if (name !== 'search_games') throw new Error('Unknown tool')
      const req: GameListQuery = {
        query: typeof args.query === 'string' ? args.query : undefined,
        metadata_source: typeof args.metadata_source === 'string' ? args.metadata_source : undefined,
        tags: Array.isArray(args.tags) ? args.tags.map(String) : undefined,
        status: typeof args.status === 'string' ? (args.status as GameStatus) : undefined,
        company: typeof args.company === 'string' ? args.company : undefined,
        min_rating: typeof args.min_rating === 'number' ? args.min_rating : undefined,
        release_year: typeof args.release_year === 'number' ? args.release_year : undefined,
        limit: 10,
      }
      const { games } = await ctx.games.list(req)
      return games.map(game => ({ name: game.name, company: game.company, rating: game.rating, release_date: game.release_date, status: game.status }))
    },
    onError: err => ctx.ui.toast(err.message, 'error'),
  })
  function Chat() {
    const [state, setState] = useState(() => chat.getState())
    useEffect(() => chat.subscribe(() => setState(chat.getState())), [])
    if (!ctx.ai.getConfig().configured) return <Text text="Configure AI in Settings first." />
    const last = state.messages.at(-1)
    return (
      <Column gap="md">
        <Markdown content={last?.content ?? ''} streaming={state.streaming} />
        <Input placeholder="Ask about a game" disabled={state.streaming} onSubmit={text => chat.send(text)} />
      </Column>
    )
  }
  ctx.ui.slot('workspace.drawer', { id: 'chat', title: 'Library chat', render: Chat })
  ctx.ui.slot('topbar.item', { id: 'ask', title: 'Ask', icon: 'robot-happy', onPress: () => ctx.ui.openDrawer('chat') })
}
