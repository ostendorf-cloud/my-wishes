// SPDX-License-Identifier: Apache-2.0
import type { AccountConfig } from '#ui/accounts'
import { readCsrfToken } from '@my-wishes/api-client'

export function useAccountSession(config: AccountConfig) {
  const { $api } = useNuxtApp()
  const session = useSessionStore()
  const owner = session.owner?.id
  const generation = session.generation
  const proof = readCsrfToken(document.cookie)

  function current() {
    return (
      generation === session.generation &&
      owner === session.owner?.id &&
      proof === readCsrfToken(document.cookie)
    )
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
      let response = await (config.fetch ? config.fetch(request) : fetch(request))
      const path = new URL(request.url).pathname
      const profile = path.includes('/accounts/current/profile')
      const sessionPage = request.method === 'GET' && path.endsWith('/sessions')
      // Another tab can sign in between the headers and the last byte of the JSON.
      if ((profile || sessionPage) && response.body) {
        response = new Response(await response.arrayBuffer(), response)
      }
      if ((profile || request.method === 'GET') && !current()) {
        if (generation === session.generation) location.reload()
        throw new DOMException('Session changed', 'AbortError')
      }
      if (generation !== session.generation) throw new DOMException('Session changed', 'AbortError')
      return response
    },
  }
  return { config: guarded, current, verifyOwner }
}
