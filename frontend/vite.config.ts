import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import AutoImport from 'unplugin-auto-import/vite'
import Components from 'unplugin-vue-components/vite'
import { ElementPlusResolver } from 'unplugin-vue-components/resolvers'
import { VitePWA } from 'vite-plugin-pwa'

const API_PROXY_TARGET = process.env.VITE_API_PROXY_TARGET || 'http://localhost:8080'

const MANUAL_CHUNK_RULES: Array<{ name: string; pattern: RegExp }> = [
  {
    name: 'vendor-vue',
    pattern: /\/node_modules\/(?:vue|vue-router|pinia|@vue\/|@vueuse\/)/,
  },
  {
    name: 'vendor-element-plus',
    pattern:
      /\/node_modules\/(?:element-plus|@element-plus\/icons-vue|@popperjs\/core|async-validator|lodash-es|@ctrl\/tinycolor|normalize-wheel-es)\//,
  },
  {
    name: 'vendor-echarts',
    pattern: /\/node_modules\/echarts\//,
  },
  {
    name: 'vendor-zrender',
    pattern: /\/node_modules\/zrender\//,
  },
  {
    name: 'vendor-markdown',
    pattern: /\/node_modules\/(?:marked|dompurify|highlight\.js)\//,
  },
  {
    name: 'vendor-http-audio',
    pattern: /\/node_modules\/(?:axios|howler)\//,
  },
]

function resolveManualChunk(id: string): string | undefined {
  if (!id.includes('node_modules')) return

  // Normalize path separators for cross-platform chunk matching.
  const normalizedId = id.replaceAll('\\', '/')
  const matchedRule = MANUAL_CHUNK_RULES.find(({ pattern }) => pattern.test(normalizedId))
  return matchedRule?.name ?? 'vendor-misc'
}

const isDesktop = process.env.WAILS_BUILD === 'true'

export default defineConfig(({ mode }) => ({
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  plugins: [
    vue(),
    AutoImport({
      resolvers: [ElementPlusResolver()],
    }),
    Components({
      resolvers: [ElementPlusResolver()],
    }),
    // PWA only for web deployment, not desktop
    ...(!isDesktop
      ? [
          VitePWA({
            registerType: 'autoUpdate',
            manifest: {
              name: '八股背诵学习助手',
              short_name: '八股助手',
              description: '面试八股文背诵学习工具',
              theme_color: '#409eff',
              background_color: '#ffffff',
              display: 'standalone',
              start_url: '/',
              icons: [
                {
                  src: '/icons/icon-192.png',
                  sizes: '192x192',
                  type: 'image/png',
                },
                {
                  src: '/icons/icon-512.png',
                  sizes: '512x512',
                  type: 'image/png',
                },
                {
                  src: '/icons/icon-512.png',
                  sizes: '512x512',
                  type: 'image/png',
                  purpose: 'maskable',
                },
              ],
            },
            workbox: {
              runtimeCaching: [
                {
                  urlPattern: /^https?:\/\/localhost:\d+\/api\/.*/i,
                  handler: 'NetworkFirst',
                  options: {
                    cacheName: 'api-cache',
                    expiration: { maxEntries: 100, maxAgeSeconds: 60 * 60 },
                  },
                },
                {
                  urlPattern: /\.(?:js|css|woff2?|png|jpg|svg)$/i,
                  handler: 'CacheFirst',
                  options: {
                    cacheName: 'static-cache',
                    expiration: {
                      maxEntries: 200,
                      maxAgeSeconds: 60 * 60 * 24 * 30,
                    },
                  },
                },
              ],
            },
          }),
        ]
      : []),
  ],
  server: {
    proxy: {
      '/api': {
        target: API_PROXY_TARGET,
        changeOrigin: true,
      },
    },
  },
  build: {
    sourcemap: mode === 'analyze',
    rollupOptions: {
      output: {
        manualChunks: resolveManualChunk,
      },
    },
  },
}))
