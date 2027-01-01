// SPDX-License-Identifier: Apache-2.0
import { secureApp } from './https'
import {
  tinyPng,
  accountPanel,
  actionDialog,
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
  await page.goto(accountPanel('delete'))
  let sent = 0
  page.on('request', (req) => {
    if (req.method() === 'POST' && req.url().endsWith('/current/deletion')) sent++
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
  await expect(page.getByRole('main')).toContainText('Check your sign-in details')
})
test('deletion with an enrolled factor and a recovery code', async ({ page }) => {
  await signUp(page)
  await enableFactor(page)
  await page.goto(accountPanel('delete'))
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
  await page.goto(accountPanel('delete'))
  await button(page, action).click()
  await submit(page, 'Example ID')
  await expect(page).toHaveURL(/account\/return$/)
  await expect(page.getByRole('dialog')).toBeVisible()
  await submit(page, action)
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
})
test('provider confirmation returns to the deletion with the pending deletion email', async ({
  page,
  request,
}) => {
  await request.post(apiOrigin + '/__mock/oidc')
  await request.post(apiOrigin + '/__mock/smtp')
  await providerLogin(page)
  await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
  await page.goto('/en-US/confirm-email#' + 'B'.repeat(43))
  await button(page, 'Confirm email').click()
  await submit(page, 'Confirm email')
  await expect(actionDialog(page)).toBeHidden()
  await page.goto(accountPanel('delete'))
  await button(page, action).click()
  await submit(page, 'Example ID')
  await expect(page).toHaveURL(/account\/return$/)
  await submit(page, 'Send link')
  await expect(page).toHaveURL(/account\?panel=delete$/)
  await expect(page.getByText('We sent an email to oidc@example.com')).toBeVisible()
  await expect(button(page, 'Withdraw request')).toBeVisible()
})
test('explicit linking, return to settings and unlinking', async ({ page, request }) => {
  await signUp(page)
  await request.post(apiOrigin + '/__mock/oidc')
  await page.goto(accountPanel('linked-sign-ins'))
  const connect = button(page, 'Connect Example ID')
  await expect(connect.locator('img:visible')).toBeVisible()
  await connect.click()
  const unlink = page.getByRole('button', { name: /Disconnect.*Example ID/ })
  await expect(unlink).toBeVisible()
  await expect(page).toHaveURL(/account\?panel=linked-sign-ins$/)
  await unlink.click()
  await submit(page, 'Disconnect')
  await expect(unlink).toBeHidden()
})
test('closed signup hides registration but keeps sign-in available', async ({ page, request }) => {
  await page.goto('/en-US/login')
  const signup = page.getByRole('button', { name: 'Create account' })
  await expect(signup).toBeVisible()
  await request.post(apiOrigin + '/__mock/signup?mode=off')
  await page.reload()
  await expect(button(page, 'Sign in')).toBeVisible()
  await expect(signup).toBeHidden()
})
test('a guest taking a wish does not change the deletion warning', async ({ page, browser }) => {
  await signUp(page)
  const link = await listWithWish(page)
  await page.goto(accountPanel('delete'))
  await button(page, action).click()
  const dialog = page.getByRole('dialog')
  const text = await dialog.innerText()
  const guest = await browser.newPage()
  const profileRequests: string[] = []
  guest.on('request', (r) => {
    if (/\/profile|\/pictures\//.test(r.url())) profileRequests.push(r.url())
  })
  await guest.goto(link)
  await guest.getByRole('button', { name: /^Take this wish/ }).click()
  await guest
    .getByRole('button', { name: /^Take this wish/ })
    .last()
    .click()
  await expect(guest.getByText('You took 1 of this wish')).toBeVisible()
  await guest.close()
  expect(profileRequests).toEqual([])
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
    await page.goto(accountPanel('delete', locale))
    await button(page, label).focus()
    await page.keyboard.press('Enter')
    await expect(page.getByRole('dialog')).toBeVisible()
    await expectAccessible(page)
    await expectNoSidewaysScroll(page)
    await page.keyboard.press('Escape')
    await expect(actionDialog(page)).toBeHidden()
    await expect(button(page, label)).toBeFocused()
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
    await signOutOwner(page)
    await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
    await login(page)
    await button(page, 'Recovery code').click()
    await page.getByLabel('Recovery code').fill('mockc-00001')
    await button(page, 'Confirm sign-in').click()
    await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
  })
})

test('verify first, withdraw a pending request and explicitly confirm a new link', async ({
  page,
  request,
  browser,
}) => {
  await request.post(apiOrigin + '/__mock/smtp')
  await signUp(page)
  const data = accountPanel('delete')
  await page.goto(data)
  await button(page, action).click()
  await expect(page.getByRole('dialog')).toContainText('deleted at once')
  await button(page, 'Cancel').click()
  await page.goto(accountPanel('profile'))
  await button(page, 'Send confirmation').click()
  await expect(page.getByRole('dialog').getByRole('status').first()).toHaveText(/.+/)
  await page.goto('/en-US/confirm-email#' + 'B'.repeat(43))
  await expect(page).toHaveURL(/confirm-email$/)
  await button(page, 'Confirm email').click()
  await submit(page, 'Confirm email')
  await expect(page.getByRole('dialog')).toBeHidden()
  const send = async () => {
    await page.goto(data)
    await button(page, action).click()
    await page.getByLabel('Current password').fill('correct horse battery')
    await submit(page, 'Send link')
    await expect(button(page, 'Withdraw request')).toBeVisible()
  }
  await send()
  await page.reload()
  await button(page, 'Withdraw request').click()
  await expect(button(page, action)).toBeVisible()
  await send()
  const other = await browser.newPage()
  await signUp(other, 'second@example.com')
  const link = '/en-US/account-deletion#' + 'A'.repeat(43)
  for (let i = 0; i < 2; i++) {
    await other.goto(link)
    await expect(other).toHaveURL(/account-deletion$/)
    await expect(other.getByText('ada@example.com')).toBeVisible()
    await expect(other.getByText(/The link works until/)).toBeVisible()
  }
  await page.reload()
  await expect(button(page, 'Withdraw request')).toBeVisible()
  await button(other, 'Delete account for good').click()
  await expect(other.getByText(/closed/)).toBeVisible()
  await other.goto('/en-US/account')
  await expect(other.getByText('second@example.com', { exact: true }).first()).toBeVisible()
  await other.close()
  await page.reload()
  await expect(page).toHaveURL(/login/)
})
test('invalid deletion fragments never offer confirmation', async ({ page }) => {
  await page.goto('/en-US/account-deletion#invalid')
  await expect(page.getByText(/link no longer works/)).toBeVisible()
  await expect(page).toHaveURL(/account-deletion$/)
  await expect(button(page, 'Delete account for good')).toHaveCount(0)
})

test('HTTPS separates application and API cookies', async ({ request, baseURL }) => {
  test.setTimeout(90000)
  await request.post(apiOrigin + '/__mock/reset')
  await secureApp(
    baseURL!,
    async (page) => {
      const context = page.context()
      context.setDefaultTimeout(12000)
      const csrf = '__Host-wishlist_csrf'
      await context.addCookies([
        { name: csrf, value: 'old', domain: 'app.wishes.test', path: '/', secure: true },
      ])
      await signUp(page)
      await page.reload()
      await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
      const cookies = await context.cookies()
      expect(cookies.find((c) => c.name === '__Host-wishlist_session')?.domain).toBe('api.wishes.test')
      const proofs = cookies.filter((c) => c.name === csrf)
      expect(proofs).toHaveLength(2)
      expect(proofs.every((c) => c.secure && c.value !== 'old' && c.value === proofs[0]?.value)).toBe(true)
      const link = await listWithWish(page)
      const second = await context.newPage()
      await second.goto(accountPanel('profile'))
      await second.getByLabel('Upload picture').setInputFiles(tinyPng)
      await button(second, 'Save picture').click()
      await expect(button(second, 'Remove picture')).toBeVisible()
      await second.reload()
      await expect(button(second, 'Remove picture')).toBeVisible()
      await second.goto('/en-US/')
      await signOutOwner(second)
      await expect.poll(async () => (await context.cookies()).filter((c) => c.name === csrf).length).toBe(0)
      await page.goto(link)
      await page.getByRole('button', { name: /^Take this wish/ }).click()
      await page
        .getByRole('button', { name: /^Take this wish/ })
        .last()
        .click()
      await expect(page.getByText('You took 1 of this wish')).toBeVisible()
      await page.reload()
      await page.getByRole('button', { name: /Give it back/ }).click()
      await expect(page.getByText('You took')).toHaveCount(0)
    },
    true,
  )
})
