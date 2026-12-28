// SPDX-License-Identifier: Apache-2.0

import { readFile } from 'node:fs/promises'
import { expect, type Page } from '@playwright/test'

export async function expectIcons(page: Page, at: (path: string) => string, app = false) {
  async function link(rel: string, file: string) {
    const element = page.locator(`link[rel="${rel}"]`)
    await expect(element).toHaveCount(1)
    expect(await element.evaluate((node: HTMLLinkElement) => node.href)).toBe(at('/' + file))
  }

  async function asset(file: string, type: string) {
    const url = at('/' + file)
    const response = await page.request.get(url)
    expect(response.url()).toBe(url)
    expect(response.status()).toBe(200)
    expect(response.headers()['content-type']).toContain(type)
    return response.body()
  }

  async function png(file: string, size: number) {
    const bytes = await asset(file, 'image/png')
    expect(bytes.toString('hex', 0, 8)).toBe('89504e470d0a1a0a')
    expect([bytes.readUInt32BE(16), bytes.readUInt32BE(20)]).toEqual([size, size])
    const opaque = await page.evaluate(
      async (url) => {
        const image = new Image()
        image.src = url
        await image.decode()
        const canvas = new OffscreenCanvas(image.width, image.height)
        const context = canvas.getContext('2d')!
        context.drawImage(image, 0, 0)
        const { data } = context.getImageData(0, 0, image.width, image.height)
        for (let i = 3; i < data.length; i += 4) {
          if (data[i] !== 255) return false
        }
        return true
      },
      at('/' + file),
    )
    expect(opaque, file + ' must have an opaque background').toBe(true)
    return bytes
  }

  const original = (file: string) => readFile(new URL('../../landing/public/' + file, import.meta.url))
  await link('icon', 'favicon.svg')
  expect(await asset('favicon.svg', 'image/svg+xml')).toEqual(await original('favicon.svg'))
  await link('apple-touch-icon', 'apple-touch-icon.png')
  expect(await png('apple-touch-icon.png', 180)).toEqual(await original('apple-touch-icon.png'))

  if (!app) return
  await link('manifest', 'manifest.webmanifest')
  const url = at('/manifest.webmanifest')
  const response = await page.request.get(url)
  expect(response.status()).toBe(200)
  expect(response.url()).toBe(url)
  const manifest = await response.json()
  expect(manifest).toMatchObject({ name: 'My Wishes', short_name: 'My Wishes', start_url: './' })
  expect(new URL(manifest.start_url, url).href).toBe(at('/'))
  expect(manifest.icons).toHaveLength(2)
  for (const size of [192, 512]) {
    const file = `icon-${size}.png`
    const icon = manifest.icons.find((item: { sizes: string }) => item.sizes === `${size}x${size}`)
    expect(icon).toMatchObject({ type: 'image/png', src: './' + file })
    expect(new URL(icon.src, url).href).toBe(at('/' + file))
    await png(file, size)
  }
}
