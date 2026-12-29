// SPDX-License-Identifier: Apache-2.0

import { once } from 'node:events'
import { createServer, type Server } from 'node:net'

async function listen(server: Server) {
  server.listen(0, '127.0.0.1')
  await once(server, 'listening')
  const address = server.address()
  if (!address || typeof address === 'string') throw new Error('Expected a TCP port')
  return String(address.port)
}

export async function screenshotPorts() {
  // Keep the first socket bound until the OS has selected a different port for the second.
  await using api = createServer()
  await using app = createServer()
  return { E2E_API_PORT: await listen(api), E2E_APP_PORT: await listen(app) }
}
