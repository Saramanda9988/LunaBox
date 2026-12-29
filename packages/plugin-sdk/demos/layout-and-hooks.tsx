// Demo: Grid, Split, Popover, ScrollArea, createContext, useContext, useReducer, useCallback, ErrorBoundary
import {
  Button, Column, ErrorBoundary, Grid, Popover, Row, ScrollArea, Split, Text,
  createContext, useCallback, useContext, useReducer, type Context,
} from 'lunabox'

const chapters = Array.from({ length: 24 }, (_, i) => i + 1)
const Chapter = createContext(1)

function Preview() {
  const chapter = useContext(Chapter)
  if (chapter === 3) throw new Error('Chapter 3 is missing from this guide.')
  return (
    <Grid
      columns={['1fr', '1fr']}
      gap="md"
      transition={{ duration: 180, enter: { opacity: 0, y: 8 } }}
    >
      <Text colSpan={2} text={`Chapter ${chapter} · Field notes`} size="xl" weight="bold" />
      <Text text={`Pages ${chapter * 4 - 3}–${chapter * 4}`} />
      <Text text={`${chapters.length - chapter} chapters left`} tone="muted" />
    </Grid>
  )
}

function Guide({ safeTop = 0 }: { safeTop?: number }) {
  const [chapter, select] = useReducer((_: number, next: number) => next, 1)
  const advance = useCallback(() => select(chapter + 1), [chapter, select])
  return (
    <Chapter.Provider value={chapter}>
      <Split height="full" paddingTop={safeTop} defaultSize={220} minFirst={160} minSecond={260}>
        <ScrollArea gap="sm" padding="md">
          <Row position="sticky" top={0} zIndex={1} background="panelBg" padding="sm" align="center" justify="between">
            <Text text="Contents" weight="bold" />
            <Popover trigger={<Button label="Help" size="sm" />} width={210}>
              <Text text="Open chapter 3 to try recovery. Drag the divider to resize." />
            </Popover>
          </Row>
          {chapters.map(n => (
            <Button key={String(n)} label={`Chapter ${n}`} variant={n === chapter ? 'primary' : 'ghost'} onPress={() => select(n)} />
          ))}
        </ScrollArea>
        <Column padding="lg" gap="lg">
          <ErrorBoundary resetKeys={[chapter]} fallback={(error, reset) => (
            <Column gap="sm">
              <Text text={error.message} tone="danger" />
              <Button label="Return to chapter 1" onPress={() => { select(1); reset() }} />
            </Column>
          )}>
            <Preview />
          </ErrorBoundary>
          <Button label="Next chapter" disabled={chapter === chapters.length} onPress={advance} />
        </Column>
      </Split>
    </Chapter.Provider>
  )
}

export function apply(ctx: Context) {
  ctx.ui.slot('sidebar.page', { id: 'guide', title: 'Field guide', render: Guide })
}
