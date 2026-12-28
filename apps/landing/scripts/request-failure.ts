// SPDX-License-Identifier: Apache-2.0

import type { Frame, Request, Response } from '@playwright/test'

type Navigation = Pick<Request, 'isNavigationRequest' | 'frame' | 'url'>

export function isMainNavigation(request: Navigation, mainFrame: Frame) {
  return request.isNavigationRequest() && request.frame() === mainFrame
}

// Chromium can cancel the root document after the language script starts the next navigation.
// Only the first main-frame request qualifies, and the automatic redirect must still pass.
export function isAbortedRoot(
  request: Navigation,
  initial: Navigation | undefined,
  root: string,
  errorText: string | undefined,
) {
  return request === initial && request.url() === root && errorText === 'net::ERR_ABORTED'
}

export function checkRedirect(
  destinations: string[],
  currentUrl: string,
  response: Pick<Response, 'url' | 'status'> | null,
) {
  if (!destinations.includes(currentUrl) || response?.url() !== currentUrl || response.status() !== 200) {
    throw new Error(
      `Expected a language redirect to ${destinations.join(' or ')}, got ${currentUrl} (document ${response?.url()}, status ${response?.status()})`,
    )
  }
}
