// Demo: Button, Column, Row, Text, useState, sidebar.page, ctx.storage
import { Button, Column, Row, Text, useState, type Context } from 'lunabox'

export function apply(ctx: Context) {
  function Counter() {
    const [count, setCount] = useState(() => ctx.storage.get<number>('count') ?? 0)
    function update(next: number) {
      ctx.storage.set('count', next)
      setCount(next)
    }
    return (
      <Column gap="md" padding="lg">
        <Row gap="sm" align="center">
          <Button label="−" onPress={() => update(count - 1)} />
          <Text text={String(count)} weight="bold" />
          <Button label="+" variant="primary" onPress={() => update(count + 1)} />
        </Row>
      </Column>
    )
  }
  ctx.ui.slot('sidebar.page', { id: 'counter', title: 'Counter', render: Counter })
}
