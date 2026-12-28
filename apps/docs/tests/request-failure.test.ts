// SPDX-License-Identifier: Apache-2.0

import assert from 'node:assert/strict'
import { test } from 'node:test'
import { isAbortedPayload } from '../scripts/request-failure.ts'

test('only ignore cancellations of Nuxt payloads', () => {
  const payload = 'https://example.org/docs/en-US/guide/_payload.json?abc'
  assert.equal(isAbortedPayload(payload, 'net::ERR_ABORTED'), true)
  assert.equal(isAbortedPayload(payload, 'net::ERR_BLOCKED_BY_CSP'), false)
  assert.equal(isAbortedPayload(payload, 'net::ERR_CONNECTION_RESET'), false)
  assert.equal(isAbortedPayload(payload, undefined), false)
  assert.equal(isAbortedPayload('https://example.org/app.js', 'net::ERR_ABORTED'), false)
})
