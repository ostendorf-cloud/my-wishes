// SPDX-License-Identifier: Apache-2.0
import {
  button,
  submit,
  enableFactor,
  providerLogin,
  apiOrigin,
  test,
  expect,
  signUp,
  expectAccessible,
  expectNoSidewaysScroll,
} from './fixtures'
for (const locale of ['en-US', 'de-DE']) {
  test('settings groups and old token link in ' + locale, async ({ page }) => {
    await signUp(page)
    await page.setViewportSize({ width: 360, height: 740 })
    await page.goto('/' + locale + '/tokens?keep=1')
    await expect(page).toHaveURL(/settings\?keep=1&tab=tokens/)
    await expect(page.locator('main h1')).toHaveCount(1)
    await expect(page.locator('main nav a')).toHaveText(
      locale === 'en-US' ? ['General', 'API tokens', 'Data'] : ['Allgemein', 'API-Token', 'Daten'],
    )
    for (const scheme of ['light', 'dark'] as const) {
      await page.emulateMedia({ colorScheme: scheme })
      for (const id of ['api-tokens', 'security', 'delete']) {
        await page.goto('/' + locale + '/settings#' + id)
        await expect(page.locator('#' + id + ' h2')).toBeVisible()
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
  await page.getByRole('menuitem', { name: 'Einstellungen' }).press('Enter')
  await expect(page).toHaveURL(/de-DE\/settings$/)
})

test('data reloads after setup and back closes its dialog', async ({ page }) => {
  await signUp(page)
  await page.goto('/en-US/settings?tab=data')
  await expect(button(page, 'Delete account')).toBeVisible()
  await page.getByRole('link', { name: 'General', exact: true }).click()
  await enableFactor(page, false)
  await page.getByRole('link', { name: 'Data', exact: true }).click()
  await button(page, 'Delete account').click()
  await expect(button(page, 'Recovery code')).toBeVisible()
  await page.goBack()
  await expect(page.getByRole('dialog')).toBeHidden()
})

test('appearance preserves the group and fragment', async ({ page }) => {
  await signUp(page)
  await page.goto('/en-US/settings?tab=general#appearance')
  const card = page.locator('#appearance')
  await card.getByRole('button', { name: /Theme/ }).click()
  await page.getByRole('menuitemradio', { name: 'Dark' }).click()
  await expect(page.locator('html')).toHaveClass(/dark/)
  await card.getByRole('button', { name: /Language/ }).click()
  await page.getByRole('menuitemradio', { name: 'Deutsch' }).click()
  await expect(page).toHaveURL(/de-DE\/settings\?tab=general#appearance$/)
})

test('a provider token returns to tokens', async ({ page, request }) => {
  await request.post(apiOrigin + '/__mock/oidc')
  await providerLogin(page)
  await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
  await page.goto('/en-US/tokens')
  await button(page, 'Create API token').click()
  await page.getByRole('combobox').selectOption({ label: 'Example ID' })
  await submit(page, 'Create API token')
  await expect(page).toHaveURL(/account\/return$/)
  await page.getByLabel('Token name').fill('Reader')
  await page.getByLabel('Scope').fill('read')
  await submit(page, 'Create API token')
  await expect(button(page, 'Copy token')).toBeVisible()
  await button(page, 'Close').first().click()
  await expect(page).toHaveURL(/settings\?tab=tokens$/)
})

test('a token stays available across browser history', async ({ page }) => {
  await signUp(page)
  await page.goto('/en-US/settings')
  await page.getByRole('link', { name: 'API tokens', exact: true }).click()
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

test('sign-in keeps the original token destination', async ({ page }) => {
  await page.goto('/en-US/tokens')
  await expect(page).toHaveURL(/login\?return_to=/)
  await page.getByRole('link', { name: 'Create account' }).click()
  await button(page, 'Create account').click()
  await page.getByLabel('Email address').fill('reader@example.com')
  await page.getByLabel('New password').fill('correct horse battery')
  await submit(page, 'Create account')
  await expect(page).toHaveURL(/settings\?tab=tokens$/)
  await expect(button(page, 'Create API token')).toBeVisible()
})
