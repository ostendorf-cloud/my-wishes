// SPDX-License-Identifier: Apache-2.0

// Loads the documentation site from a running docs image in Chromium, in both languages, searches
// it, checks the icon link, and fails on a Content-Security-Policy violation, on a page error, on a
// failed request or on a request to another origin. The site must work with no call outside its own
// origin. Loading the pages must set no cookie.
//
// Usage: node scripts/image-csp.ts <site url>
import { chromium } from '@playwright/test'
import { expectFooterVersion } from '../../app/e2e/footer-version.ts'
import { isAbortedPayload } from './request-failure.ts'

const siteUrl = process.argv[2]
if (!siteUrl) {
  console.error('usage: node scripts/image-csp.ts <site url>')
  process.exit(2)
}
const origin = new URL(siteUrl).origin
// The site may live below a path, such as /docs. The paths below are paths of the site.
const base = new URL(siteUrl).pathname.replace(/\/+$/, '')
const at = (path: string) => new URL(base + path, siteUrl).href

const problems: string[] = []
const browser = await chromium.launch()
try {
  const page = await browser.newPage({ colorScheme: 'light' })
  await page.addInitScript(() => {
    document.addEventListener('securitypolicyviolation', (event) => {
      console.error(`CSP violation: ${event.violatedDirective} ${event.blockedURI}`)
    })
  })
  page.on('console', (message) => {
    if (message.type() !== 'error') return
    problems.push(`console error: ${message.text()}`)
  })
  page.on('pageerror', (error) => problems.push(`page error: ${error.message}`))
  page.on('requestfailed', (request) => {
    if (isAbortedPayload(request.url(), request.failure()?.errorText)) return
    problems.push(`request failed: ${request.url()}`)
  })
  // The console names no address for a status of 404, so the answer is checked here.
  page.on('response', (response) => {
    if (response.status() >= 400) problems.push(`${response.url()} answered ${response.status()}`)
  })
  page.on('request', (request) => {
    const url = request.url()
    if (!url.startsWith('data:') && !url.startsWith('blob:') && new URL(url).origin !== origin) {
      problems.push(`request to another origin: ${url}`)
    }
  })

  // The root of the site and of each language leads to the first page of Getting started, and so
  // does the old address of that page.
  const oldPage = '/en-US/getting-started/what-is-wishlist' // name-ok: the old address, which redirects
  const redirects: Record<string, string> = {
    '/': '/en-US/getting-started/what-is-my-wishes',
    '/en-US': '/en-US/getting-started/what-is-my-wishes',
    '/de-DE': '/de-DE/getting-started/what-is-my-wishes',
    [oldPage]: '/en-US/getting-started/what-is-my-wishes',
  }
  for (const path of [
    '/',
    '/en-US',
    '/de-DE',
    oldPage,
    '/en-US/guides/share-a-guest-link',
    '/de-DE/concepts/the-owner-never-sees-what-guests-took',
    '/en-US/api/auth/login',
  ]) {
    const response = await page.goto(at(path), { waitUntil: 'networkidle' })
    if (response?.status() !== 200) problems.push(`${path} answered ${response?.status()}`)
    const header = response?.headers()['content-security-policy'] ?? ''
    const target = redirects[path]
    // A page has hashes for its inline scripts. A redirect page has no script at all.
    const wanted = target
      ? "script-src 'self' 'wasm-unsafe-eval'"
      : "script-src 'self' 'wasm-unsafe-eval' 'sha256-"
    if (!header.includes(wanted)) problems.push(`${path}: the policy lacks ${wanted}`)
    if (target) {
      // static-server sends a page without a trailing slash to the folder address.
      await page.waitForURL(`**${base}${target}{,/}`, { timeout: 10_000 })
      await page.waitForLoadState('networkidle')
    }
    if (path === '/') {
      const mode = await page.evaluate(() => localStorage.getItem('nuxt-color-mode'))
      if (mode !== 'system') problems.push(`first visit stored nuxt-color-mode as ${mode}`)
      await page.evaluate(() => localStorage.setItem('nuxt-color-mode', 'dark'))
      await page.reload({ waitUntil: 'networkidle' })
      if (!(await page.evaluate(() => document.documentElement.classList.contains('dark'))))
        problems.push('the docs did not restore the stored dark theme')
      if (await page.evaluate(() => localStorage.getItem('ui-color-mode') !== null))
        problems.push('the docs also stored the theme under ui-color-mode')
    }
  }

  // The site stores no language, and the API reference sets its cookies only after a choice.
  const cookies = await page.context().cookies()
  if (cookies.length > 0)
    problems.push(`loading the pages set the cookie ${cookies.map((cookie) => cookie.name).join(', ')}`)

  // Compare the prerendered page with the hydrated one, including static-server substitutions.
  const staticPage = await browser.newPage({
    javaScriptEnabled: false,
    viewport: { width: 360, height: 740 },
  })
  for (const view of [staticPage, page]) {
    for (const locale of ['en-US', 'de-DE']) {
      await view.goto(at(`/${locale}/guides/share-a-guest-link`), { waitUntil: 'networkidle' })
      await expectFooterVersion(view, locale)
      for (const href of [process.env.IMPRINT_URL, process.env.PRIVACY_URL]) {
        if (href && !(await view.locator(`footer a[href="${href}"]`).isVisible()))
          problems.push(`the footer has no link to ${href}`)
      }
    }
  }
  await staticPage.close()

  // The home pages redirect. The error page uses Duxt's default layout and renders in the browser.
  const missing = await browser.newPage()
  const response = await missing.goto(at('/en-US/no-such-page'), { waitUntil: 'networkidle' })
  if (response?.status() !== 404) problems.push('the missing page did not return 404')
  await expectFooterVersion(missing, 'en-US')
  await missing.close()

  // The icon link has to carry the base path. Below /docs, the address /favicon.svg answers 200 with
  // the icon of the root of the host, so the address is compared and not only the status.
  const icons = await page
    .locator('link[rel="icon"]')
    .evaluateAll((links) => links.map((link) => link.getAttribute('href')))
  if (icons.length !== 1) {
    problems.push(`the page has ${icons.length} icon links`)
  } else {
    const href = icons[0] ?? ''
    const wanted = `${base}/favicon.svg`
    if (href !== wanted) {
      problems.push(`the icon link points to ${href}, not ${wanted}`)
    } else {
      const address = new URL(href, siteUrl).href
      const icon = await page.request.get(address)
      const type = icon.headers()['content-type'] ?? ''
      if (icon.status() !== 200 || !type.startsWith('image/svg+xml')) {
        problems.push(`the icon ${address} answered ${icon.status()} with the type ${type}`)
      }
    }
  }

  // The search runs SQLite as WebAssembly in the page. It has to find a page.
  await page.goto(at('/en-US/guides/share-a-guest-link'), { waitUntil: 'networkidle' })
  await page.keyboard.press('Control+k')
  await page.keyboard.type('wish')
  await page.getByRole('dialog').getByText(/wish/i).first().waitFor({ timeout: 10_000 })
} catch (error) {
  problems.push(`the check failed: ${error instanceof Error ? error.message : String(error)}`)
} finally {
  await browser.close()
}

if (problems.length > 0) {
  for (const problem of new Set(problems)) console.error(`image-csp: ${problem}`)
  process.exit(1)
}
console.log('image-csp: no policy violation, no failed request and no request to another origin')
