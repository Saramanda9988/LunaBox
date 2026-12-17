// Demo: DropdownMenu, DropdownMenuItem, topbar.item
import { DropdownMenu, type Context } from 'lunabox'

export function apply(ctx: Context) {
  ctx.ui.slot('topbar.item', {
    id: 'quick-actions',
    title: 'Quick actions',
    render: () => (
      <DropdownMenu
        icon="dots-horizontal"
        items={[{ key: 'library', label: 'Library' }, { key: 'stats', label: 'Statistics' }]}
        onSelect={key => ctx.ui.navigate('/' + key)}
      />
    ),
  })
}
