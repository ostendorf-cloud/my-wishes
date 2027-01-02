// SPDX-License-Identifier: Apache-2.0

// A small stand-in for the My Wishes API, in memory, for the browser tests. It keeps the rules the app
// depends on: a session cookie for the owner, the CSRF header on every change, a guest cookie, and an
// owner view that holds nothing a guest did. POST /__mock/reset starts again from empty data.
import { createServer, type IncomingMessage, type ServerResponse } from 'node:http'
import { randomUUID } from 'node:crypto'

const port = Number(process.env.E2E_API_PORT ?? 8787)
const appOrigin = process.env.E2E_APP_ORIGIN ?? `http://127.0.0.1:${process.env.E2E_APP_PORT ?? 4173}`

interface Owner {
  firstName?: string | null
  lastName?: string | null
  displayName?: string | null
  avatar?: { version: string; bytes: Buffer }
  id: string
  email: string
  password: string
  totp: { secret: string; confirmed: boolean; usedCodes: string[]; recovery: string[] } | null
}
interface List {
  id: string
  ownerId: string
  title: string
  occasion: string
  event_date: string | null
  greeting: string
  share_token: string | null
  reserve_open: boolean
  archived: boolean
  created_at: string
}
interface Wish {
  id: string
  listId: string
  title: string
  description: string
  url: string
  shop: string
  price_cents: number | null
  currency: string
  priority: number
  quantity: number
  position: number
  archived: boolean
  picture: { type: string; bytes: Buffer } | null
  image_id: string | null
}
interface Reservation {
  wishId: string
  guest: string
  quantity: number
  name: string
}
interface Pledge {
  wishId: string
  guest: string
  name: string
  amount_cents: number
}

interface Comment {
  id: string
  wishId: string
  guest: string
  name: string
  body: string
  created_at: string
  answers: { id: string; body: string; created_at: string }[]
}
interface ApiToken {
  id: string
  ownerId: string
  name: string
  scope: string
  created_at: string
  last_used_at?: string | null
}
interface Refusal {
  id: string
  ownerId: string
  token_name: string
  tool: string
  reason: string
  created_at: string
}

let owners: Owner[] = []
let sessions = new Map<string, string>()
let lists: List[] = []
let wishes: Wish[] = []
let reservations: Reservation[] = []
let comments: Comment[] = []
let pledges: Pledge[] = []
let apiTokens: ApiToken[] = []
let refusals: Refusal[] = []
// The sign-in through a provider: off, on, or on with a provider that always fails.
let oidc: 'off' | 'on' | 'fail' = 'off'

let signupOpen = true

const providerAttempts = new Map<string, string>()
let smtp = false
let verified = ''
let pendingDeletion = ''
const linked = new Set<string>()
const challenges = new Map<string, string>()
function reset() {
  smtp = false
  verified = ''
  pendingDeletion = ''
  challenges.clear()
  providerAttempts.clear()
  linked.clear()
  signupOpen = true
  oidc = 'off'
  owners = []
  sessions = new Map()
  lists = []
  wishes = []
  reservations = []
  comments = []
  pledges = []
  apiTokens = []
  refusals = []
}

// The code a mocked authenticator app shows. It is accepted once per account. Recovery codes come from
// a counter, so a test can use a known one.
const mockCode = '123456'
const mockSecret = 'JBSWY3DPEHPK3PXP'
const recoveryCodes = () => Array.from({ length: 10 }, (_, i) => `mockc-0000${i}`)
const ownerBody = (o: Owner) => ({
  email_confirmation_enabled: smtp,
  id: o.id,
  email: o.email,
  totp_enabled: o.totp?.confirmed ?? false,
  has_password: o.password !== '',
})

const now = () => new Date().toISOString()
const problem = (status: number, code: string, errors?: { field: string; code: string }[]) => ({
  status,
  body: { type: 'about:blank', title: code, status, code, ...(errors ? { errors } : {}) },
})

type Answer = {
  status: number
  body?: unknown
  cookies?: string[]
  /** The bytes of a picture, sent as they are. */
  raw?: Buffer
  headers?: Record<string, string>
  /** The address of a redirect. The status is 303. */
  location?: string
  /** The bytes of a preview picture, sent as a PNG. */
  image?: Buffer
}

// A 1x1 PNG, the picture of every preview.
const picture = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==',
  'base64',
)
const imageId = '0192f0a0-0000-7000-8000-00000000beef'

function cookiesOf(request: IncomingMessage): Record<string, string> {
  const jar: Record<string, string> = {}
  for (const part of (request.headers.cookie ?? '').split(';')) {
    const [name, ...value] = part.trim().split('=')
    if (name) jar[name] = value.join('=')
  }
  return jar
}

function publicList(list: List) {
  const { ownerId: _owner, ...rest } = list
  return {
    ...rest,
    wish_count: wishes.filter((w) => w.listId === list.id).length,
    updated_at: list.created_at,
  }
}
function publicWish(wish: Wish) {
  const { listId, picture, ...rest } = wish
  return { ...rest, list_id: listId, has_picture: picture !== null, created_at: now(), updated_at: now() }
}

const maxPictureBytes = 5 * 1024 * 1024

/** The type of a picture from its bytes, like the real server: the type the client sends is ignored. */
function sniff(bytes: Buffer): string | null {
  if (bytes.subarray(0, 4).equals(Buffer.from([0x89, 0x50, 0x4e, 0x47]))) return 'image/png'
  if (bytes.subarray(0, 3).equals(Buffer.from([0xff, 0xd8, 0xff]))) return 'image/jpeg'
  if (bytes.subarray(0, 4).toString('latin1') === 'GIF8') return 'image/gif'
  if (
    bytes.subarray(0, 4).toString('latin1') === 'RIFF' &&
    bytes.subarray(8, 12).toString('latin1') === 'WEBP'
  )
    return 'image/webp'
  return null
}

/** The answer for the bytes of a picture. Both the owner and the guest route use it. */
function pictureAnswer(wish: Wish | undefined, request: IncomingMessage): Answer {
  if (!wish?.picture) return problem(404, 'not_found')
  const tag = `"${wish.id}-${wish.picture.bytes.length}"`
  if (request.headers['if-none-match'] === tag) return { status: 304, headers: { ETag: tag } }
  return {
    status: 200,
    raw: wish.picture.bytes,
    headers: { 'Content-Type': wish.picture.type, ETag: tag, 'Cache-Control': 'private, no-cache' },
  }
}
function sharedWish(wish: Wish, guest: string) {
  const taken = reservations.filter((r) => r.wishId === wish.id).reduce((sum, r) => sum + r.quantity, 0)
  const own = reservations.find((r) => r.wishId === wish.id && r.guest === guest)
  return {
    id: wish.id,
    title: wish.title,
    description: wish.description,
    url: wish.url,
    shop: wish.shop,
    price_cents: wish.price_cents,
    currency: wish.currency,
    priority: wish.priority,
    quantity: wish.quantity,
    has_picture: wish.picture !== null,
    image_id: wish.image_id,
    available: wish.quantity - taken,
    mine: own ? { quantity: own.quantity, state: 'reserved', name: own.name } : null,
    // The thread is private: only the comments of this guest, with the answers to them.
    comments: comments
      .filter((c) => c.wishId === wish.id && c.guest === guest)
      .map(({ id, name, body, created_at, answers }) => ({ id, name, body, created_at, answers })),
    pledged_cents: pledges.filter((p) => p.wishId === wish.id).reduce((sum, p) => sum + p.amount_cents, 0),
    pledges: pledges
      .filter((p) => p.wishId === wish.id)
      .map((p) => ({ name: p.name, amount_cents: p.amount_cents, mine: p.guest === guest })),
  }
}

function handle(
  method: string,
  path: string,
  body: Record<string, unknown>,
  request: IncomingMessage,
  rawBody: Buffer,
): Answer {
  const jar = cookiesOf(request)
  const ownerId = sessions.get(jar.wishlist_session ?? '')
  const writing = method !== 'GET'

  if (path.endsWith('/oidc/start') && oidc !== 'off') {
    const id = randomUUID().replace(/-4/, '-7').split('-')
    id[2] = '7' + id[2]!.slice(1)
    const attempt = id.join('-')
    providerAttempts.set(attempt, path)
    return {
      status: 200,
      body: { attempt_id: attempt, authorization_url: 'https://provider.example/authorize' },
    }
  }
  if (path === '/v1/oidc/results') {
    const kind = providerAttempts.get(String(body.attempt_id))
    providerAttempts.delete(String(body.attempt_id))
    if (!kind) return problem(410, 'oidc_stale')
    if (oidc === 'fail') return problem(403, 'oidc_refused')
    if (kind.includes('/credential-changes/'))
      return {
        status: 202,
        body: {
          kind: 'credential',
          operation: 'create_api_key',
          challenge: 'A'.repeat(43),
          expires_at: new Date(Date.now() + 300000).toISOString(),
        },
      }
    if (kind.includes('/deletion/'))
      return {
        status: 202,
        body: {
          kind: 'deletion',
          challenge: 'A'.repeat(43),
          expires_at: new Date(Date.now() + 300000).toISOString(),
        },
      }
    if (kind.includes('/current/') && ownerId) {
      linked.add(ownerId)
      return { status: 204 }
    }
    const existing = owners.find((o) => o.email === 'oidc@example.com')
    if (existing?.totp?.confirmed) {
      const challenge = 'C'.repeat(43)
      challenges.set(challenge, existing.id)
      return {
        status: 202,
        body: { kind: 'login', challenge, expires_at: new Date(Date.now() + 300000).toISOString() },
      }
    }
    const result = handle('GET', '/auth/oidc/login', {}, request, rawBody)
    const owner = owners.find((o) => o.email === 'oidc@example.com')!
    linked.add(owner.id)
    return { status: 200, body: ownerBody(owner), cookies: result.cookies }
  }
  if (path === '/v1/accounts/current/oidc/unlink' && ownerId) {
    linked.delete(ownerId)
    return { status: 204 }
  }
  if (path === '/v1/sign-in-methods')
    return {
      status: 200,
      body: {
        password: true,
        signup: signupOpen,
        passkey: false,
        password_reset: false,
        providers: oidc === 'off' ? [] : [{ id: 'keycloak', display_name: 'Example ID', kind: 'keycloak' }],
      },
    }
  if (path === '/v1/sessions/complete') {
    const key = String(body.challenge)
    const account = owners.find((o) => o.id === challenges.get(key))
    if (!account) return problem(401, 'unauthorized')
    const response = handle(
      'POST',
      '/auth/login',
      {
        email: account.email,
        password: account.password,
        code: body.totp_code,
        recovery_code: body.recovery_code,
      },
      request,
      rawBody,
    )
    if (response.status === 200) challenges.delete(key)
    return response
  }
  if (path === '/v1/sessions' && method === 'GET') {
    if (!ownerId) return problem(401, 'unauthorized')
    const now = new Date().toISOString()
    const items = [...sessions]
      .filter(([, id]) => id === ownerId)
      .map(([key]) => ({
        created_at: now,
        last_used_at: now,
        expires_at: new Date(Date.now() + 3600000).toISOString(),
        current: key === jar.wishlist_session,
      }))
    const offset = new URL(request.url ?? '/', 'http://mock').searchParams.has('cursor') ? 1 : 0
    return {
      status: 200,
      body: {
        items: offset ? items.slice(1) : items.slice(0, 1),
        next_cursor: !offset && items.length > 1 ? 'a'.repeat(64) : '',
      },
    }
  }
  if (path === '/v1/sessions/logout-all' && method === 'POST') {
    if (!ownerId) return problem(401, 'unauthorized')
    if (!jar.wishlist_csrf || request.headers['x-csrf-token'] !== jar.wishlist_csrf)
      return problem(403, 'forbidden')
    for (const [key, id] of sessions) if (id === ownerId) sessions.delete(key)
    path = '/auth/logout'
  }
  if (path === '/v1/sessions') {
    const account = owners.find((o) => o.email === body.email && o.password === body.password)
    if (account?.totp?.confirmed) {
      const challenge = randomUUID()
      challenges.set(challenge, account.id)
      return { status: 202, body: { challenge, expires_at: new Date(Date.now() + 300000).toISOString() } }
    }
    path = '/auth/login'
  }
  if (path === '/v1/accounts') path = '/auth/signup'
  if (path === '/v1/sessions/current') path = writing ? '/auth/logout' : '/me'
  const profile = '/v1/accounts/current/profile'
  if (path === profile || path === profile + '/picture' || path.includes('/pictures/')) {
    const owner = owners.find((o) => o.id === ownerId)
    if (!owner) return problem(401, 'unauthorized')
    if (writing && (!jar.wishlist_csrf || request.headers['x-csrf-token'] !== jar.wishlist_csrf))
      return problem(403, 'forbidden')
    if (path.includes('/pictures/')) {
      if (!owner.avatar || path !== '/v1/accounts/' + owner.id + '/pictures/' + owner.avatar.version)
        return problem(404, 'missing')
      return {
        status: 200,
        raw: owner.avatar.bytes,
        headers: { 'Content-Type': 'image/jpeg', 'Cache-Control': 'private, no-cache' },
      }
    }
    if (path === profile && method === 'PUT') {
      if ('first_name' in body)
        owner.firstName = body.first_name === null ? null : String(body.first_name).trim()
      if ('last_name' in body) owner.lastName = body.last_name === null ? null : String(body.last_name).trim()
      if ('display_name' in body)
        owner.displayName = body.display_name === null ? null : String(body.display_name).trim()
    } else if (method === 'PUT') {
      if (sniff(rawBody) !== 'image/jpeg') return problem(400, 'invalid')
      owner.avatar = { version: randomUUID(), bytes: rawBody }
    } else if (method === 'DELETE') delete owner.avatar
    return {
      status: 200,
      body: {
        account_id: owner.id,
        email: owner.email,
        first_name: owner.firstName ?? null,
        last_name: owner.lastName ?? null,
        display_name: owner.displayName ?? null,
        picture_version: owner.avatar?.version ?? null,
      },
    }
  }
  if (path === '/v1/accounts/current/sign-in-methods') {
    const o = owners.find((o) => o.id === ownerId)
    if (!o) return problem(401, 'unauthorized')
    return {
      status: 200,
      body: {
        password_set: !!o.password,
        totp_enabled: !!o.totp?.confirmed,
        recovery_codes_remaining: o.totp?.recovery.length ?? 0,
        identities: {
          items: linked.has(o.id)
            ? [
                {
                  account_url: 'https://example.com/realms/demo/account',
                  provider: { id: 'keycloak', display_name: 'Example ID', kind: 'keycloak' },
                  subject: 'example',
                  removable: !!o.password,
                  linked_at: now(),
                },
              ]
            : [],
          next_cursor: '',
        },
      },
    }
  }
  if (path === '/v1/accounts/current/email-confirmation') return { status: 202 }
  if (path === '/v1/email-confirmations/confirm') {
    verified = owners[0]!.id
    return { status: 204 }
  }
  if (path.startsWith('/v1/account-deletions/')) {
    const target = owners.find((o) => o.id === pendingDeletion)
    if (!target || body.token !== 'A'.repeat(43)) return problem(400, 'invalid')
    if (path.endsWith('/preview'))
      return { status: 200, body: { email: target.email, expires_at: '2030-01-01T10:00:00Z' } }
    for (const [id, owner] of sessions) if (owner === target.id) sessions.delete(id)
    pendingDeletion = ''
    return { status: 202, body: { status: 'accepted' } }
  }
  if (path.startsWith('/v1/accounts/current/')) {
    const op = path.slice('/v1/accounts/current/'.length)
    if (op === 'deletion' && ownerId) {
      if (method === 'GET')
        return {
          status: 200,
          body: { email_confirmation_required: verified === ownerId, pending: pendingDeletion === ownerId },
        }
      if (method === 'DELETE') {
        pendingDeletion = ''
        return { status: 204 }
      }
      if (verified === ownerId) {
        pendingDeletion = ownerId
        return { status: 202, body: { status: 'confirmation_pending' } }
      }
    }
    const routes: Record<string, string> = {
      'totp-enrollments': 'totp/setup',
      'totp-enrollments/confirm': 'totp/confirm',
      'totp/disable': 'totp/disable',
      deletion: 'delete',
      password: 'password',
    }
    const target = op.startsWith('api-keys') ? op.replace('api-keys', '/tokens') : '/me/' + routes[op]
    if (op === 'deletion' && ownerId && linked.has(ownerId) && body.challenge === 'A'.repeat(43))
      body.email = 'oidc@example.com'
    const answer = handle(
      method,
      target,
      { ...body, password: body.current_password, code: body.totp_code },
      request,
      rawBody,
    )
    if (answer.status >= 400) return answer
    if (op === 'password' && writing && ownerId) {
      sessions.delete(jar.wishlist_session ?? '')
      return {
        status: 204,
        cookies: ['wishlist_session=; Path=/; Max-Age=0', 'wishlist_csrf=; Path=/; Max-Age=0'],
      }
    }
    const data = answer.body as Record<string, unknown>
    if (op === 'api-keys' && writing)
      return { ...answer, body: { secret: data.token, key: { ...data, token: undefined } } }
    if (op === 'api-keys') return { ...answer, body: { items: data.items, next_cursor: '' } }
    if (op === 'totp-enrollments') return { ...answer, body: { provisioning_uri: data.uri } }
    if (op === 'totp-enrollments/confirm') return { ...answer, body: { recovery_codes: data.codes } }
    if (op === 'deletion') return { ...answer, status: 202, body: { status: 'accepted' } }
    return answer
  }
  if (path === '/auth/signup') {
    if (method === 'GET') return { status: 200, body: { enabled: signupOpen } }
    if (!signupOpen) return problem(403, 'signup_closed')
  }
  if (path === '/auth/signup' || path === '/auth/login') {
    const email = String(body.email ?? '').trim()
    const password = String(body.password ?? '')
    const errors: { field: string; code: string }[] = []
    if (!email.includes('@')) errors.push({ field: 'email', code: 'invalid_format' })
    if (password.length < 10) errors.push({ field: 'password', code: 'too_short' })
    if (errors.length > 0) return problem(400, 'validation_failed', errors)
    let owner = owners.find((o) => o.email === email)
    if (path.endsWith('signup')) {
      if (owner) return problem(409, 'conflict')
      owner = { id: randomUUID(), email, password, totp: null }
      owners.push(owner)
    } else if (!owner || owner.password !== password) {
      return problem(401, path.startsWith('/auth/') ? 'unauthorized' : 'unauthenticated')
    } else if (owner.totp?.confirmed) {
      const code = typeof body.code === 'string' ? body.code.replaceAll(' ', '') : ''
      const recovery = typeof body.recovery_code === 'string' ? body.recovery_code : ''
      if (!code && !recovery) return problem(401, 'totp_required')
      if (code) {
        if (code !== mockCode || owner.totp.usedCodes.includes(code)) return problem(401, 'totp_invalid')
        owner.totp.usedCodes.push(code)
      } else {
        if (!owner.totp.recovery.includes(recovery)) return problem(401, 'totp_invalid')
        owner.totp.recovery = owner.totp.recovery.filter((r) => r !== recovery)
      }
    }
    const token = randomUUID()
    sessions.set(token, owner.id)
    return {
      status: path.endsWith('signup') ? 201 : 200,
      body: ownerBody(owner),
      cookies: [
        `wishlist_session=${token}; Path=/; HttpOnly; SameSite=Lax`,
        `wishlist_csrf=${randomUUID()}; Path=/; SameSite=Lax`,
      ],
    }
  }

  if (path === '/auth/oidc') {
    return { status: 200, body: { enabled: oidc !== 'off', name: oidc === 'off' ? '' : 'Example ID' } }
  }
  if (path === '/auth/oidc/login') {
    if (oidc === 'off') return problem(404, 'not_found')
    // The real flow goes through the provider and the callback. The mock answers as the callback does at the end.
    const locale =
      new URL(request.url ?? '/', 'http://mock').searchParams.get('locale') === 'de-DE' ? 'de-DE' : 'en-US'
    if (oidc === 'fail') return { status: 303, location: `${appOrigin}/${locale}/login?error=oidc` }
    let owner = owners.find((o) => o.email === 'oidc@example.com')
    if (!owner) {
      owner = {
        id: randomUUID(),
        email: 'oidc@example.com',
        password: '',
        totp: null,
        avatar: { version: randomUUID(), bytes: picture },
      }
      owners.push(owner)
    }
    const token = randomUUID()
    sessions.set(token, owner.id)
    return {
      status: 303,
      location: `${appOrigin}/${locale}/`,
      cookies: [
        `wishlist_session=${token}; Path=/; HttpOnly; SameSite=Lax`,
        `wishlist_csrf=${randomUUID()}; Path=/; SameSite=Lax`,
      ],
    }
  }

  // The picture of a shared wish. It sets no cookie and does not look at reservations.
  const sharedPicture = /^\/shared\/([^/]+)\/wishes\/([^/]+)\/picture$/.exec(path)
  if (sharedPicture) {
    const list = lists.find((l) => l.share_token === sharedPicture[1] && !l.archived)
    const wish = wishes.find((w) => w.id === sharedPicture[2] && w.listId === list?.id && !w.archived)
    return pictureAnswer(wish, request)
  }

  const sharedImage = /^\/shared\/([^/]+)\/images\/([^/]+)$/.exec(path)
  if (sharedImage) {
    const list = lists.find((l) => l.share_token === sharedImage[1] && !l.archived)
    const shown = wishes.some((w) => w.listId === list?.id && !w.archived && w.image_id === sharedImage[2])
    return shown ? { status: 200, image: picture } : problem(404, 'not_found')
  }
  const shared =
    /^\/shared\/([^/]+)(?:\/wishes\/([^/]+)\/(reservation|pledge|comments)(?:\/([^/]+))?)?$/.exec(path)
  if (shared) {
    const list = lists.find((l) => l.share_token === shared[1] && !l.archived)
    if (!list) return problem(404, 'not_found')
    const guest = jar.wishlist_guest ?? randomUUID()
    const cookies = jar.wishlist_guest ? [] : [`wishlist_guest=${guest}; Path=/; HttpOnly; SameSite=Lax`]
    const listWishes = wishes.filter((w) => w.listId === list.id && !w.archived)
    if (!shared[2]) {
      return {
        status: 200,
        body: {
          title: list.title,
          occasion: list.occasion,
          event_date: list.event_date,
          greeting: list.greeting,
          reserve_open: list.reserve_open,
          wishes: listWishes.sort((a, b) => a.position - b.position).map((w) => sharedWish(w, guest)),
        },
      }
    }
    const wish = listWishes.find((w) => w.id === shared[2])
    if (!wish) return problem(404, 'not_found')
    if (shared[3] === 'comments') {
      if (method === 'POST') {
        const text = String(body.body ?? '').trim()
        const name = String(body.name ?? '').trim()
        const errors: { field: string; code: string }[] = []
        if (!text) errors.push({ field: 'body', code: 'required' })
        else if (text.length > 1000) errors.push({ field: 'body', code: 'too_long' })
        if (name.length > 60) errors.push({ field: 'name', code: 'too_long' })
        if (errors.length > 0) return problem(400, 'validation_failed', errors)
        if (comments.filter((c) => c.wishId === wish.id && c.guest === guest).length >= 50)
          return problem(409, 'comment_limit')
        comments.push({
          id: randomUUID(),
          wishId: wish.id,
          guest,
          name,
          body: text,
          created_at: now(),
          answers: [],
        })
        return { status: 201, body: sharedWish(wish, guest), cookies }
      }
      if (method === 'DELETE') {
        // A comment of another guest is not found, as if it did not exist.
        const found = comments.find((c) => c.id === shared[4] && c.wishId === wish.id && c.guest === guest)
        if (!found) return problem(404, 'not_found')
        comments = comments.filter((c) => c !== found)
        return { status: 200, body: sharedWish(wish, guest), cookies }
      }
      return problem(404, 'not_found')
    }
    if (shared[3] === 'pledge') {
      if (method === 'PUT') {
        if (!list.reserve_open) return problem(403, 'list_closed')
        const amount = Number(body.amount_cents ?? 0)
        if (!Number.isInteger(amount) || amount < 1)
          return problem(400, 'validation_failed', [{ field: 'amount_cents', code: 'out_of_range' }])
        if (wish.quantity !== 1 || !wish.price_cents) return problem(409, 'not_pledgeable')
        if (reservations.some((r) => r.wishId === wish.id)) return problem(409, 'has_reservation')
        const others = pledges.filter((p) => p.wishId === wish.id && p.guest !== guest)
        if (others.reduce((s, p) => s + p.amount_cents, 0) + amount > wish.price_cents)
          return problem(409, 'not_available')
        pledges = pledges.filter((p) => !(p.wishId === wish.id && p.guest === guest))
        pledges.push({ wishId: wish.id, guest, name: String(body.name ?? ''), amount_cents: amount })
      } else if (method === 'DELETE') {
        if (!pledges.some((p) => p.wishId === wish.id && p.guest === guest)) return problem(404, 'not_found')
        pledges = pledges.filter((p) => !(p.wishId === wish.id && p.guest === guest))
      }
      return { status: 200, body: sharedWish(wish, guest), cookies }
    }
    if (method === 'PUT') {
      if (!list.reserve_open) return problem(403, 'list_closed')
      if (pledges.some((p) => p.wishId === wish.id)) return problem(409, 'has_pledge')
      const quantity = Number(body.quantity ?? 1)
      const others = reservations.filter((r) => r.wishId === wish.id && r.guest !== guest)
      if (others.reduce((s, r) => s + r.quantity, 0) + quantity > wish.quantity)
        return problem(409, 'not_available')
      reservations = reservations.filter((r) => !(r.wishId === wish.id && r.guest === guest))
      reservations.push({ wishId: wish.id, guest, quantity, name: String(body.name ?? '') })
    } else if (method === 'DELETE') {
      if (!reservations.some((r) => r.wishId === wish.id && r.guest === guest))
        return problem(404, 'not_found')
      reservations = reservations.filter((r) => !(r.wishId === wish.id && r.guest === guest))
    }
    return { status: 200, body: sharedWish(wish, guest), cookies }
  }

  // Everything else is the owner.
  if (!ownerId) return problem(401, 'unauthenticated')
  if (path === '/auth/logout') {
    if (jar.wishlist_csrf !== undefined && request.headers['x-csrf-token'] !== jar.wishlist_csrf)
      return problem(403, 'forbidden')
    sessions.delete(jar.wishlist_session ?? '')
    return {
      status: 204,
      cookies: ['wishlist_session=; Path=/; Max-Age=0', 'wishlist_csrf=; Path=/; Max-Age=0'],
    }
  }
  if (writing && request.headers['x-csrf-token'] !== jar.wishlist_csrf) return problem(403, 'forbidden')

  if (path === '/me') {
    return { status: 200, body: ownerBody(owners.find((o) => o.id === ownerId)!) }
  }
  if (path === '/me/totp/setup') {
    const owner = owners.find((o) => o.id === ownerId)!
    if (owner.password === '') return problem(409, 'conflict')
    if (owner.totp?.confirmed) return problem(409, 'totp_enabled')
    owner.totp = { secret: mockSecret, confirmed: false, usedCodes: [], recovery: [] }
    return {
      status: 200,
      body: {
        secret: mockSecret,
        uri: `otpauth://totp/My%20Wishes:${owner.email}?secret=${mockSecret}&issuer=My%20Wishes&algorithm=SHA1&digits=6&period=30`,
      },
    }
  }
  if (path === '/me/totp/confirm') {
    const owner = owners.find((o) => o.id === ownerId)!
    if (!owner.totp || owner.totp.confirmed) return problem(409, 'totp_not_pending')
    if (String(body.code ?? '').replaceAll(' ', '') !== mockCode) return problem(401, 'totp_invalid')
    owner.totp.confirmed = true
    owner.totp.recovery = recoveryCodes()
    for (const [token, id] of sessions)
      if (id === ownerId && token !== jar.wishlist_session) sessions.delete(token)
    return { status: 200, body: { codes: owner.totp.recovery } }
  }
  if (path === '/me/totp/disable') {
    const owner = owners.find((o) => o.id === ownerId)!
    if (owner.password !== body.password) return problem(401, 'unauthenticated')
    if (!owner.totp?.confirmed) return problem(409, 'conflict')
    const code = String(body.code ?? '').replaceAll(' ', '')
    const recovery = String(body.recovery_code ?? '')
    const good =
      (code === mockCode && !owner.totp.usedCodes.includes(code)) ||
      (recovery !== '' && owner.totp.recovery.includes(recovery))
    if (!good) return problem(401, 'totp_invalid')
    owner.totp = null
    return { status: 204 }
  }
  if (path === '/me/password' && method === 'POST') {
    const owner = owners.find((o) => o.id === ownerId)!
    const refusal = confirmChange(owner, body)
    if (refusal) return refusal
    owner.password = String(body.new_password)
    for (const [token, id] of sessions)
      if (id === ownerId && token !== jar.wishlist_session) sessions.delete(token)
    return { status: 204 }
  }
  if (path === '/me/delete' && method === 'POST') {
    const refusal = confirmDeletion(
      owners.find((o) => o.id === ownerId)!,
      body,
    )
    if (refusal) return refusal
    deleteOwner(ownerId)
    return {
      status: 204,
      cookies: ['wishlist_session=; Path=/; Max-Age=0', 'wishlist_csrf=; Path=/; Max-Age=0'],
    }
  }
  if (path === '/wish-previews' && method === 'POST') {
    const link = String(body.url ?? '')
    if (!/^https?:\/\//.test(link))
      return problem(400, 'validation_failed', [{ field: 'url', code: 'invalid_format' }])
    if (!link.includes('shop.example')) return problem(422, 'preview_failed')
    const found = {
      unreadable: false,
      url: link,
      title: 'Espresso machine',
      shop: 'Example Shop',
      price_cents: 14990,
      currency: 'EUR',
      image_id: imageId,
    }
    const open = { price_cents: null, currency: null, image_id: null }
    if (link.endsWith('/partial')) return { status: 200, body: { ...found, ...open } }
    if (link.endsWith('/unreadable')) {
      return {
        status: 200,
        body: { ...found, ...open, unreadable: true, title: 'Blue Desk Lamp', shop: 'shop.example' },
      }
    }
    return { status: 200, body: found }
  }
  const pictureLink = /^\/wishes\/([^/]+)\/picture-link$/.exec(path)
  if (pictureLink && method === 'POST') {
    const link = URL.parse(String(body.picture_url ?? ''))
    if (!link || !['http:', 'https:'].includes(link.protocol))
      return problem(400, 'validation_failed', [{ field: 'picture_url', code: 'invalid_format' }])
    const wish = wishes.find(
      (w) => w.id === pictureLink[1] && lists.some((l) => l.id === w.listId && l.ownerId === ownerId),
    )
    if (!wish) return problem(404, 'not_found')
    if (link.hostname !== 'shop.example') return problem(422, 'picture_link_failed')
    wish.picture = { type: 'image/png', bytes: picture }
    wish.image_id = null
    return { status: 200, body: publicWish(wish) }
  }
  if (path === `/images/${imageId}` && method === 'GET') return { status: 200, image: picture }
  if (path === '/tokens') {
    if (method === 'GET') {
      return {
        status: 200,
        body: {
          items: apiTokens.filter((t) => t.ownerId === ownerId).map(({ ownerId: _owner, ...rest }) => rest),
        },
      }
    }
    const name = String(body.name ?? '').trim()
    const errors: { field: string; code: string }[] = []
    if (!name) errors.push({ field: 'name', code: 'required' })
    if (body.scope !== 'read' && body.scope !== 'write' && body.scope !== 'full')
      errors.push({ field: 'scope', code: 'invalid_format' })
    if (errors.length > 0) return problem(400, 'validation_failed', errors)
    const token: ApiToken = {
      id: randomUUID(),
      ownerId,
      name,
      scope: String(body.scope),
      created_at: now(),
      last_used_at: null,
    }
    apiTokens.push(token)
    const { ownerId: _owner, ...rest } = token
    return {
      status: 201,
      body: { ...rest, last_used_at: undefined, token: `wl_${randomUUID().replaceAll('-', '')}` },
    }
  }
  const tokenRoute = /^\/tokens\/([^/]+)$/.exec(path)
  if (tokenRoute && method === 'DELETE') {
    const token = apiTokens.find((t) => t.id === tokenRoute[1] && t.ownerId === ownerId)
    if (!token) return problem(404, 'not_found')
    apiTokens = apiTokens.filter((t) => t !== token)
    return { status: 204 }
  }
  if (path === '/mcp/refusals') {
    return {
      status: 200,
      body: {
        items: refusals
          .filter((r) => r.ownerId === ownerId)
          .map(({ ownerId: _owner, ...rest }) => ({ ...rest, token_id: null })),
      },
    }
  }
  const mine = (list: List | undefined) => (list && list.ownerId === ownerId ? list : undefined)
  if (path === '/lists') {
    if (method === 'GET')
      return { status: 200, body: { items: lists.filter((l) => l.ownerId === ownerId).map(publicList) } }
    if (!String(body.title ?? '').trim())
      return problem(400, 'validation_failed', [{ field: 'title', code: 'required' }])
    const list: List = {
      id: randomUUID(),
      ownerId,
      title: String(body.title),
      occasion: String(body.occasion ?? ''),
      event_date: (body.event_date as string | undefined) ?? null,
      greeting: String(body.greeting ?? ''),
      share_token: null,
      reserve_open: true,
      archived: false,
      created_at: now(),
    }
    lists.push(list)
    return { status: 201, body: publicList(list) }
  }
  const commentRoute = /^\/comments\/([^/]+)(\/answers)?$/.exec(path)
  if (commentRoute) {
    const comment = comments.find((c) => c.id === commentRoute[1])
    const wish = wishes.find((w) => w.id === comment?.wishId)
    if (!comment || !wish || !mine(lists.find((l) => l.id === wish.listId))) return problem(404, 'not_found')
    if (commentRoute[2] && method === 'POST') {
      const text = String(body.body ?? '').trim()
      if (!text) return problem(400, 'validation_failed', [{ field: 'body', code: 'required' }])
      if (text.length > 1000) return problem(400, 'validation_failed', [{ field: 'body', code: 'too_long' }])
      if (comment.answers.length >= 50) return problem(409, 'conflict')
      const answer = { id: randomUUID(), body: text, created_at: now() }
      comment.answers.push(answer)
      return { status: 201, body: answer }
    }
    if (!commentRoute[2] && method === 'DELETE') {
      comments = comments.filter((c) => c !== comment)
      return { status: 204 }
    }
    return problem(404, 'not_found')
  }
  const listRoute = /^\/lists\/([^/]+)(\/share|\/wishes|\/comments|\/export-pdf)?$/.exec(path)
  if (listRoute) {
    const list = mine(lists.find((l) => l.id === listRoute[1]))
    if (!list) return problem(404, 'not_found')
    if (listRoute[2] === '/export-pdf' && method === 'POST') {
      if (body.include_share_qr && !list.share_token) return problem(400, 'validation_failed')
      return { status: 200, raw: Buffer.from('%PDF-1.7'), headers: { 'Content-Type': 'application/pdf' } }
    }
    if (listRoute[2] === '/share') {
      list.share_token = method === 'POST' ? randomUUID().replaceAll('-', '') : null
      return method === 'POST' ? { status: 200, body: publicList(list) } : { status: 204 }
    }
    if (listRoute[2] === '/comments') {
      // What the owner reads: the text and the name typed for the comment, never who wrote it.
      const ids = new Set(wishes.filter((w) => w.listId === list.id).map((w) => w.id))
      const items = comments
        .filter((c) => ids.has(c.wishId))
        .map(({ id, wishId, name, body, created_at, answers }) => ({
          id,
          wish_id: wishId,
          name,
          body,
          created_at,
          answers,
        }))
      return { status: 200, body: { items } }
    }
    if (listRoute[2] === '/wishes') {
      if (!String(body.title ?? '').trim())
        return problem(400, 'validation_failed', [{ field: 'title', code: 'required' }])
      const wish: Wish = {
        id: randomUUID(),
        listId: list.id,
        title: String(body.title),
        description: String(body.description ?? ''),
        url: String(body.url ?? ''),
        shop: String(body.shop ?? ''),
        price_cents: (body.price_cents as number | undefined) ?? null,
        currency: String(body.currency ?? 'EUR'),
        priority: Number(body.priority ?? 1),
        quantity: Number(body.quantity ?? 1),
        position: wishes.filter((w) => w.listId === list.id).length + 1,
        archived: false,
        picture: null,
        image_id: (body.image_id as string | undefined) ?? null,
      }
      wishes.push(wish)
      return { status: 201, body: publicWish(wish) }
    }
    if (method === 'GET') {
      return {
        status: 200,
        body: { list: publicList(list), wishes: wishes.filter((w) => w.listId === list.id).map(publicWish) },
      }
    }
    if (method === 'PATCH') {
      if ('title' in body && !String(body.title).trim())
        return problem(400, 'validation_failed', [{ field: 'title', code: 'required' }])
      for (const key of ['title', 'occasion', 'greeting', 'reserve_open', 'archived'] as const) {
        if (key in body) (list as unknown as Record<string, unknown>)[key] = body[key]
      }
      if ('event_date' in body) list.event_date = body.event_date === '' ? null : String(body.event_date)
      return { status: 200, body: publicList(list) }
    }
    if (method === 'DELETE') {
      lists = lists.filter((l) => l !== list)
      const gone = new Set(wishes.filter((w) => w.listId === list.id).map((w) => w.id))
      comments = comments.filter((c) => !gone.has(c.wishId))
      wishes = wishes.filter((w) => w.listId !== list.id)
      return { status: 204 }
    }
  }
  const pictureRoute = /^\/wishes\/([^/]+)\/picture$/.exec(path)
  if (pictureRoute) {
    const wish = wishes.find((w) => w.id === pictureRoute[1])
    if (!wish || !mine(lists.find((l) => l.id === wish.listId))) return problem(404, 'not_found')
    if (method === 'GET') return pictureAnswer(wish, request)
    if (method === 'DELETE') {
      wish.picture = null
      return { status: 200, body: publicWish(wish) }
    }
    if (method === 'PUT') {
      if (rawBody.length > maxPictureBytes) return problem(413, 'payload_too_large')
      if (rawBody.length === 0)
        return problem(400, 'validation_failed', [{ field: 'picture', code: 'required' }])
      const type = sniff(rawBody)
      if (!type) return problem(400, 'validation_failed', [{ field: 'picture', code: 'unsupported_type' }])
      wish.picture = { type, bytes: rawBody }
      wish.image_id = null
      return { status: 200, body: publicWish(wish) }
    }
  }
  const wishRoute = /^\/wishes\/([^/]+)$/.exec(path)
  if (wishRoute) {
    const wish = wishes.find((w) => w.id === wishRoute[1])
    if (!wish || !mine(lists.find((l) => l.id === wish.listId))) return problem(404, 'not_found')
    if (method === 'GET') return { status: 200, body: publicWish(wish) }
    if (method === 'PATCH') {
      if ('title' in body && !String(body.title).trim())
        return problem(400, 'validation_failed', [{ field: 'title', code: 'required' }])
      for (const key of [
        'title',
        'description',
        'url',
        'shop',
        'price_cents',
        'currency',
        'priority',
        'quantity',
        'archived',
        'image_id',
      ] as const) {
        if (key in body) (wish as unknown as Record<string, unknown>)[key] = body[key]
      }
      if (body.clear_price) wish.price_cents = null
      if (body.clear_image) wish.image_id = null
      return { status: 200, body: publicWish(wish) }
    }
    if (method === 'DELETE') {
      wishes = wishes.filter((w) => w !== wish)
      comments = comments.filter((c) => c.wishId !== wish.id)
      return { status: 204 }
    }
  }
  return problem(404, 'not_found')
}

/** The rules of the deletion of an account. Returns the refusal, or nothing when it may go on. */
function confirmDeletion(owner: Owner, body: Record<string, unknown>): Answer | null {
  const text = (name: string) => String(body[name] ?? '').trim()
  const field = (name: string, code: string) => problem(400, 'validation_failed', [{ field: name, code }])
  const code = text('code').replaceAll(' ', '')
  const recovery = text('recovery_code')
  if (code && recovery) return field('recovery_code', 'invalid_format')
  if (owner.password) {
    if (!body.password) return field('password', 'required')
    if (body.password !== owner.password) return problem(401, 'unauthenticated')
  } else {
    if (!text('email')) return field('email', 'required')
    if (text('email').toLowerCase() !== owner.email.toLowerCase()) return field('email', 'invalid_format')
  }
  if (!owner.totp?.confirmed) return null
  if (!code && !recovery) return problem(401, 'totp_required')
  const good =
    (code === mockCode && !owner.totp.usedCodes.includes(code)) ||
    (recovery !== '' && owner.totp.recovery.includes(recovery))
  return good ? null : problem(401, 'totp_invalid')
}

/** The rules of a change of the password. Returns the refusal, or nothing when it may go on. */
function confirmChange(owner: Owner, body: Record<string, unknown>): Answer | null {
  const code = String(body.code ?? '').replaceAll(' ', '')
  const recovery = String(body.recovery_code ?? '').trim()
  if (code && recovery)
    return problem(400, 'validation_failed', [{ field: 'recovery_code', code: 'invalid_format' }])
  const errors: { field: string; code: string }[] = []
  if (!body.current_password) errors.push({ field: 'current_password', code: 'required' })
  const length = [...String(body.new_password ?? '')].length
  if (length === 0) errors.push({ field: 'new_password', code: 'required' })
  else if (length < 10) errors.push({ field: 'new_password', code: 'too_short' })
  else if (length > 200) errors.push({ field: 'new_password', code: 'too_long' })
  if (errors.length > 0) return problem(400, 'validation_failed', errors)
  if (!owner.password) return problem(409, 'conflict')
  if (body.current_password !== owner.password) return problem(401, 'unauthenticated')
  if (!owner.totp?.confirmed) return null
  if (!code && !recovery) return problem(401, 'totp_required')
  if (code === mockCode && !owner.totp.usedCodes.includes(code)) owner.totp.usedCodes.push(code)
  else if (recovery !== '' && owner.totp.recovery.includes(recovery))
    owner.totp.recovery = owner.totp.recovery.filter((r) => r !== recovery)
  else return problem(401, 'totp_invalid')
  return null
}

/** Removes the owner with everything that belongs to them. */
function deleteOwner(ownerId: string) {
  const listIds = new Set(lists.filter((l) => l.ownerId === ownerId).map((l) => l.id))
  const wishIds = new Set(wishes.filter((w) => listIds.has(w.listId)).map((w) => w.id))
  owners = owners.filter((o) => o.id !== ownerId)
  lists = lists.filter((l) => !listIds.has(l.id))
  wishes = wishes.filter((w) => !wishIds.has(w.id))
  reservations = reservations.filter((r) => !wishIds.has(r.wishId))
  pledges = pledges.filter((p) => !wishIds.has(p.wishId))
  comments = comments.filter((c) => !wishIds.has(c.wishId))
  apiTokens = apiTokens.filter((t) => t.ownerId !== ownerId)
  refusals = refusals.filter((r) => r.ownerId !== ownerId)
  for (const [token, id] of sessions) if (id === ownerId) sessions.delete(token)
}

async function readRaw(request: IncomingMessage): Promise<Buffer> {
  const chunks: Buffer[] = []
  for await (const chunk of request) chunks.push(chunk as Buffer)
  return Buffer.concat(chunks)
}

/** The body of a JSON request. A picture upload is raw bytes and has no JSON body. */
function parseBody(raw: Buffer, path: string): Record<string, unknown> {
  const text = raw.toString()
  return text && !path.endsWith('/picture') ? (JSON.parse(text) as Record<string, unknown>) : {}
}

let finishBody: (() => void) | undefined

function send(response: ServerResponse, answer: Answer, split = false) {
  const headers: Record<string, string | string[]> = {
    'Access-Control-Allow-Origin': appOrigin,
    'Access-Control-Allow-Credentials': 'true',
    'Cache-Control': 'no-store',
  }
  if (answer.cookies?.length) headers['Set-Cookie'] = answer.cookies
  Object.assign(headers, answer.headers)
  if (answer.location) headers.Location = answer.location
  if (answer.raw) {
    response.writeHead(answer.status, headers).end(answer.raw)
  } else if (answer.image) {
    headers['Content-Type'] = 'image/png'
    response.writeHead(answer.status, headers).end(answer.image)
  } else if (answer.body !== undefined) {
    headers['Content-Type'] = answer.status >= 400 ? 'application/problem+json' : 'application/json'
    const json = JSON.stringify(answer.body)
    response.writeHead(answer.status, headers)
    if (split) {
      response.write(json.slice(0, 1))
      finishBody = () => response.end(json.slice(1))
    } else response.end(json)
  } else {
    response.writeHead(answer.status, headers).end()
  }
}

export function queueDeletion() {
  pendingDeletion = owners[0]!.id
}

export const mockApi = createServer(async (request, response) => {
  const url = new URL(request.url ?? '/', `http://127.0.0.1:${port}`)
  const method = request.method ?? 'GET'
  if (url.pathname === '/health') return void response.writeHead(200).end('ok')
  if (url.pathname === '/__mock/smtp') {
    smtp = true
    return send(response, { status: 204 })
  }
  if (url.pathname === '/__mock/finish-body' || url.pathname === '/__mock/reset') {
    finishBody?.()
    finishBody = undefined
    if (url.pathname === '/__mock/finish-body') return void response.writeHead(204).end()
    reset()
    return void response.writeHead(204).end()
  }
  if (url.pathname === '/__mock/answer') {
    // A test seeds the answer of the owner to the newest comment, without the owner page.
    const body = parseBody(await readRaw(request), url.pathname)
    const target = comments.at(-1)
    if (!target || typeof body.body !== 'string') return void response.writeHead(400).end()
    target.answers.push({ id: randomUUID(), body: body.body, created_at: now() })
    return void response.writeHead(204).end()
  }
  // A test adds a refused call of the MCP endpoint, which the real server writes for a valid token.
  if (url.pathname === '/__mock/refusals' && method === 'POST') {
    const body = parseBody(await readRaw(request), url.pathname)
    for (const owner of owners) {
      refusals.unshift({
        id: randomUUID(),
        ownerId: owner.id,
        token_name: String(body.token_name ?? ''),
        tool: String(body.tool ?? ''),
        reason: String(body.reason ?? ''),
        created_at: now(),
      })
    }
    return void response.writeHead(204).end()
  }
  // A test adds a key with its last use, which the real server writes when a program calls it.
  if (url.pathname === '/__mock/keys' && method === 'POST') {
    const body = parseBody(await readRaw(request), url.pathname)
    for (const owner of owners) {
      apiTokens.push({
        id: String(body.id ?? randomUUID()),
        ownerId: owner.id,
        name: String(body.name ?? ''),
        scope: String(body.scope ?? 'read'),
        created_at: now(),
        last_used_at: body.last_used_at as string | null | undefined,
      })
    }
    return void response.writeHead(204).end()
  }
  if (url.pathname === '/__mock/signup') {
    signupOpen = url.searchParams.get('mode') !== 'off'
    return void response.writeHead(204).end()
  }
  if (url.pathname === '/__mock/oidc') {
    oidc = url.searchParams.get('mode') === 'fail' ? 'fail' : 'on'
    return void response.writeHead(204).end()
  }
  if (method === 'OPTIONS') {
    response
      .writeHead(204, {
        'Access-Control-Allow-Origin': appOrigin,
        'Access-Control-Allow-Credentials': 'true',
        'Access-Control-Allow-Methods': 'GET, POST, PUT, PATCH, DELETE',
        'Access-Control-Allow-Headers': 'content-type, x-csrf-token',
      })
      .end()
    return
  }
  // The real server refuses a change from an origin that is not allowed.
  if (method !== 'GET' && request.headers.origin !== appOrigin) {
    return send(response, problem(403, 'origin_not_allowed'))
  }
  try {
    const raw = await readRaw(request)
    const answer = handle(method, url.pathname, parseBody(raw, url.pathname), request, raw)
    if (request.headers.origin === appOrigin) {
      const csrf = answer.cookies
        ?.find((c) => c.startsWith('wishlist_csrf='))
        ?.split(';')[0]
        ?.slice('wishlist_csrf='.length)
      response.setHeader('X-CSRF-Token', csrf ?? cookiesOf(request).wishlist_csrf ?? '')
      response.setHeader('Access-Control-Expose-Headers', 'X-CSRF-Token')
    }
    send(response, answer, request.headers['x-split-body'] === 'yes')
  } catch (error) {
    console.error(error)
    send(response, problem(500, 'internal'))
  }
})
if (import.meta.main)
  mockApi.listen(port, '127.0.0.1', () => {
    console.log(`Mock API on http://127.0.0.1:${port}`)
  })
