// SPDX-License-Identifier: Apache-2.0
import type { Page } from '@playwright/test'
import {
  accountPanel,
  actionDialog,
  apiOrigin,
  button,
  enableFactor,
  expect,
  expectAccessible,
  expectNoSidewaysScroll,
  login,
  providerLogin,
  signUp,
  submit,
  test,
} from './fixtures'

const action = 'Change password'
const oldPassword = 'correct horse battery'
const newPassword = 'staple battery horse'

async function openForm(page: Page) {
  await page.goto(accountPanel('password'))
  await button(page, action).click()
  await page.locator('select').selectOption('password')
}
async function change(page: Page, current = oldPassword, next = newPassword) {
  await page.getByLabel('Current password').fill(current)
  await page.getByLabel('New password').fill(next)
  await submit(page, action)
}
test.describe('change password', () => {
  test.use({ allowStatuses: [400] })
  test('rejects short passwords and clears both fields after a wrong password', async ({ page }) => {
    await signUp(page)
    await openForm(page)
    const dialog = page.getByRole('dialog')
    await change(page, oldPassword, 'short')
    await expect(dialog).toContainText(/Check the fields|request failed|Passwords need/)
    await change(page, 'incorrect current password')
    await expect(dialog).toContainText(/request failed|Check your sign-in details/)
    await expect(page.getByLabel('Current password')).toHaveValue('')
    await expect(page.getByLabel('New password')).toHaveValue('')
    await change(page)
    await expect(page).toHaveURL(/login/)
    await login(page, oldPassword)
    await expect(page.getByRole('main')).toContainText('Check your sign-in details')
    await login(page, newPassword)
    await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
  })
  test('ends the other sessions', async ({ page, browser }) => {
    await signUp(page)
    const other = await browser.newPage()
    await login(other)
    await expect(other.getByRole('heading', { name: 'Your lists' })).toBeVisible()
    await openForm(page)
    await change(page)
    await expect(page).toHaveURL(/login/)
    await other.reload()
    await expect(other).toHaveURL(/login/)
    await other.close()
  })
  test('accepts a recovery code with a password', async ({ page }) => {
    await signUp(page)
    await enableFactor(page)
    await openForm(page)
    await button(page, 'Recovery code').click()
    await page.getByLabel('Recovery code').fill('mockc-00002')
    await change(page)
    await expect(page).toHaveURL(/login/)
  })
  test('is unavailable without a password', async ({ page, request }) => {
    await request.post(apiOrigin + '/__mock/oidc')
    await providerLogin(page)
    await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
    await page.goto('/en-US/account')
    await expect(page.getByRole('button', { name: /^Second factor|^Linked sign-ins/ })).toHaveCount(1)
    await expect(page.getByRole('button', { name: /^Password/ })).toHaveCount(0)
    await page.goto(accountPanel('linked-sign-ins'))
    await expect(page.getByText(/provider manages your password/)).toBeVisible()
    await page.goto('/en-US/settings?tab=data')
    await page.getByRole('button', { name: /^Delete account/ }).click()
    await expect(button(page, 'Delete account')).toBeVisible()
  })
  test('links to tokens that stay valid', async ({ page }) => {
    await signUp(page)
    await page.goto(accountPanel('password'))
    await expect(page.getByText(/Your API tokens stay valid/)).toBeVisible()
    await page.getByRole('link', { name: 'Go to API tokens' }).click()
    await expect(page).toHaveURL(/account\?panel=api-keys$/)
  })
  for (const [locale, label] of [
    ['de-DE', 'Passwort ändern'],
    ['en-US', action],
  ] as const) {
    for (const colorScheme of ['light', 'dark'] as const) {
      test('keyboard and accessibility in ' + locale + ' ' + colorScheme, async ({ page }) => {
        await page.setViewportSize({ width: 360, height: 740 })
        await page.emulateMedia({ colorScheme })
        await signUp(page)
        await page.goto(accountPanel('password', locale))
        await button(page, label).focus()
        await page.keyboard.press('Enter')
        await expect(actionDialog(page)).toBeVisible()
        await expectAccessible(page)
        await expectNoSidewaysScroll(page)
        await page.keyboard.press('Escape')
        await expect(button(page, label)).toBeFocused()
      })
    }
  }
})
