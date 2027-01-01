// SPDX-License-Identifier: Apache-2.0
import { afterEach, expect, it, vi } from 'vitest'
import { browserTransport } from '../app/utils/browser-transport'

const origin = 'https://app.example.test'
const api = 'https://api.example.test'
const cookie = '__Host-wishlist_csrf'
afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

it('copies, replaces and removes only a cross-origin proof', async () => {
  const doc = { cookie: '' }
  vi.stubGlobal('document', doc)
  for (const value of ['first', 'next', '']) {
    vi.stubGlobal('fetch', async () => new Response(null, { headers: { 'X-CSRF-Token': value } }))
    await browserTransport(api, origin, cookie).send(api + '/me')
    expect(doc.cookie).toBe(
      cookie + '=' + value + '; Path=/; SameSite=Strict; Secure' + (value ? '' : '; Max-Age=0'),
    )
  }
  doc.cookie = 'original'
  await browserTransport(origin + '/api', origin, cookie).send(origin + '/api/me')
  expect(doc.cookie).toBe('original')
})

it('buffers account writes and refuses foreign requests', async () => {
  vi.stubGlobal('document', { cookie: '' })
  const send = vi.fn(async (url: string, init: RequestInit) => {
    init.signal?.throwIfAborted()
    expect(url).toBe(api + '/v1/sessions?q=1')
    expect(init).toMatchObject({
      method: 'POST',
      credentials: 'include',
      mode: 'cors',
      redirect: 'error',
      cache: 'no-store',
    })
    expect(new TextDecoder().decode(init.body as ArrayBuffer)).toBe('body')
    return new Response()
  })
  vi.stubGlobal('fetch', send)
  const { account } = browserTransport(api, origin, cookie)
  await account(new Request(origin + '/api/v1/sessions?q=1', { method: 'POST', body: 'body' }))
  for (const url of [api + '/api/v1', origin + '/api-other'])
    await expect(account(new Request(url))).rejects.toThrow(TypeError)
  expect(send).toHaveBeenCalledTimes(1)
  await expect(
    account(new Request(origin + '/api/v1', { signal: AbortSignal.abort() })),
  ).rejects.toMatchObject({ name: 'AbortError' })
})

it.each([api, origin + '/api'])(
  'keeps account bodies for %s in browsers without Request.body',
  async (base) => {
    vi.stubGlobal('document', { cookie: '' })
    vi.spyOn(Request.prototype, 'body', 'get').mockReturnValue(undefined as unknown as Request['body'])
    const sent: [string | undefined, string | undefined][] = []
    vi.stubGlobal('fetch', async (_url: string, init: RequestInit) => {
      const body = init.body as ArrayBuffer | undefined
      sent.push([init.method, body && new TextDecoder().decode(body)])
      return new Response()
    })
    const { account } = browserTransport(base, origin, cookie)
    const url = origin + '/api/v1/sessions'
    await account(new Request(url, { method: 'POST', body: '{"email":"a"}' }))
    await account(new Request(url, { method: 'DELETE' }))
    await account(new Request(url))
    expect(sent).toEqual([
      ['POST', '{"email":"a"}'],
      ['DELETE', undefined],
      ['GET', undefined],
    ])
  },
)
