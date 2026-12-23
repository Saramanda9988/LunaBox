// Demo: ctx.cloud.registerProvider, CloudProviderDef, ctx.http.uploadFile, ctx.http.downloadFile
import type { Context } from 'lunabox'

export function apply(ctx: Context) {
  // Adapt the endpoint, authentication and JSON response to your storage service.
  const base = 'https://storage.example.invalid'
  const url = (key: string) => base + '/objects/' + key.split('/').map(encodeURIComponent).join('/')
  function check(res: { ok: boolean; status: number }) {
    if (!res.ok) throw new Error('Storage request failed with HTTP ' + res.status)
  }
  ctx.cloud.registerProvider({
    id: 'storage',
    name: 'Custom storage',
    async testConnection() { check(await fetch(base + '/health')) },
    async uploadFile(key, filePath) { check(await ctx.http.uploadFile(url(key), { filePath })) },
    async downloadFile(key, filePath) { check(await ctx.http.downloadFile(url(key), { filePath })) },
    async listObjects(prefix) {
      const res = await fetch(base + '/objects?prefix=' + encodeURIComponent(prefix))
      check(res)
      return await res.json() as string[]
    },
    async deleteObject(key) {
      const res = await fetch(url(key), { method: 'DELETE' })
      if (res.status !== 404) check(res)
    },
  })
}
