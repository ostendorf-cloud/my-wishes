// SPDX-License-Identifier: Apache-2.0

/** The view of the wishes that this browser remembers. Only a choice of the person writes to the storage. */
export function useWishView() {
  const view = ref<WishView>(storedView())
  return computed<WishView>({
    get: () => view.value,
    set: (next) => {
      view.value = next
      try {
        window.localStorage.setItem(wishViewKey, next)
      } catch {
        // The browser blocks the storage. The choice holds until the page is left.
      }
    },
  })
}

function storedView(): WishView {
  try {
    return parseWishView(window.localStorage.getItem(wishViewKey))
  } catch {
    return parseWishView(null)
  }
}
