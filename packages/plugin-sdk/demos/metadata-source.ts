// Demo: ctx.metadata.registerSource, MetadataSourceDef
import type { Context, MetadataResult } from 'lunabox'

export function apply(ctx: Context) {
  // Replace this local catalog with a provider API.
  const catalog = new Map<string, MetadataResult>([['demo', { game: { name: 'Demo Game', source_id: 'demo' } }]])
  ctx.metadata.registerSource({
    id: 'catalog',
    name: 'Local catalog',
    normalizeId: id => id.trim().toLowerCase(),
    async fetch(id) {
      const result = catalog.get(id)
      if (!result) throw new Error('Unknown game')
      return result
    },
    async search(query, { limit }) {
      return [...catalog.values()].filter(item =>
        item.game.name?.toLowerCase().includes(query.toLowerCase())
      ).slice(0, limit)
    },
  })
}
