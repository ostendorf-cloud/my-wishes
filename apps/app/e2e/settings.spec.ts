// SPDX-License-Identifier: Apache-2.0
import {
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
  login,
  expectAccessible,
  expectNoSidewaysScroll,
} from './fixtures'
for (const locale of ['en-US', 'de-DE']) {
  test('account pages and old token link in ' + locale, async ({ page }) => {
    await signUp(page)
    await page.setViewportSize({ width: 360, height: 740 })
    await page.goto('/' + locale + '/tokens?keep=1')
    await expect(page).toHaveURL(/account\/api-keys\?keep=1/)
    await expect(page.locator('main h1')).toHaveCount(1)
    await expect(page.locator('main nav a')).toHaveText(
      locale === 'en-US'
        ? ['Profile', 'Sign-in and security', 'API keys']
        : ['Profil', 'Anmeldung und Sicherheit', 'API-Schlüssel'],
    )
    for (const scheme of ['light', 'dark'] as const) {
      await page.emulateMedia({ colorScheme: scheme })
      for (const id of ['api-tokens', 'security', 'account']) {
        await page.goto('/' + locale + '/settings#' + id)
        await expect(page.locator('#' + id)).toBeVisible()
        await expectNoSidewaysScroll(page)
        await expectAccessible(page)
      }
    }
  })
}
test('account menu keyboard preferences and settings', async ({ page }) => {
  await signUp(page)
  await page.setViewportSize({ width: 360, height: 740 })
  for (const [menu, option, choice] of [
    ['Account menu', 'Language', 'Deutsch'],
    ['Kontomenü', 'Darstellung', 'Dunkel'],
  ] as const) {
    await page.getByRole('button', { name: new RegExp(menu) }).press('Enter')
    await expect(page.getByRole('menu')).toBeVisible()
    await expectAccessible(page)
    await expectNoSidewaysScroll(page)
    await page.getByRole('menuitem', { name: option }).press('ArrowRight')
    await page.getByRole('menuitemradio', { name: choice }).press('Enter')
    await expect(page.getByRole('menu')).toHaveCount(0)
  }
  await expect(page.locator('html')).toHaveClass(/dark/)
  expect(await page.evaluate(() => localStorage.getItem('ui-locale'))).toBe('de-DE')
  await page.getByRole('button', { name: /Kontomenü/ }).press('Enter')
  await page.getByRole('menuitem', { name: 'Profil' }).press('Enter')
  await expect(page).toHaveURL(/de-DE\/account\/profile$/)
})

test('security uses the newly enrolled factor and Back closes the dialog', async ({ page }) => {
  await signUp(page)
  await page.goto('/en-US/settings?tab=data')
  await expect(button(page, 'Delete account')).toBeVisible()
  await page.getByRole('link', { name: 'Profile', exact: true }).click()
  await page.getByRole('link', { name: 'Sign-in and security', exact: true }).click()
  await enableFactor(page, false)
  await button(page, 'Delete account').click()
  await expect(button(page, 'Recovery code')).toBeVisible()
  await page.goBack()
  await expect(page.getByRole('dialog')).toBeHidden()
})

test('appearance preserves the profile path and fragment', async ({ page }) => {
  await signUp(page)
  await page.goto('/en-US/settings?tab=general#appearance')
  // Wait for the editor above the menu to take its space.
  await expect(page.getByLabel('Display name')).toBeVisible()
  const card = page.locator('#appearance')
  await card.getByRole('button', { name: /Theme/ }).click()
  await page.getByRole('menuitemradio', { name: 'Dark' }).click()
  await expect(page.locator('html')).toHaveClass(/dark/)
  await card.getByRole('button', { name: /Language/ }).click()
  await page.getByRole('menuitemradio', { name: 'Deutsch' }).click()
  await expect(page).toHaveURL(/de-DE\/account\/profile#appearance$/)
})

test('a provider token returns to tokens', async ({ page, request }) => {
  await request.post(apiOrigin + '/__mock/oidc')
  await providerLogin(page)
  await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
  await page.goto('/en-US/tokens')
  await button(page, 'Create API token').click()
  await submit(page, 'Example ID')
  await expect(page).toHaveURL(/account\/return$/)
  await page.getByLabel('Token name').fill('Reader')
  await page.getByLabel('Scope').fill('read')
  await submit(page, 'Create API token')
  await expect(button(page, 'Copy token')).toBeVisible()
  await button(page, 'Close').first().click()
  await expect(page).toHaveURL(/account\/api-keys$/)
})

test('a token stays available across browser history', async ({ page }) => {
  await signUp(page)
  await page.goto('/en-US/settings')
  await page.getByRole('link', { name: 'API keys', exact: true }).click()
  await button(page, 'Create API token').click()
  await page.getByLabel('Token name').fill('Reader')
  await page.getByLabel('Scope').fill('read')
  await submit(page, 'Create API token')
  await expect(button(page, 'Copy token')).toBeVisible()
  await page.goBack()
  await expect(page.getByRole('dialog')).toBeHidden()
  await page.goForward()
  await expect(button(page, 'Copy token')).toBeVisible()
})

test('Forward forgets a token after a session switch in another tab', async ({ page, context }) => {
  await signUp(page)
  await page.goto('/en-US/account/security')
  await page.getByRole('link', { name: 'API keys', exact: true }).click()
  await button(page, 'Create API token').click()
  await page.getByLabel('Token name').fill('Reader')
  await page.getByLabel('Scope').fill('read')
  await submit(page, 'Create API token')
  await expect(button(page, 'Copy token')).toBeVisible()
  await page.goBack()
  await expect(page).toHaveURL(/account\/security$/)
  await expect(page.getByRole('dialog')).toBeHidden()

  const other = await context.newPage()
  await other.goto('/en-US/')
  await signOutOwner(other)
  await expect(other).toHaveURL(/login/)
  await signUp(other, 'second@example.com')

  const checking = page.waitForRequest('**/api/me')
  let resume!: () => void
  const paused = new Promise<void>((resolve) => {
    resume = resolve
  })
  await page.route(
    '**/api/me',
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
  await expect(page).toHaveURL(/account\/api-keys$/)
  await expect(button(page, 'Account menu second@example.com')).toBeVisible()
  await expect(button(page, 'Create API token')).toBeEnabled()
  await expect(button(page, 'Copy token')).toHaveCount(0)
})

test('sign-in keeps the original token destination', async ({ page }) => {
  await page.goto('/en-US/tokens')
  await expect(page).toHaveURL(/login\?return_to=/)
  await button(page, 'Create account').click()
  await page.getByLabel('Email address').fill('reader@example.com')
  await page.getByLabel('New password').fill('correct horse battery')
  await button(page, 'Create account').click()
  await expect(page).toHaveURL(/account\/api-keys$/)
  await expect(button(page, 'Create API token')).toBeVisible()
})

test('profile updates the menu, survives reload and clears private details', async ({ page }) => {
  await signUp(page)
  await page.getByRole('button', { name: /Account menu/ }).press('Enter')
  await page.getByRole('menuitem', { name: 'Profile' }).press('Enter')
  const field = page.getByLabel('Display name')
  await field.fill('  Test Owner  ')
  await button(page, 'Save name').first().click()
  const menu = button(page, 'Account menu Test Owner')
  await expect(menu).toBeVisible()
  await menu.click()
  await expect(page.getByRole('menu').getByText('ada@example.com')).toHaveCount(1)
  await page.keyboard.press('Escape')
  await expect(menu).toBeFocused()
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
  await expect(button(page, 'Account menu ada@example.com')).toBeVisible()
})
for (const action of ['Save name', 'Save picture']) {
  test(action + ' keeps profile drafts with the original session', async ({ page, context }) => {
    await signUp(page)
    await page.goto('/en-US/account/profile')
    await page.getByLabel('Display name').fill('First draft')
    await page.getByLabel('Upload picture').setInputFiles(tinyPng)
    await expect(button(page, 'Save picture')).toBeEnabled()

    const other = await context.newPage()
    await other.goto('/en-US/')
    await signOutOwner(other)
    await expect(other).toHaveURL(/login/)
    await signUp(other, 'second@example.com')
    await other.goto('/en-US/account/profile')
    await other.getByLabel('Display name').fill('Second owner')
    await button(other, 'Save name').first().click()
    await expect(button(other, 'Account menu Second owner')).toBeVisible()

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
    await page.goto('/en-US/account/profile')
    await button(page, 'Account menu ada@example.com').click()
    await expect(page.getByRole('menuitem', { name: 'API keys' })).toBeVisible()
    await page.keyboard.press('Escape')
    await page.unroute('**/current/profile')
    await button(page, 'Try again').click()
    await expect(page.getByLabel('Display name')).toBeVisible()
  })
  test('failed edit keeps saved identity and draft', async ({ page }) => {
    await signUp(page)
    await page.goto('/en-US/account/profile')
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
    await expect(button(page, 'Account menu ada@example.com')).toBeVisible()
    await expect(field).toHaveValue('New name')
    await button(page, 'Save name').first().click()
    await expect(button(page, 'Account menu New name')).toBeVisible()
  })
})

test('signing out clears the edited identity before another owner signs in', async ({ page }) => {
  await signUp(page)
  await page.goto('/en-US/settings?tab=general')
  await page.getByLabel('Display name').fill('First owner')
  await button(page, 'Save name').first().click()
  await expect(button(page, 'Account menu First owner')).toBeVisible()
  await signOutOwner(page)
  await button(page, 'Create account').click()
  await page.getByLabel('Email address').fill('next@example.com')
  await page.getByLabel('New password').fill('correct horse battery')
  await button(page, 'Create account').click()
  await expect(button(page, 'Account menu next@example.com')).toBeVisible()
  await expect(page.getByText('First owner')).toHaveCount(0)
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
  await page.goto('/en-US/account/api-keys')
  await page.locator('#api-tokens a[href$="/cli"]').click()
  await page.getByRole('link', { name: 'Open API keys.' }).click()
  await button(page, 'Create API token').click()
  await page.getByLabel('Token name').fill('Terminal')
  await page.getByLabel('Scope').fill('full')
  await submit(page, 'Create API token')
  await expect(button(page, 'Copy token')).toBeVisible()
  await page.keyboard.press('Escape')
  await page.getByRole('button', { name: /Revoke.*Terminal/ }).click()
  await submit(page, 'Revoke')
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
      await page.goto('/' + locale + '/account/profile')
      const field = page.getByLabel(de ? 'Vorname' : 'First name', { exact: true })
      await field.fill('Ada')
      await field.press('Enter')
      await expect(page.getByRole('button', { name: /Ada/ })).toBeVisible()
      await page.reload()
      await expect(field).toHaveValue('Ada')
      await button(page, de ? 'Vorname löschen' : 'Clear first name').click()
      await expect(field).toHaveValue('')
      await page.goto('/' + locale + '/account/security')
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
      response.url().startsWith(new URL(page.url()).origin + '/api/v1/accounts/') &&
      response.url().includes('/pictures/'),
  )
  await request.post(apiOrigin + '/__mock/oidc')
  await providerLogin(page)
  await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
  expect((await copy).headers()['cache-control']).toBe('private, no-cache')
  await page.goto('/en-US/account/security')
  await expect(page.getByRole('link', { name: 'Manage sign-in at Example ID' })).toHaveAttribute(
    'href',
    'https://example.com/realms/demo/account',
  )
  await expect(button(page, 'Change password')).toHaveCount(0)
  await signOutOwner(page)
  await expect(page).toHaveURL(/login/)
  await signUp(page)
  await page.goto('/en-US/account/security')
  await expect(button(page, 'Change password')).toBeVisible()
  await expect(page.getByRole('link', { name: 'Manage sign-in at Example ID' })).toHaveCount(0)
  await button(page, 'Connect Example ID').click()
  await expect(page.getByRole('link', { name: 'Manage sign-in at Example ID' })).toBeVisible()
  await expect(button(page, 'Change password')).toBeVisible()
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
        await page.goto('/en-US/account/' + (paging ? 'security' : 'profile'))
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
        await other.goto('/en-US/account/profile')
        await other.getByLabel('Display name').fill('Current name')
        await button(other, 'Save name').first().click()
        await expect(button(other, 'Account menu Current name')).toBeVisible()
        await request.post(apiOrigin + '/__mock/finish-body')
        await expect(button(page, 'Account menu Current name')).toBeVisible()
        if (paging) {
          await expect(page.locator('time')).toHaveCount(3)
          await expect(button(page, 'Show more sessions')).toHaveCount(owner === 'same owner' ? 1 : 0)
        } else await expect(field).toHaveValue('Current name')
      },
    )
  }
}
