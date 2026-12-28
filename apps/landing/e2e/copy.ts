// SPDX-License-Identifier: Apache-2.0

import { expect, type Page } from '@playwright/test'
import { checkCopy } from '../../app/scripts/i18n-check-lib.ts'

export async function expectLandingCopy(page: Page, locale: string) {
  const messages = await page.evaluate(() => {
    const result: Record<string, string> = { body: document.body.innerText, title: document.title }
    for (const element of document.querySelectorAll('meta[content], [aria-label], [alt], [title]')) {
      for (const attr of ['content', 'aria-label', 'alt', 'title']) {
        const value = element.getAttribute(attr)
        if (value) result[element.outerHTML.slice(0, 80) + attr] = value
      }
    }
    return result
  })
  expect(checkCopy({ name: locale, messages }, true)).toEqual([])
  expect(Object.values(messages).join(' ')).not.toContain('{productName}')
  await expect(page.getByRole('banner')).toContainText('My Wishes')
  await expect(page.getByRole('contentinfo')).toContainText('My Wishes')
  await expect(page.locator('meta[property="og:site_name"]')).toHaveAttribute('content', 'My Wishes')
  await expect(page.locator('meta[property="og:title"]')).toHaveAttribute('content', await page.title())
}
