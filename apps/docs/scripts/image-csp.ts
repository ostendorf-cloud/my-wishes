// SPDX-License-Identifier: Apache-2.0

// Loads the documentation site from a running docs image in Chromium, in both languages, searches
// it, checks the icon link, and fails on a Content-Security-Policy violation, on a page error, on a
// failed request or on a request to another origin. The site must work with no call outside its own
// origin. Loading the pages must set no cookie.
//
// Usage: node scripts/image-csp.ts <site url>
import { chromium, expect, type Page } from '@playwright/test'
import { expectIcons } from '../../app/e2e/brand.ts'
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
const intro = '/getting-started/what-is-my-wishes'
const titles = { 'en-US': 'What is My Wishes', 'de-DE': 'So funktioniert My Wishes' }
const policy = "script-src 'self' 'wasm-unsafe-eval'"
const articlePolicy = policy + " 'sha256-"

async function checkStarts(locale: keyof typeof titles) {
  const view = await browser.newPage({ javaScriptEnabled: false, locale })
  const alias = '/getting-started/what-is-wishlist/' // name-ok: old introduction
  for (const path of ['/', `/${locale}`, `/${locale}/`, `/${locale}${alias}`]) {
    const language = path === '/' ? 'en-US' : locale
    const target = at(`/${language}${intro}`)
    // Read the redirect independently. Chromium can follow a refresh before goto resolves.
    const response = await view.request.get(at(path))
    expect(response.status(), path).toBe(200)
    expect(response.headers()['content-security-policy'], path).toContain(policy)
    const { refresh, links } = await view.evaluate(
      (html) => {
        const doc = new DOMParser().parseFromString(html, 'text/html')
        return {
          refresh: doc.querySelector('meta[http-equiv="refresh" i]')?.getAttribute('content'),
          links: Array.from(doc.links, (link) => link.getAttribute('href') ?? ''),
        }
      },
      await response.text(),
    )
    const resolve = (href: string) => new URL(href, response.url()).href.replace(/\/$/, '')
    const match = /^0;\s*url=(.+)$/i.exec(refresh ?? '')
    expect(match, path).toBeTruthy()
    expect(resolve(match?.[1] ?? ''), path).toBe(target)
    expect(links.map(resolve), path).toContain(target)
    if (path === '/') expect(links.map(resolve)).toContain(at(`/de-DE${intro}`))

    const article = view.waitForResponse(
      (res) =>
        res.request().isNavigationRequest() &&
        res.url().replace(/\/$/, '') === target &&
        res.status() === 200,
    )
    const [destination] = await Promise.all([article, view.goto(at(path), { waitUntil: 'commit' })])
    expect(destination.headers()['content-security-policy']).toContain(articlePolicy)
    await expect(view.getByRole('heading', { level: 1 })).toHaveText(titles[language])
    expect(view.url().replace(/\/$/, '')).toBe(target)
  }
  await view.close()
}

const guide = '/guides/share-a-guest-link'
const labels = {
  'en-US': {
    language: 'English (US)',
    section: 'Guides',
    sidebar: 'Documentation',
    breadcrumb: 'Breadcrumb',
    navigation: 'Page navigation',
    title: 'Share a guest link',
    previous: 'Fill a wish from a shop link',
    next: 'Take a wish and pledge money',
    back: 'Previous',
    forward: 'Next',
  },
  'de-DE': {
    language: 'Deutsch',
    section: 'Anleitungen',
    sidebar: 'Dokumentation',
    breadcrumb: 'Navigationspfad',
    navigation: 'Seitennavigation',
    title: 'Einen Gästelink teilen',
    previous: 'Einen Wunsch aus einem Shop-Link ausfüllen',
    next: 'Einen Wunsch übernehmen und Geld zusagen',
    back: 'Zurück',
    forward: 'Weiter',
  },
}

async function checkSwitch(page: Page) {
  await page.goto(at('/en-US' + guide), { waitUntil: 'networkidle' })
  const document = await page.evaluateHandle(() => window.document)
  for (const locale of ['de-DE', 'en-US'] as const) {
    const text = labels[locale]
    await page.getByRole('button', { name: /Change language|Sprache wechseln/ }).click()
    await page.getByRole('menuitem', { name: text.language }).click()
    const current = `/${locale}${guide}`
    await expect(page.getByRole('heading', { level: 1 })).toHaveText(text.title)
    await expect.poll(() => page.url().replace(/\/$/, '')).toBe(at(current))
    expect(await document.evaluate((original) => original === window.document)).toBe(true)

    const sidebar = page.getByRole('navigation', { name: text.sidebar, exact: true })
    const active = sidebar.getByRole('link', { name: text.title })
    await expect(active).toHaveAttribute('aria-current', 'page')
    await expect(active).toHaveAttribute('href', base + current)
    await expect(sidebar.getByRole('button', { name: text.section })).toBeVisible()
    const breadcrumb = page.getByRole('navigation', { name: text.breadcrumb })
    await expect(breadcrumb.getByRole('link', { name: text.title })).toBeVisible()
    const previous = `${base}/${locale}/guides/fill-a-wish-from-a-shop-link`
    const next = `${base}/${locale}/guides/take-a-wish-and-pledge-money`
    await expect(breadcrumb.getByRole('link', { name: text.section })).toHaveAttribute('href', previous)
    const navigation = page.getByRole('navigation', { name: text.navigation, exact: true })
    for (const [direction, title, href] of [
      [text.back, text.previous, previous],
      [text.forward, text.next, next],
    ] as const) {
      await expect(sidebar.getByRole('link', { name: title })).toHaveAttribute('href', href)
      await expect(navigation.getByRole('link', { name: `${direction} ${title}` })).toHaveAttribute(
        'href',
        href,
      )
    }
  }
  await page
    .getByRole('navigation', { name: 'Page navigation' })
    .getByRole('link', { name: /^Next / })
    .click()
  await expect(page.getByRole('heading', { level: 1 })).toHaveText(labels['en-US'].next)
  await document.dispose()
}

async function checkSearch(page: Page, locale: keyof typeof titles) {
  await page.goto(at(`/${locale}${guide}`), { waitUntil: 'networkidle' })
  await page.keyboard.press('Control+k')
  const dialog = page.getByRole('dialog')
  await dialog.getByRole('textbox').fill('My Wishes')
  const result = dialog.getByRole('option', { name: new RegExp(`^${titles[locale]} `, 'i') })
  await expect(result).toBeVisible({ timeout: 10_000 })
  await expect(
    dialog.getByRole('option', { name: /^(My Wishes documentation|Dokumentation zu My Wishes) /i }),
  ).toHaveCount(0)
  await result.click()
  await expect(page.getByRole('heading', { level: 1 })).toHaveText(titles[locale])
  await expect.poll(() => page.url().replace(/\/$/, '')).toBe(at(`/${locale}${intro}`))
}

try {
  await checkStarts('en-US')
  await checkStarts('de-DE')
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

  for (const path of [
    '/en-US' + intro,
    '/en-US/guides/share-a-guest-link',
    '/de-DE/concepts/the-owner-never-sees-what-guests-took',
    '/en-US/api/owner/login',
  ]) {
    const response = await page.goto(at(path), { waitUntil: 'networkidle' })
    if (response?.status() !== 200) problems.push(`${path} answered ${response?.status()}`)
    const header = response?.headers()['content-security-policy'] ?? ''
    if (!header.includes(articlePolicy)) problems.push(`${path}: the policy lacks ${articlePolicy}`)
    if (path === '/en-US' + intro) {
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

  // The last page above is the login operation. Choosing a sample can set a preference cookie.
  for (const [language, snippet] of [
    ['Python', 'import requests'],
    ['Go', 'http.NewRequest'],
  ] as const) {
    await page.getByRole('tab', { name: language, exact: true }).click()
    const sample = page.getByRole('tabpanel').locator('code').filter({ hasText: snippet })
    await expect(sample).toBeVisible()
    await expect
      .poll(() =>
        sample
          .locator('span')
          .evaluateAll((spans) => new Set(spans.map((span) => getComputedStyle(span).color)).size),
      )
      .toBeGreaterThan(1)
  }

  // Compare the prerendered page with the hydrated one, including static-server substitutions.
  const staticPage = await browser.newPage({
    javaScriptEnabled: false,
    viewport: { width: 360, height: 740 },
  })
  for (const view of [staticPage, page]) {
    for (const locale of ['en-US', 'de-DE']) {
      await view.goto(at(`/${locale}/guides/share-a-guest-link`), { waitUntil: 'networkidle' })
      const legal = view.locator('footer').getByRole('navigation', {
        name: locale === 'de-DE' ? 'Rechtliches' : 'Legal',
        exact: true,
      })
      await expect(legal).toBeVisible()
      await expectFooterVersion(view, locale)
      for (const href of [process.env.IMPRINT_URL, process.env.PRIVACY_URL]) {
        if (href && !(await legal.locator(`a[href="${href}"]`).isVisible()))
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

  await expectIcons(page, at)

  await checkSwitch(page)
  await checkSearch(page, 'en-US')
  await checkSearch(page, 'de-DE')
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
