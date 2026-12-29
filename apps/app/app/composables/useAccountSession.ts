// SPDX-License-Identifier: Apache-2.0
import type { AccountConfig } from '#ui/accounts'
import { readCsrfToken } from '@my-wishes/api-client'

export function useAccountSession(config: AccountConfig) {
  const { $api } = useNuxtApp()
  const session = useSessionStore()
  const owner = session.owner?.id
  const proof = readCsrfToken(document.cookie)

  function current() {
    return owner === session.owner?.id && proof === readCsrfToken(document.cookie)
  }
  async function verifyOwner() {
    try {
      const { data } = await $api.GET('/me')
      return !!owner && data?.id === owner
    } catch {
      return false
    }
  }
  function refresh() {
    if (!current()) location.reload()
  }
  onMounted(() => window.addEventListener('focus', refresh))
  onUnmounted(() => window.removeEventListener('focus', refresh))

  const guarded: AccountConfig = {
    ...config,
    async fetch(request) {
      // The shared client reads the cookie at submission. Bind writes to the panel's original session.
      if (
        request.method !== 'GET' &&
        (!current() || !proof || request.headers.get('X-CSRF-Token') !== proof)
      ) {
        location.reload()
        throw new DOMException('Session changed', 'AbortError')
      }
      return config.fetch ? config.fetch(request) : fetch(request)
    },
  }
  return { config: guarded, current, verifyOwner }
}
