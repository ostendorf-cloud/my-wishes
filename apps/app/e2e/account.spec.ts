// SPDX-License-Identifier: Apache-2.0
import { secureApp } from './https'
import {
  apiOrigin,
  signOutOwner,
  button,
  enableFactor,
  expect,
  expectAccessible,
  expectNoSidewaysScroll,
  listWithWish,
  login,
  providerLogin,
  signUp,
  submit,
  test,
} from './fixtures'
const action = 'Delete account'
test('a password confirms deletion and all sessions end', async ({ page }) => {
  await signUp(page)
  await page.goto('/en-US/settings?tab=data')
  let sent = 0
  page.on('request', (req) => {
    if (req.url().endsWith('/current/deletion')) sent++
  })
  await button(page, action).click()
  const dialog = page.getByRole('dialog')
  await expect(dialog).toContainText('permanently deleted')
  await submit(page, action)
  await expect(dialog).toContainText('Check the fields')
  await button(page, 'Cancel').click()
  expect(sent).toBe(0)
  await button(page, action).click()
  await page.getByLabel('Current password').fill('wrong password here')
  await submit(page, action)
  await expect(dialog).toContainText('request failed')
  await expect(page.getByLabel('Current password')).toHaveValue('')
  await page.getByLabel('Current password').fill('correct horse battery')
  await submit(page, action)
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
  await login(page)
  await expect(dialog).toContainText('Check your sign-in details')
})
test('deletion with an enrolled factor and a recovery code', async ({ page }) => {
  await signUp(page)
  await enableFactor(page)
  await page.goto('/en-US/settings?tab=data')
  await button(page, action).click()
  await button(page, 'Recovery code').click()
  await page.getByLabel('Current password').fill('correct horse battery')
  await page.getByLabel('Recovery code').fill('mockc-00002')
  await submit(page, action)
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
})
test('a provider owner confirms deletion with a fresh provider sign-in', async ({ page, request }) => {
  await request.post(apiOrigin + '/__mock/oidc')
  await providerLogin(page)
  await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
  await page.goto('/en-US/settings?tab=data')
  await button(page, action).click()
  await submit(page, action)
  await expect(page).toHaveURL(/account\/return$/)
  await expect(page.getByRole('dialog')).toBeVisible()
  await submit(page, action)
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
})
test('explicit linking, return to settings and unlinking', async ({ page, request }) => {
  await signUp(page)
  await request.post(apiOrigin + '/__mock/oidc')
  await page.goto('/en-US/settings')
  const connect = button(page, 'Connect Example ID')
  await expect(connect.locator('img:visible')).toBeVisible()
  await connect.click()
  await submit(page, 'Connect')
  const unlink = page.getByRole('button', { name: /Disconnect.*Example ID/ })
  await expect(unlink).toBeVisible()
  await unlink.click()
  await submit(page, 'Disconnect')
  await expect(unlink).toBeHidden()
})
test('closed signup hides registration but keeps sign-in available', async ({ page, request }) => {
  await page.goto('/en-US/login')
  const signup = page.getByRole('link', { name: 'Create account' })
  await expect(signup).toBeVisible()
  await request.post(apiOrigin + '/__mock/signup?mode=off')
  await page.reload()
  await expect(button(page, 'Sign in')).toBeVisible()
  await expect(signup).toBeHidden()
})
test('a guest taking a wish does not change the deletion warning', async ({ page, browser }) => {
  await signUp(page)
  const link = await listWithWish(page)
  await page.goto('/en-US/settings?tab=data')
  await button(page, action).click()
  const dialog = page.getByRole('dialog')
  const text = await dialog.innerText()
  const guest = await browser.newPage()
  await guest.goto(link)
  await guest.getByRole('button', { name: /^Take this wish/ }).click()
  await guest
    .getByRole('button', { name: /^Take this wish/ })
    .last()
    .click()
  await expect(guest.getByText('You took 1 of this wish')).toBeVisible()
  await guest.close()
  await page.reload()
  await button(page, action).click()
  await expect(dialog).toBeVisible()
  expect(await dialog.innerText()).toBe(text)
})
for (const [locale, label] of [
  ['de-DE', 'Konto löschen'],
  ['en-US', action],
] as const) {
  test('deletion dialog fits a phone in ' + locale, async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 740 })
    await signUp(page)
    await page.goto('/' + locale + '/settings?tab=data')
    await button(page, label).focus()
    await page.keyboard.press('Enter')
    await expect(page.getByRole('dialog')).toBeVisible()
    await expectAccessible(page)
    await expectNoSidewaysScroll(page)
    await page.keyboard.press('Escape')
    await expect(page.getByRole('dialog')).toBeHidden()
  })
}

test('HTTPS binds the owner cookies to the app host and signs out with CSRF', async ({
  baseURL,
  request,
}) => {
  await request.post(apiOrigin + '/__mock/reset')
  await secureApp(baseURL!, async (page) => {
    await signUp(page)
    const cookies = await page.context().cookies()
    expect(cookies.some((c) => c.name === '__Host-wishlist_session' && c.secure && c.httpOnly)).toBe(true)
    expect(cookies.some((c) => c.name === '__Host-wishlist_csrf' && c.secure && !c.httpOnly)).toBe(true)
    await enableFactor(page)
    await page.goto('/en-US/settings?tab=data')
    await signOutOwner(page)
    await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
    await login(page)
    await button(page, 'Recovery code').click()
    await page.getByLabel('Recovery code').fill('mockc-00001')
    await submit(page, 'Confirm sign-in')
    await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
  })
})
