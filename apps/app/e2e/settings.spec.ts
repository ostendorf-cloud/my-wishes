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
