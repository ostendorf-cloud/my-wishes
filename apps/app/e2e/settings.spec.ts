// SPDX-License-Identifier: Apache-2.0
import { test, expect, signUp, expectAccessible, expectNoSidewaysScroll } from './fixtures'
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
