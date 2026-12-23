import { refresh, safePath, send, accessToken } from './session'

const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), { status })

/** A server whose refresh gives token-1, token-2 … and which accepts only the latest. */
const server = (signedIn = true) => {
  let n = 0
  return vi.spyOn(globalThis, 'fetch').mockImplementation((input) => {
    if (input === '/api/v1/auth/refresh') {
      n++
      return Promise.resolve(json({ session: signedIn ? { token: `token-${String(n)}` } : null }))
    }
    const good = (input as Request).headers.get('Authorization') === `Bearer token-${String(n)}`
    return Promise.resolve(json({}, good ? 200 : 401))
  })
}

const request = () => new Request('http://localhost/api/v1/me')

afterEach(() => {
  vi.restoreAllMocks()
})

it('refreshes once for several callers', async () => {
  const fetch = server()
  await Promise.all([refresh(), refresh(), refresh()])
  expect(fetch).toHaveBeenCalledTimes(1)
  expect(accessToken()).toBe('token-1')
})

it('refreshes an expired token and tries again', async () => {
  server()
  await refresh()
  await fetch('/api/v1/auth/refresh') // the server has moved on to token-2, so token-1 is refused
  const response = await send(request())
  expect(response.status).toBe(200)
  expect(accessToken()).toBe('token-3')
})

it('renews a token that is about to run out, before sending it', async () => {
  const claims = btoa(JSON.stringify({ iat: 1000, exp: 1005 })) // five seconds: stale at once
  const sent: (string | null)[] = []
  vi.spyOn(globalThis, 'fetch').mockImplementation((input) => {
    if (input === '/api/v1/auth/refresh')
      return Promise.resolve(json({ session: { token: `head.${claims}.${String(sent.length)}` } }))
    sent.push((input as Request).headers.get('Authorization'))
    return Promise.resolve(json({}))
  })
  await refresh()
  await send(request())
  await send(request())
  expect(sent).toEqual([`Bearer head.${claims}.0`, `Bearer head.${claims}.1`])
})

it('gives up when nobody is signed in any more', async () => {
  server()
  await refresh()
  vi.restoreAllMocks()
  server(false)
  const response = await send(request())
  expect(response.status).toBe(401)
  expect(accessToken()).toBeNull()
})

// Last of those that send: once leaving, the module stays leaving.
it('leaves a page of the app for sign-in when the session is over', async () => {
  const assign = vi.fn()
  vi.stubGlobal('location', { pathname: '/app/tickets', search: '?page=2', assign })
  server()
  await refresh()
  vi.restoreAllMocks()
  server(false)
  void send(request()) // never answers: the page is going
  await vi.waitFor(() => {
    expect(assign).toHaveBeenCalledWith('/login?expired=1&to=%2Fapp%2Ftickets%3Fpage%3D2')
  })
  vi.unstubAllGlobals()
})

it('goes on only to pages of this app', () => {
  expect(safePath('/admin/users?page=2')).toBe('/admin/users?page=2')
  for (const bad of [
    null,
    '',
    '//evil.example',
    '/\\evil.example',
    'https://evil.example',
    '/application',
    '/api/v1/me',
  ])
    expect(safePath(bad)).toBe('/app')
})
