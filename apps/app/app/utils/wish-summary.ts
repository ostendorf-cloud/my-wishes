// SPDX-License-Identifier: Apache-2.0
import type { Schemas } from '@my-wishes/api-client'
import { pledgeState } from './pledge'

/** What a tile or a line shows of a wish. The details show the rest. */
export interface WishSummary {
  title: string
  price: string | null
  pictureSrc: string | null
  /** The translated states, the most important one first. */
  states: string[]
}

export type OwnerState = 'archived' | 'mostWanted' | 'idea'
export type GuestState = 'minePledge' | 'mine' | 'funded' | 'taken' | 'mostWanted'

/** The states of a wish for its owner. They come from what the owner wrote and from nothing a guest did. */
export function ownerStates(wish: Pick<Schemas['Wish'], 'archived' | 'priority'>): OwnerState[] {
  const states: OwnerState[] = []
  if (wish.archived) states.push('archived')
  if (wish.priority === 2) states.push('mostWanted')
  if (wish.priority === 0) states.push('idea')
  return states
}

/** The states of a wish for a guest. What this guest did comes first. */
export function guestStates(wish: Schemas['SharedWish']): GuestState[] {
  const pledge = pledgeState(wish)
  const states: GuestState[] = []
  if (pledge.own !== null) states.push('minePledge')
  if (wish.mine) states.push('mine')
  if (pledge.funded) states.push('funded')
  if (wish.available === 0) states.push('taken')
  if (wish.priority === 2) states.push('mostWanted')
  return states
}
