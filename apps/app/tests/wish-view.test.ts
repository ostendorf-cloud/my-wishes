// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'
import { parseWishView } from '../app/utils/wish-view'

describe('parseWishView', () => {
  it.each(['list', 'tiles', 'compact'])('keeps %s', (value) => {
    expect(parseWishView(value)).toBe(value)
  })

  it.each([null, undefined, '', 'cards', 'Tiles', 1])('shows the list for %s', (value) => {
    expect(parseWishView(value)).toBe('list')
  })
})
