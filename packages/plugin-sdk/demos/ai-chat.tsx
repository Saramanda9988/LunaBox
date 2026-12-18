// Demo: createAIChatStore, workspace.drawer, Markdown, useEffect, Input
import { Column, Input, Markdown, Text, createAIChatStore, useEffect, useState, type Context } from 'lunabox'

export function apply(ctx: Context) {
  const chat = createAIChatStore(ctx, {
    tools: [{
      type: 'function',
      function: {
        name: 'search_games', description: 'Find games by title',
        parameters: { type: 'object', properties: { query: { type: 'string' } } },
      },
    }],
    async onToolCall({ name, arguments: args }) {
      if (name !== 'search_games') throw new Error('Unknown tool')
      const { games } = await ctx.games.list({ query: String(args.query ?? ''), limit: 10 })
      return games.map(game => game.name)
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
