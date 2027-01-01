// SPDX-License-Identifier: Apache-2.0
import { expect, it, vi } from 'vitest'
import { accountName, sessionProfile } from '../app/utils/profile'

const data = { account_id: 'first', email: 'one@example.com', display_name: 'First', picture_version: 'old' }

it('discards late profile data across logout, edits and account switches', async () => {
  const state = sessionProfile()
  const expire = vi.fn()
  for (const next of [
    undefined,
    { id: 'first', email: data.email, displayName: 'Edited' },
    { id: 'second', email: 'two@example.com' },
  ]) {
    const request = state.load('first', async () => data, expire)
    state.replace(next)
    await request
    expect(state.profile.value).toEqual(next)
  }
  expect(expire).not.toHaveBeenCalled()
})

it('clears expired and mismatched sessions but keeps navigation on transient errors', async () => {
  const state = sessionProfile()
  const expire = vi.fn(() => state.replace())
  await state.load('first', async () => data, expire)
  expect(state.profile.value?.pictureUrl).toBe('/api/v1/accounts/first/pictures/old')
  const error = (status: number) => async () => {
    throw Object.assign(new Error(), { status })
  }
  await state.load('first', error(500), expire)
  expect(expire).not.toHaveBeenCalled()
  await state.load('first', error(401), expire)
  expect(state.profile.value).toBeUndefined()
  await state.load('second', async () => data, expire)
  expect(expire).toHaveBeenCalledTimes(2)
  expect(state.profile.value).toBeUndefined()
})

it('prefers a display name and falls back to the available parts', () => {
  const account = { id: 'a', email: 'a@example.org', firstName: 'Ada', lastName: 'Lovelace' }
  expect(accountName({ ...account, displayName: 'A' })).toBe('A')
  expect(accountName(account)).toBe('Ada Lovelace')
  expect(accountName({ ...account, firstName: null })).toBe('Lovelace')
  expect(accountName()).toBe('')
})

it('discards a delayed private picture when the session changes', async () => {
  vi.stubGlobal('location', { origin: 'https://app.example.test' })
  try {
    const picture = Promise.withResolvers<Blob>()
    const read = vi.fn(() => picture.promise)
    const state = sessionProfile('https://api.example.test', read)
    const loading = state.load('first', async () => data, vi.fn())
    await Promise.resolve()
    expect(read).toHaveBeenCalledWith('first', 'old')
    state.replace()
    picture.resolve(new Blob())
    await loading
    expect(state.profile.value).toBeUndefined()
  } finally {
    vi.unstubAllGlobals()
  }
})
