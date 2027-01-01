// SPDX-License-Identifier: Apache-2.0

import type { AccountPanel } from '#ui/account-page'
import type { Schemas } from '@my-wishes/api-client'
import type { RouteLocation } from 'vue-router'

export type Owner = Schemas['Owner']

export interface GuardDeps {
  /** The active locale code, for example `en-US`. */
  locale: string
  /** All locale codes the app serves. */
  locales: readonly string[]
  /** Returns the signed-in owner, or `null` without a session. Throws for other errors. */
  loadSession: () => Promise<Owner | null>
}

export interface GuardTarget {
  path: string
  fullPath: string
}

/** `null` lets the navigation pass. */
export type GuardResult = null | { redirect: string } | { unavailable: true }

export function loginPath(locale: string): string {
  return `/${locale}/login`
}

/** The path below the locale: `/en-US/login` gives `/login`, `/en-US` gives `/`. */
export function pathBelowLocale(path: string, locales: readonly string[]): string | null {
  const clean = path.replace(/\/+$/, '')
  for (const code of locales) {
    if (clean === `/${code}`) return '/'
    if (clean.startsWith(`/${code}/`)) return clean.slice(code.length + 1)
  }
  return null
}

/** The pages that a person without a session may open. A guest page is one of them. */
function isPublic(below: string): boolean {
  return (
    below === '/account-deletion' ||
    below === '/confirm-email' ||
    below === '/cli' ||
    below === '/login' ||
    below === '/signup' ||
    below.startsWith('/s/')
  )
}

// eslint-disable-next-line no-control-regex
const controlCharacters = /[\u0000-\u001f\u007f]/
const base = 'http://app.invalid'

/**
 * A path of the app is safe to go to after the sign-in: one leading slash, no second slash or
 * backslash, no control character, and not a page for people who are not signed in.
 */
export function safeReturnPath(value: unknown, locales: readonly string[]): string | null {
  if (typeof value !== 'string' || value.length > 512) return null
  if (controlCharacters.test(value) || !/^\/([^/\\].*)?$/.test(value)) return null
  let url: URL
  try {
    url = new URL(value, base)
  } catch {
    return null
  }
  if (url.origin !== base) return null
  const below = pathBelowLocale(url.pathname, locales)
  if (below === null || isPublic(below)) return null
  return value
}

/**
 * Decides where a navigation goes. Without a session every page except the login, the signup and a
 * guest page goes to the login page, and the page the person wanted is kept as `return_to`. A person
 * with a session who opens the login or the signup page goes on to their lists. When the session
 * call fails for another reason than a missing session, the answer is `unavailable`.
 */
export async function guardSession(
  to: GuardTarget,
  returnTo: string | null,
  deps: GuardDeps,
): Promise<GuardResult> {
  const below = pathBelowLocale(to.path, deps.locales)
  // A path outside the locales is the bare share link or a missing page. Neither needs a session.
  if (below === null) return null
  // A guest page never asks the API who the visitor is.
  if (
    below === '/cli' ||
    below === '/account-deletion' ||
    below === '/confirm-email' ||
    below.startsWith('/s/')
  )
    return null
  let owner: Owner | null
  try {
    owner = await deps.loadSession()
  } catch {
    return { unavailable: true }
  }
  if (below === '/login' || below === '/signup') {
    if (owner) return { redirect: safeReturnPath(returnTo, deps.locales) ?? `/${deps.locale}` }
    return null
  }
  if (owner) return null
  const back = safeReturnPath(to.fullPath, deps.locales)
  const query = back ? `?${new URLSearchParams({ return_to: back }).toString()}` : ''
  return { redirect: `${loginPath(deps.locale)}${query}` }
}

/** The token of a bare share path `/s/<token>`, the link format of the share panel, or null. */
export function bareSharePath(path: string, locales: readonly string[]): string | null {
  if (pathBelowLocale(path, locales) !== null) return null
  const match = /^\/s\/([^/]+)\/?$/.exec(path)
  return match?.[1] ?? null
}

const accountPanels: readonly AccountPanel[] = [
  'profile',
  'passkeys',
  'password',
  'second-factor',
  'linked-sign-ins',
  'api-keys',
  'delete',
]

/** The panel of Your account with this name in the address. */
export function accountPanel(name: unknown): AccountPanel | undefined {
  return accountPanels.find((panel) => panel === name)
}

/**
 * Where an address from before Your account leads. `name` is the old page or settings tab. Areas that
 * are now several groups open the page without a panel. The query and the fragment stay.
 */
export function accountDestination(to: Pick<RouteLocation, 'query' | 'hash'>, name?: string) {
  const { tab, ...query } = to.query
  const old = name ?? tab
  const panel =
    old === 'tokens' || to.hash === '#api-tokens' || to.hash === '#refused-calls'
      ? 'api-keys'
      : to.hash === '#delete'
        ? 'delete'
        : accountPanel(old)
  return { path: '/account', query: { ...query, ...(panel && { panel }) }, hash: to.hash }
}

/**
 * The path that a provider returns to. The account library keeps only a path, so a panel goes back
 * through its own address `/account/<panel>`, which opens it again.
 */
export function providerReturnPath(href: string): string {
  const { pathname, searchParams } = new URL(href, base)
  const panel = accountPanel(searchParams.get('panel'))
  return panel && /\/account\/?$/.test(pathname) ? pathname.replace(/\/$/, '') + '/' + panel : pathname
}
