// Demo: game.detail.hero, HeroBanner, HeroBannerProps
// Include "exclusive": ["game"] in plugin.json.
import { HeroBanner, type Context, type Game } from 'lunabox'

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
      return (
        <HeroBanner
          title={game.name}
          subtitle={game.company}
          banner={game.cover_url}
          blur={blurNsfw}
          safeTop={safeTop}
          contentMaxWidth={contentMaxWidth}
        />
      )
    },
  })
}
