// SPDX-License-Identifier: Apache-2.0
import { fileURLToPath } from 'node:url'
import type { Page, TestInfo } from '@playwright/test'
import {
  checkAccountPlacement,
  checkLayout,
  checkLayoutCoverage,
} from '@ostendorf-cloud/ui/scripts/layout.mjs'
import { expect, test } from './fixtures.ts'
import { layoutViews, prepareView, readyView, seedLayout, themes, type LayoutView } from './layout.ts'

// Measures every page, panel and state with long content. German has the longer words. A failure names
// the page and the element, and leaves a picture of each affected width in the test output.
const locale = 'de-DE'
const placeholder = { list: 'list', emptyList: 'empty', wish: 'wish', token: 'token', closedToken: 'closed' }
const views = layoutViews(locale, placeholder)
const pages = fileURLToPath(new URL('../app/pages', import.meta.url))

function coverage(measured: LayoutView[]) {
  const routes: Record<string, string> = {}
  for (const { file, url } of views) if (file) routes[file] ??= new URL(url, 'http://localhost').pathname
  checkLayoutCoverage(
    pages,
    measured.map(({ url }) => url),
    {
      routes,
      exceptions: {
        'account/[panel].vue': 'Only leads to the panel of /account. settings.spec.ts opens it.',
        'settings.vue': 'Only leads old bookmarks to /account. settings.spec.ts opens it.',
        'settings-data.vue': 'Only leads old bookmarks to /account. settings.spec.ts opens it.',
        'tokens/index.vue': 'Only leads old bookmarks to /account. settings.spec.ts opens it.',
      },
    },
  )
}

test('the list of measured pages is complete', () => {
  coverage(views)
  for (const { file } of views) {
    if (!file) continue
    expect(() => coverage(views.filter((view) => view.file !== file))).toThrow(
      'Missing measured page /' + (file === 'account/return.vue' ? '' : locale),
    )
  }
})

/** Shows the affected widths and themes again. All of them when the failure names none. */
async function captureFailure(page: Page, view: LayoutView, error: unknown, testInfo: TestInfo) {
  const affected = new Set<string>()
  for (const match of String(error).matchAll(/ (\d+)px (light|dark) /g))
    affected.add(match[2] + ' ' + match[1])
  if (!affected.size) {
    for (const theme of themes) for (const width of [390, 1280, 1920, 2560]) affected.add(theme + ' ' + width)
  }
  for (const theme of themes) {
    const widths = [...affected]
      .filter((key) => key.startsWith(theme))
      .map((key) => Number(key.split(' ')[1]))
    if (!widths.length) continue
    await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
    await page.goto(view.url)
    // The page may fail to get ready. The picture then shows what it shows.
    await readyView(page, view, theme).catch(() => {})
    for (const width of widths) {
      await page.setViewportSize({ width, height: 900 })
      await page.screenshot({
        path: testInfo.outputPath(`${view.name}-${theme}-${width}.png`),
        fullPage: true,
      })
    }
  }
}

test.describe('the layout of', () => {
  // The unknown guest link answers 404, and Nuxt logs the error of a missing page.
  test.use({ allowStatuses: [404], allowErrors: ['NUXT_E1005'] })
  for (const { name } of views) {
    test(name, async ({ page, baseURL }, testInfo) => {
      const view = layoutViews(locale, await seedLayout(page, baseURL!)).find((v) => v.name === name)!
      await prepareView(page, view)
      try {
        await checkLayout(page, [view.url], (current, _url, theme) => readyView(current, view, theme))
        if (view.signedIn) await checkAccountPlacement(page)
      } catch (error) {
        await captureFailure(page, view, error, testInfo).catch((reason: unknown) =>
          console.error('No pictures of the failure:', reason),
        )
        throw error
      }
    })
  }
})

test('the open wish takes its new width at once when motion is reduced', async ({ page, baseURL }) => {
  const view = layoutViews(locale, await seedLayout(page, baseURL!)).find((v) => v.name === 'list-wish-open')!
  await prepareView(page, view)
  await page.emulateMedia({ colorScheme: 'light', reducedMotion: 'reduce' })
  await page.setViewportSize({ width: 390, height: 900 })
  await page.goto(view.url)
  await readyView(page, view, 'light')
  // A slow clock for animations keeps a transition of the width running while it is measured.
  const devtools = await page.context().newCDPSession(page)
  await devtools.send('Animation.enable')
  await devtools.send('Animation.setPlaybackRate', { playbackRate: 0.001 })
  await page.setViewportSize({ width: 1920, height: 900 })
  await expect.poll(() => page.evaluate(() => window.innerWidth)).toBe(1920)
  const width = await page.getByRole('dialog').evaluate(async (element) => {
    await new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve)))
    return (element as HTMLElement).offsetWidth
  })
  expect(width).toBe(672)
})
