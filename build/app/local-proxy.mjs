// SPDX-License-Identifier: Apache-2.0
// Compose exposes a single browser origin for static files and the account API.
import { createServer, request } from 'node:http'

createServer((req, res) => {
  const api = req.url.startsWith('/api/')
  const upstream = request({
    hostname: api ? 'api' : 'app',
    port: api ? 8080 : 3000,
    method: req.method,
    path: req.url,
    headers: req.headers,
  }, (reply) => {
    res.writeHead(reply.statusCode, reply.headers)
    reply.pipe(res)
  })
  upstream.on('error', () => {
    if (!res.headersSent) res.writeHead(502)
    res.end()
  })
  req.pipe(upstream)
}).listen(3000)
