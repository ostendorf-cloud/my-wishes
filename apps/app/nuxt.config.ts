// SPDX-License-Identifier: Apache-2.0

import { writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { productName } from './shared/brand'

export default defineNuxtConfig({
  compatibilityDate: '2026-12-01',
  ssr: false,
  runtimeConfig: { public: { appVersion: process.env.VERSION?.trim() || 'dev' } },
  devtools: { enabled: false },
  telemetry: false,

  // The shared UI library: components, tokens and the color mode.
  extends: ['@ostendorf-cloud/ui'],

  modules: ['@nuxt/eslint', '@nuxtjs/i18n', '@pinia/nuxt'],

  // The color tokens of the product, loaded after the layer. They override the defaults of the
  // library. The stylesheet of the toasts: the library should bring it with its toaster.
  css: ['vue-sonner/style.css', '@my-wishes/theme/tokens.css'],

  typescript: {
    strict: true,
    typeCheck: false,
  },

  devServer: {
    host: '127.0.0.1',
    port: 3000,
  },

  // static-server compresses nothing when a request arrives. The build writes .gz and .br files
  // next to its text files, and the server serves them to a client that accepts them.
  nitro: {
    compressPublicAssets: true,
    hooks: {
      async compiled(nitro) {
        const manifest = {
          name: productName,
          short_name: productName,
          start_url: './',
          icons: [192, 512].map((size) => ({
            src: `./icon-${size}.png`,
            sizes: `${size}x${size}`,
            type: 'image/png',
          })),
        }
        await writeFile(
          join(nitro.options.output.publicDir, 'manifest.webmanifest'),
          JSON.stringify(manifest),
        )
      },
    },
    devProxy: { '/api': { target: 'http://127.0.0.1:8080/api', changeOrigin: true } },
  },

  // The API address is not part of the build. The app loads /config.json at start.
  app: {
    head: {
      htmlAttrs: { lang: 'en-US' },
      meta: [
        { name: 'viewport', content: 'width=device-width, initial-scale=1' },
        // Every page is behind a sign-in or behind a secret link. None of them belongs in a search
        // engine. The server (static-server) sends the same as a header.
        { name: 'robots', content: 'noindex, nofollow' },
        // A guest link carries a secret. The page never sends it on to another site.
        { name: 'referrer', content: 'no-referrer' },
      ],
    },
  },

  i18n: {
    strategy: 'prefix',
    defaultLocale: 'en-US',
    locales: [
      { code: 'en-US', language: 'en-US', name: 'English', file: 'en-US.json' },
      { code: 'de-DE', language: 'de-DE', name: 'Deutsch', file: 'de-DE.json' },
    ],
    detectBrowserLanguage: false,
  },
})
