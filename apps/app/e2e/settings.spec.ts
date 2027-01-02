// SPDX-License-Identifier: Apache-2.0
import type { Browser, Page } from '@playwright/test'
import {
  accountPanel,
  actionDialog,
  ownerMenu,
  tinyPng,
  signOutOwner,
  button,
  submit,
  enableFactor,
  providerLogin,
  apiOrigin,
  test,
  expect,
  signUp,
  listWithWish,
  login,
  expectAccessible,
  expectNoSidewaysScroll,
} from './fixtures'
for (const locale of ['en-US', 'de-DE'] as const) {
  const de = locale === 'de-DE'
  test('old account and settings addresses open Your account in ' + locale, async ({ page }) => {
    await signUp(page)
    const keys = de ? 'API-Schlüssel' : 'API keys'
    const profile = de ? 'Profil bearbeiten' : 'Edit profile'
    for (const [from, to, panel] of [
      ['/account/profile', '?panel=profile', profile],
      ['/account/security', ''],
      ['/account/api-keys', '?panel=api-keys', keys],
      ['/account/unknown', ''],
      ['/settings', ''],
      ['/settings?tab=general#appearance', '#appearance'],
      ['/settings?tab=security', ''],
      ['/settings?tab=tokens', '?panel=api-keys', keys],
      ['/settings?tab=data#delete', '?panel=delete#delete', de ? 'Konto löschen' : 'Delete account'],
      ['/settings-data', ''],
      ['/settings#api-tokens', '?panel=api-keys#api-tokens', keys],
      ['/tokens?keep=1', '?keep=1&panel=api-keys', keys],
    ] as const) {
      await page.goto('/' + locale + from)
      await expect(page).toHaveURL(new URL('/' + locale + '/account' + to, page.url()).href)
      // The sheet hides the page below it from the accessibility tree.
      await expect(
        page.getByRole('heading', {
          level: 1,
          name: de ? 'Dein Konto' : 'Your account',
          includeHidden: true,
        }),
      ).toBeVisible()
      if (panel) await expect(page.getByRole('dialog', { name: panel, exact: true })).toBeVisible()
      else await expect(page.getByRole('dialog')).toHaveCount(0)
    }
  })

  for (const colorScheme of ['light', 'dark'] as const) {
    test('Your account fits a phone in ' + locale + ' ' + colorScheme, async ({ page }) => {
      await signUp(page)
      await seedKeys(page)
      await page.setViewportSize({ width: 360, height: 740 })
      await page.emulateMedia({ colorScheme })
      for (const panel of ['profile', 'password', 'second-factor', 'api-keys', 'delete']) {
        await page.goto(accountPanel(panel, locale))
        await expect(page.locator('[data-ui-account-panel]')).toBeVisible()
        await expectNoSidewaysScroll(page)
        await expectAccessible(page)
      }
    })
  }

  test('Your account survives twice the text size in ' + locale, async ({ page }) => {
    await signUp(page)
    await page.setViewportSize({ width: 360, height: 740 })
    await page.goto('/' + locale + '/account')
    await expect(page.locator('[data-ui-account-page] time').first()).toBeVisible()
    await expectAccessible(page)
    await page.addStyleTag({ content: 'html { font-size: 200% }' })
    await expectNoSidewaysScroll(page)
    for (const name of de
      ? ['Profil bearbeiten', 'Überall abmelden']
      : ['Edit profile', 'Sign out everywhere']) {
      await button(page, name).scrollIntoViewIfNeeded()
      await expect(button(page, name)).toBeInViewport({ ratio: 1 })
    }
  })
}

/** Adds a key of each right: used today, never used, and used on an earlier day. */
async function seedKeys(page: Page, first = 'Laptop') {
  for (const data of [
    { id: 'key-1', name: first, scope: 'write', last_used_at: new Date().toISOString() },
    { id: 'key-2', name: 'Reader', scope: 'read', last_used_at: null },
    { id: 'key-3', name: 'Terminal', scope: 'full', last_used_at: '2026-11-24T12:00:00Z' },
    { id: 'key-4', name: 'Script', scope: 'read' },
  ])
    await page.request.post(apiOrigin + '/__mock/keys', { data })
}

for (const locale of ['en-US', 'de-DE'] as const) {
  const de = locale === 'de-DE'
  const create = de ? 'Neuer Schlüssel' : 'New key'
  const remove = (name: string) => (de ? 'Löschen: ' : 'Delete ') + name

  test('only Delete starts the deletion of an API key in ' + locale, async ({ page }) => {
    await signUp(page)
    await seedKeys(page)
    await page.goto(accountPanel('api-keys', locale))
    const list = page.getByRole('list', { name: de ? 'API-Schlüssel' : 'API keys' })
    await expect(list.getByRole('listitem')).toHaveText(
      de
        ? [
            /Laptop.*Lesen und ändern · zuletzt heute/,
            /Reader.*Nur lesen · noch nie benutzt/,
            /Terminal.*Voller Zugriff · zuletzt am 24\.11\.2026/,
            /Script.*Nur lesen · noch nie benutzt/,
          ]
        : [
            /Laptop.*Read and change · last used today/,
            /Reader.*Read only · never used/,
            /Terminal.*Full access · last used Nov 24, 2026/,
            /Script.*Read only · never used/,
          ],
    )
    await list.getByText('Reader').click()
    await expect(actionDialog(page)).toHaveCount(0)

    await button(page, remove('Laptop')).focus()
    for (const name of [remove('Reader'), remove('Terminal'), remove('Script'), create]) {
      await page.keyboard.press('Tab')
      await expect(button(page, name)).toBeFocused()
    }
    await button(page, remove('Reader')).press('Enter')
    await expect(actionDialog(page)).toContainText('Reader')
    await button(page, de ? 'Abbrechen' : 'Cancel').click()
    await expect(actionDialog(page)).toHaveCount(0)
    await expect(button(page, remove('Reader'))).toBeFocused()

    // The keys load again after the deletion. Until then no action is available.
    let resume!: () => void
    const paused = new Promise<void>((resolve) => {
      resume = resolve
    })
    await page.route(
      '**/current/api-keys*',
      async (route) => {
        await paused
        await route.continue()
      },
      { times: 1 },
    )
    const deletion = page.waitForRequest((request) => request.method() === 'DELETE')
    await button(page, remove('Reader')).press('Enter')
    await submit(page, de ? 'Löschen' : 'Delete')
    expect(new URL((await deletion).url()).pathname).toMatch(/\/api-keys\/key-2$/)
    await expect(actionDialog(page)).toHaveCount(0)
    await expect(button(page, create)).toBeDisabled()
    await expect(button(page, remove('Laptop'))).toBeDisabled()
    resume()
    await expect(button(page, create)).toBeFocused()
    await expect(button(page, remove('Reader'))).toHaveCount(0)
    for (const name of ['Laptop', 'Terminal', 'Script'])
      await expect(button(page, remove(name))).toBeEnabled()
  })

  test('a long API key name leaves room for Delete on a phone in ' + locale, async ({ page }) => {
    const name = 'Notizassistent'.repeat(7)
    await signUp(page)
    await seedKeys(page, name)
    await page.setViewportSize({ width: 360, height: 740 })
    await page.goto(accountPanel('api-keys', locale))
    for (const target of [remove(name), create])
      expect((await button(page, target).boundingBox())!.height).toBeGreaterThanOrEqual(44)
    await page.addStyleTag({ content: 'html { font-size: 200% }' })
    await expectNoSidewaysScroll(page)
    const sheet = page.getByRole('dialog')
    expect(await sheet.evaluate((element) => element.scrollWidth - element.clientWidth)).toBeLessThanOrEqual(
      0,
    )
    for (const target of [remove(name), create]) {
      await button(page, target).scrollIntoViewIfNeeded()
      await expect(button(page, target)).toBeInViewport({ ratio: 1 })
    }
    await expectAccessible(page)
  })
}

test.describe('a failed deletion of an API key', () => {
  test.use({ allowStatuses: [500] })
  test('keeps the key and returns the focus to its Delete button', async ({ page }) => {
    await signUp(page)
    await seedKeys(page)
    await page.goto(accountPanel('api-keys'))
    await page.route('**/api-keys/key-2', (route) =>
      route.fulfill({
        status: 500,
        contentType: 'application/problem+json',
        json: { status: 500, code: 'internal' },
      }),
    )
    await button(page, 'Delete Reader').click()
    await submit(page, 'Delete')
    await expect(actionDialog(page).getByRole('status')).not.toBeEmpty()
    await button(page, 'Cancel').click()
    await expect(button(page, 'Delete Reader')).toBeFocused()
  })
})

test('the account menu and the preferences work with the keyboard and survive a reload', async ({ page }) => {
  await signUp(page)
  await page.setViewportSize({ width: 360, height: 740 })
  await page.getByRole('button', { name: /Account menu/ }).press('Enter')
  await expect(page.getByRole('menu')).toBeVisible()
  await expectAccessible(page)
  await expectNoSidewaysScroll(page)
  await page.getByRole('menuitem', { name: 'Language and appearance' }).press('Enter')
  await expect(page).toHaveURL(/en-US\/account#appearance$/)
  const appearance = page.locator('#appearance')
  await expect(appearance).toBeInViewport({ ratio: 1 })
  await appearance.getByRole('button', { name: 'Dark' }).press('Enter')
  await expect(page.locator('html')).toHaveClass(/dark/)
  await appearance.getByRole('button', { name: /Language/ }).press('Enter')
  await page.getByRole('menuitemradio', { name: 'Deutsch' }).press('Enter')
  await expect(page).toHaveURL(/de-DE\/account#appearance$/)
  await page.reload()
  await expect(appearance.getByRole('button', { name: 'Dunkel' })).toHaveAttribute('aria-pressed', 'true')
  await expect(page.locator('html')).toHaveClass(/dark/)
  expect(await page.evaluate(() => localStorage.getItem('ui-locale'))).toBe('de-DE')
  await page.getByRole('button', { name: /Kontomenü/ }).press('Enter')
  await page.getByRole('menuitem', { name: /^Dein Konto/ }).press('Enter')
  await expect(page).toHaveURL(/de-DE\/account$/)
})

for (const width of [360, 1280]) {
  test(`language and appearance come into view at ${width} px`, async ({ page }) => {
    await signUp(page)
    await page.setViewportSize({ width, height: 740 })
    const appearance = page.locator('#appearance')
    const title = page.getByText('Language and appearance', { exact: true })
    const expectShown = async () => {
      await expect(appearance).toBeInViewport({ ratio: 1 })
      await expect(title).toBeInViewport({ ratio: 1 })
    }
    const choose = async () => {
      await page.getByRole('button', { name: /Account menu/ }).click()
      await page.getByRole('menuitem', { name: 'Language and appearance' }).click()
      await expect(page.getByRole('menu')).toHaveCount(0)
    }
    await choose()
    await expect(page).toHaveURL(/en-US\/account#appearance$/)
    await expectShown()

    await page.evaluate(() => scrollTo(0, 0))
    if (width === 360) await expect(appearance).not.toBeInViewport()
    await choose()
    await expectShown()
    await page.keyboard.press('Tab')
    await expect(appearance.getByRole('button', { name: /Language/ })).toBeFocused()

    await page.goto('/en-US/')
    await page.goto('/en-US/settings?tab=general#appearance')
    await expect(page).toHaveURL(/en-US\/account#appearance$/)
    await expectShown()
  })
}

for (const hash of ['', '#appearance']) {
  test(`/account${hash} keeps the position on Back, Forward and around a panel`, async ({ page }) => {
    await signUp(page)
    await page.setViewportSize({ width: 360, height: 740 })
    // A slow account shows that the position waits for the content.
    await page.route('**/v1/accounts/current/**', async (route) => {
      await new Promise((resolve) => setTimeout(resolve, 300))
      await route.fallback()
    })
    const scrollY = () => page.evaluate(() => Math.round(window.scrollY))
    const press = (name: string | RegExp, role: 'button' | 'link') =>
      page
        .getByRole(role, { name })
        .first()
        .evaluate((element) => {
          // Like a click of a person, but without the scrolling of Playwright.
          ;(element as HTMLElement).focus({ preventScroll: true })
          ;(element as HTMLElement).click()
        })
    await page.goto('/en-US/')
    await page.goto('/en-US/account' + hash)
    await expect(page.locator('#appearance')).toBeVisible()
    if (hash) await expect(page.locator('#appearance')).toBeInViewport({ ratio: 1 })
    await page.evaluate(() => scrollTo(0, 400))
    await press('Lists', 'link')
    await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
    await page.goBack()
    await expect.poll(scrollY).toBe(400)
    await page.evaluate(() => scrollTo(0, 300))
    await page.goForward()
    await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
    await page.goBack()
    await expect.poll(scrollY).toBe(300)

    await press(/^Password/, 'button')
    await expect(page.getByRole('dialog', { name: 'Password' })).toBeVisible()
    expect(await scrollY()).toBe(300)
    await page.goBack()
    await expect(page.getByRole('dialog')).toHaveCount(0)
    expect(await scrollY()).toBe(300)
  })
}

test('panels open with the keyboard, follow the history and return the focus', async ({ page }) => {
  await signUp(page)
  await page.goto('/en-US/account')
  const password = page.getByRole('button', { name: /^Password/ })
  await password.press('Enter')
  await expect(page).toHaveURL(/account\?panel=password$/)
  await expect(page.getByRole('dialog', { name: 'Password' })).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(page).toHaveURL(/account$/)
  await expect(password).toBeFocused()
  await page.getByRole('switch', { name: 'Second factor' }).press('Space')
  await expect(button(page, 'Set up an authenticator')).toBeVisible()
  await page.goBack()
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await page.goForward()
  await expect(button(page, 'Set up an authenticator')).toBeVisible()
  await page.reload()
  await expect(button(page, 'Set up an authenticator')).toBeVisible()
})

test('deletion asks for the newly enrolled factor and Back closes the dialog', async ({ page }) => {
  await signUp(page)
  await enableFactor(page)
  await expect(page.getByRole('switch', { name: 'Second factor' })).toBeChecked()
  await page.getByRole('button', { name: /^Delete account/ }).click()
  await button(page, 'Delete account').click()
  await expect(button(page, 'Recovery code')).toBeVisible()
  await page.goBack()
  await expect(page.getByRole('dialog')).toHaveCount(0)
})

test('a profile draft survives Back, Forward and another panel', async ({ page }) => {
  await signUp(page)
  await page.goto('/en-US/account')
  await button(page, 'Edit profile').click()
  await page.getByLabel('Display name').fill('Half a name')
  await page.goBack()
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await page.goForward()
  await expect(page.getByLabel('Display name')).toHaveValue('Half a name')
  await page.keyboard.press('Escape')
  await page.getByRole('button', { name: /^Password/ }).click()
  await expect(page.getByRole('dialog', { name: 'Password' })).toBeVisible()
  await page.keyboard.press('Escape')
  await button(page, 'Edit profile').click()
  await expect(page.getByLabel('Display name')).toBeVisible()
  await expect(page.getByLabel('Display name')).toHaveValue('Half a name')
  await button(page, 'Save name').first().click()
  await expect(ownerMenu(page, 'Half a name')).toBeVisible()
})

test('a provider token returns to tokens', async ({ page, request }) => {
  await request.post(apiOrigin + '/__mock/oidc')
  await providerLogin(page)
  await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
  await page.goto('/en-US/tokens')
  await button(page, 'New key').click()
  await submit(page, 'Example ID')
  await expect(page).toHaveURL(/account\/return$/)
  await page.getByLabel('Token name').fill('Reader')
  await page.getByLabel('Scope').fill('read')
  await submit(page, 'New key')
  await expect(button(page, 'Copy token')).toBeVisible()
  await button(page, 'Close').first().click()
  await expect(page).toHaveURL(/account\?panel=api-keys$/)
})

test('a token stays available across browser history', async ({ page }) => {
  await signUp(page)
  await page.goto('/en-US/account')
  await page.getByRole('button', { name: /^API keys/ }).click()
  await button(page, 'New key').click()
  await page.getByLabel('Token name').fill('Reader')
  await page.getByLabel('Scope').fill('read')
  await submit(page, 'New key')
  await expect(button(page, 'Copy token')).toBeVisible()
  await page.goBack()
  await expect(page.getByRole('dialog')).toHaveCount(0)
  // A value that is shown once does not appear over another panel's page before it is opened again.
  await expect(page.getByText(/wl_[0-9a-f]{32}/)).toHaveCount(0)
  await page.goForward()
  await expect(button(page, 'Copy token')).toBeVisible()
  await page.keyboard.press('Escape')
  await page.goBack()
  await page.goForward()
  await expect(button(page, 'New key')).toBeVisible()
  await expect(button(page, 'Copy token')).toHaveCount(0)
})

test('Forward forgets a token after a session switch in another tab', async ({ page, context }) => {
  await signUp(page)
  await page.goto('/en-US/account')
  await page.getByRole('button', { name: /^API keys/ }).click()
  await button(page, 'New key').click()
  await page.getByLabel('Token name').fill('Reader')
  await page.getByLabel('Scope').fill('read')
  await submit(page, 'New key')
  await expect(button(page, 'Copy token')).toBeVisible()
  await page.goBack()
  await expect(page).toHaveURL(/account$/)
  await expect(page.getByRole('dialog')).toHaveCount(0)

  const other = await context.newPage()
  await other.goto('/en-US/')
  await signOutOwner(other)
  await expect(other).toHaveURL(/login/)
  await signUp(other, 'second@example.com')

  const checking = page.waitForRequest('**/me')
  let resume!: () => void
  const paused = new Promise<void>((resolve) => {
    resume = resolve
  })
  await page.route(
    '**/me',
    async (route) => {
      await paused
      await route.continue()
    },
    { times: 1 },
  )
  await page.goForward()
  await checking
  await expect(page.getByRole('dialog')).toHaveCount(0)
  resume()
  await expect(page).toHaveURL(/account\?panel=api-keys$/)
  await expect(ownerMenu(page, 'second@example.com')).toBeVisible()
  await expect(button(page, 'New key')).toBeEnabled()
  await expect(button(page, 'Copy token')).toHaveCount(0)
})

test('sign-in keeps the original token destination', async ({ page }) => {
  await page.goto('/en-US/tokens')
  await expect(page).toHaveURL(/login\?return_to=/)
  await button(page, 'Create account').click()
  await page.getByLabel('Email address').fill('reader@example.com')
  await page.getByLabel('New password').fill('correct horse battery')
  await button(page, 'Create account').click()
  await expect(page).toHaveURL(/account\?panel=api-keys$/)
  await expect(button(page, 'New key')).toBeVisible()
})

test('profile updates the menu, survives reload and clears private details', async ({ page }) => {
  await signUp(page)
  await page.goto(accountPanel('profile'))
  const field = page.getByLabel('Display name')
  await field.fill('  Test Owner  ')
  await button(page, 'Save name').first().click()
  const menu = ownerMenu(page, 'Test Owner')
  await expect(menu).toBeVisible()
  await page.getByLabel('Upload picture').setInputFiles(tinyPng)
  await button(page, 'Save picture').click()
  const image = menu.locator('img')
  await expect(image).toBeVisible()
  const first = await image.getAttribute('src')
  await page.reload()
  await expect(field).toHaveValue('Test Owner')
  await expect(image).toHaveAttribute('src', first!)
  // The avatar renders JPEG data, so a replacement needs different pixels.
  await page.getByLabel('Replace picture').setInputFiles({
    ...tinyPng,
    buffer: Buffer.from(
      'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAIAAACQd1PeAAAADElEQVR4nGP4z8AAAAMBAQDJ/pLvAAAAAElFTkSuQmCC',
      'base64',
    ),
  })
  await button(page, 'Save picture').click()
  await expect(image).not.toHaveAttribute('src', first!)
  await button(page, 'Remove picture').click()
  await expect(menu).toHaveText('TO')
  await button(page, 'Clear name').click()
  await expect(ownerMenu(page, 'ada@example.com')).toBeVisible()
})
for (const action of ['Save name', 'Save picture']) {
  test(action + ' keeps profile drafts with the original session', async ({ page, context }) => {
    await signUp(page)
    await page.goto(accountPanel('profile'))
    await page.getByLabel('Display name').fill('First draft')
    await page.getByLabel('Upload picture').setInputFiles(tinyPng)
    await expect(button(page, 'Save picture')).toBeEnabled()

    const other = await context.newPage()
    await other.goto('/en-US/')
    await signOutOwner(other)
    await expect(other).toHaveURL(/login/)
    await signUp(other, 'second@example.com')
    await other.goto(accountPanel('profile'))
    await other.getByLabel('Display name').fill('Second owner')
    await button(other, 'Save name').first().click()
    await expect(ownerMenu(other, 'Second owner')).toBeVisible()

    const writes: string[] = []
    page.on('request', (request) => {
      if (request.method() !== 'GET' && request.url().includes('/current/profile'))
        writes.push(request.method())
    })
    // Submit without a focus event so the write guard must catch the changed session.
    await button(page, action)
      .first()
      .evaluate((element) => (element as HTMLButtonElement).click())
    await expect(page.getByLabel('Display name')).toHaveValue('Second owner')
    expect(writes).toEqual([])
    await other.reload()
    await expect(other.getByLabel('Display name')).toHaveValue('Second owner')
    await expect(other.getByLabel('Upload picture')).toHaveCount(1)
  })
}
test.describe('profile retry', () => {
  test.use({ allowStatuses: [500] })
  test('profile outage keeps the menu usable and allows retry', async ({ page }) => {
    await signUp(page)
    await page.route('**/current/profile', (route) =>
      route.fulfill({
        status: 500,
        contentType: 'application/problem+json',
        json: { code: 'internal', status: 500, detail: 'Unavailable' },
      }),
    )
    await page.goto(accountPanel('profile'))
    await ownerMenu(page, 'ada@example.com').click()
    await expect(page.getByRole('menuitem', { name: /^Your account/ })).toBeVisible()
    await page.keyboard.press('Escape')
    await page.unroute('**/current/profile')
    await button(page, 'Try again').click()
    await expect(page.getByLabel('Display name')).toBeVisible()
  })
  test('failed edit keeps saved identity and draft', async ({ page }) => {
    await signUp(page)
    await page.goto(accountPanel('profile'))
    const field = page.getByLabel('Display name')
    await field.fill('New name')
    await page.route(
      '**/current/profile',
      (route) =>
        route.fulfill({
          status: 500,
          contentType: 'application/problem+json',
          json: { code: 'internal', status: 500, detail: 'Unavailable' },
        }),
      { times: 1 },
    )
    await button(page, 'Save name').first().click()
    await expect(button(page, 'Save name').first()).toBeEnabled()
    await expect(ownerMenu(page, 'ada@example.com')).toBeVisible()
    await expect(field).toHaveValue('New name')
    await button(page, 'Save name').first().click()
    await expect(ownerMenu(page, 'New name')).toBeVisible()
  })
})

test('signing out clears the edited identity before another owner signs in', async ({ page }) => {
  await signUp(page)
  await page.goto(accountPanel('profile'))
  await page.getByLabel('Display name').fill('First owner')
  await button(page, 'Save name').first().click()
  await expect(ownerMenu(page, 'First owner')).toBeVisible()
  await button(page, 'Close').click()
  await signOutOwner(page)
  await button(page, 'Create account').click()
  await page.getByLabel('Email address').fill('next@example.com')
  await page.getByLabel('New password').fill('correct horse battery')
  await button(page, 'Create account').click()
  await expect(ownerMenu(page, 'next@example.com')).toBeVisible()
  await expect(page.getByText('First owner')).toHaveCount(0)
})

test.describe('another owner signs in after the session ended', () => {
  test.use({ allowStatuses: [404], allowErrors: ['ERR_INTERNET_DISCONNECTED'] })
  const detail = /\/(lists|wishes)\/[0-9a-f-]{36}$/
  const isDetail = (url: URL) => url.origin === apiOrigin && detail.test(url.pathname)

  async function refreshInBackground(page: Page) {
    await page.clock.fastForward(11_000)
    await page.evaluate(() => document.dispatchEvent(new Event('visibilitychange')))
  }

  /** Opens a page of the first owner. The account of the second owner exists too. */
  async function openAsFirst(page: Page, browser: Browser, link: string | null) {
    const second = await (await browser.newContext()).newPage()
    await signUp(second, 'next@example.com')
    await second.context().close()
    await page.clock.install()
    await signUp(page)
    await listWithWish(page)
    if (!link) return
    await page.getByRole('link', { name: link }).click()
    await expect(page.getByLabel('Title', { exact: true })).not.toHaveValue('')
  }

  async function signInAsSecond(page: Page) {
    await expect(page).toHaveURL(/\/login\?return_to=/)
    await page.getByLabel('Email address').fill('next@example.com')
    await page.getByLabel('Password', { exact: true }).fill('correct horse battery')
    await button(page, 'Sign in').click()
    await expect(ownerMenu(page, 'next@example.com')).toBeVisible()
    await expect(page).not.toHaveURL(/\/login/)
  }

  async function expectNothingOfFirst(page: Page) {
    await expect(page.getByLabel('Title', { exact: true })).toHaveCount(0)
    await expect(page.getByLabel('Guest link', { exact: true })).toHaveCount(0)
    await expect(page.getByText(/Birthday|Espresso machine/)).toHaveCount(0)
  }

  for (const [name, link] of [
    ['a list', 'Edit list'],
    ['a wish', 'Edit: Espresso machine'],
  ] as const) {
    for (const offline of [false, true]) {
      test(`${name} stays hidden${offline ? ' while its request fails' : ''}`, async ({ page, browser }) => {
        await openAsFirst(page, browser, link)
        await page.context().clearCookies()
        await refreshInBackground(page)
        await expect(page).toHaveURL(/\/login\?return_to=/)
        if (offline) await page.route(isDetail, (route) => route.abort('internetdisconnected'))
        await signInAsSecond(page)
        await expect(page.getByRole('alert').filter({ hasText: /\S/ }).first()).toBeVisible()
        await expectNothingOfFirst(page)
      })
    }
  }

  test('a late answer for the first owner does not come back', async ({ page, browser }) => {
    await openAsFirst(page, browser, null)
    const fetched = Promise.withResolvers<undefined>()
    const gate = Promise.withResolvers<undefined>()
    const delivered = Promise.withResolvers<undefined>()
    let held = false
    await page.route(isDetail, async (route) => {
      if (held) return route.abort('internetdisconnected')
      held = true
      const response = await route.fetch()
      fetched.resolve(undefined)
      await gate.promise
      await route.fulfill({ response }).catch(() => {})
      delivered.resolve(undefined)
    })
    await refreshInBackground(page)
    await fetched.promise
    await page.context().clearCookies()
    await refreshInBackground(page)
    await signInAsSecond(page)
    gate.resolve(undefined)
    await delivered.promise
    // The page has to take in the late answer first.
    await page.waitForTimeout(300)
    await expect(page.getByRole('alert').filter({ hasText: /\S/ }).first()).toBeVisible()
    await expectNothingOfFirst(page)
  })

  test('a page that stays open loads again for the owner who signed in elsewhere', async ({
    page,
    browser,
  }) => {
    await openAsFirst(page, browser, 'Edit list')
    await page.context().clearCookies()
    const other = await page.context().newPage()
    await other.goto('/en-US/login')
    await other.getByLabel('Email address').fill('next@example.com')
    await other.getByLabel('Password', { exact: true }).fill('correct horse battery')
    await button(other, 'Sign in').click()
    await expect(ownerMenu(other, 'next@example.com')).toBeVisible()

    // The first answer still belongs to the ended session.
    await page.route(
      isDetail,
      async (route) =>
        route.fulfill({
          response: await route.fetch({ headers: { ...route.request().headers(), cookie: '' } }),
        }),
      { times: 1 },
    )
    const ended = page.waitForResponse((response) => isDetail(new URL(response.url())))
    await refreshInBackground(page)
    expect((await ended).status()).toBe(401)
    await expect(ownerMenu(page, 'next@example.com')).toBeVisible()
    await expect(page.getByRole('alert').filter({ hasText: 'does not exist' })).toBeVisible()
    await expectNothingOfFirst(page)
  })
})

test('command line setup uses the configured instance and localized reference', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 740 })
  await page.route('**/config.json', (route) =>
    route.fulfill({ json: { api_url: apiOrigin, docs_url: 'https://example.com/docs/' } }),
  )
  for (const locale of ['en-US', 'de-DE']) {
    await page.goto(`/${locale}/login`)
    await page.locator('footer a[href$="/cli"]').click()
    await expect(page.locator('pre')).toContainText(apiOrigin)
    await expect(page.locator('main a[href*="/reference/"]')).toHaveAttribute(
      'href',
      `https://example.com/docs/${locale}/reference/command-line`,
    )
    await expectNoSidewaysScroll(page)
    await expectAccessible(page)
  }
  await page.route('**/config.json', (route) => route.fulfill({ json: { api_url: apiOrigin } }))
  await page.goto('/en-US/cli')
  await expect(page.locator('pre')).toBeVisible()
  await expect(page.locator('main a[href*="/reference/"]')).toHaveCount(0)
})

test('the API key card links to setup and supports full keys', async ({ page }) => {
  await signUp(page)
  await page.goto(accountPanel('api-keys'))
  await expect(page.getByRole('tab', { name: 'Command line' })).toBeVisible()
  await button(page, 'New key').click()
  await page.getByLabel('Token name').fill('Terminal')
  await page.getByLabel('Scope').fill('full')
  await submit(page, 'New key')
  await expect(button(page, 'Copy token')).toBeVisible()
  await page.keyboard.press('Escape')
  await page.getByRole('tab', { name: /MCP/ }).click()
  await expect(page.getByRole('tabpanel').locator('code')).toHaveText([
    apiOrigin + '/mcp',
    'Authorization: Bearer YOUR_KEY',
  ])
  await button(page, 'Delete Terminal').click()
  await submit(page, 'Delete')
  await expect(page.getByText('You have no active API tokens.')).toBeVisible()
})

test.describe('session management', () => {
  test.use({ allowStatuses: [500] })
  for (const de of [false, true]) {
    const locale = de ? 'de-DE' : 'en-US'
    test('structured profile and sign out everywhere in ' + locale, async ({ page, browser }) => {
      await signUp(page)
      const second = await browser.newPage()
      await login(second)
      await expect(second.getByRole('heading', { name: 'Your lists' })).toBeVisible()
      await page.goto(accountPanel('profile', locale))
      const field = page.getByLabel(de ? 'Vorname' : 'First name', { exact: true })
      await field.fill('Ada')
      await field.press('Enter')
      await expect(page.getByRole('button', { name: /Ada/, includeHidden: true })).toBeVisible()
      await page.reload()
      await expect(field).toHaveValue('Ada')
      await button(page, de ? 'Vorname löschen' : 'Clear first name').click()
      await expect(field).toHaveValue('')
      await page.goto('/' + locale + '/account')
      await expect(page.getByText(de ? 'Dieses Gerät' : 'This device', { exact: true })).toBeVisible()
      await button(page, de ? 'Weitere Sitzungen anzeigen' : 'Show more sessions').click()
      await expect(page.locator('time')).toHaveCount(6)
      await expect(page.getByText(de ? /Nutzung wird nicht erfasst/ : /activity is not tracked/)).toHaveCount(
        2,
      )
      const logout = button(page, de ? 'Überall abmelden' : 'Sign out everywhere')
      await logout.click()
      await button(page, de ? 'Abbrechen' : 'Cancel').click()
      await logout.click()
      const confirm = button(page, de ? 'Auf allen Geräten abmelden' : 'Sign out on all devices')
      await page.route(
        '**/sessions/logout-all',
        (route) => route.fulfill({ status: 500, json: { code: 'internal' } }),
        { times: 1 },
      )
      await confirm.click()
      await expect(page.getByRole('alertdialog').getByRole('alert')).toBeVisible()
      await confirm.click()
      await expect(page).toHaveURL(new RegExp('/' + locale + '/login'))
      await second.reload()
      await expect(second).toHaveURL(/login/)
      await second.close()
    })
  }
})

test('only linked providers offer account management', async ({ page, request }) => {
  const pictures: string[] = []
  page.on('request', (req) => {
    if (new URL(req.url()).hostname === 'example.com') pictures.push(req.url())
  })
  const copy = page.waitForResponse(
    (response) =>
      response.url().startsWith(apiOrigin + '/v1/accounts/') && response.url().includes('/pictures/'),
  )
  await request.post(apiOrigin + '/__mock/oidc')
  await providerLogin(page)
  await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
  expect((await copy).headers()['cache-control']).toBe('private, no-cache')
  await expect(ownerMenu(page, 'oidc@example.com').locator('img')).toBeVisible()
  await page.goto(accountPanel('linked-sign-ins'))
  await expect(page.getByRole('link', { name: 'Manage sign-in at Example ID' })).toHaveAttribute(
    'href',
    'https://example.com/realms/demo/account',
  )
  await button(page, 'Close').click()
  await expect(page.getByRole('button', { name: /^Password/ })).toHaveCount(0)
  await signOutOwner(page)
  await expect(page).toHaveURL(/login/)
  await signUp(page)
  await page.goto(accountPanel('linked-sign-ins'))
  await expect(page.getByRole('link', { name: 'Manage sign-in at Example ID' })).toHaveCount(0)
  await button(page, 'Connect Example ID').click()
  await expect(page.getByRole('link', { name: 'Manage sign-in at Example ID' })).toBeVisible()
  await button(page, 'Close').click()
  await expect(page.getByRole('button', { name: /^Password/ })).toBeVisible()
  expect(pictures).toEqual([])
})

for (const paging of [false, true]) {
  for (const owner of ['same owner', 'different owner']) {
    const operation = paging ? 'session page' : 'profile save'
    test(
      'discards late ' + operation + ' after sign-in with ' + owner,
      async ({ page, context, browser, request }) => {
        await signUp(page)
        if (paging) {
          const second = await browser.newPage()
          await login(second)
          await expect(second.getByRole('heading', { name: 'Your lists' })).toBeVisible()
          await second.close()
        }
        await page.goto(paging ? '/en-US/account' : accountPanel('profile'))
        const target = paging ? '**/sessions?*cursor=*' : '**/current/profile'
        const field = page.getByLabel('Display name')
        if (!paging) await field.fill('Old draft')
        const headers = page.waitForResponse(target)
        await page.route(
          target,
          (route) => route.continue({ headers: { ...route.request().headers(), 'x-split-body': 'yes' } }),
          { times: 1 },
        )
        await button(page, paging ? 'Show more sessions' : 'Save name')
          .first()
          .click()
        expect((await headers).status()).toBe(200)
        const other = await context.newPage()
        await other.goto('/en-US/')
        await signOutOwner(other)
        await expect(other).toHaveURL(/login/)
        if (owner === 'same owner') {
          await login(other)
          await expect(other.getByRole('heading', { name: 'Your lists' })).toBeVisible()
        } else await signUp(other, 'second@example.com')
        await other.goto(accountPanel('profile'))
        await other.getByLabel('Display name').fill('Current name')
        await button(other, 'Save name').first().click()
        await expect(ownerMenu(other, 'Current name')).toBeVisible()
        await request.post(apiOrigin + '/__mock/finish-body')
        await expect(ownerMenu(page, 'Current name')).toBeVisible()
        if (paging) {
          await expect(page.locator('time')).toHaveCount(3)
          await expect(button(page, 'Show more sessions')).toHaveCount(owner === 'same owner' ? 1 : 0)
        } else await expect(field).toHaveValue('Current name')
      },
    )
  }
}

for (const locale of ['de-DE', 'en-US'] as const) {
  test('connect a program in ' + locale, async ({ page, context }) => {
    const de = locale === 'de-DE'
    await context.grantPermissions(['clipboard-read', 'clipboard-write'])
    await page.setViewportSize({ width: 360, height: 800 })
    await signUp(page)
    const path = accountPanel('api-keys', locale)
    await page.goto(path)
    const tab = page.getByRole('tab', { name: de ? 'Kommandozeile' : 'Command line' })
    await tab.focus()
    const panel = page.getByRole('tabpanel')
    async function check(values: string[]) {
      for (const [i, value] of values.entries()) {
        await panel.getByRole('button').nth(i).click()
        expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(value)
      }
      await expectNoSidewaysScroll(page)
      await expectAccessible(page)
    }
    await check([
      'brew install ostendorf-cloud/tap/my-wishes',
      'my-wishes context create home --server ' + apiOrigin,
      'my-wishes lists list',
    ])
    // The draft wraps a long command, so a phone shows all of it.
    for (const code of await panel.locator('code').all()) {
      const cut = await code.evaluate((el) => el.parentElement!.scrollWidth - el.parentElement!.clientWidth)
      expect(cut).toBeLessThanOrEqual(0)
    }
    await page.evaluate(() => {
      navigator.clipboard.writeText = () => Promise.reject(new Error('refused'))
    })
    await panel.getByRole('button').first().click()
    await expect(
      page.getByText(
        de
          ? 'Es wurde nichts kopiert. Markiere den Text und kopiere ihn von Hand.'
          : 'Nothing was copied. Select the text and copy it by hand.',
      ),
    ).toBeVisible()
    await page.reload()
    await tab.focus()
    await tab.press('ArrowRight')
    await expect(panel.getByRole('link')).toHaveAttribute(
      'href',
      'https://docs.example.com/' + locale + '/guides/connect-an-assistant-with-an-api-token',
    )
    await check([apiOrigin + '/mcp', 'Authorization: Bearer ' + (de ? 'DEIN_SCHLÜSSEL' : 'YOUR_KEY')])
    await page.getByRole('tab', { name: /MCP/ }).press('ArrowLeft')
    await expect(tab).toHaveAttribute('aria-selected', 'true')
    await page.route('**/config.json', (route) => route.fulfill({ json: { api_url: apiOrigin } }))
    await page.reload()
    await expect(tab).toBeVisible()
    await expect(panel.getByRole('link')).toHaveCount(0)
  })
}
