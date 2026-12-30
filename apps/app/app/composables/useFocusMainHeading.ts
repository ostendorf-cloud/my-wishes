// SPDX-License-Identifier: Apache-2.0

/** After a navigation to another page, focus moves to the main heading. */
export function useFocusMainHeading() {
  const route = useRoute()
  watch(
    () => route.path,
    async () => {
      await nextTick()
      const heading = document.querySelector<HTMLElement>('main h1')
      if (!heading) return
      heading.tabIndex = -1
      heading.focus({ preventScroll: true })
    },
  )
}
