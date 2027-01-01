// SPDX-License-Identifier: Apache-2.0
import { readCsrfToken } from '@my-wishes/api-client'

export function browserTransport(base: string, origin: string, cookie: string) {
  const crossOrigin = new URL(base).origin !== origin
  const send: typeof fetch = async (input, init) => {
    const before = readCsrfToken(document.cookie)
    const response = await fetch(input, { ...init, redirect: 'error' })
    const value = response.headers.get('X-CSRF-Token')
    // A delayed response must not restore the previous tab's session proof.
    if (crossOrigin && value !== null && before === readCsrfToken(document.cookie)) {
      const secure = origin.startsWith('https:') ? '; Secure' : ''
      document.cookie = `${cookie}=${encodeURIComponent(value)}; Path=/; SameSite=Strict${secure}${value ? '' : '; Max-Age=0'}`
    }
    return response
  }
  async function account(request: Request) {
    const url = new URL(request.url)
    if (url.origin !== origin || !url.pathname.startsWith('/api/'))
      throw new TypeError('Invalid account address')
    // A streaming request body requires HTTP/2 in Chromium, and Firefox before 162 has no Request.body.
    const body = await request.arrayBuffer()
    return send(base + url.pathname.slice(4) + url.search, {
      method: request.method,
      headers: request.headers,
      signal: request.signal,
      body: body.byteLength ? body : undefined,
      mode: 'cors',
      credentials: 'include',
      redirect: 'error',
      cache: 'no-store',
    })
  }
  return { send, account }
}
