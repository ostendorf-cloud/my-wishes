// SPDX-License-Identifier: Apache-2.0

import { once } from 'node:events'
import { createServer } from 'node:net'
import { expect, it } from 'vitest'
import { screenshotPorts } from '../scripts/screenshot-ports'

it('releases two distinct loopback ports for the screenshot servers', async () => {
  const { E2E_API_PORT, E2E_APP_PORT } = await screenshotPorts()
  expect(E2E_API_PORT).not.toBe(E2E_APP_PORT)
  await using api = createServer()
  await using app = createServer()
  for (const [server, port] of [
    [api, E2E_API_PORT],
    [app, E2E_APP_PORT],
  ] as const) {
    expect(Number(port)).toBeGreaterThan(0)
    server.listen(Number(port), '127.0.0.1')
    await once(server, 'listening')
  }
})
