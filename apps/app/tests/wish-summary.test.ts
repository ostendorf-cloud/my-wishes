// SPDX-License-Identifier: Apache-2.0

import type { Schemas } from '@my-wishes/api-client'
import { describe, expect, it } from 'vitest'
import { guestStates, ownerStates } from '../app/utils/wish-summary'

const shared = (over: Partial<Schemas['SharedWish']> = {}): Schemas['SharedWish'] => ({
  id: 'w',
  title: 'Espresso machine',
  description: '',
  url: '',
  shop: '',
  price_cents: 5000,
  currency: 'EUR',
  priority: 1,
  quantity: 1,
  available: 1,
  mine: null,
  pledges: [],
  pledged_cents: 0,
  comments: [],
  has_picture: false,
  image_id: null,
  ...over,
})
const pledge = (amount_cents: number, mine: boolean) => ({ amount_cents, mine, name: '' })

describe('ownerStates', () => {
  it('names nothing for a normal wish', () => {
    expect(ownerStates({ archived: false, priority: 1 })).toEqual([])
  })

  it('names each state, archived first', () => {
    expect(ownerStates({ archived: true, priority: 2 })).toEqual(['archived', 'mostWanted'])
    expect(ownerStates({ archived: true, priority: 0 })).toEqual(['archived', 'idea'])
    expect(ownerStates({ archived: false, priority: 0 })).toEqual(['idea'])
  })

  it('does not look at what a guest did', () => {
    const wish = { archived: false, priority: 2 }
    const leaked = {
      ...wish,
      available: 0,
      mine: { quantity: 1, name: 'Mia' },
      pledges: [pledge(5000, true)],
      pledged_cents: 5000,
    }
    expect(ownerStates(leaked)).toEqual(ownerStates(wish))
  })
})

describe('guestStates', () => {
  it('names nothing for an open wish, and no idea', () => {
    expect(guestStates(shared())).toEqual([])
    expect(guestStates(shared({ priority: 0 }))).toEqual([])
  })

  it('names each state alone', () => {
    expect(guestStates(shared({ priority: 2 }))).toEqual(['mostWanted'])
    expect(guestStates(shared({ available: 0 }))).toEqual(['taken'])
    expect(guestStates(shared({ quantity: 2, mine: { quantity: 1, name: '', state: 'reserved' } }))).toEqual([
      'mine',
    ])
    expect(guestStates(shared({ pledged_cents: 2000, pledges: [pledge(2000, true)] }))).toEqual([
      'minePledge',
    ])
    expect(guestStates(shared({ pledged_cents: 2000, pledges: [pledge(2000, false)] }))).toEqual([])
    expect(guestStates(shared({ pledged_cents: 5000, pledges: [pledge(5000, false)] }))).toEqual(['funded'])
  })

  it('puts what this guest did first', () => {
    expect(
      guestStates(
        shared({
          priority: 2,
          available: 0,
          mine: { quantity: 1, name: '', state: 'reserved' },
          pledged_cents: 5000,
          pledges: [pledge(5000, true)],
        }),
      ),
    ).toEqual(['minePledge', 'mine', 'funded', 'taken', 'mostWanted'])
  })
})
