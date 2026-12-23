import { fileURLToPath, URL } from 'node:url'
import { defineConfig, type UserConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

const API = process.env.APP_API ?? 'http://localhost:8090'

/**
 * Other projects' servers share this machine, and a proxy pointed at the wrong
 * one reports its errors as if they were ours. Nothing answering is fine: the
 * API may just be starting.
 */
const refuseTheWrongApi = async (): Promise<void> => {
  let title: unknown
  try {
    const response = await fetch(`${API}/api/openapi.json`, { signal: AbortSignal.timeout(2000) })
    title = ((await response.json()) as { info?: { title?: unknown } }).info?.title
  } catch (error) {
    if (error instanceof SyntaxError) title = 'something that is not an API'
    else return
  }
  if (title !== 'Boilerplate API') {
    throw new Error(`${API} is not this app's API (it says: ${String(title)}). Set APP_API.`)
  }
}

export default defineConfig(async ({ command, isPreview }): Promise<UserConfig> => {
  if (command === 'serve' && !isPreview) await refuseTheWrongApi()
  return {
    plugins: [react(), tailwindcss()],
    resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } },
    server: {
      port: 5190,
      // A clash is an error: moving to another port would break emailed links.
      strictPort: true,
      proxy: {
        '/api': { target: API, changeOrigin: false },
      },
    },
    // Without this a small file becomes a data: URL the content policy refuses.
    build: { assetsInlineLimit: 0 },
  }
})
