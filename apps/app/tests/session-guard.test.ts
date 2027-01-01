// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'
import {
  accountDestination,
  providerReturnPath,
  bareSharePath,
  guardSession,
  pathBelowLocale,
  safeReturnPath,
  type GuardDeps,
  type Owner,
} from '../app/utils/session-guard'

const locales = ['en-US', 'de-DE']
const ada: Owner = { id: '1', email: 'ada@example.com', totp_enabled: false, has_password: true }

function deps(owner: Owner | null | Error): GuardDeps & { calls: number } {
  const state = { calls: 0 }
  return {
    locale: 'en-US',
    locales,
    loadSession: async () => {
      state.calls += 1
      if (owner instanceof Error) throw owner
      return owner
    },
    get calls() {
      return state.calls
    },
  }
}

describe('pathBelowLocale', () => {
  it.each([
    ['/en-US', '/'],
    ['/en-US/', '/'],
    ['/de-DE/login', '/login'],
    ['/en-US/lists/1/edit', '/lists/1/edit'],
    ['/english', null],
    ['/s/abc', null],
    ['/', null],
  ])('%s gives %s', (path, want) => {
    expect(pathBelowLocale(path, locales)).toBe(want)
  })
})

describe('guardSession', () => {
  const cases: {
    name: string
    to: string
    returnTo?: string | null
    owner: Owner | null | Error
    want: unknown
    asks: boolean
  }[] = [
    { name: 'a guest page needs no session', to: '/en-US/s/abc', owner: null, want: null, asks: false },
    {
      name: 'a page of the owner goes to the login page and keeps the way back',
      to: '/en-US/lists/new',
      owner: null,
      want: { redirect: '/en-US/login?return_to=%2Fen-US%2Flists%2Fnew' },
      asks: true,
    },
    {
      name: 'the dashboard goes to the login page without a way back to the login page itself',
      to: '/de-DE',
      owner: null,
      want: { redirect: '/en-US/login?return_to=%2Fde-DE' },
      asks: true,
    },
    {
      name: 'the login page is open without a session',
      to: '/en-US/login',
      owner: null,
      want: null,
      asks: true,
    },
    {
      name: 'the signup page is open without a session',
      to: '/de-DE/signup',
      owner: null,
      want: null,
      asks: true,
    },
    {
      name: 'a page of the owner opens with a session',
      to: '/en-US/lists/1',
      owner: ada,
      want: null,
      asks: true,
    },
    {
      name: 'the login page of a signed-in owner goes to the lists',
      to: '/en-US/login',
      owner: ada,
      want: { redirect: '/en-US' },
      asks: true,
    },
    {
      name: 'the login page of a signed-in owner goes back to the wanted page',
      to: '/en-US/login',
      returnTo: '/en-US/lists/1',
      owner: ada,
      want: { redirect: '/en-US/lists/1' },
      asks: true,
    },
    {
      name: 'a way back to another site is ignored',
      to: '/en-US/login',
      returnTo: '//evil.example/en-US/lists',
      owner: ada,
      want: { redirect: '/en-US' },
      asks: true,
    },
    {
      name: 'an API that cannot be reached is not a missing session',
      to: '/en-US/lists/1',
      owner: new Error('down'),
      want: { unavailable: true },
      asks: true,
    },
    { name: 'a path outside the locales passes', to: '/s/abc', owner: null, want: null, asks: false },
  ]
  it.each(cases)('$name', async ({ to, returnTo, owner, want, asks }) => {
    const d = deps(owner)
    expect(await guardSession({ path: to, fullPath: to }, returnTo ?? null, d)).toEqual(want)
    expect(d.calls).toBe(asks ? 1 : 0)
  })
})

describe('safeReturnPath', () => {
  it.each([
    ['/en-US', '/en-US'],
    ['/en-US/lists/1?x=1', '/en-US/lists/1?x=1'],
    ['//evil.example', null],
    ['/\\evil.example', null],
    ['https://evil.example', null],
    ['/en-US/login', null],
    ['/en-US/s/abc', null],
    ['/other', null],
    ['/en/lists/1', null],
    ['/en-US/a\nb', null],
    [42, null],
    [`/en-US/${'a'.repeat(600)}`, null],
  ])('%s gives %s', (value, want) => {
    expect(safeReturnPath(value, locales)).toBe(want)
  })
})

describe('bareSharePath', () => {
  it.each([
    ['/s/abc123', 'abc123'],
    ['/s/abc123/', 'abc123'],
    ['/en-US/s/abc123', null],
    ['/s/a/b', null],
    ['/lists', null],
    ['/en/s/abc123', null],
  ])('%s gives %s', (path, want) => {
    expect(bareSharePath(path, locales)).toBe(want)
  })
})

it.each(['/account-deletion', '/confirm-email'])(
  'keeps %s public and out of sign-in redirects',
  async (suffix) => {
    const path = '/en-US' + suffix
    const guard = deps(new Error('offline'))
    expect(await guardSession({ path, fullPath: path + '#link' }, null, guard)).toBeNull()
    expect(guard.calls).toBe(0)
    expect(safeReturnPath(path, locales)).toBeNull()
  },
)

it.each(['profile', 'security', 'api-keys'])('requires sign-in for %s and keeps the locale', async (page) => {
  const path = '/de-DE/account/' + page
  const result = await guardSession({ path, fullPath: path }, null, { ...deps(null), locale: 'de-DE' })
  expect(result).toEqual({ redirect: '/de-DE/login?return_to=' + encodeURIComponent(path) })
})

it.each([
  [{ tab: 'general' }, '#appearance', undefined, {}],
  [{ tab: 'tokens' }, '', undefined, { panel: 'api-keys' }],
  [{ tab: 'data' }, '', undefined, {}],
  [{}, '#delete', 'data', { panel: 'delete' }],
  [{}, '#security', undefined, {}],
  [{ keep: '1', tab: 'x' }, '#refused-calls', undefined, { keep: '1', panel: 'api-keys' }],
  [{ tab: 'https://example.com' }, '', undefined, {}],
  [{ filter: 'a/b' }, '#name', 'profile', { filter: 'a/b', panel: 'profile' }],
  [{}, '', 'api-keys', { panel: 'api-keys' }],
  [{}, '', 'security', {}],
  [{}, '', 'unknown', {}],
])('leads query %o with anchor %s of page %s to Your account', (query, hash, name, wanted) => {
  expect(accountDestination({ query, hash }, name)).toEqual({ path: '/account', query: wanted, hash })
})

it.each([
  ['/en-US/account?panel=api-keys#x', '/en-US/account/api-keys'],
  ['/base/de-DE/account/?panel=delete', '/base/de-DE/account/delete'],
  ['/en-US/account?panel=unknown', '/en-US/account'],
  ['/en-US/lists/1?panel=api-keys', '/en-US/lists/1'],
  ['/en-US/account/profile/?filter=a%2Fb#name', '/en-US/account/profile/'],
])('a provider returns from %s to %s', (href, path) => {
  expect(providerReturnPath(href)).toBe(path)
})

it('opens CLI setup without loading a session', async () => {
  const state = deps(null)
  const path = '/de-DE/cli'
  expect(await guardSession({ path, fullPath: path }, null, state)).toBeNull()
  expect(state.calls).toBe(0)
})

it.each(['profile', 'security', 'api-keys'])('protects both spellings of %s', async (page) => {
  for (const suffix of ['', '/']) {
    const path = '/en-US/account/' + page + suffix
    const fullPath = path + '?view=details#name'
    const result = await guardSession({ path, fullPath }, null, deps(null))
    expect(result).toEqual({ redirect: '/en-US/login?' + new URLSearchParams({ return_to: fullPath }) })
    expect(safeReturnPath(fullPath, locales)).toBe(fullPath)
  }
})

it.each(locales)('allows the logout destination in %s without an owner', async (locale) => {
  const path = '/' + locale + '/login'
  expect(await guardSession({ path, fullPath: path }, null, { ...deps(null), locale })).toBeNull()
})
