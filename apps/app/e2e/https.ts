// SPDX-License-Identifier: Apache-2.0
import { execFileSync } from 'node:child_process'
import { createHash, X509Certificate } from 'node:crypto'
import { request } from 'node:http'
import { createServer } from 'node:https'
import { chromium, type Page } from '@playwright/test'
import { apiOrigin } from './fixtures'

// Trust only this test server's ephemeral public key in an isolated Chromium process.
export async function secureApp(app: string, run: (page: Page) => Promise<void>) {
  const pem = execFileSync(
    'openssl',
    [
      'req',
      '-new',
      '-x509',
      '-newkey',
      'ec',
      '-pkeyopt',
      'ec_paramgen_curve:prime256v1',
      '-nodes',
      '-subj',
      '/CN=localhost',
      '-addext',
      'subjectAltName=IP:127.0.0.1',
      '-days',
      '1',
      '-keyout',
      '-',
      '-out',
      '-',
    ],
    { stdio: ['ignore', 'pipe', 'ignore'] },
  )
  const key = new X509Certificate(pem).publicKey.export({ type: 'spki', format: 'der' })
  const pin = createHash('sha256').update(key).digest('base64')
  const browser = await chromium.launch({ args: ['--ignore-certificate-errors-spki-list=' + pin] })
  let origin = ''
  const server = createServer({ key: pem, cert: pem }, (req, res) => {
    const path = req.url ?? '/'
    if (path === '/config.json') return void res.end(JSON.stringify({ api_url: '' }))
    if (req.method !== 'GET' && req.headers.origin !== origin) return void res.writeHead(403).end()
    const headers = {
      ...req.headers,
      origin: app,
      cookie: req.headers.cookie?.replaceAll('__Host-wishlist_', 'wishlist_') ?? '',
    }
    const upstream = request(
      (path.startsWith('/api/') ? apiOrigin : app) + path,
      { method: req.method, headers },
      (reply) => {
        const cookies = reply.headers['set-cookie']
        if (cookies)
          reply.headers['set-cookie'] = cookies.map(
            (value) => value.replace(/^wishlist_/, '__Host-wishlist_') + '; Secure',
          )
        res.writeHead(reply.statusCode ?? 502, reply.headers)
        reply.pipe(res)
      },
    )
    upstream.on('error', () => res.writeHead(502).end())
    req.pipe(upstream)
  })
  try {
    await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve))
    const address = server.address()
    if (!address || typeof address === 'string') throw new Error('Missing test port')
    origin = 'https://127.0.0.1:' + address.port
    await run(await browser.newPage({ baseURL: origin }))
  } finally {
    await browser.close()
    server.close()
  }
}
