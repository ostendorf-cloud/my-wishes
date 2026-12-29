// SPDX-License-Identifier: Apache-2.0

// `task landing:screenshots`: takes the pictures of the hero from the real web app.
//
// It starts the mock API of the browser tests of the app and the static build of the app, opens
// the board in Chromium in both languages and both themes, and writes optimized WebP files into
// public/screenshots. Then the owner adds pictures to three of the wishes, and the script writes the
// wishes as tiles into the public folder of the documentation. The files are committed. Run it again
// when the web app changes its look.
//
// The static build of the app must exist: the task builds it first.
import { type ChildProcess, spawn } from 'node:child_process'
import { mkdir, readdir, rm, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { chromium, type Page } from '@playwright/test'
import sharp from 'sharp'
import { locales } from '../shared/settings.ts'
import { shotHeight, shotName, shotScales, shotWidth, themes } from '../shared/shots.ts'

const appDir = fileURLToPath(new URL('../../app', import.meta.url))
const outDir = fileURLToPath(new URL('../public/screenshots', import.meta.url))
const docsDir = fileURLToPath(new URL('../../docs/public/pictures', import.meta.url))
// The mock API allows the origin of the static build on port 4173 only, so the ports are the ones
// of the browser tests of the app. Stop `task check:web-e2e` before this task.
const zoomOut = 1.25
const apiPort = 8787
const appPort = 4173
const apiOrigin = `http://127.0.0.1:${apiPort}`
const appOrigin = `http://127.0.0.1:${appPort}`

// What the picture shows: the page a guest opens from the link of a list. Two other guests took and
// pledged before, so the page shows a wish that is taken, one that is partly taken, one with a
// pledge and one that is open. The texts are in the language of the picture.
interface Shown {
  appLocale: string
  list: { title: string; occasion: string; greeting: string }
  wishes: {
    title: string
    description: string
    shop: string
    price: number
    priority: number
    quantity: number
  }[]
  names: [string, string, string]
}
const shown: Record<string, Shown> = {
  'en-US': {
    appLocale: 'en-US',
    list: {
      title: 'Ada turns 40',
      occasion: 'Birthday',
      greeting: 'Thank you for helping me celebrate. Take what you like, I will not know who took what.',
    },
    wishes: [
      {
        title: 'Espresso machine',
        description: 'A small one for the kitchen, with a steam wand.',
        shop: 'Kaffeeland',
        price: 14990,
        priority: 2,
        quantity: 1,
      },
      {
        title: 'Hiking boots',
        description: 'Size 40, waterproof.',
        shop: 'Trailhouse',
        price: 12900,
        priority: 1,
        quantity: 1,
      },
      {
        title: 'Seasonal baking book',
        description: 'Cakes and bread for every month.',
        shop: 'Bookshop Nord',
        price: 2800,
        priority: 1,
        quantity: 2,
      },
      {
        title: 'Picnic blanket',
        description: 'Large and waterproof on one side.',
        shop: 'Outdoor Corner',
        price: 3900,
        priority: 0,
        quantity: 1,
      },
    ],
    names: ['Grandma', 'Uncle Tom', 'Mia'],
  },
  'de-DE': {
    appLocale: 'de-DE',
    list: {
      title: 'Ada wird 40',
      occasion: 'Geburtstag',
      greeting:
        'Schön, dass ihr mit mir feiert. Sucht euch aus, was ihr schenken möchtet. Ich erfahre nicht, wer was übernimmt.',
    },
    wishes: [
      {
        title: 'Espressomaschine',
        description: 'Eine kleine für die Küche, mit Dampfdüse.',
        shop: 'Kaffeeland',
        price: 14990,
        priority: 2,
        quantity: 1,
      },
      {
        title: 'Wanderschuhe',
        description: 'Größe 40, wasserdicht.',
        shop: 'Trailhaus',
        price: 12900,
        priority: 1,
        quantity: 1,
      },
      {
        title: 'Backbuch für jede Jahreszeit',
        description: 'Kuchen und Brot für jeden Monat.',
        shop: 'Buchhandlung Nord',
        price: 2800,
        priority: 1,
        quantity: 2,
      },
      {
        title: 'Picknickdecke',
        description: 'Groß und mit wasserdichter Unterseite.',
        shop: 'Outdoor-Ecke',
        price: 3900,
        priority: 0,
        quantity: 1,
      },
    ],
    names: ['Oma', 'Onkel Tom', 'Mia'],
  },
}

// The pictures of the first three wishes: plain drawings made here, so no photo and no file of others
// is needed. The fourth wish has none and shows the placeholder.
const drawing = (background: string, shapes: string) =>
  Buffer.from(
    `<svg xmlns="http://www.w3.org/2000/svg" width="640" height="640" viewBox="0 0 64 64"><rect width="64" height="64" fill="${background}"/>${shapes}</svg>`,
  )
const drawings = [
  // An espresso machine with a cup.
  drawing(
    '#f3d9c4',
    '<rect x="16" y="14" width="32" height="10" rx="2" fill="#8c3f3f"/><rect x="16" y="22" width="9" height="28" fill="#a95252"/><rect x="14" y="48" width="36" height="5" rx="1.5" fill="#5b2a2a"/><rect x="33" y="24" width="8" height="5" fill="#5b2a2a"/><path d="M31 37h12v5a5 5 0 0 1-5 5h-2a5 5 0 0 1-5-5z" fill="#fff"/><path d="M43 39h2a2 2 0 0 1 0 5h-2" fill="none" stroke="#fff" stroke-width="1.5"/><path d="M37 30v5" stroke="#5b2a2a" stroke-width="1.5"/><circle cx="42" cy="19" r="1.8" fill="#f3d9c4"/>',
  ),
  // A hiking boot.
  drawing(
    '#cfe3d4',
    '<path d="M20 14h14v18l12 5q5 2 5 8v3H20z" fill="#9a6a3c"/><path d="M18 47h34v3a3 3 0 0 1-3 3H18z" fill="#4b3a2a"/><rect x="19" y="12" width="16" height="5" rx="2" fill="#6f4a28"/><path d="M28 22h7M28 27h7M30 32h7" stroke="#f6e7c8" stroke-width="1.8" stroke-linecap="round"/>',
  ),
  // A baking book with a cake on its cover.
  drawing(
    '#d5dcf0',
    '<rect x="17" y="11" width="31" height="42" rx="2" fill="#4a5a94"/><rect x="17" y="11" width="5" height="42" rx="2" fill="#35427a"/><path d="M27 34h16v7H27z" fill="#f3c98b"/><path d="M27 34q0-5 8-5t8 5q-2 3-4 0-2 3-4 0-2 3-4 0-2 3-4 0z" fill="#fff"/><circle cx="35" cy="27" r="2" fill="#d6455d"/><rect x="25" y="42" width="20" height="2" rx="1" fill="#fff"/><rect x="28" y="17" width="14" height="2.5" rx="1.2" fill="#d5dcf0"/>',
  ),
]

// A client of the mock API with its own cookies: the owner who makes the list, and the guests who
// took and pledged before the picture. The mock API accepts a change from the origin of the app only.
class Client {
  private jar = new Map<string, string>()

  /** Sends a JSON body, or the bytes of a picture as they are. */
  async call(method: string, path: string, body?: unknown): Promise<unknown> {
    const picture = body instanceof Uint8Array
    const headers: Record<string, string> = {
      Origin: appOrigin,
      Cookie: [...this.jar].map(([name, value]) => `${name}=${value}`).join('; '),
    }
    const csrf = this.jar.get('wishlist_csrf')
    if (csrf) headers['X-CSRF-Token'] = csrf
    if (body !== undefined) headers['Content-Type'] = picture ? 'image/png' : 'application/json'
    const response = await fetch(`${apiOrigin}${path}`, {
      method,
      headers,
      body: picture ? new Uint8Array(body) : body === undefined ? undefined : JSON.stringify(body),
    })
    for (const line of response.headers.getSetCookie()) {
      const [pair = ''] = line.split(';')
      const [name = '', ...value] = pair.split('=')
      this.jar.set(name, value.join('='))
    }
    if (!response.ok)
      throw new Error(`${method} ${path} answered ${response.status} ${await response.text()}`)
    return response.status === 204 ? null : response.json()
  }
}

interface Seeded {
  /** The token of the guest link. */
  token: string
  owner: Client
  wishIds: string[]
}

/** Makes the list of the picture. */
async function seed(locale: string): Promise<Seeded> {
  const data = shown[locale]!
  // Every picture starts from empty data, so the accounts and the guests do not pile up.
  await fetch(`${apiOrigin}/__mock/reset`, { method: 'POST' })
  const owner = new Client()
  await owner.call('POST', '/api/v1/accounts', {
    email: `ada-${locale}@example.com`,
    password: 'a long password',
  })
  const list = (await owner.call('POST', '/api/lists', data.list)) as { id: string }
  const wishes: { id: string }[] = []
  for (const wish of data.wishes) {
    wishes.push(
      (await owner.call('POST', `/api/lists/${list.id}/wishes`, {
        title: wish.title,
        description: wish.description,
        shop: wish.shop,
        price_cents: wish.price,
        currency: 'EUR',
        priority: wish.priority,
        quantity: wish.quantity,
      })) as { id: string },
    )
  }
  const shared = (await owner.call('POST', `/api/lists/${list.id}/share`)) as { share_token: string }
  const token = shared.share_token
  const [first, second, third] = data.names
  const guestA = new Client()
  const guestB = new Client()
  const guestC = new Client()
  const wish = (index: number) => `/api/shared/${token}/wishes/${wishes[index]!.id}`
  // Two guests chip in for the espresso machine, one takes the boots and one takes one book.
  await guestA.call('PUT', `${wish(0)}/pledge`, { amount_cents: 6000, name: first })
  await guestB.call('PUT', `${wish(0)}/pledge`, { amount_cents: 4000, name: second })
  await guestC.call('PUT', `${wish(1)}/reservation`, { quantity: 1, name: third })
  await guestA.call('PUT', `${wish(2)}/reservation`, { quantity: 1, name: first })
  return { token, owner, wishIds: wishes.map((made) => made.id) }
}

/** Shows the same page as tiles with pictures and returns a picture of the wishes. */
async function tiles(page: Page, { owner, wishIds }: Seeded): Promise<Buffer> {
  for (const [index, svg] of drawings.entries()) {
    await owner.call('PUT', `/api/wishes/${wishIds[index]!}/picture`, await sharp(svg).png().toBuffer())
  }
  await page.evaluate(() => window.localStorage.setItem('wish-view', 'tiles'))
  await page.reload({ waitUntil: 'networkidle' })
  await page.waitForFunction((count) => {
    const shown = [...document.querySelectorAll<HTMLImageElement>('main li img')]
    return shown.length === count && shown.every((img) => img.complete && img.naturalWidth > 0)
  }, drawings.length)
  await page.evaluate(() => document.fonts.ready)
  // The heading, the switch and the tiles, with some room around them.
  const wishes = page.getByRole('heading', { level: 2 }).first().locator('xpath=../..')
  const box = (await wishes.boundingBox())!
  const room = 16
  return page.screenshot({
    type: 'png',
    fullPage: true,
    clip: { x: box.x - room, y: box.y - room, width: box.width + 2 * room, height: box.height + 2 * room },
  })
}

const children: ChildProcess[] = []

function start(script: string, env: Record<string, string>) {
  const child = spawn('node', [script], { cwd: appDir, env: { ...process.env, ...env }, stdio: 'ignore' })
  children.push(child)
}

async function waitFor(url: string) {
  for (let attempt = 0; attempt < 100; attempt++) {
    try {
      if ((await fetch(url)).ok) return
    } catch {
      // Not up yet.
    }
    await new Promise((resolve) => setTimeout(resolve, 200))
  }
  throw new Error(`${url} did not answer`)
}

try {
  start('e2e/mock-api.ts', { E2E_API_PORT: String(apiPort) })
  start('e2e/static-server.ts', {
    E2E_APP_PORT: String(appPort),
    E2E_API_URL: apiOrigin,
  })
  await waitFor(`${apiOrigin}/health`)
  await waitFor(`${appOrigin}/config.json`)

  await mkdir(outDir, { recursive: true })
  await mkdir(docsDir, { recursive: true })
  // A name that no longer belongs to the set goes away.
  const wanted = new Set(
    locales.flatMap((locale) =>
      themes.flatMap((theme) => shotScales.map((scale) => shotName(locale, theme, scale))),
    ),
  )
  for (const name of await readdir(outDir)) {
    if (!wanted.has(name)) await rm(join(outDir, name))
  }

  const browser = await chromium.launch()
  try {
    for (const locale of locales) {
      for (const theme of themes) {
        const context = await browser.newContext({
          // The page of a guest is a narrow column that is tall. The browser is larger than the
          // picture and the picture is scaled down, so more of the page fits in.
          viewport: { width: shotWidth * zoomOut, height: shotHeight * zoomOut },
          deviceScaleFactor: Math.max(...shotScales) / zoomOut,
          colorScheme: theme,
          locale,
          reducedMotion: 'reduce',
        })
        const seeded = await seed(locale)
        const page = await context.newPage()
        await page.goto(`${appOrigin}/${shown[locale]!.appLocale}/s/${seeded.token}`, {
          waitUntil: 'networkidle',
        })
        // The page shows the title of the list and the wishes. Wait for the last wish, then the fonts.
        await page.getByRole('heading', { name: shown[locale]!.wishes.at(-1)!.title }).waitFor()
        await page.evaluate(() => document.fonts.ready)
        const picture = await page.screenshot({ type: 'png' })
        const tilesPicture = await tiles(page, seeded)
        await context.close()

        const tilesName = `wish-tiles-${locale}-${theme}.webp`
        const tilesWebp = await sharp(tilesPicture)
          .webp({ quality: 82, effort: 6, smartSubsample: true })
          .toBuffer()
        await writeFile(join(docsDir, tilesName), tilesWebp)
        console.log(`${tilesName}: ${(tilesWebp.length / 1024).toFixed(0)} KiB`)

        for (const scale of shotScales) {
          const width = shotWidth * scale
          const webp = await sharp(picture)
            .resize({ width })
            .webp({ quality: 82, effort: 6, smartSubsample: true })
            .toBuffer()
          const name = shotName(locale, theme, scale)
          await writeFile(join(outDir, name), webp)
          console.log(`${name}: ${(webp.length / 1024).toFixed(0)} KiB`)
        }
      }
    }
  } finally {
    await browser.close()
  }
} finally {
  for (const child of children) child.kill()
}
