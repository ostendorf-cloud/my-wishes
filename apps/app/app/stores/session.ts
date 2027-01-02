// SPDX-License-Identifier: Apache-2.0

import { accountClient, type ProfileAccount } from '#ui/accounts'
import { useQueryCache } from '@pinia/colada'
import { defineStore } from 'pinia'
import { ref } from 'vue'
import { ApiError } from '@my-wishes/api-client'

// Client state of the session. Filled from GET /me.
export const useSessionStore = defineStore('session', () => {
  const owner = ref<Owner | null>(null)
  const { $settings, $accounts: accounts } = useNuxtApp()
  const identity = sessionProfile($settings.api_url, async (id, version) => {
    const { data } = await accountClient(accounts).GET(
      '/v1/accounts/{account_id}/pictures/{picture_version}',
      {
        params: { path: { account_id: id, picture_version: version } },
        parseAs: 'blob',
      },
    )
    return data
  })
  const queries = useQueryCache()
  const generation = ref(0)
  const loaded = ref(false)
  let pending: Promise<Owner | null> | null = null

  async function fetchOwner(): Promise<Owner | null> {
    const current = generation.value
    const { $api } = useNuxtApp()
    try {
      const { data } = await $api.GET('/me')
      if (current !== generation.value) return owner.value
      if (data) set(data)
      else clear()
    } catch (error) {
      if (current !== generation.value) return owner.value
      if (error instanceof ApiError && error.code === 'unauthenticated') {
        clear()
      } else {
        throw error
      }
    }
    loaded.value = true
    return owner.value
  }

  /** Returns the owner. Asks the API once, then answers from memory. */
  function load(): Promise<Owner | null> {
    if (loaded.value) return Promise.resolve(owner.value)
    if (!pending) {
      const request = fetchOwner().finally(() => {
        if (pending === request) pending = null
      })
      pending = request
    }
    return pending
  }

  /**
   * Empties the answers of the API, so the next owner in this tab never sees them. The keys name no
   * owner. Only the page of a guest keeps its answer, which depends on no session.
   */
  function dropAnswers() {
    for (const entry of queries.getEntries({ predicate: ({ key }) => key[0] !== 'shared' })) {
      queries.setEntryState(entry, { status: 'pending', data: undefined, error: null })
      // Marks the entry as old and ignores the answer of a request that still runs.
      queries.invalidate(entry)
      if (!entry.active) queries.remove(entry)
    }
  }

  /** Remembers the owner that a sign-in or a signup returned. */
  function set(value: Owner) {
    const changed = owner.value?.id !== value.id
    generation.value++
    pending = null
    identity.replace()
    if (changed) dropAnswers()
    owner.value = value
    loaded.value = true
    // A page that stayed open loads its data again for this owner.
    if (changed) void queries.invalidateQueries({ predicate: ({ key }) => key[0] !== 'shared' })
  }

  /** Forgets the session. The next navigation asks the API again. */
  function clear() {
    generation.value++
    pending = null
    identity.replace()
    dropAnswers()
    owner.value = null
    loaded.value = false
  }

  /** Ends the session on the server, then forgets it. Throws when the server does not answer. */
  async function signOut() {
    const { $accounts } = useNuxtApp()
    const current = generation.value
    await accountClient($accounts).DELETE('/v1/sessions/current', {
      params: { header: { Origin: location.origin } },
    })
    if (current === generation.value) clear()
  }

  function loadProfile(id: string, expired: () => void) {
    const { $accounts } = useNuxtApp()
    return identity.load(
      id,
      async () => (await accountClient($accounts).GET('/v1/accounts/current/profile')).data!,
      () => {
        clear()
        expired()
      },
    )
  }

  function updateProfile(account: ProfileAccount) {
    if (owner.value?.id === account.id) identity.replace(account)
  }

  return {
    generation,
    profile: identity.profile,
    loadProfile,
    updateProfile,
    owner,
    loaded,
    load,
    set,
    clear,
    signOut,
  }
})
