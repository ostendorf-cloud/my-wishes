// SPDX-License-Identifier: Apache-2.0

import type { Frame } from '@playwright/test'
import { describe, expect, it } from 'vitest'
import { checkRedirect, isAbortedRoot, isMainNavigation } from '../scripts/request-failure.ts'

const root = 'https://example.org/site/'
const english = root + 'en-US/'
const german = root + 'de-DE/'
const locales = [english, german]
const main = {} as Frame
const child = {} as Frame
const request = (url: string, navigation = true, frame = main) => ({
  url: () => url,
  isNavigationRequest: () => navigation,
  frame: () => frame,
})
const aborted = 'net::ERR_ABORTED'

describe('the initial navigation', () => {
  it('only accepts cancellation of the first main-frame document at the exact root', () => {
    const resource = request(root, false)
    const iframe = request(root, true, child)
    const first = request(root)
    const later = request(root)
    const requests = [resource, iframe, first, later]
    const initial = requests.find((entry) => isMainNavigation(entry, main))
    expect(initial).toBe(first)
    expect(requests.map((entry) => isAbortedRoot(entry, initial, root, aborted))).toEqual([
      false,
      false,
      true,
      false,
    ])
  })

  it.each(['https://other.example/site/', 'https://example.org/', root + '?q=1', english, german])(
    'reports an aborted initial request for %s',
    (url) => {
      const first = request(url)
      expect(isAbortedRoot(first, first, root, aborted)).toBe(false)
    },
  )

  it.each([undefined, '', 'net::ERR_BLOCKED_BY_CSP', 'net::ERR_CONNECTION_RESET'])(
    'reports the root failure for %s',
    (error) => {
      const first = request(root)
      expect(isAbortedRoot(first, first, root, error)).toBe(false)
    },
  )
})

describe('the automatic redirect before the explicit locale visits', () => {
  const document = (url: string, status = 200) => ({ url: () => url, status: () => status })

  it.each(locales)('accepts a 200 document at %s', (url) => {
    expect(() => checkRedirect(locales, url, document(url))).not.toThrow()
  })

  it.each([
    [root, null],
    [english, null],
    [english, document(german)],
    [english, document(english, 404)],
    [german, document(german, 500)],
    [root + 'fr/', document(root + 'fr/')],
    [english + '?q=1', document(english + '?q=1')],
  ] as const)('rejects a missing, wrong or unsuccessful redirect at %s', (url, response) => {
    expect(() => checkRedirect(locales, url, response)).toThrow('Expected a language redirect')
  })
})
