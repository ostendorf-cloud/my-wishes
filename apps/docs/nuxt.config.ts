// SPDX-License-Identifier: Apache-2.0

import { legalUrls, siteLocales, siteUrl } from './site'

// The base path of the site, without a trailing slash. The theme writes the address of the logo as
// it finds it, so the address carries the base path. The image build sets a placeholder for it,
// which the file server replaces when it starts. The favicon link uses it too.
const basePath = (process.env.NUXT_APP_BASE_URL ?? '').replace(/\/+$/, '')

// The documentation site of My Wishes. It extends the duxt layer and reads its pages from the
// docs folder at the root of the repository.
export default defineNuxtConfig({
  appConfig: {
    duxt: { logo: { src: `${basePath}/wordmark.svg`, srcDark: `${basePath}/wordmark-dark.svg` } },
  },

  compatibilityDate: '2026-12-01',
  extends: ['@kirchdev/duxt', '@kirchdev/duxt-api-reference', '@ostendorf-cloud/ui'],
  modules: ['@nuxt/eslint'],
  devtools: { enabled: false },
  telemetry: false,

  // Keep the first-visit storage described in apps/landing/app/legal/text.ts.
  colorMode: { storageKey: 'nuxt-color-mode', persistOnLoad: true },

  // Load the product colors and docs footer styles after the layer.
  css: ['@my-wishes/theme/tokens.css', '~/assets/footer.css'],

  hooks: {
    // The UI layer also writes theme changes to ui-color-mode independently of Nuxt.
    'app:resolve'(app) {
      app.plugins = app.plugins.filter(
        (plugin) => !plugin.src.endsWith('/@ostendorf-cloud/ui/app/plugins/color-mode-storage.client.ts'),
      )
    },
    // Duxt registers its own Ui components. Keep the shared layer's Custom components.
    'components:dirs'(dirs) {
      for (const dir of dirs) {
        if (typeof dir !== 'string' && dir.path.endsWith('/@ostendorf-cloud/ui/app/components')) {
          dir.ignore = [...(dir.ignore ?? []), 'ui/**']
        }
      }
    },
  },

  // Duxt renders the preview images of both languages together during prerendering.
  ogImage: { security: { renderTimeout: 120_000 } },

  devServer: {
    host: '127.0.0.1',
    port: 3100,
  },

  // The robots module answers /robots.txt at run time only. The image has no server, so the build
  // writes the file. It names the sitemap of the site. static-server compresses nothing when a
  // request arrives, so the build also writes .gz and .br files next to its text files.
  robots: { robotsTxt: false },
  nitro: { compressPublicAssets: true, prerender: { routes: ['/robots.txt', '/index.html'] } },

  // The public settings of the page. The legal links are placeholders in the image build, and the
  // file server writes the addresses into the HTML (see app/plugins/legal-links.ts).
  runtimeConfig: { public: { appVersion: process.env.VERSION?.trim() || 'dev', legal: legalUrls } },

  // The origin of the site: canonical links, hreflang, the sitemap and llms.txt need it.
  i18n: {
    locales: siteLocales.map((code) => ({ code, language: code, file: `${code}.json` })),
    strategy: 'prefix',
    defaultLocale: 'en-US',
    baseUrl: siteUrl,
    // No redirect by the browser language and no cookie: the language is in the address. The root is
    // prerendered by server/routes/index.html.ts.
    detectBrowserLanguage: false,
  },

  // Icons come from the bundle of the site, never from the Iconify API. The layer names the
  // icons of its own components, and this one is chosen at run time by the language menu.
  icon: {
    // Never fall back to the Iconify API: an icon that is not in the bundle stays empty.
    fallbackToApi: false,
    // The server renders the icons into the pages. The browser uses the bundle only.
    provider: { server: 'server', client: 'none' },
    clientBundle: { icons: ['lucide:globe'] },
  },

  app: {
    head: {
      link: [
        { rel: 'icon', type: 'image/svg+xml', href: `${basePath}/favicon.svg` },
        { rel: 'apple-touch-icon', href: `${basePath}/apple-touch-icon.png` },
      ],
    },
  },
})
