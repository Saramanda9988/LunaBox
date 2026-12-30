// Demo: game.detail.hero, NativeSlot
// Include "exclusive": ["game"] in plugin.json.
import { Box, Column, Image, NativeSlot, Row, Text, type Context, type Game } from 'lunabox'

interface HeroProps {
  game: Game
  safeTop: number
  blurNsfw: boolean
  contentMaxWidth: number
}

export function apply(ctx: Context) {
  ctx.ui.slot('game.detail.hero', {
    id: 'hero',
    render({ game, safeTop, blurNsfw, contentMaxWidth }: HeroProps) {
      const height = 520
      const padTop = 20 + safeTop
      return (
        <Box width="full" minHeight={height} overflow="hidden" background="fadeBg">
          {game.cover_url ? (
            <Image
              src={game.cover_url}
              position="absolute"
              inset={0}
              zIndex={-2}
              pointerEvents="none"
              fit="cover"
              objectPosition={{ x: 0.5, y: 0.35 }}
              blur={blurNsfw && game.is_nsfw ? 20 : 0}
            />
          ) : null}
          <Box
            position="absolute"
            inset={0}
            zIndex={-1}
            pointerEvents="none"
            gradient={{
              angle: 180,
              stops: [
                { color: { light: 'fadeBg@0.2', dark: 'black@0.2' }, at: 0 },
                { color: 'fadeBg@0.5', at: 0.7 },
                { color: 'fadeBg', at: 1 },
              ],
            }}
          />
          <Column width="full" minHeight={height} paddingTop={padTop} paddingX={32} paddingBottom={28}>
            <Column width="full" maxWidth={contentMaxWidth} centerX minHeight={height - padTop - 28} justify="space-between">
              <Box alignSelf="start" paddingX={10} paddingY={4} radius="full" background={{ light: 'white@0.76', dark: 'black@0.38' }}>
                <NativeSlot name="back" />
              </Box>
              <Row width="full" gap={24} align="end">
                <Column grow={1} basis={0} minWidth={0} gap={10}>
                  <Text text={game.name} size={34} weight="bold" color={{ light: 'textStrong', dark: 'white' }} />
                  {game.company ? <Text text={game.company} size="sm" color={{ light: 'textMuted', dark: 'white@0.8' }} /> : null}
                  <NativeSlot name="toolbar" maxWidth={Math.max(320, contentMaxWidth - 220)} />
                </Column>
                <Box shrink={0} radius={10} overflow="hidden">
                  <NativeSlot name="cover" width={196} />
                </Box>
              </Row>
            </Column>
          </Column>
        </Box>
      )
    },
  })
}
