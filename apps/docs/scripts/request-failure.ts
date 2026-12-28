// SPDX-License-Identifier: Apache-2.0

export function isAbortedPayload(url: string, errorText: string | undefined) {
  // Focusing the release link starts adjacent page prefetches. Navigating away can cancel them.
  return errorText === 'net::ERR_ABORTED' && new URL(url).pathname.endsWith('/_payload.json')
}
