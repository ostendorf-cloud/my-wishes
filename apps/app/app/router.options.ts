// SPDX-License-Identifier: Apache-2.0

import type { RouterConfig } from '@nuxt/schema'
// This file replaces the scroll behavior of Nuxt. Nuxt exports it under no other name.
import defaults from '#app/../pages/runtime/router.options'

/** The section of Your account that the account menu and old bookmarks lead to. */
const section = 'appearance'

// Your account is short until the account has loaded. Nuxt scrolls before that, so it misses the section
// in the address and loses the position on Back. On this page the router waits for the content.
export default {
  async scrollBehavior(to, from, saved) {
    const router = useRouter()
    const found = await defaults.scrollBehavior!(to, from, saved)
    if (!/^\/[^/]+\/account\/?$/.test(to.path)) return found
    // A panel opens above the page, which stays where it is.
    if (to.path === from.path && to.query.panel) return saved ?? false
    const position = saved ?? found
    if (!position) return false
    await shown(() => router.currentRoute.value !== to)
    if (saved || to.hash !== '#' + section) return position
    const target = router.currentRoute.value === to && document.getElementById(section)
    if (target) {
      // The next Tab goes on from here and not from the menu at the top.
      target.focus({ preventScroll: true })
      // Keeps the scroll margin of the section, which leaves room for its title.
      target.scrollIntoView()
    }
    return false
  },
} satisfies RouterConfig

/** Waits until the section is on the page and no menu is open, or until the person has left. */
async function shown(left: () => boolean) {
  const done = () =>
    left() || (!!document.getElementById(section) && !document.querySelector('[role="menu"]'))
  if (!done())
    await new Promise<void>((resolve) => {
      const observer = new MutationObserver(() => {
        if (!done()) return
        observer.disconnect()
        resolve()
      })
      observer.observe(document.body, { childList: true, subtree: true })
    })
  // A closed menu gives the focus back to its button in a timer of its own, which scrolls to the top.
  await new Promise((resolve) => setTimeout(resolve))
}
