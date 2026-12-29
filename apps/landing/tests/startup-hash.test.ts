// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'
import { mergeStartupHash } from '../shared/startup-hash'

describe('mergeStartupHash', () => {
  it.each([
    ['/en-US/', '/en-US/', '#main', '/en-US/#main'],
    ['/en-US', '/en-US/#old', '#main', '/en-US#main'],
    ['/de-DE/?q=a', '/de-DE?q=a', '#a%20b', '/de-DE/?q=a#a%20b'],
    ['/en-US/#other', '/en-US/', '#main', '/en-US/#other'],
    ['/en-US/#', '/en-US/', '#main', '/en-US/#'],
    ['/en-US/', '/en-US/#old', '', '/en-US/'],
    ['/de-DE/', '/en-US/', '#main', '/de-DE/'],
    ['/?q=a', '/?q=b', '#main', '/?q=a'],
    ['/?q=a/', '/?q=a', '#main', '/?q=a/'],
  ])('replaces %s from %s with live hash "%s" as %s', (to, current, hash, expected) => {
    expect(mergeStartupHash(to, current, hash)).toBe(expected)
  })
})
