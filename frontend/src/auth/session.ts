/**
 * Being signed in. The access token lives in this variable and nowhere else;
 * what survives a reload is a cookie no script can read, exchanged for a new
 * token by refresh().
 */
let token: string | null = null
/** When to get a new token rather than send this one. */
let staleAt = Infinity
let refreshing: Promise<string | null> | null = null
/** True once this page is on its way to being loaded afresh. */
let leaving = false

export const accessToken = (): string | null => token

const SIGNED_IN = 'signed-in'

/** Remembers, across reloads, that someone was signed in and has not signed out. */
const remember = (signedIn: boolean): void => {
  try {
    // eslint-disable-next-line no-restricted-globals -- a yes or no, not a credential
    if (signedIn) localStorage.setItem(SIGNED_IN, '1')
    // eslint-disable-next-line no-restricted-globals
    else localStorage.removeItem(SIGNED_IN)
  } catch {
    // Storage is blocked: a session that ends between visits goes unexplained.
  }
}

export const wasSignedIn = (): boolean => {
  try {
    // eslint-disable-next-line no-restricted-globals
    return localStorage.getItem(SIGNED_IN) !== null
  } catch {
    return false
  }
}

/** Where to sign in again, saying why, and going back to `from` afterwards. */
export const timedOutAt = (from: string): string =>
  `/login?expired=1&to=${encodeURIComponent(from)}`

/**
 * A little before the token runs out, counted on this computer's clock from
 * how long it was made to last, since the clock may be wrong.
 */
const staleTime = (jwt: string): number => {
  try {
    const claims = atob((jwt.split('.')[1] ?? '').replaceAll('-', '+').replaceAll('_', '/'))
    const { iat, exp } = JSON.parse(claims) as { iat: number; exp: number }
    return Date.now() + (exp - iat - 10) * 1000
  } catch {
    return Infinity // not one that says: the server's 401 will
  }
}

const exchange = async (): Promise<string | null> => {
  const response = await fetch('/api/v1/auth/refresh', { method: 'POST' })
  if (!response.ok) throw new Error('The server could not be reached.')
  const body = (await response.json()) as { session: { token: string } | null }
  token = body.session?.token ?? null
  staleAt = token ? staleTime(token) : Infinity
  if (token) remember(true)
  return token
}

/**
 * A new access token, or null if nobody is signed in. Each cookie works once,
 * so only one refresh happens at a time, across every tab.
 */
export const refresh = (): Promise<string | null> => {
  refreshing ??= (
    'locks' in navigator
      ? navigator.locks.request('session-refresh', exchange)
      : Promise.resolve(exchange())
  ).finally(() => {
    refreshing = null
  })
  return refreshing
}

/**
 * What a request gets when the session it was sent in is over: the sign-in
 * page, and no answer, so that nothing on the page being left says something
 * went wrong. `otherwise` answers on a page that needs nobody signed in.
 */
const over = (otherwise: () => Response | Promise<Response>): Response | Promise<Response> => {
  // Signing out, or becoming someone else, ends the token too: that is no timeout.
  if (!leaving) {
    const { pathname, search } = window.location
    if (!/^\/(app|admin)(\/|$)/.test(pathname)) return otherwise()
    leaving = true
    remember(false)
    window.location.assign(timedOutAt(pathname + search))
  }
  return new Promise<Response>(() => undefined)
}

/** Sends a request as whoever is signed in, with a token that has not run out. */
export const send = async (request: Request): Promise<Response> => {
  const attempt = (as: string | null): Promise<Response> => {
    const copy = request.clone()
    if (as) copy.headers.set('Authorization', `Bearer ${as}`)
    return globalThis.fetch(copy)
  }
  // Renewed before it is refused, or the browser logs a 401 each quarter of an hour.
  if (token && Date.now() >= staleAt && !(await refresh())) return over(() => attempt(null))
  const used = token
  const response = await attempt(used)
  if (response.status !== 401 || !used) return response
  // Another request may have refreshed it already.
  const next = token === used ? await refresh() : token
  return next ? attempt(next) : over(() => response)
}

/** Ends the session here and on the server, for someone who has left it idle. */
export const timeOut = async (): Promise<void> => {
  if (leaving) return
  leaving = true
  remember(false)
  const { pathname, search } = window.location
  try {
    await fetch('/api/v1/auth/session', { method: 'DELETE', signal: AbortSignal.timeout(5000) })
  } catch {
    // Not reached: the cookie runs out by itself.
  }
  window.location.assign(timedOutAt(pathname + search))
}

const tabs = 'BroadcastChannel' in globalThis ? new BroadcastChannel('session') : null

/** The other tabs start again as whoever is now signed in. */
tabs?.addEventListener('message', () => {
  leaving = true
  window.location.reload()
})

/**
 * After signing in or out, or becoming someone else: every tab starts again
 * from nothing, so that nothing of the last person is left on a screen.
 */
export const startAgainAt = (path: string): void => {
  leaving = true
  token = null
  // Only signing out leaves nobody, and on purpose, so not timed out. The other tabs read this.
  remember(path !== '/login')
  tabs?.postMessage('changed')
  window.location.assign(path)
}

/** A path in this app to go on to, from a URL that anyone may have written. */
export const safePath = (to: string | null): string =>
  to && /^\/(app|admin)(\/|\?|$)/.test(to) ? to : '/app'
