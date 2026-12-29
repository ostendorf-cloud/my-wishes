// SPDX-License-Identifier: Apache-2.0

const ownerStateKeys: Record<OwnerState, string> = {
  archived: messageKey('wish.archivedBadge'),
  mostWanted: messageKey('wish.mostWanted'),
  idea: messageKey('wish.idea'),
}
const guestStateKeys: Record<GuestState, string> = {
  minePledge: messageKey('guest.pledgeMine'),
  mine: messageKey('guest.mineShort'),
  funded: messageKey('guest.funded'),
  taken: messageKey('guest.taken'),
  mostWanted: messageKey('wish.mostWanted'),
}

/** What the tiles and the lines show of a wish. The owner and the guest each have their own function. */
export function useWishSummary() {
  const { t, locale } = useI18n()
  const { $settings } = useNuxtApp()
  const imageSrc = useImageUrl()

  const price = (wish: { price_cents: number | null; currency: string }) =>
    wish.price_cents === null ? null : formatPrice(wish.price_cents, wish.currency, locale.value)

  function ownerSummary(wish: Schemas['Wish']): WishSummary {
    let pictureSrc: string | null = null
    if (wish.has_picture) pictureSrc = ownerPictureUrl($settings.api_url, wish.id, wish.updated_at)
    else if (wish.image_id) pictureSrc = imageSrc(wish.image_id)
    return {
      title: wish.title,
      price: price(wish),
      pictureSrc,
      states: ownerStates(wish).map((state) => t(ownerStateKeys[state])),
    }
  }

  function guestSummary(wish: Schemas['SharedWish'], token: string): WishSummary {
    let pictureSrc: string | null = null
    if (wish.has_picture) pictureSrc = sharedPictureUrl($settings.api_url, token, wish.id)
    else if (wish.image_id) pictureSrc = imageSrc(wish.image_id, token)
    return {
      title: wish.title,
      price: price(wish),
      pictureSrc,
      states: guestStates(wish).map((state) => t(guestStateKeys[state])),
    }
  }

  return { ownerSummary, guestSummary }
}
