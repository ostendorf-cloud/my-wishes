// SPDX-License-Identifier: Apache-2.0

export const productName = 'My Wishes'

// Error pages render without app.vue and need the same links.
export function iconLinks(base: string) {
  return [
    { rel: 'icon', type: 'image/svg+xml', href: `${base}favicon.svg` },
    { rel: 'apple-touch-icon', href: `${base}apple-touch-icon.png` },
    { rel: 'manifest', href: `${base}manifest.webmanifest` },
  ]
}
