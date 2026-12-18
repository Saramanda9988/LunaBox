// Demo: ctx.window.open, PluginWindowHandle, game/launched, session/ended, Icon
import { Row, Text, Icon, type Context, type PluginWindowHandle } from 'lunabox'

export function apply(ctx: Context) {
  let win: PluginWindowHandle | undefined
  ctx.on('game/launched', ({ game }) => {
    win?.close()
    const next = ctx.window.open('playing', {
      width: 260, height: 60, frameless: true, alwaysOnTop: true,
      render: () => (
        <Row dragWindow gap="sm" align="center" padding="md">
          <Icon name="gamepad-variant" />
          <Text text={game.name} maxLines={1} />
        </Row>
      ),
    })
    win = next
    next.onClose(() => { if (win === next) win = undefined })
  })
  ctx.on('session/ended', () => win?.close())
}
