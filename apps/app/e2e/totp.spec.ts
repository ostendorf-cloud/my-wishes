// SPDX-License-Identifier: Apache-2.0
import { readFile } from 'node:fs/promises'
import { encode } from 'uqr'
import {
  accountPanel,
  actionDialog,
  signOutOwner,
  button,
  enableFactor,
  enterCode,
  expect,
  expectAccessible,
  expectNoSidewaysScroll,
  login,
  signUp,
  submit,
  test,
} from './fixtures'

test('turn on, sign in with a code and with a recovery code, then turn off', async ({ page }) => {
  await signUp(page)
  await enableFactor(page)
  await signOutOwner(page)
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
  await login(page)
  await enterCode(page)
  await button(page, 'Confirm sign-in').click()
  await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
  await signOutOwner(page)
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
  await login(page)
  await button(page, 'Recovery code').click()
  await page.getByLabel('Recovery code').fill('mockc-00001')
  await button(page, 'Confirm sign-in').click()
  await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
  await page.goto(accountPanel('second-factor'))
  await expect(page.getByText('Recovery codes left 9')).toBeVisible()
  const action = 'Turn off two-step verification'
  await button(page, action).click()
  await page.locator('select').selectOption('password')

  await button(page, 'Recovery code').click()
  await page.getByLabel('Recovery code').fill('mockc-00002')
  await page.getByLabel('Current password').fill('correct horse battery')
  await submit(page, action)
  await expect(button(page, 'Set up an authenticator')).toBeVisible()
})
test('cancel returns to the first step', async ({ page }) => {
  await signUp(page)
  await page.goto(accountPanel('second-factor'))
  await button(page, 'Set up an authenticator').click()
  await submit(page, 'Set up an authenticator')
  await expect(page.getByRole('dialog')).toContainText('otpauth://')
  await button(page, 'Cancel').click()
  await expect(actionDialog(page)).toBeHidden()
  await expect(button(page, 'Set up an authenticator')).toBeVisible()
})

for (const [locale, text] of [
  [
    'en-US',
    {
      setup: 'Set up an authenticator',
      qr: 'QR code for your authenticator app',
      link: 'Open in an authenticator app on this device',
      otp: 'Authenticator code',
      confirm: 'Confirm setup',
      copy: 'Copy codes',
      copied: 'Recovery codes copied',
      failed: 'Nothing was copied.',
      download: 'Download as text',
      file: 'my-wishes-recovery-codes.txt',
    },
  ],
  [
    'de-DE',
    {
      setup: 'Authenticator einrichten',
      qr: 'QR-Code für deine Authenticator-App',
      link: 'In einer Authenticator-App auf diesem Gerät öffnen',
      otp: 'Authenticator-Code',
      confirm: 'Einrichtung bestätigen',
      copy: 'Codes kopieren',
      copied: 'Wiederherstellungscodes kopiert',
      failed: 'Es wurde nichts kopiert.',
      download: 'Als Text herunterladen',
      file: 'my-wishes-wiederherstellungscodes.txt',
    },
  ],
] as const) {
  test('QR code, key and saving the recovery codes on a phone in ' + locale, async ({ page, context }) => {
    await context.grantPermissions(['clipboard-read', 'clipboard-write'])
    await page.setViewportSize({ width: 360, height: 740 })
    await signUp(page)
    await page.goto(accountPanel('second-factor', locale))
    await button(page, text.setup).click()
    await submit(page, text.setup)

    const dialog = actionDialog(page)
    const uri = await dialog.getByRole('link', { name: text.link }).getAttribute('href')
    expect(uri).toMatch(/^otpauth:\/\/totp\/.*[?&]secret=JBSWY3DPEHPK3PXP&/)
    await expect(dialog.getByTestId('totp-key')).toHaveText('JBSW Y3DP EHPK 3PXP')
    // The squares of the picture are the QR code of that same address.
    const qr = dialog.getByRole('img', { name: text.qr })
    await expect(qr).toBeInViewport({ ratio: 1 })
    const drawn = await qr
      .locator('rect[width="1"]')
      .evaluateAll((all) => all.map((r) => `${r.getAttribute('x')},${r.getAttribute('y')}`))
    const expected = encode(uri!, { ecc: 'M', border: 0 }).data.flatMap((row, y) =>
      row.flatMap((dark, x) => (dark ? [`${x},${y}`] : [])),
    )
    expect(drawn).toEqual(expected)
    await expectAccessible(page)
    await expectNoSidewaysScroll(page)

    await page.getByLabel(text.otp, { exact: true }).first().focus()
    await page.keyboard.type('123456')
    await submit(page, text.confirm)
    await expect(dialog).toContainText('mockc-00000')
    await expect(qr).toBeHidden()
    await expectAccessible(page)
    await expectNoSidewaysScroll(page)
    const codes = Array.from({ length: 10 }, (_, i) => `mockc-0000${i}`).join('\n')
    await button(page, text.copy).click()
    await expect(page.getByText(text.copied)).toBeVisible()
    expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(codes)
    const waiting = page.waitForEvent('download')
    await button(page, text.download).click()
    const download = await waiting
    expect(download.suggestedFilename()).toBe(text.file)
    expect(await readFile(await download.path(), 'utf8')).toBe(codes + '\n')
    await page.evaluate(() => {
      navigator.clipboard.writeText = () => Promise.reject(new Error('refused'))
    })
    await button(page, text.copy).click()
    await expect(page.getByText(text.failed)).toBeVisible()
    await expect(dialog).toContainText('mockc-00009')
  })
}
