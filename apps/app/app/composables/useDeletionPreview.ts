// SPDX-License-Identifier: Apache-2.0
import type { AccountConfig } from '#ui/accounts'
import type { Schemas } from '@my-wishes/api-client'

// Read the expiry from the same preview that the shared page requests.
export function useDeletionPreview() {
  const { $accounts } = useNuxtApp()
  const session = useSessionStore()
  const expiry = ref('')
  let email = ''
  const config: AccountConfig = {
    ...$accounts,
    async fetch(request) {
      const response = await ($accounts.fetch ?? fetch)(request)
      if (request.url.endsWith('/preview') && response.ok) {
        const data: Schemas['SharedAccountDeletionPreview'] = await response.clone().json()
        email = data.email
        expiry.value = data.expires_at
      } else if (response.ok || response.status === 400) expiry.value = ''
      return response
    },
  }
  function deleted() {
    if (session.owner?.email === email) session.clear()
    email = ''
  }
  return { config, expiry, deleted }
}
