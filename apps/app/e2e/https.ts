// SPDX-License-Identifier: Apache-2.0
import { execFileSync } from 'node:child_process'
import { createHash, X509Certificate } from 'node:crypto'
import { request } from 'node:http'
import { createServer } from 'node:https'
import { chromium, type Page } from '@playwright/test'
import { apiOrigin } from './fixtures'

// Trust only this test server's ephemeral public key in an isolated Chromium process.
export async function secureApp(app: string, run: (page: Page) => Promise<void>, separate = false) {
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
      'subjectAltName=IP:127.0.0.1,DNS:app.wishes.test,DNS:api.wishes.test',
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
  const browser = await chromium.launch({
    args: [
      '--host-resolver-rules=MAP *.wishes.test 127.0.0.1',
      '--no-proxy-server',
      '--ignore-certificate-errors-spki-list=' + pin,
    ],
  })
  let origin = ''
  let api = ''
  const server = createServer({ key: pem, cert: pem }, (req, res) => {
    const path = req.url ?? '/'
    const isAPI = separate && 'https://' + req.headers.host === api
    if (path === '/config.json') return void res.end(JSON.stringify({ api_url: api }))
    if (req.method !== 'GET' && req.headers.origin !== origin) return void res.writeHead(403).end()
    const headers = {
      ...req.headers,
      origin: app,
      cookie: req.headers.cookie?.replaceAll('__Host-', '') ?? '',
    }
    const upstream = request(
      isAPI
        ? apiOrigin + path
        : !separate && path.startsWith('/api/')
          ? apiOrigin + path.slice(4)
          : app + path,
      { method: req.method, headers },
      (reply) => {
        if (isAPI) reply.headers['access-control-allow-origin'] = origin
        const cookies = reply.headers['set-cookie']
        if (cookies) reply.headers['set-cookie'] = cookies.map((value) => '__Host-' + value + '; Secure')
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
    origin = (separate ? 'https://app.wishes.test:' : 'https://127.0.0.1:') + address.port
    if (separate) api = 'https://api.wishes.test:' + address.port
    const context = await browser.newContext({ baseURL: origin })
    await run(await context.newPage())
  } finally {
    await browser.close()
    server.close()
  }
}
