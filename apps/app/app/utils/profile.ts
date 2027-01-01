// SPDX-License-Identifier: Apache-2.0
import { apiBase } from '@my-wishes/api-client'
import type { ProfileAccount, Schema } from '#ui/accounts'
import { shallowRef } from 'vue'

export function accountName(profile?: ProfileAccount) {
  return profile?.displayName || [profile?.firstName, profile?.lastName].filter(Boolean).join(' ')
}

export function sessionProfile(
  apiUrl = '',
  readPicture?: (id: string, version: string) => Promise<Blob | undefined>,
) {
  const profile = shallowRef<ProfileAccount>()
  let revision = 0

  function replace(value?: ProfileAccount) {
    revision++
    profile.value = value
  }

  async function load(id: string, read: () => Promise<Schema['Profile']>, expired: () => void) {
    const current = ++revision
    try {
      const data = await read()
      if (current !== revision) return
      if (data.account_id !== id) return expired()
      const version = data.picture_version
      let pictureUrl: string | undefined
      if (version) {
        const base = apiBase(apiUrl)
        if (readPicture && new URL(base).origin !== location.origin) {
          // The shared avatar accepts same-origin addresses and inline JPEGs only.
          try {
            const blob = await readPicture(id, version)
            if (blob?.type === 'image/jpeg' && blob.size <= 256 * 1024) {
              pictureUrl = await new Promise<string>((resolve, reject) => {
                const reader = new FileReader()
                reader.onload = () => resolve(String(reader.result))
                reader.onerror = () => reject(reader.error)
                reader.readAsDataURL(blob)
              })
            }
          } catch (error) {
            if (error instanceof Error && 'status' in error && error.status === 401) throw error
          }
          if (current !== revision) return
        } else
          pictureUrl =
            base + '/v1/accounts/' + encodeURIComponent(id) + '/pictures/' + encodeURIComponent(version)
      }
      replace({
        id,
        email: data.email,
        firstName: data.first_name,
        lastName: data.last_name,
        displayName: data.display_name ?? undefined,
        pictureVersion: version ?? undefined,
        pictureUrl,
      })
    } catch (error) {
      // A temporary profile failure must leave the account menu usable.
      if (current === revision && error instanceof Error && 'status' in error && error.status === 401)
        expired()
    }
  }
  return { profile, replace, load }
}
