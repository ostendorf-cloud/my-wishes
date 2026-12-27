// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'
import { loadSettings, parseSettings, SettingsError } from '../app/utils/runtime-settings'

describe('parseSettings', () => {
  it('reads the address of the API and the legal links', () => {
    expect(
      parseSettings({
        api_url: 'http://localhost:8080/',
        imprint_url: 'https://example.com/imprint',
        privacy_url: 'https://example.com/privacy',
      }),
    ).toEqual({
      api_url: 'http://localhost:8080',
      imprint_url: 'https://example.com/imprint',
      privacy_url: 'https://example.com/privacy',
      docs_url: null,
    })
  })

  it.each([
    ['https://docs.example.com', 'https://docs.example.com'],
    ['https://docs.example.com/', 'https://docs.example.com'],
    ['https://example.com/my-wishes/docs/', 'https://example.com/my-wishes/docs'],
    ['', null],
  ])('reads the address of the documentation %s', (docs_url, expected) => {
    expect(parseSettings({ docs_url }).docs_url).toBe(expected)
  })

  it('takes an empty address of the API as the same host', () => {
    expect(parseSettings({ api_url: '' }).api_url).toBe('')
    expect(parseSettings({}).api_url).toBe('')
  })

  it('leaves out a link that is empty', () => {
    expect(parseSettings({ api_url: '', imprint_url: '', privacy_url: null })).toMatchObject({
      imprint_url: null,
      privacy_url: null,
    })
  })

  it.each([
    ['not an object', 'text'],
    ['an API address that is not a URL', { api_url: 'nope' }],
    ['an API address with another scheme', { api_url: 'ftp://example.com' }],
    ['a script link', { api_url: '', imprint_url: 'javascript:alert(1)' }],
    ['a link that is not a URL', { api_url: '', privacy_url: 'x' }],
    ['a documentation address with another scheme', { docs_url: 'ftp://docs.example.com' }],
  ])('refuses %s', (_name, value) => {
    expect(() => parseSettings(value)).toThrow(SettingsError)
  })
})

describe('loadSettings', () => {
  it('loads config.json below the base path and never from the cache', async () => {
    let seen: { url: string; init?: RequestInit } | undefined
    const fake = (async (url: string, init?: RequestInit) => {
      seen = { url, init }
      return new Response(JSON.stringify({ api_url: 'https://example.com' }))
    }) as unknown as typeof fetch
    expect((await loadSettings(fake, '/app/')).api_url).toBe('https://example.com')
    expect(seen?.url).toBe('/app/config.json')
    expect(seen?.init?.cache).toBe('no-store')
  })

  it('fails when the file is missing', async () => {
    const fake = (async () => new Response('', { status: 404 })) as unknown as typeof fetch
    await expect(loadSettings(fake)).rejects.toThrow('status 404')
  })
})
