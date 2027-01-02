// SPDX-License-Identifier: Apache-2.0

import {
  addWish,
  apiOrigin,
  button,
  chooseView,
  commentAsGuest,
  details,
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
} from './fixtures'

test('a guest takes a wish and gives it back, and the owner sees nothing of it', async ({
  browser,
  page,
}) => {
  await signUp(page)
  const link = await listWithWish(page, 'Espresso machine', 2)

  // A second browser context is a private window: no cookie of the owner.
  const guestContext = await browser.newContext()
  const guest = await guestContext.newPage()
  const problems: string[] = []
  guest.on('console', (message) => message.type() === 'error' && problems.push(message.text()))

  // The bare link goes to the page in the language of the visitor.
  await guest.goto(link)
  await expect(guest).toHaveURL(/\/en-US\/s\/[0-9a-f]{32}$/)
  await expect(guest.getByRole('heading', { name: 'Birthday', level: 1 })).toBeVisible()
  await expect(guest.getByText('2 still open')).toBeVisible()
  await expect(guest.getByRole('button', { name: /^Account menu/ })).toHaveCount(0)
  await expectAccessible(guest)

  // Opening the list sets no cookie, also not a second time. Taking a wish does.
  const guestCookie = async () => (await guestContext.cookies()).find((c) => c.name === 'wishlist_guest')
  expect(await guestCookie()).toBeUndefined()
  await guest.reload()
  await expect(guest.getByText('2 still open')).toBeVisible()
  expect(await guestCookie()).toBeUndefined()

  await guest.getByRole('button', { name: 'Take this wish: Espresso machine' }).click()
  await guest.getByLabel('How many do you take?').fill('1')
  await guest.getByLabel('Your name').fill('Grandma')
  await guest.getByRole('button', { name: 'Take this wish' }).click()
  await expect(guest.getByText('You took 1 of this wish')).toBeVisible()
  await expect(guest.getByText('1 still open')).toBeVisible()
  expect(await guestCookie()).toBeDefined()

  // The same guest after a reload still knows what they took: the browser carries the guest cookie.
  await guest.reload()
  await expect(guest.getByText('You took 1 of this wish')).toBeVisible()

  // The owner reloads: nothing shows a reservation, in the page or in the answers of the API.
  const answers: string[] = []
  page.on('response', async (response) => {
    if (response.url().startsWith(apiOrigin) && response.request().method() === 'GET') {
      answers.push(await response.text())
    }
  })
  await page.reload()
  await expect(page.getByRole('heading', { name: 'Espresso machine' })).toBeVisible()
  const text = (await page.locator('body').innerText()).toLowerCase()
  for (const word of ['grandma', 'took 1', 'still open', 'taken', 'reserved']) {
    expect(text, word).not.toContain(word)
  }
  expect(answers.length).toBeGreaterThan(0)
  for (const answer of answers) {
    expect(answer.toLowerCase()).not.toMatch(/grandma|reservation|available|"mine"|taken|bought/)
  }

  await guest.getByRole('button', { name: 'Give it back: Espresso machine' }).click()
  await expect(guest.getByText('2 still open')).toBeVisible()
  await expect(guest.getByText('You took')).toHaveCount(0)
  expect(problems).toEqual([])
  await guestContext.close()
})

test('a guest writes a comment, reads the answer of the owner and deletes the comment, and no other guest sees it', async ({
  browser,
  page,
  request,
}) => {
  await signUp(page)
  const link = await listWithWish(page)

  const guest = await commentAsGuest(browser, link, 'Does it come in red?', 'Ottilie')
  await expect(guest.getByText('Ottilie ·', { exact: false })).toBeVisible()
  // The form closes after sending and opens empty the next time.
  const write = guest.getByRole('button', { name: 'Write a comment: Espresso machine' })
  await expect(guest.getByLabel('Comment', { exact: true })).toHaveCount(0)
  await expect(write).toBeFocused()
  await write.click()
  await expect(guest.getByLabel('Comment', { exact: true })).toHaveValue('')

  // The owner answers. The guest sees the answer after a reload.
  await request.post(`${apiOrigin}/__mock/answer`, { data: { body: 'Yes, in red and in black.' } })
  await guest.reload()
  await expect(guest.getByText('Does it come in red?')).toBeVisible()
  await expect(guest.getByText('Yes, in red and in black.')).toBeVisible()

  // A second private window is another guest: no comment, no answer.
  const other = await (await browser.newContext()).newPage()
  await other.goto(link)
  await expect(other.getByRole('heading', { name: 'Birthday', level: 1 })).toBeVisible()
  await expect(other.getByText('Does it come in red?')).toHaveCount(0)
  await expect(other.getByText('Yes, in red and in black.')).toHaveCount(0)

  await guest.getByRole('button', { name: 'Delete comment: Espresso machine' }).click()
  await guest.getByRole('alertdialog').getByRole('button', { name: 'Delete' }).click()
  await expect(guest.getByText('Does it come in red?')).toHaveCount(0)
  await guest.reload()
  await expect(guest.getByRole('heading', { name: 'Birthday', level: 1 })).toBeVisible()
  await expect(guest.getByText('Does it come in red?')).toHaveCount(0)
})

test('a guest at the comment cap is told that no more comments are possible', async ({ browser, page }) => {
  await signUp(page)
  const link = await listWithWish(page)
  const guest = await (await browser.newContext()).newPage()
  await guest.goto(link)
  const field = guest.getByLabel('Comment', { exact: true })
  const send = guest.getByRole('button', { name: 'Send comment' })
  const write = guest.getByRole('button', { name: 'Write a comment: Espresso machine' })
  for (let i = 1; i <= 50; i++) {
    await write.click()
    await field.fill(`Comment ${i}`)
    await send.click()
    await expect(field).toHaveCount(0)
  }
  await write.click()
  await field.fill('One too many')
  await send.click()
  await expect(guest.getByText('You cannot write more comments on this wish.')).toBeVisible()
  // A refused comment keeps the form open with its text.
  await expect(field).toHaveValue('One too many')
  await expect(guest.getByText('Reload the page')).toHaveCount(0)
})

test('the comment form opens from its button and closes with Cancel', async ({ browser, page }) => {
  await signUp(page)
  const link = await listWithWish(page)
  const guest = await (await browser.newContext()).newPage()
  await guest.goto(link)
  const write = guest.getByRole('button', { name: 'Write a comment: Espresso machine' })
  const field = guest.getByLabel('Comment', { exact: true })
  await expect(write).toBeVisible()
  await expect(field).toHaveCount(0)
  await expect(guest.getByRole('heading', { name: 'Your comments' })).toHaveCount(0)

  await write.click()
  await expect(field).toBeFocused()
  await field.fill('Never sent')
  await expectAccessible(guest)
  await guest.getByRole('button', { name: 'Cancel' }).click()
  await expect(field).toHaveCount(0)
  await expect(write).toBeFocused()
})

test('a guest cannot cancel a comment that is being sent', async ({ browser, page }) => {
  await signUp(page)
  const link = await listWithWish(page)
  const guest = await (await browser.newContext()).newPage()
  await guest.goto(link)
  // The answer waits until the test has looked at the form.
  let release = () => {}
  const released = new Promise<void>((resolve) => (release = resolve))
  await guest.route('**/comments', async (route) => {
    await released
    await route.continue()
  })
  const field = guest.getByLabel('Comment', { exact: true })
  const cancel = guest.getByRole('button', { name: 'Cancel' })
  await guest.getByRole('button', { name: 'Write a comment: Espresso machine' }).click()
  await field.fill('Does it come in red?')
  await guest.getByRole('button', { name: 'Send comment' }).click()
  await expect(cancel).toBeDisabled()
  release()
  await expect(field).toHaveCount(0)
  await expect(guest.getByText('Does it come in red?')).toBeVisible()
})

// Two first actions at once would get two keys, and one of the entries could not be taken back.
test('a guest without a cookie cannot send a comment while the wish is being taken', async ({
  browser,
  page,
}) => {
  await signUp(page)
  const link = await listWithWish(page)
  const context = await browser.newContext()
  const guest = await context.newPage()
  await guest.goto(link)

  const field = guest.getByLabel('Comment', { exact: true })
  const name = guest.getByLabel('Name for this comment')
  const send = guest.getByRole('button', { name: 'Send comment' })
  await guest.getByRole('button', { name: 'Write a comment: Espresso machine' }).click()
  await field.fill('Does it come in red?')
  await name.fill('Ottilie')

  // The answer of the reservation waits until the test has tried to send the comment.
  let release = () => {}
  const released = new Promise<void>((resolve) => (release = resolve))
  await guest.route('**/reservation', async (route) => {
    await released
    await route.continue()
  })
  const comments: string[] = []
  guest.on('request', (sent) => {
    if (sent.method() === 'POST' && sent.url().endsWith('/comments')) comments.push(sent.url())
  })
  await guest.getByRole('button', { name: 'Take this wish: Espresso machine' }).click()
  await guest.getByRole('button', { name: 'Take this wish', exact: true }).click()
  await expect(send).toBeDisabled()
  await name.press('Enter')
  await expect(field).toHaveValue('Does it come in red?')
  expect(comments).toEqual([])
  expect(await context.cookies()).toEqual([])

  release()
  await expect(guest.getByText('You took 1 of this wish')).toBeVisible()
  await send.click()
  await expect(field).toHaveCount(0)
  expect(comments).toHaveLength(1)

  await guest.reload()
  await expect(guest.getByText('You took 1 of this wish')).toBeVisible()
  await expect(guest.getByText('Does it come in red?')).toBeVisible()
  await context.close()
})

test('a guest cannot send an empty comment', async ({ browser, page }) => {
  await signUp(page)
  const link = await listWithWish(page)
  const guest = await (await browser.newContext()).newPage()
  await guest.goto(link)
  await guest.getByRole('button', { name: 'Write a comment: Espresso machine' }).click()
  await guest.getByRole('button', { name: 'Send comment' }).click()
  await expect(guest.getByText('This field is required.')).toBeVisible()
})

test('a second guest sees what the first guest took as taken, not who took it', async ({ browser, page }) => {
  await signUp(page)
  const link = await listWithWish(page)

  const first = await (await browser.newContext()).newPage()
  await first.goto(link)
  await first.getByRole('button', { name: 'Take this wish: Espresso machine' }).click()
  await first.getByRole('button', { name: 'Take this wish', exact: true }).click()
  await expect(first.getByText('You took 1 of this wish')).toBeVisible()

  const second = await (await browser.newContext()).newPage()
  await second.goto(link)
  await expect(second.getByText('All taken')).toBeVisible()
  await expect(second.getByRole('button', { name: /Take this wish/ })).toHaveCount(0)
  await expect(second.getByText('You took')).toHaveCount(0)
})

test('guests pool money for a wish, and the owner sees nothing of it', async ({ browser, page }) => {
  await signUp(page)
  const link = await listWithWish(page, 'Espresso machine', 1)

  const first = await (await browser.newContext()).newPage()
  await first.goto(link)
  await expect(first.getByRole('button', { name: 'Chip in: Espresso machine' })).toBeVisible()
  await first.getByRole('button', { name: 'Chip in: Espresso machine' }).click()
  await first.getByLabel('Your amount').fill('100,00')
  await first.getByLabel('Your name').fill('Anna')
  await first.getByRole('button', { name: 'Save pledge' }).click()
  await expect(first.getByText('Pledge saved')).toBeVisible()
  await expect(first.getByText('Your pledge')).toBeVisible()
  await expect(first.getByRole('button', { name: 'Take this wish' })).toHaveCount(0)

  // A second guest sees the name and the amount, and chips in the rest.
  const secondContext = await browser.newContext({ viewport: { width: 360, height: 740 } })
  const second = await secondContext.newPage()
  await second.goto(link)
  await expect(second.getByText('Anna')).toBeVisible()
  await expect(second.getByText('€100.00', { exact: true })).toBeVisible()
  await expect(second.getByText('€100.00 of €149.90 pledged')).toBeVisible()
  await expect(second.getByRole('button', { name: 'Take this wish' })).toHaveCount(0)
  await expectAccessible(second)
  await expectNoSidewaysScroll(second)

  await second.getByRole('button', { name: 'Chip in: Espresso machine' }).click()
  await second.getByLabel('Your amount').fill('50')
  await second.getByRole('button', { name: 'Save pledge' }).click()
  await expect(second.getByLabel('Your amount')).toBeVisible()
  await expect(second.getByText('This number is out of range.')).toBeVisible()
  await second.getByLabel('Your amount').fill('49,90')
  await second.getByRole('button', { name: 'Save pledge' }).click()
  await expect(second.getByText('Funded', { exact: true })).toBeVisible()
  await expect(second.getByRole('button', { name: 'Chip in: Espresso machine' })).toHaveCount(0)
  await expect(second.getByRole('button', { name: 'Change pledge: Espresso machine' })).toBeVisible()
  await expectAccessible(second)
  await expectNoSidewaysScroll(second)

  // The owner page shows no pledge, no name and no sum.
  const answers: string[] = []
  page.on('response', async (response) => {
    if (response.url().startsWith(apiOrigin) && response.request().method() === 'GET') {
      answers.push(await response.text())
    }
  })
  await page.reload()
  await expect(page.getByRole('heading', { name: 'Espresso machine' })).toBeVisible()
  const text = (await page.locator('body').innerText()).toLowerCase()
  for (const word of ['anna', 'pledge', 'funded', '100,00', '49,90']) {
    expect(text, word).not.toContain(word)
  }
  expect(answers.length).toBeGreaterThan(0)
  for (const answer of answers) {
    expect(answer.toLowerCase()).not.toMatch(/anna|pledge|funded/)
  }

  // A withdrawal frees the rest again.
  await second.getByRole('button', { name: 'Withdraw pledge: Espresso machine' }).click()
  await expect(second.getByText('Funded', { exact: true })).toHaveCount(0)
  await expect(second.getByRole('button', { name: 'Chip in: Espresso machine' })).toBeVisible()
})

test('a closed list takes no pledge but lets a guest withdraw theirs', async ({ browser, page }) => {
  await signUp(page)
  const link = await listWithWish(page)

  const guest = await (await browser.newContext()).newPage()
  await guest.goto(link)
  await guest.getByRole('button', { name: 'Chip in: Espresso machine' }).click()
  await guest.getByLabel('Your amount').fill('20')
  await guest.getByRole('button', { name: 'Save pledge' }).click()
  await expect(guest.getByText('Your pledge')).toBeVisible()

  await page.getByRole('link', { name: 'Edit list' }).click()
  await page.getByLabel('Guests can take wishes from this list').click()
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByText('Guests cannot take wishes from this list.')).toBeVisible()

  await guest.reload()
  await expect(guest.getByRole('button', { name: /Change pledge/ })).toHaveCount(0)
  await guest.getByRole('button', { name: 'Withdraw pledge: Espresso machine' }).click()
  await expect(guest.getByText('Your pledge')).toHaveCount(0)
})

test('a closed list shows the notice and no button to take, but a guest can still give back', async ({
  browser,
  page,
}) => {
  await signUp(page)
  const link = await listWithWish(page)

  const guest = await (await browser.newContext()).newPage()
  await guest.goto(link)
  await guest.getByRole('button', { name: 'Take this wish: Espresso machine' }).click()
  await guest.getByRole('button', { name: 'Take this wish', exact: true }).click()
  await expect(guest.getByText('You took 1 of this wish')).toBeVisible()

  await page.getByRole('link', { name: 'Edit list' }).click()
  await page.getByLabel('Guests can take wishes from this list').click()
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByText('Guests cannot take wishes from this list.')).toBeVisible()

  await guest.reload()
  await expect(guest.getByText('This list is closed')).toContainText('still read it and write comments')
  await expect(guest.getByRole('button', { name: /^Change/ })).toHaveCount(0)
  await guest.getByRole('button', { name: 'Give it back: Espresso machine' }).click()
  await expect(guest.getByText('All taken')).toHaveCount(0)
})

test.describe('an unknown link', () => {
  test.use({ allowStatuses: [404] })

  test('shows that the list is not available', async ({ page }) => {
    await page.goto('/en-US/s/0000000000000000')
    await expect(page.getByRole('heading', { name: 'This list is not available' })).toBeVisible()
    await expect(page.getByText('Ask the person who sent it to you for a new one.')).toBeVisible()
    await expectAccessible(page)

    await page.goto('/s/0000000000000000')
    await expect(page).toHaveURL(/\/en-US\/s\/0000000000000000$/)
  })
})

test('the guest page is German in a browser that asks for German, accessible, and fits a phone', async ({
  browser,
  page,
}) => {
  await signUp(page)
  const link = await listWithWish(page)

  const context = await browser.newContext({ locale: 'de-DE', viewport: { width: 360, height: 740 } })
  const guest = await context.newPage()
  await guest.goto(link)
  await expect(guest).toHaveURL(/\/de-DE\/s\//)
  await expect(guest.getByText('Noch 1 offen')).toBeVisible()
  await expect(guest.getByText('149,90')).toBeVisible()
  await expectAccessible(guest)
  await expectNoSidewaysScroll(guest)

  // The comment form and a comment with an answer are accessible and fit a phone too.
  await guest.getByRole('button', { name: 'Kommentar schreiben: Espresso machine' }).click()
  await guest.getByLabel('Kommentar', { exact: true }).fill('Gibt es ihn auch in Rot?')
  await guest.getByLabel('Name für diesen Kommentar').fill('Ottilie')
  await guest.getByRole('button', { name: 'Kommentar senden' }).click()
  await expect(guest.getByText('Gibt es ihn auch in Rot?')).toBeVisible()
  await expectAccessible(guest)
  await expectNoSidewaysScroll(guest)

  await guest.getByRole('button', { name: 'Darstellung' }).click()
  await guest.getByRole('menuitemradio', { name: 'Dunkel' }).click()
  await expectAccessible(guest)
  await context.close()
})

test('a guest sees the picture of a wish, and it does not change when the wish is taken', async ({
  browser,
  page,
}) => {
  await signUp(page)
  const link = await listWithWish(page, 'Espresso machine', 1, tinyPng)
  await expectPicture(page, 'Espresso machine')

  const context = await browser.newContext({ viewport: { width: 360, height: 740 } })
  const guest = await context.newPage()
  const pictures: string[] = []
  guest.on('response', (response) => {
    if (response.url().endsWith('/picture')) pictures.push(`${response.status()} ${response.url()}`)
  })
  await guest.goto(link)
  await expectPicture(guest, 'Espresso machine')
  await expectAccessible(guest)
  await expectNoSidewaysScroll(guest)
  // The guest asks the API for it, below the share link, and the request carries no wish of the owner.
  expect(pictures.some((entry) => /^200 .*\/shared\/[0-9a-f]{32}\/wishes\/[^/]+\/picture$/.test(entry))).toBe(
    true,
  )

  await guest.getByRole('button', { name: 'Take this wish: Espresso machine' }).click()
  await guest.getByRole('button', { name: 'Take this wish', exact: true }).click()
  await expect(guest.getByText('All taken')).toBeVisible()
  await expectPicture(guest, 'Espresso machine')
  await context.close()
})

for (const view of ['Tiles', 'Compact'] as const) {
  test(`a guest takes a wish, chips in and comments from the details in ${view}`, async ({
    browser,
    page,
  }) => {
    await signUp(page)
    const link = await listWithWish(page)
    const context = await browser.newContext()
    const guest = await context.newPage()
    await guest.goto(link)
    await chooseView(guest, view)
    const wish = guest.getByRole('listitem').filter({ has: button(guest, 'Espresso machine') })
    const close = async () => {
      await guest.keyboard.press('Escape')
      await expect(details(guest)).toHaveCount(0)
    }

    await openDetails(guest, 'Espresso machine')
    await details(guest).getByRole('button', { name: 'Take this wish: Espresso machine' }).click()
    await details(guest).getByRole('button', { name: 'Take this wish', exact: true }).click()
    await expect(details(guest).getByText('You took 1 of this wish')).toBeVisible()
    await close()
    await expect(wish.getByText('You took this')).toBeVisible()

    await openDetails(guest, 'Espresso machine')
    await details(guest).getByRole('button', { name: 'Give it back: Espresso machine' }).click()
    await expect(details(guest).getByText('1 still open')).toBeVisible()
    await close()
    await expect(wish.getByText('You took this')).toHaveCount(0)

    await openDetails(guest, 'Espresso machine')
    await details(guest).getByRole('button', { name: 'Chip in: Espresso machine' }).click()
    await details(guest).getByLabel('Your amount').fill('20')
    await details(guest).getByRole('button', { name: 'Save pledge' }).click()
    await expect(details(guest).getByText('€20.00 of €149.90 pledged')).toBeVisible()
    await details(guest).getByRole('button', { name: 'Write a comment: Espresso machine' }).click()
    await details(guest).getByLabel('Comment', { exact: true }).fill('Does it come in red?')
    await details(guest).getByRole('button', { name: 'Send comment' }).click()
    await expect(details(guest).getByText('Does it come in red?')).toBeVisible()
    await close()
    await expect(wish.getByText('Your pledge')).toBeVisible()
    await context.close()
  })
}

test('the owner sees nothing of the guests in Tiles, in Compact and in the details', async ({
  browser,
  page,
}) => {
  await signUp(page)
  const link = await listWithWish(page)
  await addWish(page, 'Scarf')

  const guest = await (await browser.newContext()).newPage()
  await guest.goto(link)
  await guest.getByRole('button', { name: 'Take this wish: Scarf' }).click()
  await guest.getByLabel('Your name').fill('Zebediah')
  await guest.getByRole('button', { name: 'Take this wish', exact: true }).click()
  await expect(guest.getByText('You took 1 of this wish')).toBeVisible()
  await guest.getByRole('button', { name: 'Chip in: Espresso machine' }).click()
  await guest.getByLabel('Your amount').fill('149,90')
  await guest.getByLabel('Your name').fill('Grandma')
  await guest.getByRole('button', { name: 'Save pledge' }).click()
  await expect(guest.getByText('Funded', { exact: true })).toBeVisible()

  const words = ['zebediah', 'grandma', 'took 1', 'still open', 'taken', 'reserved', 'reservation']
  const expectBlind = async () => {
    const html = (await page.locator('body').innerHTML()).toLowerCase()
    const text = (await page.locator('body').innerText()).toLowerCase()
    for (const word of [...words, 'pledge', 'funded']) {
      expect(text, word).not.toContain(word)
      expect(html, word).not.toContain(word)
    }
  }
  await page.reload()
  for (const view of ['Tiles', 'Compact'] as const) {
    await chooseView(page, view)
    await expectBlind()
    for (const wish of ['Scarf', 'Espresso machine']) {
      await openDetails(page, wish)
      await expectBlind()
      await page.keyboard.press('Escape')
      await expect(details(page)).toHaveCount(0)
    }
  }
})

test('tiles, lines and details of a guest are accessible and fit a phone', async ({ browser, page }) => {
  await signUp(page)
  const link = await listWithWish(page, 'Espresso machine', 1, tinyPng)
  await addWish(page, 'A wish with a title that is much too long for one line of a narrow phone')
  const guest = await (await browser.newContext()).newPage()
  await guest.goto(link)
  await guest.getByRole('button', { name: 'Chip in: Espresso machine' }).click()
  await guest.getByLabel('Your amount').fill('20')
  await guest.getByRole('button', { name: 'Save pledge' }).click()
  await expect(guest.getByText('Your pledge')).toBeVisible()
  // Without the toast, which fades out while axe measures the contrast.
  await guest.reload()
  await expect(guest.getByText('Your pledge')).toBeVisible()
  await guest.setViewportSize({ width: 2560, height: 1080 })
  const title = guest.getByRole('heading', { level: 1, name: 'Birthday' })
  expect(await title.evaluate((heading) => heading.clientWidth)).toBe(1280)
  await expectViewsFitPhone(guest, 'Espresso machine')
})

for (const [view, outage] of [
  ['List', 'disconnect'],
  ['Tiles', 'disconnect'],
  ['List', 'HTTP 503'],
  ['Tiles', 'HTTP 503'],
] as const) {
  test(`failed pledge keeps the draft in ${view} during ${outage}`, async ({ page, browser }) => {
    await signUp(page)
    const link = await listWithWish(page)
    const guest = await browser.newPage()
    await guest.goto(link)
    if (view === 'Tiles') {
      await chooseView(guest, view)
      await openDetails(guest, 'Espresso machine')
    }
    await button(guest, 'Chip in: Espresso machine').click()
    const amount = guest.getByLabel('Your amount')
    const name = guest.getByLabel('Your name')
    await amount.fill('49.90')
    await name.fill('Sam')
    let attempts = 0
    const retry = Promise.withResolvers<undefined>()
    let offline = true
    await guest.route(`${apiOrigin}/**`, async (route) => {
      const request = route.request()
      const pledge = request.method() === 'PUT' && request.url().endsWith('/pledge')
      if (pledge) attempts++
      if (offline) {
        if (outage === 'disconnect') return route.abort('internetdisconnected')
        return route.fulfill({
          status: 503,
          contentType: 'text/html',
          body: '<h1>Service Unavailable</h1>',
        })
      }
      if (!pledge) return route.continue()
      await retry.promise
      await route.continue()
    })
    const save = button(guest, 'Save pledge')
    await save.click()
    const message =
      outage === 'disconnect' ? /server could not be reached/ : /Something went wrong on the server/
    await expect(guest.getByRole('alert').filter({ hasText: message })).toBeVisible()
    await expect(amount).toHaveValue('49.90')
    await expect(name).toHaveValue('Sam')
    offline = false
    await amount.press('Enter')
    await expect(save).toBeDisabled()
    await guest.keyboard.press('Enter')
    retry.resolve(undefined)
    await expect(save).toHaveCount(0)
    const item = view === 'Tiles' ? details(guest) : guest
    await expect(item.getByText('€49.90 of €149.90 pledged')).toBeVisible()
    await expect(item.getByText('Your pledge')).toHaveCount(1)
    await expect(item.getByRole('button', { name: /Take this wish/ })).toHaveCount(0)
    expect(attempts).toBe(2)
    await guest.close()
  })
}

for (const [view, outage] of [
  ['List', 'disconnect'],
  ['Tiles', 'HTTP 503'],
] as const) {
  test(`a failed reservation or comment keeps the draft in ${view} during ${outage}`, async ({
    page,
    browser,
  }) => {
    await signUp(page)
    const link = await listWithWish(page, 'Cups', 3)
    const guest = await browser.newPage()
    await guest.goto(link)
    if (view === 'Tiles') {
      await chooseView(guest, view)
      await openDetails(guest, 'Cups')
    }
    await expect(button(guest, 'Write a comment: Cups')).toBeVisible()
    let offline = true
    let attempts = 0
    const answer = Promise.withResolvers<undefined>()
    await guest.route(`${apiOrigin}/**`, async (route) => {
      const taking = route.request().method() === 'PUT'
      if (taking) attempts++
      if (offline)
        return outage === 'disconnect'
          ? route.abort('internetdisconnected')
          : route.fulfill({ status: 503, contentType: 'text/html', body: '<h1>Service Unavailable</h1>' })
      if (taking) await answer.promise
      await route.continue()
    })
    const message =
      outage === 'disconnect' ? /server could not be reached/ : /Something went wrong on the server/

    await button(guest, 'Write a comment: Cups').click()
    const comment = guest.getByLabel('Comment', { exact: true })
    await comment.fill('Which color?')
    await button(guest, 'Send comment').click()
    await expect(guest.getByText(message).first()).toBeVisible()
    await expect(comment).toHaveValue('Which color?')

    await button(guest, 'Take this wish: Cups').click()
    const quantity = guest.getByLabel('How many do you take?')
    const name = guest.getByLabel('Your name', { exact: true })
    await quantity.fill('2')
    await name.fill('Sam')
    const take = button(guest, 'Take this wish')
    await take.click()
    await expect(guest.getByRole('alert').filter({ hasText: message })).toBeVisible()
    await expect(quantity).toHaveValue('2')
    await expect(name).toHaveValue('Sam')
    await expect(comment).toHaveValue('Which color?')
    offline = false
    await name.fill('Samira')
    await name.press('Enter')
    await expect(take).toBeDisabled()
    await guest.keyboard.press('Enter')
    answer.resolve(undefined)
    await expect(take).toHaveCount(0)
    await expect(guest.getByText('You took 2 of this wish')).toBeVisible()
    await expect(guest.getByRole('alert').filter({ hasText: message })).toHaveCount(0)
    expect(attempts).toBe(2)
    await button(guest, 'Change how many: Cups').click()
    await expect(name).toHaveValue('Samira')

    // The reason goes with the form, also when the wish is given back later.
    const failure = guest.getByRole('alert').filter({ hasText: message })
    offline = true
    await button(guest, 'Save').click()
    await expect(failure).toBeVisible()
    const form = guest.locator('form').filter({ has: name })
    await form.getByRole('button', { name: 'Cancel' }).click()
    await expect(failure).toHaveCount(0)
    offline = false
    await button(guest, 'Give it back: Cups').click()
    await expect(button(guest, 'Take this wish: Cups')).toBeVisible()
    await expect(failure).toHaveCount(0)
    await guest.close()
  })
}

for (const view of ['List', 'Tiles'] as const) {
  for (const [open, send] of [
    ['Take this wish', 'Take this wish'],
    ['Chip in', 'Save pledge'],
  ] as const) {
    test(`a guest reads why ${open} fails in ${view} once the wish is gone`, async ({ page, browser }) => {
      await signUp(page)
      const link = await listWithWish(page)
      await addWish(page, 'Tea kettle')
      const guest = await browser.newPage()
      await guest.goto(link)
      if (view === 'Tiles') {
        await chooseView(guest, view)
        await openDetails(guest, 'Espresso machine')
      }
      await button(guest, `${open}: Espresso machine`).click()
      if (open === 'Chip in') await guest.getByLabel('Your amount').fill('20')
      await button(page, 'Archive: Espresso machine').click()
      await expect(page.getByText('Wish archived')).toBeVisible()

      await button(guest, send).click()
      // A dialog shows its last wish while it closes. The reason has to stay longer than that.
      await expect(guest.getByRole('button', { name: /: Espresso machine$/ })).toHaveCount(0)
      await expect(guest.getByText('This list or wish does not exist')).toBeVisible()
      await expect(guest.getByText('Espresso machine')).toHaveCount(0)
      await expect(guest.getByText('Tea kettle')).toBeVisible()
      await guest.close()
    })
  }
}

test('a failed refresh in the background keeps the form of a guest', async ({ page, browser }) => {
  await signUp(page)
  const link = await listWithWish(page)
  const guest = await browser.newPage()
  await guest.goto(link)
  await button(guest, 'Take this wish: Espresso machine').click()
  const name = guest.getByLabel('Your name')
  await name.fill('Sam')
  const shared = /\/shared\/[^/]+$/
  await guest.route(shared, (route) => route.abort('internetdisconnected'))
  const failed = guest.waitForEvent('requestfailed', (request) => shared.test(request.url()))
  await guest.evaluate(() => document.dispatchEvent(new Event('visibilitychange')))
  await failed
  // The page has to take in the failure first.
  await guest.waitForTimeout(300)
  await expect(name).toHaveValue('Sam')
  await guest.unroute(shared)
  await button(guest, 'Take this wish').click()
  await expect(guest.getByText('You took 1 of this wish')).toBeVisible()
  await guest.close()
})

test('a guest who is too late reads why and can go on', async ({ page, browser }) => {
  await signUp(page)
  const link = await listWithWish(page)
  const late = await browser.newPage()
  const first = await (await browser.newContext()).newPage()
  for (const guest of [late, first]) {
    await guest.goto(link)
    await button(guest, 'Take this wish: Espresso machine').click()
  }
  await button(first, 'Take this wish').click()
  await expect(first.getByText('You took 1 of this wish')).toBeVisible()
  await button(late, 'Take this wish').click()
  await expect(late.getByRole('alert').filter({ hasText: 'Someone else was faster.' })).toBeVisible()
  await expect(late.getByText('All taken')).toBeVisible()
  await expect(late.getByLabel('Your name')).toHaveCount(0)
  await expect(button(late, 'Write a comment: Espresso machine')).toBeEnabled()
  await first.context().close()
  await late.close()
})

test('a guest with the only piece can change just the name', async ({ page, browser }) => {
  await signUp(page)
  const link = await listWithWish(page)
  const guest = await browser.newPage()
  await guest.goto(link)
  await button(guest, 'Take this wish: Espresso machine').click()
  await button(guest, 'Take this wish').click()
  await expect(button(guest, 'Change how many: Espresso machine')).toHaveCount(0)
  for (const typed of ['Sam', 'Samira']) {
    await button(guest, 'Change name: Espresso machine').press('Enter')
    await expect(guest.getByLabel('How many do you take?')).toHaveCount(0)
    await guest.getByLabel('Your name').fill(typed)
    await guest.getByLabel('Your name').press('Enter')
    await expect(guest.getByLabel('Your name')).toHaveCount(0)
  }
  await guest.reload()
  await button(guest, 'Change name: Espresso machine').click()
  await expect(guest.getByLabel('Your name')).toHaveValue('Samira')
  await guest.close()
})

for (const [locale, open, label, save, example, range, change, prefilled] of [
  [
    'en-US',
    'Chip in',
    'Your amount',
    'Save pledge',
    'such as 1234.56',
    'This number is out of range.',
    'Change pledge',
    '19.90',
  ],
  [
    'de-DE',
    'Geld dazugeben',
    'Dein Betrag',
    'Zusage speichern',
    'wie 1234,56',
    'Diese Zahl liegt außerhalb des erlaubten Bereichs.',
    'Zusage ändern',
    '19,90',
  ],
] as const) {
  test(`a pledge that cannot be read gets an example in ${locale}`, async ({ page, browser }) => {
    await signUp(page)
    const link = await listWithWish(page)
    const guest = await browser.newPage({ locale })
    await guest.goto(link)
    await button(guest, `${open}: Espresso machine`).click()
    const amount = guest.getByLabel(label)
    for (const value of ['1.234,56', '1,234.56', '12 €', '19.999']) {
      await amount.fill(value)
      await button(guest, save).click()
      await expect(guest.getByText(example)).toBeVisible()
      await expect(amount).toHaveValue(value)
    }
    for (const value of ['0', '149.91']) {
      await amount.fill(value)
      await button(guest, save).click()
      await expect(guest.getByText(range)).toBeVisible()
      await expect(guest.getByText(example)).toHaveCount(0)
    }
    await amount.fill('19,90')
    await button(guest, save).click()
    await button(guest, `${change}: Espresso machine`).click()
    await expect(amount).toHaveValue(prefilled)
    await guest.close()
  })
}

test('whole quantities only when taking pieces', async ({ page, browser }) => {
  await signUp(page)
  const link = await listWithWish(page, 'Cups', 3)
  await addWish(page, 'Plate')
  const guest = await browser.newPage()
  await guest.goto(link)
  const sent: number[] = []
  guest.on('request', (r) => {
    if (r.method() === 'PUT' && r.url().endsWith('/reservation')) sent.push(r.postDataJSON().quantity)
  })
  await button(guest, 'Take this wish: Cups').click()
  const input = guest.getByLabel('How many do you take?')
  for (const value of ['2.5', '', '0', '4']) {
    await input.fill(value)
    await button(guest, 'Take this wish').click()
    await expect(input).toHaveAttribute('aria-invalid', 'true')
    await expect(input).toHaveValue(value)
    expect(sent).toEqual([])
  }
  await input.fill('2')
  await button(guest, 'Take this wish').click()
  await expect(guest.getByText('You took 2 of this wish')).toBeVisible()
  await button(guest, 'Change how many: Cups').click()
  await input.fill('3')
  await button(guest, 'Save').click()
  await expect(guest.getByText('You took 3 of this wish')).toBeVisible()
  await button(guest, 'Take this wish: Plate').click()
  await expect(input).toHaveCount(0)
  await button(guest, 'Take this wish').click()
  await expect(guest.getByText('You took 1 of this wish')).toBeVisible()
  expect(sent).toEqual([2, 3, 1])
  await guest.close()
})

test('long title fits a guest phone', async ({ page, browser }) => {
  await signUp(page)
  const link = await listWithWish(page)
  const title = 'W'.repeat(200)
  await page.getByRole('link', { name: 'Edit list' }).click()
  await page.getByLabel('Title').fill(title)
  await button(page, 'Save').click()
  await expect(page.getByRole('heading', { name: title })).toBeVisible()
  const guest = await browser.newPage({ viewport: { width: 360, height: 740 } })
  await guest.goto(link)
  await expect(guest.getByRole('heading', { name: title })).toBeVisible()
  await expectNoSidewaysScroll(guest)
  await button(guest, 'Take this wish: Espresso machine').click()
  await expect(button(guest, 'Take this wish')).toBeVisible()
  await guest.close()
})

test('an empty list title leaves just the app name in both languages', async ({ page }) => {
  const token = 'a'.repeat(32)
  await page.route(`**/shared/${token}`, (route) =>
    route.fulfill({
      json: { title: '', occasion: '', event_date: null, greeting: '', reserve_open: true, wishes: [] },
    }),
  )
  for (const locale of ['en-US', 'de-DE']) {
    await page.goto(`/${locale}/s/${token}`)
    await expect(page.locator('h1')).toBeAttached()
    await expect(page).toHaveTitle('My Wishes')
  }
})
