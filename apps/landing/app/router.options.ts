// SPDX-License-Identifier: Apache-2.0

import type { RouterConfig } from 'nuxt/schema'
import { createMemoryHistory, createWebHistory } from 'vue-router'
import { mergeStartupHash, sameStartupPage } from '../shared/startup-hash'

export default {
  history(base) {
    if (import.meta.server) return createMemoryHistory(base)

    const nuxt = useNuxtApp()
    const history = createWebHistory(base)
    const replace = history.replace.bind(history)
    // Startup can replace the URL it captured before a native anchor moved focus.
    // Once hydrated, navigation must be free to clear the fragment again.
    history.replace = (to, data) => {
      replace(nuxt.isHydrating ? mergeStartupHash(to, history.location, window.location.hash) : to, data)
    }

    // Register after app:created so Nuxt restores any deferred route first.
    nuxt.hooks.hookOnce('app:beforeMount', () => {
      nuxt.hooks.hookOnce('app:suspense:resolve', async () => {
        const router = nuxt.$router
        const current = router.currentRoute.value
        if (!window.location.hash || !sameStartupPage(current.fullPath, history.location)) return
        const { path, query, hash } = router.resolve(history.location)
        if (hash && hash !== current.hash) await router.replace({ path, query, hash })
      })
    })
    return history
  },
} satisfies RouterConfig
