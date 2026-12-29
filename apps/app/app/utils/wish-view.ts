// SPDX-License-Identifier: Apache-2.0

/** The ways to show the wishes of a list. The first one is the default. */
export const wishViews = ['list', 'tiles', 'compact'] as const
export type WishView = (typeof wishViews)[number]

/** The key of the choice in the local storage. It holds for every list, of an owner and of a guest. */
export const wishViewKey = 'wish-view'

/** The stored choice, or the list for anything unknown. */
export function parseWishView(value: unknown): WishView {
  return wishViews.find((view) => view === value) ?? 'list'
}
