// Demo: game.detail.tab, Textarea, Button, ctx.storage.set
import { Button, Column, Textarea, type Context } from 'lunabox'

export function apply(ctx: Context) {
  ctx.ui.slot('game.detail.tab', {
    id: 'notes',
    title: 'Notes',
    render({ gameId }: { gameId: string }) {
      const key = 'note-' + gameId
      return (
        <Column gap="md">
          <Textarea key="draft" value={ctx.storage.get<string>(key) ?? ''} rows={6} />
          <Button label="Save" icon="content-save-outline" inputKeys={['draft']}
            onPress={values => {
              if (values?.draft !== undefined) ctx.storage.set(key, values.draft)
            }} />
        </Column>
      )
    },
  })
}
