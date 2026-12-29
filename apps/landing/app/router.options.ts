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
    const [startupPage = ''] = history.location.split('#', 1)
    const [startupPath = ''] = startupPage.split('?', 1)
    let payloadPath: string | undefined
    // Nuxt temporarily renders the prerendered payload route in app:created.
    // Keep the address of the original request while that route is mounted.
    nuxt.hooks.hookOnce('app:created', () => {
      const { path, prerenderedAt } = nuxt.payload
      if (
        prerenderedAt &&
        path &&
        !path.includes('#') &&
        startupPage !== startupPath &&
        sameStartupPage(path, startupPath)
      ) {
        payloadPath = path
      }
    })
    // Startup can replace the URL it captured before a native anchor moved focus.
    // Once hydrated, navigation must be free to clear the fragment again.
    history.replace = (to, data) => {
      if (!nuxt.isHydrating) {
        replace(to, data)
        return
      }
      const current = history.location
      if (to === payloadPath && sameStartupPage(current, startupPage)) {
        payloadPath = undefined
        to = startupPage
      }
      replace(mergeStartupHash(to, current, window.location.hash), data)
    }

    // Register after app:created so Nuxt restores any deferred route first.
    nuxt.hooks.hookOnce('app:beforeMount', () => {
      payloadPath = undefined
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
