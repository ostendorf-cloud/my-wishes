// SPDX-License-Identifier: Apache-2.0

import type { Page } from '@playwright/test'
import { expectIcons } from './brand.ts'
import { expectFooterVersion } from './footer-version.ts'
import {
  accountPanel,
  actionDialog,
  addWish,
  enableFactor,
  enterCode,
  apiOrigin,
  signOutOwner,
  button,
  chooseView,
  details,
  providerLogin,
  submit,
  login,
  commentAsGuest,
  expect,
  expectAccessible,
  expectNoSidewaysScroll,
  expectPicture,
  expectViewsFitPhone,
  listWithWish,
  openDetails,
  signUp,
  test,
  tinyPng,
  viewButton,
} from './fixtures'

test('without a session every page goes to the login page and back after the sign-in', async ({ page }) => {
  await page.goto('/en-US/lists/new')
  await expect(page).toHaveURL(/\/en-US\/login\?return_to=(%2F|\/)en-US(%2F|\/)lists(%2F|\/)new/)
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
  await expect(page).toHaveTitle('Sign in - My Wishes')
  await expect(page.getByLabel('Email address')).toBeVisible()
  await expect(page.getByLabel('Password', { exact: true })).toBeVisible()
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(page.getByRole('button', { name: /^Language:/ })).toHaveCount(1)
  await expect(page.getByText('Forgot password?')).toHaveCount(0)
  await expect(
    page.getByText('My Wishes', { exact: true }).locator('svg[aria-hidden="true"] path'),
  ).toHaveCount(3)
  await expectIcons(page, (path) => new URL(path, page.url()).href, true)
  await button(page, 'Create account').click()
  await page.getByLabel('Email address').fill('ada@example.com')
  await page.getByLabel('New password').fill('correct horse battery')
  await button(page, 'Create account').click()
  await expect(page.getByRole('heading', { name: 'New list' })).toBeVisible()
  await expect(page).toHaveTitle('New list - My Wishes')
  await expect(
    page.getByText('My Wishes', { exact: true }).locator('svg[aria-hidden="true"] path'),
  ).toHaveCount(3)
})

test('the login page offers the provider only when the operator set one up', async ({ page, request }) => {
  await page.goto('/en-US/login')
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
  await expect(page.getByRole('button', { name: /Sign in with/ })).toHaveCount(0)

  await request.post(`${apiOrigin}/__mock/oidc?mode=on`)
  await page.goto('/de-DE/login')
  const link = page.getByRole('button', { name: 'Mit Example ID anmelden', exact: true })
  await expect(link).toBeVisible()
  await expect(page.getByRole('button', { name: /^Sprache:/ })).toHaveCount(1)
  await expect(page.getByText('Passwort vergessen?')).toHaveCount(0)
  await expect
    .poll(() =>
      link
        .locator('img:visible')
        .first()
        .evaluate((el: HTMLImageElement) => el.naturalWidth),
    )
    .toBeGreaterThan(0)
  await expectAccessible(page)
  await expectNoSidewaysScroll(page)
})

test('an owner signs in through the provider and lands on the lists', async ({ page, request }) => {
  await request.post(`${apiOrigin}/__mock/oidc?mode=on`)
  await providerLogin(page)
  await expect(page).toHaveURL(/\/en-US\/?$/)
  await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
})

test('an owner who signs in only through the provider can set up a second factor', async ({
  page,
  request,
}) => {
  await request.post(`${apiOrigin}/__mock/oidc?mode=on`)
  await providerLogin(page)
  await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
  await page.goto(accountPanel('second-factor'))
  await expect(button(page, 'Set up an authenticator')).toBeVisible()
  await button(page, 'Close').click()
  await expect(page.getByRole('button', { name: /^Password/ })).toHaveCount(0)
})

test.describe('provider errors', () => {
  test.use({ allowStatuses: [403] })
  test('a sign-in the provider could not finish shows a notice and clears the query', async ({
    page,
    request,
  }) => {
    await request.post(`${apiOrigin}/__mock/oidc?mode=fail`)
    await providerLogin(page)
    await expect(page.getByText(/refused/i)).toBeVisible()
    await expect(page).toHaveURL(/account\/return$/)
    await expectAccessible(page)
    await page.getByRole('link', { name: 'Sign in', exact: true }).click()
    await expect(page.getByLabel('Email address')).toBeVisible()
  })
})
test('an owner signs up, makes a list and a wish and shares it', async ({ page }) => {
  await signUp(page)
  await expect(page.getByText('No lists yet')).toBeVisible()
  await expect(
    page.getByText('Create a list for Christmas, a birthday, a wedding or any other occasion.'),
  ).toBeVisible()
  await expectAccessible(page)

  const link = await listWithWish(page)
  expect(link).toMatch(/\/s\/[0-9a-f]{32}$/)
  await expect(page.getByText('€149.90')).toBeVisible()
  await expect(page.getByText('You never see which wish a guest took.')).toBeVisible()

  await page.getByRole('link', { name: 'Your lists', exact: true }).first().click()
  await expect(page.getByRole('link', { name: 'Birthday' })).toBeVisible()
  await expect(page.getByText('1 wish', { exact: true })).toBeVisible()
  await expect(page.getByText('Shared')).toBeVisible()
})

test('a wish can be edited, archived and deleted, and a list closed', async ({ page }) => {
  await signUp(page)
  await listWithWish(page)

  await page.getByRole('link', { name: 'Edit: Espresso machine' }).click()
  await page.getByLabel('Title').fill('Coffee grinder')
  await page.getByLabel('Price').fill('')
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('heading', { name: 'Coffee grinder' })).toBeVisible()
  await expect(page.getByText('€149.90')).toHaveCount(0)

  await page.getByRole('button', { name: 'Archive: Coffee grinder' }).click()
  await expect(page.getByRole('heading', { name: 'Coffee grinder' })).toHaveCount(0)
  await page.getByLabel('Show archived wishes').check()
  await expect(page.getByText('Archived', { exact: true })).toBeVisible()
  await page.getByRole('button', { name: 'Delete: Coffee grinder' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Delete' }).click()
  await expect(page.getByText('No wishes yet')).toBeVisible()

  await page.getByRole('link', { name: 'Edit list' }).click()
  await page.getByLabel('Guests can take wishes from this list').click()
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByText('Guests cannot take wishes from this list.')).toBeVisible()
})

test.describe('fill from a link', () => {
  test.use({ allowStatuses: [422] })

  test('a wish is filled from a shop link and shows its picture to the owner and a guest', async ({
    page,
    browser,
  }) => {
    await signUp(page)
    await page.getByRole('link', { name: 'New list' }).click()
    await page.getByLabel('Title').fill('Birthday')
    await page.getByRole('button', { name: 'Save' }).click()
    await expect(page.getByRole('heading', { name: 'Birthday' })).toBeVisible()
    await page.getByRole('link', { name: 'Add wish' }).click()

    // A link the server cannot read shows the message and keeps the form.
    await page.getByLabel('Product link').fill('https://127.0.0.1/')
    await page.getByRole('button', { name: 'Fill from link' }).click()
    await expect(page.getByRole('alert')).toContainText('could not be read')
    await expect(page.getByLabel('Title', { exact: true })).toHaveValue('')
    await expect(page.getByLabel('Link', { exact: true })).toHaveValue('https://127.0.0.1/')

    // A readable link fills the fields. What the owner typed is replaced only after a question.
    await page.getByLabel('Title', { exact: true }).fill('My own title')
    await page.getByLabel('Product link').fill('https://shop.example/p/1')
    await page.getByRole('button', { name: 'Fill from link' }).click()
    const dialog = page.getByRole('alertdialog')
    await expect(dialog).toBeVisible()
    // Canceling leaves the fields and the picture as they were.
    await dialog.getByRole('button', { name: 'Cancel' }).click()
    await expect(dialog).toBeHidden()
    await expect(page.getByLabel('Title', { exact: true })).toHaveValue('My own title')
    await expect(page.locator('form img')).toHaveCount(0)
    await page.getByRole('button', { name: 'Fill from link' }).click()
    await expect(dialog).toBeVisible()
    await dialog.getByRole('button', { name: 'Replace' }).click()
    await expect(page.getByLabel('Title', { exact: true })).toHaveValue('Espresso machine')
    await expect(page.getByLabel('Shop')).toHaveValue('Example Shop')
    await expect(page.getByLabel('Price')).toHaveValue('149.90')
    await expect(page.getByLabel('Currency')).toHaveValue('EUR')
    await expect(page.getByLabel('Link', { exact: true })).toHaveValue('https://shop.example/p/1')
    await expect(page.getByText('The fields are filled from the link')).toBeVisible()
    await expectAccessible(page)
    await expect(page.locator('form img')).toHaveCount(1)
    await expect(page.locator('form img')).toHaveJSProperty('complete', true)

    await page.getByRole('button', { name: 'Save' }).click()
    await expect(page.getByRole('heading', { name: 'Espresso machine' })).toBeVisible()
    const picture = page.locator('img[src*="/images/"]')
    await expect(picture).toHaveCount(1)
    await expect.poll(() => picture.evaluate((img: HTMLImageElement) => img.naturalWidth)).toBeGreaterThan(0)

    // The picture can be removed on edit.
    await page.getByRole('link', { name: 'Edit: Espresso machine' }).click()
    await page.getByRole('button', { name: 'Remove picture' }).click()
    const removal = page.waitForRequest((r) => r.method() === 'PATCH')
    await page.getByRole('button', { name: 'Save' }).click()
    expect((await removal).postDataJSON()).toEqual({ clear_image: true })
    await expect(page.getByRole('heading', { name: 'Espresso machine' })).toBeVisible()
    await expect(page.locator('img[src*="/images/"]')).toHaveCount(0)

    // A guest sees the picture of a wish that has one.
    await page.getByRole('link', { name: 'Edit: Espresso machine' }).click()
    await page.getByLabel('Product link').fill('https://shop.example/p/1')
    await page.getByRole('button', { name: 'Fill from link' }).click()
    await expect(page.locator('form img')).toHaveCount(1)
    await page.getByRole('button', { name: 'Save' }).click()
    await page.getByRole('button', { name: 'Create guest link' }).click()
    const link = await page.getByLabel('Guest link', { exact: true }).inputValue()
    const guestContext = await browser.newContext()
    const guest = await guestContext.newPage()
    await guest.goto(link)
    const shared = guest.locator('img[src*="/images/"]')
    await expect(shared).toHaveCount(1)
    await expect.poll(() => shared.evaluate((img: HTMLImageElement) => img.naturalWidth)).toBeGreaterThan(0)
    await guestContext.close()
  })

  test('a partial and an unreadable page say what is left to do', async ({ page }) => {
    await signUp(page)
    await listWithWish(page)
    await page.getByRole('link', { name: 'Add wish' }).click()

    await page.getByLabel('Product link').fill('https://shop.example/partial')
    await page.getByRole('button', { name: 'Fill from link' }).click()
    await expect(page.getByRole('status').filter({ hasText: 'Still missing' })).toHaveText(
      'The page does not name everything. Still missing: Price and Picture. Check the fields and add what is missing.',
    )
    await expect(page.getByLabel('Title', { exact: true })).toHaveValue('Espresso machine')

    // The form of a new wish: the link fills the field Link, and the title is a guess from the address.
    await page.reload()
    await page.getByLabel('Product link').fill('https://shop.example/unreadable')
    await page.getByRole('button', { name: 'Fill from link' }).click()
    await expect(page.getByText('This shop does not allow its page to be read.')).toBeVisible()
    await expect(page.getByLabel('Link', { exact: true })).toHaveValue('https://shop.example/unreadable')
    await expect(page.getByLabel('Title', { exact: true })).toHaveValue('Blue Desk Lamp')
    await expectAccessible(page)

    // The picture that is already in the form stays.
    await page.reload()
    await page.getByLabel('Product link').fill('https://shop.example/p/1')
    await page.getByRole('button', { name: 'Fill from link' }).click()
    await expect(page.locator('form img')).toHaveCount(1)
    await page.getByLabel('Product link').fill('https://shop.example/unreadable')
    await page.getByRole('button', { name: 'Fill from link' }).click()
    await page.getByRole('alertdialog').getByRole('button', { name: 'Replace' }).click()
    await expect(page.getByText('This shop does not allow its page to be read.')).toBeVisible()
    await expect(page.getByLabel('Title', { exact: true })).toHaveValue('Espresso machine')
    await expect(page.locator('form img')).toHaveCount(1)
  })
})

test('the owner reads a comment, answers it and deletes it, and sees no reservation word', async ({
  browser,
  page,
}) => {
  await signUp(page)
  await expect(page.getByText('No lists yet')).toBeVisible()
  const link = await listWithWish(page)
  await expect(page.getByText('No comments yet')).toBeVisible()

  // A guest takes the wish and comments with another name: the owner sees only the name of the comment.
  const guest = await commentAsGuest(browser, link, 'Does it come in red?', 'Ottilie')
  await guest.getByRole('button', { name: 'Take this wish: Espresso machine' }).click()
  await guest.getByLabel('Your name').fill('Zebediah')
  await guest.getByRole('button', { name: 'Take this wish', exact: true }).click()
  await expect(guest.getByText('You took 1 of this wish')).toBeVisible()
  await commentAsGuest(browser, link, 'Is the price final?')

  await page.reload()
  await expect(page.getByText('Does it come in red?')).toBeVisible()
  await expect(page.getByText('Ottilie ·', { exact: false })).toBeVisible()
  await expect(page.getByText('Without a name ·', { exact: false })).toBeVisible()
  const text = (await page.locator('body').innerText()).toLowerCase()
  for (const word of ['zebediah', 'took 1', 'still open', 'taken', 'reserved', 'reservation']) {
    expect(text, word).not.toContain(word)
  }
  await expectAccessible(page)

  await page.getByLabel('Your answer to Ottilie').fill('Yes, in red and in black.')
  await page.getByRole('button', { name: 'Send answer' }).first().click()
  await expect(page.getByText('Yes, in red and in black.')).toBeVisible()
  await expect(page.getByLabel('Your answer to Ottilie')).toHaveValue('')

  // The guest reads it.
  await guest.reload()
  await expect(guest.getByText('Yes, in red and in black.')).toBeVisible()

  await page.getByRole('button', { name: 'Delete comment: Espresso machine' }).first().click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Delete' }).click()
  await expect(page.getByText('Does it come in red?')).toHaveCount(0)
  await expect(page.getByText('Is the price final?')).toBeVisible()
  await guest.reload()
  await expect(guest.getByText('Does it come in red?')).toHaveCount(0)
})

test('the comments of the owner view are accessible and fit a phone', async ({ browser, page }) => {
  await page.setViewportSize({ width: 360, height: 740 })
  await signUp(page)
  const link = await listWithWish(page)
  await commentAsGuest(browser, link, 'Does it come in red?', 'Ottilie')
  await page.reload()
  await expect(page.getByText('Does it come in red?')).toBeVisible()
  await expectAccessible(page)
  await expectNoSidewaysScroll(page)
})

test.describe('refused sign-ins', () => {
  test.use({ allowStatuses: [400, 401, 409] })

  test('a wrong password and a taken address show the message of the error', async ({ page }) => {
    await signUp(page)
    await signOutOwner(page)
    await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()

    await login(page, 'wrong password here')
    await expect(page.getByRole('main')).toContainText('Check your sign-in details')
    // The password is gone after a failure, the address stays.
    await expect(page.getByLabel('Password')).toHaveValue('')
    await expect(page.getByLabel('Email address')).toHaveValue('ada@example.com')

    await page.keyboard.press('Escape')
    await button(page, 'Create account').click()
    await page.getByLabel('Email address').fill('ada@example.com')
    await page.getByLabel('New password').fill('correct horse battery')
    await button(page, 'Create account').click()
    await expect(page.getByRole('main').getByText(/Check for an existing account/)).toBeVisible()

    await page.getByLabel('New password').fill('short')
    await button(page, 'Create account').click()
    await expect(page.getByRole('main').getByText(/Check the fields|Passwords need/)).toBeVisible()
  })
})

test('the owner views are accessible and fit a phone', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 740 })
  await page.goto('/en-US/login')
  await expectAccessible(page)
  await expectNoSidewaysScroll(page)
  await signUp(page)
  await expectNoSidewaysScroll(page)

  await listWithWish(page)
  await expectAccessible(page)
  await expectNoSidewaysScroll(page)

  await page.getByRole('link', { name: 'Edit: Espresso machine' }).click()
  await expect(page.getByRole('heading', { name: 'Edit wish' })).toBeVisible()
  await expectAccessible(page)
  await expectNoSidewaysScroll(page)
})

test('an owner creates a token, sees it once and revokes it', async ({ page, context }) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write'])
  await signUp(page)
  await page.goto('/en-US/settings?tab=tokens')
  await expect(page.getByRole('dialog', { name: 'API keys' })).toBeVisible()
  await expect(page.getByText('You have no active API tokens.')).toBeVisible()
  await expect(page.getByText('No refused calls')).toBeVisible()
  await expectAccessible(page)

  await button(page, 'Create API token').click()
  await page.getByLabel('Token name').fill('Notes assistant')
  await page.getByLabel('Scope').fill('write')
  await submit(page, 'Create API token')
  const panel = actionDialog(page)
  await expect(panel).toContainText('appears only once')
  const secret = (await panel.innerText()).match(/wl_[0-9a-f]{32}/)?.[0]
  expect(!!secret).toBe(true)
  await expectAccessible(page)
  await button(page, 'Copy token').click()
  await expect(page.getByText('Token copied')).toBeVisible()
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(secret)
  // A click next to the dialog leaves it open, because the token is shown only once.
  await page.mouse.click(5, 5)
  await expect(panel).toBeVisible()
  await page.evaluate(() => {
    navigator.clipboard.writeText = () => Promise.reject(new Error('refused'))
  })
  await button(page, 'Copy token').click()
  await expect(page.getByText('Nothing was copied.')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(panel).toBeHidden()
  await page.reload()
  await expect(page.getByText('Notes assistant')).toBeVisible()
  await expect(page.getByText(secret!)).toHaveCount(0)
  await page.getByRole('button', { name: /Revoke.*Notes assistant/ }).click()
  await submit(page, 'Revoke')
  await expect(page.getByText('You have no active API tokens.')).toBeVisible()
})
test('a token needs a name', async ({ page }) => {
  await signUp(page)
  await page.goto('/en-US/tokens')
  await button(page, 'Create API token').click()
  await submit(page, 'Create API token')
  await expect(page.getByRole('dialog')).toContainText('Check the fields')
})

test('the refused calls of a token are listed', async ({ page, request }) => {
  await page.setViewportSize({ width: 360, height: 740 })
  await signUp(page)
  await page.goto('/en-US/settings?tab=tokens')
  await expect(page.getByText('No refused calls')).toBeVisible()

  await request.post(`${apiOrigin}/__mock/refusals`, {
    data: { token_name: 'Notes assistant', tool: 'create_wish', reason: 'scope' },
  })
  await page.reload()
  await expect(page.getByText('create_wish')).toBeVisible()
  await expect(page.getByText('with Notes assistant')).toBeVisible()
  await expect(page.getByText('The token is read only.')).toBeVisible()
  await expect(page.getByText('No refused calls')).toHaveCount(0)
  await expectAccessible(page)
  await expectNoSidewaysScroll(page)
})

test('the language switch keeps the page and the theme switch sets the theme', async ({ page }) => {
  await page.goto('/en-US/signup')
  await page.getByRole('button', { name: /^Language: English/ }).click()
  await page.getByRole('menuitemradio', { name: 'Deutsch' }).click()
  await expect(page).toHaveURL(/\/de-DE\/signup$/)
  await expect(page.getByRole('heading', { name: 'Konto anlegen' })).toBeVisible()

  await page.getByRole('button', { name: 'Darstellung' }).click()
  await expect(page.getByRole('menuitemradio', { name: 'System' })).toBeChecked()
  await page.getByRole('menuitemradio', { name: 'Dunkel' }).click()
  await expect(page.locator('html')).toHaveClass(/dark/)
  await expectAccessible(page)
})

test.describe('the language without a language in the address', () => {
  // The token of the guest link is made up, so the guest page gets a 404 from the API.
  test.use({ allowStatuses: [404] })

  test('a choice of language is stored without a cookie, and / and a bare guest link follow it', async ({
    page,
    context,
  }) => {
    await page.goto('/en-US/signup')
    await page.getByRole('button', { name: /^Language: English/ }).click()
    await page.getByRole('menuitemradio', { name: 'Deutsch' }).click()
    await expect(page).toHaveURL(/\/de-DE\/signup$/)
    expect(await page.evaluate(() => localStorage.getItem('ui-locale'))).toBe('de-DE')
    expect(
      (await context.cookies()).map((cookie) => cookie.name).filter((name) => name.includes('locale')),
    ).toEqual([])

    // The browser of the test is English, so German comes from the stored choice.
    await page.goto('/')
    await expect(page).toHaveURL(/\/de-DE\/login/)
    await page.goto('/s/not-a-token')
    await expect(page).toHaveURL(/\/de-DE\/s\/not-a-token$/)
  })

  for (const [language, target] of [
    ['de-AT', 'de-DE'],
    ['fr-FR', 'en-US'],
  ] as const) {
    test.describe(`a browser in ${language}`, () => {
      test.use({ locale: language })

      test(`gets ${target} for / and for a bare guest link`, async ({ page, context }) => {
        await page.goto('/?from=a#top')
        await expect(page).toHaveURL(new RegExp(`/${target}/login`))
        await page.goto('/s/not-a-token')
        await expect(page).toHaveURL(new RegExp(`/${target}/s/not-a-token$`))
        expect(await page.evaluate(() => localStorage.getItem('ui-locale'))).toBeNull()
        expect(
          (await context.cookies()).map((cookie) => cookie.name).filter((name) => name.includes('locale')),
        ).toEqual([])
      })
    })
  }
})

test('a list needs no date and no occasion', async ({ page, browser }) => {
  await page.setViewportSize({ width: 360, height: 740 })
  await signUp(page)
  await page.getByRole('link', { name: 'New list' }).click()
  await expect(page.getByLabel('Occasion (optional)')).toBeVisible()
  await expect(page.getByLabel('Date (optional)')).toHaveAccessibleDescription(
    'A collection of ideas needs no date.',
  )
  await expectAccessible(page)
  await expectNoSidewaysScroll(page)
  await page.getByLabel('Title').fill('Ideas')
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('heading', { name: 'Ideas' })).toBeVisible()

  // Nothing stands where a date or an occasion would, and no separator is left over.
  const clean = async (target: typeof page) => {
    const text = await target.getByRole('main').innerText()
    expect(text).not.toMatch(/null|undefined|Invalid Date/)
    expect(text).not.toMatch(/^\s*[·,|–-]|[·,|–-]\s*$/m)
  }
  await clean(page)
  await page.getByRole('button', { name: 'Create guest link' }).click()
  const link = await page.getByLabel('Guest link', { exact: true }).inputValue()
  const guest = await (await browser.newContext()).newPage()
  await guest.goto(link)
  await expect(guest.getByRole('heading', { name: 'Ideas' })).toBeVisible()
  await clean(guest)
  await guest.context().close()
  await page.getByRole('link', { name: 'Your lists', exact: true }).first().click()
  await expect(page.getByRole('link', { name: 'Ideas' })).toBeVisible()
  await clean(page)

  // A date that was set is removed again.
  await page.getByRole('link', { name: 'Ideas' }).click()
  await page.getByRole('link', { name: 'Edit list' }).click()
  await page.getByLabel('Date (optional)').fill('2027-12-24')
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByText('December 24, 2027')).toBeVisible()
  await page.getByRole('link', { name: 'Edit list' }).click()
  await page.getByLabel('Date (optional)').fill('')
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('heading', { name: 'Ideas' })).toBeVisible()
  await expect(page.getByText('December 24, 2027')).toHaveCount(0)
  await clean(page)
})

test('the build stays visible without configured links', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 740 })
  await page.route('**/config.json', (route) => route.fulfill({ json: { api_url: apiOrigin } }))
  await page.goto('/de-DE/login')
  await expectFooterVersion(page, 'de-DE')
  await expectNoSidewaysScroll(page)
})

test('the footer links to the documentation in the language of the page', async ({ page }) => {
  for (const [locale, name] of [
    ['en-US', 'Documentation'],
    ['de-DE', 'Dokumentation'],
  ]) {
    await page.goto(`/${locale}/login`)
    const docs = page.getByRole('link', { name })
    await expect(docs).toHaveAttribute('href', `https://docs.example.com/${locale}/`)
    await expect(docs).toHaveAttribute('target', '_blank')
    await expect(docs).toHaveAttribute('rel', 'noopener noreferrer')
  }
})

test('a wish takes its picture from a link, on a new wish and on edit', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 740 })
  const foreign: string[] = []
  page.on('request', (request) => {
    if (new URL(request.url()).hostname === 'shop.example') foreign.push(request.url())
  })
  await signUp(page)
  await listWithWish(page)

  await page.getByRole('link', { name: 'Add wish' }).click()
  await page.getByLabel('Title').fill('Vase')
  const file = page.getByLabel('Picture', { exact: true })
  const link = page.getByLabel('Or a link to a picture')
  // A file and a link clear each other.
  await file.setInputFiles(tinyPng)
  await link.fill('https://shop.example/vase.png')
  await expect(file).toHaveValue('')
  await file.setInputFiles(tinyPng)
  await expect(link).toHaveValue('')
  await link.fill('https://shop.example/vase.png')
  await expect(file).toHaveValue('')
  await expectAccessible(page)
  await expectNoSidewaysScroll(page)
  await page.getByRole('button', { name: 'Save' }).click()
  await expectPicture(page, 'Vase')

  // Typing a link takes back a pending removal.
  await page.getByRole('link', { name: 'Edit: Vase' }).click()
  await page.getByRole('button', { name: 'Remove the picture' }).click()
  await link.fill('https://shop.example/other.png')
  await expect(page.getByText('The picture will be removed when you save.')).toHaveCount(0)
  await expectAccessible(page)
  await expectNoSidewaysScroll(page)
  await page.getByRole('button', { name: 'Save' }).click()
  await expectPicture(page, 'Vase')

  await page.getByRole('link', { name: 'Edit: Espresso machine' }).click()
  await link.fill('https://shop.example/espresso.png')
  await page.getByRole('button', { name: 'Save' }).click()
  await expectPicture(page, 'Espresso machine')
  expect(foreign).toEqual([])
})

test.describe('a failed picture link', () => {
  test.use({ allowStatuses: [422] })

  for (const restore of [true, false]) {
    test(`retry a picture after a rename and ${restore ? 'restore the original title' : 'keep the new title'}`, async ({
      page,
    }) => {
      await signUp(page)
      await listWithWish(page)
      await page.getByRole('link', { name: 'Edit: Espresso machine' }).click()
      const patches: unknown[] = []
      page.on('request', (request) => {
        if (request.method() === 'PATCH') patches.push(request.postDataJSON())
      })
      const title = page.getByLabel('Title')
      const link = page.getByLabel('Or a link to a picture')
      const save = page.getByRole('button', { name: 'Save' })
      await title.fill('Grinder')
      await link.fill('https://other.example/grinder.png')
      await save.click()
      await expect(page.getByRole('alert')).toContainText('could not be loaded')
      expect(patches).toEqual([{ title: 'Grinder' }])

      if (restore) await title.fill('Espresso machine')
      await link.fill('https://shop.example/grinder.png')
      await save.click()
      await expect(page.getByRole('link', { name: 'Add wish' })).toBeVisible()
      await page.reload()
      await expectPicture(page, restore ? 'Espresso machine' : 'Grinder')
      expect(patches).toEqual(
        restore ? [{ title: 'Grinder' }, { title: 'Espresso machine' }] : [{ title: 'Grinder' }],
      )
    })
  }

  test('keeps the wish and shows why', async ({ page }) => {
    const foreign: string[] = []
    page.on('request', (request) => {
      if (new URL(request.url()).hostname === 'other.example') foreign.push(request.url())
    })
    await signUp(page)
    await listWithWish(page)
    await page.getByRole('link', { name: 'Add wish' }).click()
    await page.getByLabel('Title').fill('Vase')
    const link = page.getByLabel('Or a link to a picture')
    await link.fill('https://other.example/vase.png')
    await page.getByRole('button', { name: 'Save' }).click()
    // The wish is saved, and the owner lands on its form.
    await expect(page.getByRole('heading', { name: 'Edit wish' })).toBeVisible()
    await expect(page.getByText(/The picture behind this link could not be loaded/)).toBeVisible()
    await expect(page.getByLabel('Title')).toHaveValue('Vase')

    await link.fill('https://other.example/vase.png')
    await page.getByRole('button', { name: 'Save' }).click()
    await expect(page.getByRole('alert')).toContainText('could not be loaded')
    await expect(page.getByLabel('Title')).toHaveValue('Vase')
    expect(foreign).toEqual([])
  })
})

test('the footer links to the imprint and the privacy page of the operator', async ({ page }) => {
  await page.goto('/en-US/login')
  const imprint = page.getByRole('link', { name: 'Imprint' })
  await expect(imprint).toHaveAttribute('href', 'https://example.com/imprint')
  await expect(imprint).toHaveAttribute('target', '_blank')
  await expect(imprint).toHaveAttribute('rel', 'noopener noreferrer')
  await expect(page.getByRole('link', { name: 'Privacy' })).toHaveAttribute(
    'href',
    'https://example.com/privacy',
  )
})

test('an owner adds a picture to a wish, replaces it and removes it', async ({ page }) => {
  await signUp(page)
  await listWithWish(page, 'Espresso machine', 1, tinyPng)
  await expectPicture(page, 'Espresso machine')

  // The edit form shows the current picture, and a new file replaces it.
  await page.getByRole('link', { name: 'Edit: Espresso machine' }).click()
  await expect(page.getByRole('img', { name: 'Picture of the wish Espresso machine' })).toBeVisible()
  await page.getByLabel('Picture', { exact: true }).setInputFiles({ ...tinyPng, name: 'other.png' })
  await page.getByRole('button', { name: 'Save' }).click()
  await expectPicture(page, 'Espresso machine')

  // Remove: the picture stays until the form is saved.
  await page.getByRole('link', { name: 'Edit: Espresso machine' }).click()
  await page.getByRole('button', { name: 'Remove the picture' }).click()
  await expect(page.getByText('The picture will be removed when you save.')).toBeVisible()
  await expect(page.getByRole('img', { name: 'Picture of the wish Espresso machine' })).toHaveCount(0)
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('heading', { name: 'Espresso machine' })).toBeVisible()
  await expect(page.getByRole('img', { name: /Picture of the wish/ })).toHaveCount(0)
})

test('a wrong or too large file shows the error of the field and keeps the old picture', async ({ page }) => {
  await signUp(page)
  await listWithWish(page, 'Espresso machine', 1, tinyPng)
  await page.getByRole('link', { name: 'Edit: Espresso machine' }).click()
  const field = page.getByLabel('Picture', { exact: true })

  // The browser checks the type and the size before it sends a byte.
  await field.setInputFiles({ name: 'notes.txt', mimeType: 'text/plain', buffer: Buffer.from('hello') })
  await expect(page.getByText('Use a JPEG, PNG, GIF or WebP picture.')).toBeVisible()
  await field.setInputFiles({
    name: 'big.png',
    mimeType: 'image/png',
    buffer: Buffer.alloc(6 * 1024 * 1024),
  })
  await expect(page.getByText('This picture is larger than 5 MB.')).toBeVisible()
  await expectAccessible(page)
})

test.describe('a refused picture', () => {
  test.use({ allowStatuses: [400] })

  test('a text file renamed to .png is refused by the server and shown on the field', async ({ page }) => {
    await signUp(page)
    await listWithWish(page)
    await page.getByRole('link', { name: 'Edit: Espresso machine' }).click()
    await page
      .getByLabel('Picture', { exact: true })
      .setInputFiles({ name: 'fake.png', mimeType: 'image/png', buffer: Buffer.from('this is text') })
    await page.getByRole('button', { name: 'Save' }).click()
    await expect(page.getByText('Use a JPEG, PNG, GIF or WebP picture.')).toBeVisible()
    await expect(page.getByRole('heading', { name: 'Edit wish' })).toBeVisible()
  })
})

test('the views with a picture are accessible and fit a phone', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 740 })
  await signUp(page)
  await listWithWish(page, 'Espresso machine', 1, tinyPng)
  await expectPicture(page, 'Espresso machine')
  await expectAccessible(page)
  await expectNoSidewaysScroll(page)

  await page.getByRole('link', { name: 'Edit: Espresso machine' }).click()
  await expect(page.getByLabel('Picture', { exact: true })).toBeVisible()
  await expectAccessible(page)
  await expectNoSidewaysScroll(page)
})

test.describe('with sign-up closed', () => {
  // The page is named so that it is set up first: its set-up resets the mock.
  test.beforeEach(async ({ page, request }) => {
    expect(page.url()).toBe('about:blank')
    await request.post(`${apiOrigin}/__mock/signup?mode=off`)
  })

  test('the login page offers no sign-up and passes axe', async ({ page }) => {
    const asked = page.waitForResponse((response) => response.url().endsWith('/v1/sign-in-methods'))
    await page.goto('/en-US/login')
    await asked
    await expect(page.getByRole('button', { name: 'Sign in' })).toBeVisible()
    await expect(page.getByRole('button', { name: 'Create account' })).toHaveCount(0)
    await expectAccessible(page)
  })

  test('the address of the sign-up leads to the login page of the same language', async ({ page }) => {
    // Notes a password field for a new account, should one ever reach the page.
    await page.addInitScript(() => {
      new MutationObserver(() => {
        if (document.querySelector('input[autocomplete="new-password"]'))
          sessionStorage.setItem('form', 'shown')
      }).observe(document, { childList: true, subtree: true })
    })
    await page.goto('/de-DE/signup?return_to=/de-DE/settings')
    await expect(page).toHaveURL(/\/de-DE\/login\?return_to=(%2F|\/)de-DE(%2F|\/)settings$/)
    await expect(page.getByRole('heading', { name: 'Anmelden' })).toBeVisible()
    expect(await page.evaluate(() => sessionStorage.getItem('form'))).toBeNull()

    await page.goto('/en-US/signup')
    await expect(page).toHaveURL(/\/en-US\/login$/)
    await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
  })
})

const headers = [
  { locale: 'en-US', links: ['Your lists'], signOut: 'Account menu ada@example.com' },
  { locale: 'de-DE', links: ['Deine Listen'], signOut: 'Kontomenü ada@example.com' },
]
for (const { locale, links, signOut } of headers) {
  test(`the header has two rows on a phone in ${locale}`, async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 740 })
    await signUp(page)
    await page.goto(`/${locale}/`)
    await expect(page).toHaveTitle(`${links[0]} - My Wishes`)
    const header = page.getByRole('banner')
    const middle = async (name: string, role: 'link' | 'button' = 'link') => {
      const box = await header.getByRole(role, { name, exact: true }).boundingBox()
      expect(box, name).not.toBeNull()
      return Math.round(box!.y + box!.height / 2)
    }
    const second = await Promise.all(links.map((name) => middle(name)))
    expect(new Set(second).size, `links at ${second.join(', ')}`).toBe(1)
    const first = await middle(signOut, 'button')
    const name = await header.getByRole('link').first().boundingBox()
    expect(Math.abs(Math.round(name!.y + name!.height / 2) - first)).toBeLessThanOrEqual(2)
    expect(second[0]).toBeGreaterThan(first)
    await expectNoSidewaysScroll(page)
  })
}

test.describe('an unknown address', () => {
  // Nuxt logs the error of a page that is not found while the app starts.
  test.use({ allowErrors: ['NUXT_E1005'] })

  test('has a title, passes axe and offers no second try', async ({ page }) => {
    // Without a session the address leads to the login page.
    await signUp(page)
    await page.goto('/de-DE/nothing-here')
    await expect(page.getByRole('link', { name: 'Zurück zu deinen Listen' })).toBeVisible()
    await expect(page).toHaveTitle('Seite nicht gefunden - My Wishes')
    await expectIcons(page, (path) => new URL(path, page.url()).href, true)
    await expect(page.locator('html')).toHaveAttribute('lang', 'de-DE')
    await expectAccessible(page)

    await page.goto('/en-US/nothing-here')
    await expect(page).toHaveTitle('Page not found - My Wishes')
    await expect(page.getByRole('link', { name: 'Back to your lists' })).toBeVisible()
    await expect(page.getByRole('button', { name: 'Try again' })).toHaveCount(0)
    await expectAccessible(page)
  })
})

test('the owner chooses a view, and the browser remembers it for every list', async ({ page, context }) => {
  await signUp(page)
  await listWithWish(page)
  const stored = () => page.evaluate(() => window.localStorage.getItem('wish-view'))
  await expect(viewButton(page, 'List')).toHaveAttribute('aria-pressed', 'true')
  expect(await stored()).toBeNull()

  const cookies = async () => (await context.cookies()).map((cookie) => cookie.name).sort()
  const before = await cookies()
  const requests: string[] = []
  page.on('request', (request) => requests.push(request.url()))
  await chooseView(page, 'Tiles')
  await expect(page.getByRole('heading', { name: 'Espresso machine' })).toBeVisible()
  await expect(page.getByRole('link', { name: 'Edit: Espresso machine' })).toHaveCount(0)
  await chooseView(page, 'Compact')
  await expect(page.getByRole('heading', { name: 'Espresso machine' })).toBeVisible()
  await expect(page.getByText('€149.90')).toBeVisible()
  expect(requests).toEqual([])
  expect(await cookies()).toEqual(before)
  expect(await stored()).toBe('compact')

  await page.reload()
  await expect(viewButton(page, 'Compact')).toHaveAttribute('aria-pressed', 'true')

  // Another list has the same view. Without a wish there is no switch.
  await page.getByRole('link', { name: 'Your lists', exact: true }).first().click()
  await page.getByRole('link', { name: 'New list' }).click()
  await page.getByLabel('Title').fill('Christmas')
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByText('No wishes yet')).toBeVisible()
  await expect(page.getByRole('group', { name: 'View' })).toHaveCount(0)
  await addWish(page, 'Scarf')
  await expect(viewButton(page, 'Compact')).toHaveAttribute('aria-pressed', 'true')
})

test('the switch of the views works with the keyboard and always keeps one view', async ({ page }) => {
  await signUp(page)
  await listWithWish(page)
  await page.getByRole('link', { name: 'Add wish' }).focus()
  await page.keyboard.press('Tab')
  await expect(viewButton(page, 'List')).toBeFocused()
  await page.keyboard.press('ArrowRight')
  await expect(viewButton(page, 'Tiles')).toBeFocused()
  await page.keyboard.press('Enter')
  await expect(viewButton(page, 'Tiles')).toHaveAttribute('aria-pressed', 'true')
  await expect(viewButton(page, 'List')).toHaveAttribute('aria-pressed', 'false')

  await page.keyboard.press('Enter')
  await expect(viewButton(page, 'Tiles')).toHaveAttribute('aria-pressed', 'true')
  await page.keyboard.press('Tab')
  await expect(button(page, 'Espresso machine')).toBeFocused()
  await page.keyboard.press('Enter')
  await expect(details(page)).toBeVisible()
})

for (const view of ['Tiles', 'Compact'] as const) {
  test(`the owner edits, archives, answers and deletes from the details in ${view}`, async ({
    browser,
    page,
  }) => {
    await signUp(page)
    const link = await listWithWish(page)
    await commentAsGuest(browser, link, 'Does it come in red?', 'Ottilie')
    await page.reload()
    await chooseView(page, view)

    await openDetails(page, 'Espresso machine')
    await details(page).getByLabel('Your answer to Ottilie').fill('Yes, in red.')
    await details(page).getByRole('button', { name: 'Send answer' }).click()
    await expect(details(page).getByText('Yes, in red.')).toBeVisible()

    await details(page).getByRole('link', { name: 'Edit: Espresso machine' }).click()
    await page.getByLabel('Title').fill('Tea kettle')
    await page.getByRole('button', { name: 'Save' }).click()
    await expect(page.getByRole('heading', { name: 'Tea kettle' })).toBeVisible()

    // An archived wish leaves the page, and with it the details. They stay open while it is shown.
    await openDetails(page, 'Tea kettle')
    await details(page).getByRole('button', { name: 'Archive: Tea kettle' }).click()
    await expect(details(page)).toHaveCount(0)
    await expect(page).not.toHaveURL(/wish=/)
    await expect(page.getByRole('heading', { name: 'Birthday', level: 1 })).toBeFocused()
    await page.getByLabel('Show archived wishes').click()
    await expect(page.getByText('Archived', { exact: true })).toBeVisible()
    await openDetails(page, 'Tea kettle')
    await details(page).getByRole('button', { name: 'Unarchive: Tea kettle' }).click()
    await expect(details(page).getByRole('button', { name: 'Archive: Tea kettle' })).toBeVisible()

    await details(page).getByRole('button', { name: 'Delete: Tea kettle' }).click()
    await page.getByRole('alertdialog').getByRole('button', { name: 'Delete' }).click()
    await expect(details(page)).toHaveCount(0)
    await expect(page.getByText('No wishes yet')).toBeVisible()
    await expect(page).not.toHaveURL(/wish=/)
  })
}

test('the details follow the address and give the focus back', async ({ page }) => {
  await signUp(page)
  await listWithWish(page)
  await addWish(page, 'Scarf')
  await chooseView(page, 'Tiles')
  const list = page.url()

  // Escape goes back to the list, also when it is pressed twice.
  await openDetails(page, 'Scarf')
  await expect(page).toHaveURL(/[?&]wish=/)
  const opened = page.url()
  await page.keyboard.press('Escape')
  await page.keyboard.press('Escape')
  await expect(details(page)).toHaveCount(0)
  await expect(page).toHaveURL(list)
  await expect(button(page, 'Scarf')).toBeFocused()

  await openDetails(page, 'Scarf')
  await button(page, 'Close').click()
  await expect(details(page)).toHaveCount(0)
  await expect(page).toHaveURL(list)

  // A press outside keeps them open.
  await openDetails(page, 'Scarf')
  await page.mouse.click(5, 5)
  await expect(details(page)).toBeVisible()

  await page.goBack()
  await expect(details(page)).toHaveCount(0)
  await expect(page).toHaveURL(list)
  await expect(button(page, 'Scarf')).toBeFocused()

  await page.goForward()
  await expect(details(page).getByRole('heading', { name: 'Scarf' })).toBeVisible()
  await page.reload()
  await expect(details(page).getByRole('heading', { name: 'Scarf' })).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(page).toHaveURL(list)

  // An address from elsewhere has no entry to go back to. Closing stays on the page.
  await page.goto('about:blank')
  await page.goto(opened)
  await expect(details(page).getByRole('heading', { name: 'Scarf' })).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(details(page)).toHaveCount(0)
  await expect(page).toHaveURL(list)

  await page.goto(`${list}?wish=unknown&from=mail`)
  await expect(page).toHaveURL(`${list}?from=mail`)
  await expect(page.getByRole('heading', { name: 'Scarf' })).toBeVisible()
  await expect(details(page)).toHaveCount(0)
})

test.describe('the pictures of the tiles', () => {
  test.use({ allowStatuses: [500] })

  test('show each kind of picture or the placeholder in a box of the same size', async ({ page }) => {
    await signUp(page)
    await listWithWish(page, 'Uploaded', 1, tinyPng)
    await addWish(page, 'Without')
    await addWish(page, 'Failing', tinyPng)
    await page.getByRole('link', { name: 'Add wish' }).click()
    await page.getByLabel('Product link').fill('https://shop.example/p/1')
    await page.getByRole('button', { name: 'Fill from link' }).click()
    await expect(page.getByText('The fields are filled from the link')).toBeVisible()
    await page.getByLabel('Title', { exact: true }).fill('Imported')
    await page.getByRole('button', { name: 'Save' }).click()
    await expect(page.getByRole('heading', { name: 'Imported' })).toBeVisible()

    const failing = await page
      .getByRole('img', { name: 'Picture of the wish Failing' })
      .evaluate((img: HTMLImageElement) => new URL(img.src).pathname)
    await page.route(`**${failing}*`, (route) => route.fulfill({ status: 500 }))
    await chooseView(page, 'Tiles')
    await page.reload()
    await expectPicture(page, 'Uploaded')
    await expectPicture(page, 'Imported')
    await expect(page.getByRole('heading', { name: 'Failing' })).toBeVisible()
    await expect(page.getByRole('img', { name: /Picture of the wish/ })).toHaveCount(2)

    const tiles = page.getByRole('listitem').filter({ has: page.getByRole('heading', { level: 3 }) })
    await expect(tiles).toHaveCount(4)
    const sizes = await tiles.evaluateAll((items) =>
      items.map((item) => {
        const box = item.querySelector('[data-slot="card"] > div')!.getBoundingClientRect()
        return `${Math.round(box.width)}x${Math.round(box.height)}`
      }),
    )
    expect(new Set(sizes).size).toBe(1)
    const [width, height] = sizes[0]!.split('x')
    expect(width).toBe(height)
  })
})

test('tiles, lines and details of the owner are accessible and fit a phone', async ({ browser, page }) => {
  await signUp(page)
  const link = await listWithWish(page, 'Espresso machine', 1, tinyPng)
  await commentAsGuest(browser, link, 'Does it come in red?', 'Ottilie')
  await addWish(page, 'A wish with a title that is much too long for one line of a narrow phone')
  await expectViewsFitPhone(page, 'Espresso machine')
})

for (const kind of ['list', 'wish']) {
  test(`independent edits survive a reload of the ${kind}`, async ({ page, context }) => {
    await signUp(page)
    await listWithWish(page)
    const list = kind === 'list'
    await page.getByRole('link', { name: list ? 'Edit list' : 'Edit: Espresso machine' }).click()
    await expect(page.getByLabel('Title')).toBeVisible()
    const second = await context.newPage()
    await second.goto(page.url())
    await expect(second.getByLabel('Title')).toHaveValue(list ? 'Birthday' : 'Espresso machine')
    const patches: unknown[] = []
    for (const tab of [page, second])
      tab.on('request', (r) => {
        if (r.method() === 'PATCH') patches.push(r.postDataJSON())
      })
    await page.getByLabel('Title').fill('New title')
    await button(page, 'Save').click()
    await expect(page.getByRole('heading', { name: 'New title' })).toBeVisible()
    await second.getByLabel(list ? 'Occasion' : 'Price').fill(list ? 'Party' : '50')
    await button(second, 'Save').click()
    const changed = second.getByText(list ? 'Party' : '€50.00')
    await expect(changed).toBeVisible()
    await second.reload()
    await expect(changed).toBeVisible()
    await expect(second.getByRole('heading', { name: 'New title' })).toBeVisible()
    expect(patches).toEqual([{ title: 'New title' }, list ? { occasion: 'Party' } : { price_cents: 5000 }])
  })
}

test('explicit clears leave unrelated wish fields alone', async ({ page }) => {
  await signUp(page)
  await listWithWish(page)
  const patches: unknown[] = []
  page.on('request', (r) => {
    if (r.method() === 'PATCH') patches.push(r.postDataJSON())
  })
  for (const date of ['2030-01-02', '']) {
    await page.getByRole('link', { name: 'Edit list' }).click()
    await page.getByLabel('Date (optional)').fill(date)
    await button(page, 'Save').click()
    await expect(page.getByRole('heading', { name: 'Birthday' })).toBeVisible()
  }
  await page.getByRole('link', { name: 'Edit: Espresso machine' }).click()
  await page.getByLabel('Price').fill('')
  await button(page, 'Save').click()
  await page.getByRole('link', { name: 'Edit: Espresso machine' }).click()
  await page.getByLabel('Title').fill('Grinder')
  await button(page, 'Save').click()
  await expect(page.getByRole('heading', { name: 'Grinder' })).toBeVisible()
  expect(patches).toEqual([
    { event_date: '2030-01-02' },
    { event_date: '' },
    { clear_price: true },
    { title: 'Grinder' },
  ])
})

async function replaceLink(page: Page) {
  await button(page, 'Create a new link').click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Replace link' }).click()
}

for (const colorScheme of ['light', 'dark'] as const) {
  test.describe(`guest link in ${colorScheme} mode`, () => {
    test.use({ colorScheme, allowStatuses: [404] })

    test('replacing and revoking ask first and say what is lost', async ({ page, browser }) => {
      await signUp(page)
      const old = await listWithWish(page)
      await page.setViewportSize({ width: 390, height: 844 })
      // Without the toast, which fades out while axe measures the contrast.
      await page.reload()
      const changes: string[] = []
      page.on('request', (r) => {
        if (r.url().endsWith('/share') && ['POST', 'DELETE'].includes(r.method())) changes.push(r.method())
      })
      const guest = await (await browser.newContext()).newPage()
      const works = async (link: string) => {
        await guest.goto(link)
        await expect(guest.getByRole('heading', { name: 'Birthday', level: 1 })).toBeVisible()
      }
      const isGone = async (link: string) => {
        await guest.goto(link)
        await expect(guest.getByRole('heading', { name: 'This list is not available' })).toBeVisible()
      }
      const dialog = page.getByRole('alertdialog')
      for (const [name, text] of [
        ['Create a new link', 'The old link stops working for good.'],
        ['Revoke link', 'This link stays off for good'],
      ] as const) {
        for (const leave of ['Cancel', 'Escape']) {
          await button(page, name).press('Enter')
          await expect(dialog).toContainText(text)
          await expectAccessible(page)
          if (leave === 'Escape') await page.keyboard.press('Escape')
          else await dialog.getByRole('button', { name: 'Cancel' }).click()
          await expect(dialog).toHaveCount(0)
          await expect(button(page, name)).toBeFocused()
        }
      }
      expect(changes).toEqual([])
      await works(old)

      await replaceLink(page)
      const field = page.getByLabel('Guest link', { exact: true })
      await expect(field).not.toHaveValue(old)
      const current = await field.inputValue()
      expect(changes).toEqual(['POST'])
      await isGone(old)
      await works(current)

      await button(page, 'Revoke link').click()
      await dialog.getByRole('button', { name: 'Revoke link' }).click()
      await expect(button(page, 'Create guest link')).toBeVisible()
      expect(changes).toEqual(['POST', 'DELETE'])
      await isGone(current)
      await guest.context().close()
    })

    test('archiving suspends the link, offers no QR code and can still revoke', async ({ page, browser }) => {
      await signUp(page)
      const link = await listWithWish(page)
      await page.setViewportSize({ width: 390, height: 844 })
      const field = page.getByLabel('Guest link', { exact: true })
      const option = page.getByRole('checkbox', { name: /Include the guest link/ })
      const guest = await (await browser.newContext()).newPage()
      await guest.goto(link)
      await expect(guest.getByRole('heading', { name: 'Birthday', level: 1 })).toBeVisible()

      await option.check()
      await button(page, 'Archive list').click()
      await expect(page.getByText('Guests cannot open the link while this list is archived.')).toBeVisible()
      await expect(field).toHaveCount(0)
      for (const name of ['Copy link', 'Create a new link', 'Create guest link'])
        await expect(button(page, name)).toHaveCount(0)
      await expect(option).toHaveCount(0)
      await page.reload()
      await expect(button(page, 'Revoke link')).toBeEnabled()
      await expectAccessible(page)
      await expectNoSidewaysScroll(page)
      await guest.reload()
      await expect(guest.getByRole('heading', { name: 'This list is not available' })).toBeVisible()
      const sent = page.waitForRequest('**/export-pdf')
      const download = page.waitForEvent('download')
      await button(page, 'Export as PDF').click()
      expect((await sent).postDataJSON()).toEqual({ locale: 'en-US', include_share_qr: false })
      await download

      await button(page, 'Unarchive list').click()
      await expect(field).toHaveValue(link)
      await expect(option).not.toBeChecked()
      await guest.reload()
      await expect(guest.getByRole('heading', { name: 'Birthday', level: 1 })).toBeVisible()

      await button(page, 'Archive list').click()
      await button(page, 'Revoke link').click()
      await page.getByRole('alertdialog').getByRole('button', { name: 'Revoke link' }).click()
      await expect(page.getByText('Unarchive it to create a guest link.')).toBeVisible()
      await expect(button(page, 'Create guest link')).toHaveCount(0)
      await button(page, 'Unarchive list').click()
      await expect(button(page, 'Create guest link')).toBeVisible()
      await guest.context().close()
    })
  })
}

test.describe('a list title', () => {
  test.use({ allowStatuses: [400] })
  test('cannot be cleared', async ({ page }) => {
    await signUp(page)
    await listWithWish(page)
    await page.getByRole('link', { name: 'Edit list' }).click()
    await page.getByLabel('Title').fill(' ')
    await button(page, 'Save').click()
    await expect(page.getByText('This field is required.')).toBeVisible()
  })
})

test('a price that cannot be read gets an example in the language of the page', async ({ page }) => {
  await signUp(page)
  await listWithWish(page)
  for (const [locale, edit, label, save, shown, example, fixed, price] of [
    ['en-US', /^Edit: /, 'Price', 'Save', '149.90', 'such as 1234.56', '1234.56', '€1,234.56'],
    ['de-DE', /^Bearbeiten: /, 'Preis', 'Speichern', '1234,56', 'wie 1234,56', '19,90', /19,90\s€/],
  ] as const) {
    await page.goto(page.url().replace(/\/(en-US|de-DE)\//, `/${locale}/`))
    await page.getByRole('link', { name: edit }).click()
    const field = page.getByLabel(label, { exact: true })
    await expect(field).toHaveValue(shown)
    for (const value of ['1.234,56', '1,234.56', '12 €', '19.999']) {
      await field.fill(value)
      await button(page, save).click()
      await expect(page.getByText(example)).toBeVisible()
      await expect(field).toHaveAttribute('aria-invalid', 'true')
      await expect(field).toHaveValue(value)
    }
    await field.fill(fixed)
    await button(page, save).click()
    await expect(page.getByText(price)).toBeVisible()
  }
})

test.describe('a failed refresh in the background', () => {
  test.use({ allowErrors: ['ERR_INTERNET_DISCONNECTED'] })
  for (const [form, label] of [
    ['Edit: Espresso machine', 'Title'],
    ['Edit list', 'Title'],
    [null, 'Your answer to Ottilie'],
  ] as const) {
    test(`keeps what the owner typed in ${form ?? 'an answer'}`, async ({ page, browser }) => {
      await page.clock.install()
      await signUp(page)
      const link = await listWithWish(page)
      const guest = await commentAsGuest(browser, link, 'Which color?', 'Ottilie')
      await guest.context().close()
      await page.reload()
      if (form) await page.getByRole('link', { name: form }).click()
      const field = page.getByLabel(label, { exact: true })
      await field.fill('Half a sentence')
      const detail = /\/(lists|wishes)\/[0-9a-f-]{36}$/
      await page.route(
        (url) => url.origin === apiOrigin && detail.test(url.pathname),
        (route) => route.abort('internetdisconnected'),
      )
      const failed = page.waitForEvent('requestfailed', (request) => detail.test(request.url()))
      await page.clock.fastForward(11_000)
      await page.evaluate(() => document.dispatchEvent(new Event('visibilitychange')))
      await failed
      // The page has to take in the failure first.
      await page.waitForTimeout(300)
      await expect(field).toHaveValue('Half a sentence')
    })
  }
})

test.describe('a list that was deleted in another tab', () => {
  test.use({ allowStatuses: [404] })
  test('is gone after the next refresh', async ({ page }) => {
    await page.clock.install()
    await signUp(page)
    await listWithWish(page)
    const other = await page.context().newPage()
    await other.goto(page.url())
    await button(other, 'Delete list').click()
    await other.getByRole('alertdialog').getByRole('button', { name: 'Delete' }).click()
    await expect(other.getByRole('heading', { name: 'Your lists' })).toBeVisible()

    await page.clock.fastForward(11_000)
    await page.evaluate(() => document.dispatchEvent(new Event('visibilitychange')))
    await expect(page.getByRole('alert').filter({ hasText: 'does not exist' })).toBeVisible()
    await expect(page.getByRole('heading', { name: 'Birthday' })).toHaveCount(0)
    await expect(button(page, 'Copy link')).toHaveCount(0)
  })

  test('shows no error in the tab that deletes it', async ({ page }) => {
    await signUp(page)
    await listWithWish(page)
    await page.evaluate(() => {
      const seen = window as unknown as { errorSeen: boolean }
      seen.errorSeen = false
      new MutationObserver(() => {
        seen.errorSeen ||= document.body.innerText.includes('does not exist')
      }).observe(document.body, { childList: true, subtree: true, characterData: true })
    })
    await button(page, 'Delete list').click()
    await page.getByRole('alertdialog').getByRole('button', { name: 'Delete' }).click()
    await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
    expect(await page.evaluate(() => (window as unknown as { errorSeen: boolean }).errorSeen)).toBe(false)
  })
})

test('rotated link is ready to copy before refresh', async ({ page, context }) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write'])
  await signUp(page)
  const old = await listWithWish(page)
  const field = page.getByLabel('Guest link', { exact: true })
  const gate = Promise.withResolvers<undefined>()
  const post = Promise.withResolvers<undefined>()
  await page.route('**/lists/*/share', async (route) => {
    if (route.request().method() !== 'POST') return route.continue()
    const response = await route.fetch()
    await post.promise
    await route.fulfill({ response, json: { ...(await response.json()), wish_count: 0 } })
  })
  await page.route('**/lists/*', async (route) => {
    if (route.request().method() === 'GET') await gate.promise
    await route.continue()
  })
  const rotation = page.waitForResponse((r) => r.url().endsWith('/share') && r.request().method() === 'POST')
  const refresh = page.waitForResponse(
    (r) => /\/lists\/[^/]+$/.test(r.url()) && r.request().method() === 'GET',
  )
  await replaceLink(page)
  await expect(button(page, 'Copy link')).toBeDisabled()
  post.resolve(undefined)
  const current = new URL('/s/' + (await (await rotation).json()).share_token, old).href
  expect(current).not.toBe(old)
  try {
    await expect(page.getByText(/New guest link created/).first()).toBeVisible()
    await button(page, 'Copy link').click()
    await expect.poll(() => page.evaluate(() => navigator.clipboard.readText())).toBe(current)
    await expect(field).toHaveValue(current)
    await expect(page.getByRole('heading', { name: 'Espresso machine' })).toHaveCount(1)
  } finally {
    gate.resolve(undefined)
  }
  expect((await (await refresh).json()).list.wish_count).toBe(1)
  await expect(field).toHaveValue(current)
  await button(page, 'Revoke link').click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Revoke link' }).click()
  await expect(button(page, 'Create guest link')).toBeVisible()
  await expect(button(page, 'Copy link')).toHaveCount(0)
  await page.getByRole('link', { name: 'Your lists', exact: true }).first().click()
  await expect(page.getByText('1 wish', { exact: true })).toBeVisible()
})

test('whole quantities only when adding a wish', async ({ page }) => {
  await signUp(page)
  await listWithWish(page)
  await page.getByRole('link', { name: 'Add wish' }).click()
  await page.getByLabel('Title').fill('Cups')
  const input = page.getByLabel('How many')
  const sent: number[] = []
  page.on('request', (r) => {
    if (r.method() === 'POST' && r.url().endsWith('/wishes')) sent.push(r.postDataJSON().quantity)
  })
  for (const value of ['2.5', '', '0', '1000']) {
    await input.fill(value)
    await button(page, 'Save').click()
    await expect(input).toHaveAttribute('aria-invalid', 'true')
    await expect(input).toHaveValue(value)
    expect(sent).toEqual([])
  }
  await input.fill('2')
  await button(page, 'Save').click()
  await expect(page.getByRole('heading', { name: 'Cups' })).toBeVisible()
  expect(sent).toEqual([2])
})

test('long title fits owner pages on a phone', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 740 })
  await signUp(page)
  const title = 'W'.repeat(200)
  await page.getByRole('link', { name: 'New list' }).click()
  await page.getByLabel('Title').fill(title)
  await button(page, 'Save').click()
  await expect(page.getByRole('heading', { name: title })).toBeVisible()
  await expectNoSidewaysScroll(page)
  await page.getByRole('link', { name: 'Add wish' }).click({ trial: true })
  await page.getByRole('link', { name: 'Your lists', exact: true }).first().click()
  const link = page.getByRole('link', { name: title })
  await expect(link).toBeVisible()
  await expectNoSidewaysScroll(page)
  await link.click()
  await expect(page.getByRole('heading', { name: title })).toBeVisible()
})

test('archive filters explain where the only wish and list went', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  await signUp(page)
  await listWithWish(page)
  await button(page, 'Archive: Espresso machine').press('Enter')
  const wishes = page.getByRole('checkbox', { name: 'Show archived wishes' })
  await expect(wishes).toBeVisible()
  await expect.soft(page.getByText('No active wishes')).toBeVisible({ timeout: 1000 })
  await wishes.press('Space')
  await expect(page.getByRole('heading', { name: 'Espresso machine' })).toBeVisible()

  await button(page, 'Archive list').click()
  await page.getByRole('link', { name: 'Your lists', exact: true }).first().click()
  const lists = page.getByRole('checkbox', { name: 'Show archived lists' })
  await expect(lists).toBeVisible()
  await expect.soft(page.getByText('No active lists')).toBeVisible({ timeout: 1000 })
  await lists.press('Space')
  await expect(page.getByRole('link', { name: 'Birthday' })).toBeVisible()
})

test.describe('when owner comments fail to load', () => {
  test.use({ allowStatuses: [500] })

  const commentsPath = /\/lists\/[^/]+\/comments$/
  const failure = {
    status: 500,
    contentType: 'application/problem+json',
    json: {
      type: 'about:blank',
      title: 'The server failed to handle the request',
      status: 500,
      code: 'internal',
    },
  }

  test('the owner can retry without losing the list', async ({ page, browser }) => {
    await signUp(page)
    const link = await listWithWish(page)
    const question = 'Would a refurbished machine be OK?'
    const guest = await commentAsGuest(browser, link, question)
    await guest.context().close()

    await page.route(commentsPath, (route) => route.fulfill(failure), { times: 1 })
    await page.reload()
    await expect(page.getByRole('heading', { name: 'Espresso machine' })).toBeVisible()
    await expect(page.getByText('No comments yet')).toHaveCount(0)
    await expect(page.getByText('Comments could not be loaded.')).toBeVisible()
    await button(page, 'Try again').press('Enter')
    await expect(page.getByText(question)).toBeVisible()
    await expect(page.getByText('Comments could not be loaded.')).toHaveCount(0)
  })

  for (const view of ['Tiles', 'Compact'] as const) {
    test(`the owner can retry a stale comments refresh in ${view} details and keep a draft`, async ({
      page,
      browser,
    }) => {
      await page.emulateMedia({ colorScheme: view === 'Tiles' ? 'light' : 'dark' })
      await page.clock.install()
      await signUp(page)
      const link = await listWithWish(page)
      await chooseView(page, view)
      await openDetails(page, 'Espresso machine')
      const wish = details(page)
      await expect(wish.getByText('No comments yet')).toBeVisible()

      const refreshFails = async () => {
        await page.route(commentsPath, (route) => route.fulfill(failure), { times: 1 })
        await page.clock.fastForward(11_000)
        await page.bringToFront()
        await page.evaluate(() => document.dispatchEvent(new Event('visibilitychange')))
        await expect(wish.getByText('Comments could not be loaded.')).toBeVisible()
      }
      const question = 'Would a refurbished machine be OK?'
      const guest = await commentAsGuest(browser, link, question)
      await guest.context().close()
      await refreshFails()
      await expect(wish.getByText('No comments yet')).toHaveCount(0)
      await expectAccessible(page)
      const retry = wish.getByRole('button', { name: 'Try again' })
      await retry.press('Enter')
      await expect(wish.getByText(question)).toBeVisible()
      await expect(retry).toHaveCount(0)

      const draft = wish.getByRole('textbox', { name: /^Your answer to/ })
      await draft.fill('Yes, that would be great.')
      await refreshFails()
      await expect(draft).toHaveValue('Yes, that would be great.')
      await retry.press('Enter')
      await expect(retry).toHaveCount(0)
      await expect(draft).toHaveValue('Yes, that would be great.')
    })
  }
})

test.describe('PDF download', () => {
  test.use({ allowStatuses: [400] })
  test('PDF export asks for guest access again on retry and on the next download', async ({ page }) => {
    await signUp(page)
    await listWithWish(page)
    await page.setViewportSize({ width: 360, height: 800 })
    await expectNoSidewaysScroll(page)
    const option = page.getByRole('checkbox', { name: /Include the guest link/ })
    await expect(option).not.toBeChecked()
    await option.press('Space')
    await expect(option).toBeChecked()
    await replaceLink(page)
    await expect(option).not.toBeChecked()
    await option.check()
    const requests: unknown[] = []
    await page.route('**/lists/*/export-pdf', async (route) => {
      requests.push(route.request().postDataJSON())
      if (requests.length === 1)
        return route.fulfill({
          status: 400,
          contentType: 'application/problem+json',
          json: {
            status: 400,
            code: 'validation_failed',
            title: 'Unavailable',
            errors: [{ field: 'pdf_text', code: 'invalid_format' }],
          },
        })
      await route.continue()
    })
    await button(page, 'Export as PDF').click()
    await expect.poll(() => requests.length).toBe(1)
    await expect(page.getByText(/The PDF font cannot display/)).toBeVisible()
    await expect(page.getByRole('alert').filter({ hasText: /The PDF font cannot display/ })).toBeVisible()
    await expect(button(page, 'Export as PDF')).toBeEnabled()
    await expect(option).not.toBeChecked()
    for (const include of [false, true, false]) {
      if (include) await option.check()
      const download = page.waitForEvent('download')
      await button(page, 'Export as PDF').click()
      expect((await download).suggestedFilename()).toBe('wish-list.pdf')
      expect(requests.at(-1)).toEqual({ locale: 'en-US', include_share_qr: include })
      await expect(option).not.toBeChecked()
    }
    expect(requests[0]).toEqual({ locale: 'en-US', include_share_qr: true })
    await expect(page.getByText(/The PDF font cannot display/)).toHaveCount(0)
    await expectAccessible(page)
    await button(page, 'Revoke link').click()
    await page.getByRole('alertdialog').getByRole('button', { name: 'Revoke link' }).click()
    await expect(option).toHaveCount(0)
    await page.goto(page.url().replace('/en-US/', '/de-DE/'))
    const download = page.waitForEvent('download')
    await button(page, 'Als PDF exportieren').click()
    await download
    expect(requests.at(-1)).toEqual({ locale: 'de-DE', include_share_qr: false })
  })
})

for (const colorScheme of ['light', 'dark'] as const) {
  test(`PDF keyboard download in ${colorScheme} mode`, async ({ page }) => {
    await page.emulateMedia({ colorScheme })
    await signUp(page)
    await listWithWish(page)
    await page.reload()
    const option = page.getByRole('checkbox', { name: /Include the guest link/ })
    const downloadButton = button(page, 'Export as PDF')
    const warning = page.getByText('Anyone with the PDF can scan the code and open the list.')
    for (const width of [360, 1920, 2560]) {
      await page.setViewportSize({ width, height: width === 360 ? 800 : 1080 })
      await expectNoSidewaysScroll(page)
      await downloadButton.focus()
      await page.keyboard.press('Shift+Tab')
      await expect(option).toBeFocused()
      await expect(option).not.toBeChecked()
      await page.keyboard.press('Space')
      await expect(option).toBeChecked()
      await page.keyboard.press('Tab')
      await expect(downloadButton).toBeFocused()
      await expect(warning).toBeInViewport({ ratio: 1 })
      await expect(downloadButton).toBeInViewport({ ratio: 1 })
      const download = page.waitForEvent('download')
      await page.keyboard.press('Enter')
      expect((await download).suggestedFilename()).toBe('wish-list.pdf')
      await expect(option).not.toBeChecked()
    }
  })
}

const profileLogin =
  '/en-US/login?return_to=' + encodeURIComponent('/en-US/account/profile/?filter=a%2Fb#name')

test('password sign-in preserves an encoded query and fragment', async ({ page }) => {
  await signUp(page)
  await signOutOwner(page)
  await expect(page).toHaveURL(/login/)
  await page.goto(profileLogin)
  await page.getByLabel('Email address').fill('ada@example.com')
  await page.getByLabel('Password', { exact: true }).fill('correct horse battery')
  await button(page, 'Sign in').click()
  await expect(page).toHaveURL(
    (url) =>
      url.pathname === '/en-US/account' &&
      url.searchParams.get('panel') === 'profile' &&
      url.searchParams.get('filter') === 'a/b' &&
      url.hash === '#name',
  )
  await expect(page.getByRole('dialog', { name: 'Edit profile' })).toBeVisible()
})

test('a provider ignores an external return destination', async ({ page, request }) => {
  await request.post(apiOrigin + '/__mock/oidc')
  await page.goto('/en-US/login?return_to=//example.com/')
  await button(page, 'Sign in with Example ID').click()
  await expect(page.getByRole('heading', { name: 'Your lists' })).toBeVisible()
})

test('provider sign-in returns once to the profile path despite an encoded query', async ({
  page,
  request,
}) => {
  await request.post(apiOrigin + '/__mock/oidc')
  let starts = 0
  let exchanges = 0
  page.on('request', (request) => {
    if (request.url().endsWith('/oidc/start')) starts++
    if (request.url().endsWith('/oidc/results')) exchanges++
  })
  await page.goto(profileLogin)
  await button(page, 'Sign in with Example ID').click()
  await expect(page).toHaveURL(/\/en-US\/account\?panel=profile$/)
  await expect(page.getByRole('dialog', { name: 'Edit profile' })).toBeVisible()
  expect(starts).toBe(1)
  expect(exchanges).toBe(1)
})

test('a directory return asks for the factor inline and redeems only once', async ({ page, request }) => {
  await signUp(page, 'oidc@example.com')
  await enableFactor(page)
  await signOutOwner(page)
  await expect(page).toHaveURL(/login/)
  await request.post(apiOrigin + '/__mock/oidc')
  await page.route('https://provider.example/authorize', (route) =>
    route.fulfill({ status: 303, headers: { location: new URL('/account/return/', page.url()).href } }),
  )
  let exchanges = 0
  page.on('request', (request) => {
    if (request.url().endsWith('/oidc/results')) exchanges++
  })
  await page.goto('/en-US/account/profile/?filter=a%2Fb#name')
  await button(page, 'Sign in with Example ID').click()
  await expect(page.getByRole('heading', { name: 'Confirm sign-in' })).toBeVisible()
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await enterCode(page)
  await button(page, 'Confirm sign-in').click()
  await expect(page).toHaveURL(/\/en-US\/account\?panel=profile$/)
  await expect(page.getByRole('dialog', { name: 'Edit profile' })).toBeVisible()
  await page.goto('/account/return/')
  await expect(page.getByRole('link', { name: 'Sign in', exact: true })).toBeVisible()
  expect(exchanges).toBe(1)
})
