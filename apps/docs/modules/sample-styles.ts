// SPDX-License-Identifier: Apache-2.0

import { addVitePlugin, createResolver, defineNuxtModule } from 'nuxt/kit'

// Duxt does not expose its Shiki options. Only change the browser highlighter. The server
// hashes the styles of the initial sample, but cannot know which tokens later samples need.
export default defineNuxtModule({
  meta: { name: 'sample-styles' },
  setup() {
    const styles = createResolver(import.meta.url).resolve('../app/sample-styles.ts')
    addVitePlugin(
      {
        name: 'sample-styles',
        enforce: 'pre',
        transform(code, id) {
          if (!id.endsWith('/@kirchdev/duxt/app/utils/code-highlight.ts')) return
          const options = 'defaultColor: false, transformers: sampleStyles'
          const updated = code.replace(/defaultColor: false(?=\s*})/, options)
          if (updated === code) return this.error('Update sample-styles for the new Duxt highlighter')
          return { code: `import { sampleStyles } from ${JSON.stringify(styles)};\n${updated}`, map: null }
        },
      },
      { server: false },
    )
  },
})
