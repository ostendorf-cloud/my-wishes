// SPDX-License-Identifier: Apache-2.0

import { defineNuxtModule } from '@nuxt/kit'
import { fixSectionRedirects } from '../build/section-redirects'
import { fixSitemaps, removePreviews } from '../build/sitemap-alternates'
import { siteLocales } from '../site'

// The sitemap module lists a sitemap for every language of the theme and knows only some of the
// alternate links. After the prerender the sitemaps get the languages of the site and the
// alternate links of every page (build/sitemap-alternates.ts), and the previews of the layer, a
// development aid, are left out of the files.
export default defineNuxtModule({
  meta: { name: 'fix-static-output' },
  setup(_options, nuxt) {
    nuxt.hook('nitro:init', (nitro) => {
      // Nuxt emits only a refresh for navigateTo. Use its already based target for the link.
      nitro.hooks.hook('prerender:generate', (route) => {
        const locale = siteLocales.find((code) => route.fileName === `/${code}/index.html`)
        if (!locale || !route.contents) return
        const href = /content="0; url=([^"]+)"/.exec(route.contents)?.[1]
        if (!href || route.contents.includes('<a ')) return
        const title = locale === 'de-DE' ? 'So funktioniert My Wishes' : 'What is My Wishes'
        route.contents = route.contents.replace(
          '</html>',
          `<body lang="${locale}"><a href="${href}">${title}</a></body></html>`,
        )
      })
      nitro.hooks.hook('prerender:done', async () => {
        await fixSitemaps(nitro.options.output.publicDir, [...siteLocales], siteLocales[0])
      })
      // The static files of the layer are copied when the build ends, after the prerender.
      nitro.hooks.hook('compiled', async () => {
        await removePreviews(nitro.options.output.publicDir)
        // Duxt 0.29.0 omits the base from both section targets. Nitro has already compressed
        // the export here, so update any compressed copies alongside the redirect HTML.
        await fixSectionRedirects(nitro.options.output.publicDir, nuxt.options.app.baseURL)
      })
    })
  },
})
