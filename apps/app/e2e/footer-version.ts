// SPDX-License-Identifier: Apache-2.0

import { expect, type Page } from '@playwright/test'

// All three sites must agree with the input to Compose, even if a build dropped the argument.
export async function expectFooterVersion(page: Page, locale: string) {
  const value = process.env.VERSION?.trim() || 'dev'
  const release = value !== 'dev'
  const label = release ? 'Version' : locale === 'de-DE' ? 'Entwicklungsstand' : 'Build'
  const footer = page.locator('footer')
  const text = footer.locator('span[aria-hidden="true"]:visible').filter({ hasText: /^(dev|v+\d)/ })
  await expect(text).toHaveCount(1)
  await expect(text).toHaveText(release ? `v${value}` : value)
  await expect(footer.locator('a:not([href]), a[href=""]')).toHaveCount(0)
  const links = footer.locator('a[href*="/releases/tag/"]')
  if (!release) {
    await expect(links).toHaveCount(0)
    await expect(text.locator('xpath=ancestor::a')).toHaveCount(0)
    await expect(footer.getByText(`${label} ${value}`, { exact: true })).toHaveCount(1)
    return
  }
  await expect(links).toHaveCount(1)
  await expect(links).toHaveAccessibleName(`${label} ${value}`)
  await expect(links).toHaveAttribute(
    'href',
    `https://github.com/ostendorf-cloud/my-wishes/releases/tag/v${value}`,
  )
  await expect(links).toContainText(`v${value}`)
  await links.focus()
  await page.keyboard.press('Shift+Tab')
  await page.keyboard.press('Tab')
  await expect(links).toBeFocused()
}
