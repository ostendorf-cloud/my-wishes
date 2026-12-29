// SPDX-License-Identifier: Apache-2.0

function pageLocation(location: string): string {
  const [page = ''] = location.split('#', 1)
  return page.replace(/^([^?]*)\/(?=\?|$)/, '$1')
}

export function sameStartupPage(left: string, right: string): boolean {
  return pageLocation(left) === pageLocation(right)
}

export function mergeStartupHash(to: string, currentLocation: string, currentHash: string): string {
  if (!currentHash || to.includes('#') || !sameStartupPage(to, currentLocation)) return to
  return to + currentHash
}
