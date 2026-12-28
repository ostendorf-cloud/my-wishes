// SPDX-License-Identifier: Apache-2.0

export const productName = 'My Wishes'

// Error pages render without app.vue and need the same links.
export function iconLinks(base: string) {
  return [
    { rel: 'icon' as const, type: 'image/svg+xml', href: `${base}favicon.svg` },
    { rel: 'apple-touch-icon' as const, href: `${base}apple-touch-icon.png` },
    { rel: 'manifest' as const, href: `${base}manifest.webmanifest` },
  ]
}
