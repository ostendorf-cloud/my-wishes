// SPDX-License-Identifier: Apache-2.0

import type { AccountConfig } from '#ui/accounts'
import { apiBase, createApiClient } from '@my-wishes/api-client'

// Loads /config.json before the app starts and builds the API client from it.
export default defineNuxtPlugin({
  name: 'my-wishes-settings',
  async setup(nuxtApp) {
    let settings: RuntimeSettings
    try {
      settings = await loadSettings(fetch, useRuntimeConfig().app.baseURL)
    } catch (error) {
      throw createError({
        fatal: true,
        statusCode: 500,
        statusMessage: 'settings',
        message: error instanceof Error ? error.message : String(error),
      })
    }

    let leaving = false
    const base = apiBase(settings.api_url)
    const csrfCookie = location.protocol === 'https:' ? '__Host-wishlist_csrf' : 'wishlist_csrf'
    const transport = browserTransport(base, location.origin, csrfCookie)
    const api = createApiClient(settings.api_url, {
      fetch: transport.send,
      onUnauthenticated(url) {
        // The calls of the sign-in, of the session check, of turning off the second factor, of changing
        // the password and of deleting the account handle their own answer: the last three answer
        // `unauthenticated` for a wrong password.
        const path = new URL(url, location.href).pathname
        if (/\/(me|auth\/login|auth\/signup|me\/totp\/disable|me\/password|me\/delete)$/.test(path)) return
        // A guest page has no session to lose.
        const here = nuxtApp.$router.currentRoute.value.fullPath
        if (
          pathBelowLocale(
            here,
            nuxtApp.$i18n.locales.value.map((l) => l.code),
          )?.startsWith('/s/')
        )
          return
        // Several calls fail at once. One of them takes the person to the login page.
        if (leaving) return
        leaving = true
        useSessionStore(nuxtApp.$pinia).clear()
        void Promise.resolve(
          navigateTo({ path: loginPath(nuxtApp.$i18n.locale.value), query: { return_to: here } }),
        ).finally(() => {
          leaving = false
        })
      },
    })

    const accounts: AccountConfig = {
      mount: '/api',
      csrfCookie,
      fetch: transport.account,
      providerReturnPath: useRouter().options.history.base.replace(/\/$/, '') + '/account/return',
    }
    return { provide: { settings, api, accounts } }
  },
})
