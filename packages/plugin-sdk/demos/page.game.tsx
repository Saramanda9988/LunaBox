// Demo: page.game, PageSlotDef, PageSlotProps
// Include "exclusive": ["game"] in plugin.json.
import { Column, Text, type Context } from 'lunabox'

export function apply(ctx: Context) {
  ctx.ui.slot('page.game', {
    id: 'detail',
    hideTopBar: true,
    render({ params, safeTop }) {
      if (!params.id) return null
      return (
        <Column paddingTop={safeTop}>
          <Text text={'Game ID ' + params.id} />
        </Column>
      )
    },
  })
}
