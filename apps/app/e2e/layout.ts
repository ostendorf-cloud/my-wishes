// SPDX-License-Identifier: Apache-2.0
import { expect, type Locator, type Page } from '@playwright/test'
import { wishViewKey } from '../app/utils/wish-view.ts'
import { apiOrigin, tinyPng } from './fixtures.ts'

export const themes = ['light', 'dark'] as const
export type Theme = (typeof themes)[number]
export type Locale = 'en-US' | 'de-DE'

/** One rendered state of a page. Several states can share the path of one page file. */
export interface LayoutView {
  /** A safe name for the test and its pictures. */
  name: string
  /** The page file below `app/pages`. The error page has none. */
  file?: string
  url: string
  /** Shows that the intended page has its content. */
  ready: (page: Page) => Locator
  signedIn?: boolean
  /** The view of the wishes that the browser remembers. */
  wishes?: 'list' | 'tiles' | 'compact'
  /** The value of `?panel=` that has to be open. */
  panel?: string
}

export interface LayoutData {
  list: string
  emptyList: string
  wish: string
  token: string
  closedToken: string
}

const longName = 'Maximiliane-Alexandra Wolkenstein-Trostberg'
const longTitle =
  'Christmas with the whole family in the old farmhouse, including grandparents and Weihnachtsüberraschungspakete'

/** Fills the mock API with long, invented content and signs the browser in. */
export async function seedLayout(page: Page, origin: string): Promise<LayoutData> {
  const context = page.context()
  async function call(method: string, path: string, data?: unknown) {
    const csrf = (await context.cookies(origin)).find((cookie) => cookie.name === 'wishlist_csrf')?.value
    const response = await context.request.fetch((path.startsWith('/api/v1/') ? origin : apiOrigin) + path, {
      method,
      headers: { Origin: origin, ...(csrf && { 'X-CSRF-Token': csrf }) },
      data,
    })
    expect(response.ok(), method + ' ' + path + ' ' + response.status()).toBe(true)
    const text = await response.text()
    return text ? JSON.parse(text) : undefined
  }
  for (const service of ['oidc', 'smtp']) await context.request.post(apiOrigin + '/__mock/' + service)
  await call('POST', '/api/auth/signup', {
    email: 'maximiliane.wolkenstein-trostberg@family-and-friends.example.com',
    password: 'correct horse battery',
  })
  await call('PUT', '/api/v1/accounts/current/profile', { display_name: longName })
  for (const [name, scope] of [
    ['Notes assistant on the computer in the study', 'read'],
    ['Terminal', 'full'],
  ])
    await call('POST', '/api/tokens', { name, scope })
  const lists = []
  for (const body of [
    {
      title: longTitle,
      occasion: 'Christmas Eve at the farmhouse',
      event_date: '2027-12-24',
      greeting: 'Thank you for thinking of us.\nPlease talk to each other before you buy something large.',
    },
    { title: 'Birthday', occasion: '', event_date: '2027-05-09' },
    { title: 'Housewarming', occasion: 'Moving in' },
    { title: 'Wedding of Alex and Robin', occasion: 'Wedding', event_date: '2027-08-21' },
    { title: 'Empty for now' },
  ])
    lists.push(await call('POST', '/api/lists', body))
  const [full, birthday, , , empty] = lists
  // Every wish has a link, a price and a quantity, so the rows of a list offer the same controls.
  const wishes = []
  for (const body of [
    {
      title: 'Donaudampfschifffahrtsgesellschaftskapitänsmütze in navy blue with an embroidered anchor',
      description: 'Size 58. The one with the leather strap, not the one with the cord.',
      url: 'https://shop.example.com/hats/captain',
      shop: 'Hats and more by the harbor',
      price_cents: 1234900,
      priority: 2,
      quantity: 3,
    },
    { title: 'Espresso cups', shop: 'Example shop', price_cents: 1490, quantity: 6 },
    { title: 'Tickets for the lake', description: 'With a picnic.', price_cents: 2500, priority: 0 },
    { title: 'Board game for six people', price_cents: 3999 },
    { title: 'Warm socks', description: 'Wool, please.', price_cents: 1290, quantity: 4 },
    { title: 'Garden chairs', shop: 'Example garden', price_cents: 8900, quantity: 2 },
    { title: 'Seed packets', price_cents: 299, quantity: 12 },
  ])
    wishes.push(
      await call('POST', '/api/lists/' + full.id + '/wishes', {
        url: 'https://shop.example.com/gifts',
        quantity: 2,
        ...body,
      }),
    )
  await call('PUT', '/api/wishes/' + wishes[1].id + '/picture', tinyPng.buffer)
  const { share_token: token } = await call('POST', '/api/lists/' + full.id + '/share')
  const { share_token: closedToken } = await call('POST', '/api/lists/' + birthday.id + '/share')
  await call('PATCH', '/api/lists/' + birthday.id, { reserve_open: false })
  // The visitor of the guest link keeps the cookie, so the page shows what this guest did.
  const shared = '/api/shared/' + token + '/wishes/' + wishes[0].id
  await call('POST', shared + '/comments', {
    name: 'Aunt Gertrud from the lake house',
    body: 'Is the hat for winter or for summer? https://shop.example.com/hats/captain/winter-edition-with-ear-flaps',
  })
  await context.request.post(apiOrigin + '/__mock/refusals', {
    data: {
      token_name: 'Notes assistant on the computer in the study',
      tool: 'create_wish',
      reason: 'scope',
    },
  })
  return { list: full.id, emptyList: empty.id, wish: wishes[0].id, token, closedToken }
}

/** Every rendered page, panel and state in one language. */
export function layoutViews(locale: Locale, data: LayoutData): LayoutView[] {
  const de = locale === 'de-DE'
  const at = (path: string) => '/' + locale + path
  const heading = (name: string) => (page: Page) => page.getByRole('heading', { level: 1, name, exact: true })
  const list = { file: 'lists/[id]/index.vue', url: at('/lists/' + data.list), signedIn: true }
  const guest = { file: 's/[token].vue', url: at('/s/' + data.token) }
  const account = (panel: string, ready: LayoutView['ready']): LayoutView => ({
    name: 'account-' + panel,
    file: 'account/index.vue',
    url: at('/account?panel=' + panel),
    signedIn: true,
    panel,
    ready,
  })
  const named = (role: 'button' | 'heading', name: string | RegExp) => (page: Page) =>
    page.getByRole('dialog').getByRole(role, { name })
  return [
    {
      name: 'lists',
      file: 'index.vue',
      url: at(''),
      signedIn: true,
      ready: (page) => page.getByRole('link', { name: longTitle }),
    },
    {
      name: 'list-new',
      file: 'lists/new.vue',
      url: at('/lists/new'),
      signedIn: true,
      ready: heading(de ? 'Neue Liste' : 'New list'),
    },
    {
      name: 'list-edit',
      file: 'lists/[id]/edit.vue',
      url: at('/lists/' + data.list + '/edit'),
      signedIn: true,
      ready: (page) => page.getByLabel(de ? 'Titel' : 'Title'),
    },
    ...(['list', 'tiles', 'compact'] as const).flatMap((wishes): LayoutView[] => [
      { ...list, name: 'list-' + wishes, wishes, ready: heading(longTitle) },
      { ...guest, name: 'guest-' + wishes, wishes, ready: heading(longTitle) },
    ]),
    {
      ...list,
      name: 'list-wish-open',
      wishes: 'tiles',
      url: list.url + '?wish=' + data.wish,
      ready: (page) => page.getByRole('dialog').getByRole('heading', { name: /^Donaudampfschiff/ }),
    },
    {
      ...list,
      name: 'list-empty',
      url: at('/lists/' + data.emptyList),
      ready: heading('Empty for now'),
    },
    {
      ...guest,
      name: 'guest-closed',
      url: at('/s/' + data.closedToken),
      ready: heading('Birthday'),
    },
    {
      name: 'wish-new',
      file: 'lists/[id]/wishes/new.vue',
      url: at('/lists/' + data.list + '/wishes/new'),
      signedIn: true,
      ready: (page) => page.getByLabel(de ? 'Titel' : 'Title'),
    },
    {
      name: 'wish-edit',
      file: 'wishes/[id]/edit.vue',
      url: at('/wishes/' + data.wish + '/edit'),
      signedIn: true,
      ready: (page) => page.getByLabel(de ? 'Titel' : 'Title'),
    },
    {
      name: 'account',
      file: 'account/index.vue',
      url: at('/account'),
      signedIn: true,
      ready: (page) => page.locator('[data-ui-account-page] time').first(),
    },
    account('profile', (page) => page.getByLabel(de ? 'Anzeigename' : 'Display name')),
    account('password', named('button', de ? 'Passwort ändern' : 'Change password')),
    account('second-factor', named('button', de ? 'Authenticator einrichten' : 'Set up an authenticator')),
    account('linked-sign-ins', named('button', de ? 'Mit Example ID verbinden' : 'Connect Example ID')),
    account('api-keys', (page) => page.getByRole('dialog').getByText('create_wish')),
    account('delete', named('button', de ? 'Konto löschen' : 'Delete account')),
    {
      name: 'login',
      file: 'login.vue',
      url: at('/login'),
      ready: (page) =>
        page.getByRole('button', { name: de ? 'Mit Example ID anmelden' : 'Sign in with Example ID' }),
    },
    {
      name: 'signup',
      file: 'signup.vue',
      url: at('/signup'),
      ready: (page) => page.getByRole('button', { name: de ? 'Konto erstellen' : 'Create account' }),
    },
    {
      name: 'cli',
      file: 'cli.vue',
      url: at('/cli'),
      ready: heading(de ? 'Kommandozeile' : 'Command line'),
    },
    {
      name: 'confirm-email',
      file: 'confirm-email.vue',
      url: at('/confirm-email#' + 'B'.repeat(43)),
      ready: (page) => page.getByRole('button', { name: de ? 'E-Mail bestätigen' : 'Confirm email' }),
    },
    {
      name: 'confirm-email-invalid',
      file: 'confirm-email.vue',
      url: at('/confirm-email'),
      ready: (page) => page.getByText(de ? 'Dieser Link ist ungültig.' : 'This link is invalid.'),
    },
    {
      name: 'account-deletion-invalid',
      file: 'account-deletion.vue',
      url: at('/account-deletion#invalid'),
      ready: (page) => page.getByText(de ? /Link funktioniert nicht mehr/ : /link no longer works/),
    },
    // The provider returns to this address without a language. Opened by hand, it offers the sign-in.
    {
      name: 'provider-return',
      file: 'account/return.vue',
      url: '/account/return',
      ready: (page) => page.getByRole('main').getByRole('link'),
    },
    {
      name: 'guest-unknown-link',
      file: 's/[token].vue',
      url: at('/s/unknown'),
      ready: heading(de ? 'Diese Liste ist nicht verfügbar' : 'This list is not available'),
    },
    {
      name: 'error-missing-page',
      url: at('/missing'),
      signedIn: true,
      ready: (page) => page.getByRole('main').getByRole('link'),
    },
  ]
}

/** Prepares the browser before the first visit of a view. */
export async function prepareView(page: Page, view: LayoutView) {
  if (!view.signedIn) {
    const guest = (await page.context().cookies()).filter((cookie) => cookie.name === 'wishlist_guest')
    await page.context().clearCookies()
    await page.context().addCookies(guest)
  }
  await page.addInitScript(
    ([key, value]) => window.localStorage.setItem(key!, value!),
    [wishViewKey, view.wishes ?? 'list'],
  )
}

/** Waits for the content of a view in the theme of the system. */
export async function readyView(page: Page, view: LayoutView, theme: Theme) {
  await expect(view.ready(page).first()).toBeVisible()
  const html = page.locator('html')
  if (theme === 'dark') await expect(html).toHaveClass(/\bdark\b/)
  else await expect(html).not.toHaveClass(/\bdark\b/)
  if (view.panel) {
    await expect(page.locator('[data-ui-account-panel]')).toBeVisible()
    expect(new URL(page.url()).searchParams.get('panel')).toBe(view.panel)
  }
  // A dialog scrolls on its own, so the page does not show that its content is too wide.
  for (const dialog of await page.getByRole('dialog').all()) {
    expect(await dialog.evaluate((element) => element.scrollWidth - element.clientWidth)).toBeLessThanOrEqual(
      0,
    )
  }
  await expect(page.getByRole('status', { name: /^(Loading|Wird geladen)/ })).toHaveCount(0)
  await page.evaluate(() => document.fonts.ready)
}
