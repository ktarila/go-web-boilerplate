import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, test, vi } from 'vitest'
import { Toolbar } from './Toolbar'
import { createSeen, grouped, repeated, tree, type Step, type Trace } from './traces'

const step = (id: string, more: Partial<Step> = {}): Step => ({
  id,
  kind: 'query',
  name: id,
  from: 0,
  ms: 2,
  ...more,
})

const trace = (id: string, more: Partial<Trace> = {}): Trace => ({
  id,
  requestId: `request-${id}`,
  kind: 'request',
  name: `GET /api/v1/${id}`,
  at: `2027-01-01T10:00:0${String(id.length)}Z`,
  ms: 10,
  status: 200,
  failed: false,
  steps: [],
  logs: [],
  told: [],
  ...more,
})

afterEach(() => {
  vi.useRealTimers()
  // eslint-disable-next-line no-restricted-globals -- that the bar is hidden
  localStorage.clear()
  window.history.replaceState(null, '', '/')
})

test('steps are in the order of a tree, and one whose parent is gone is at its foot', () => {
  const steps = [step('a'), step('b', { within: 'gone' }), step('c', { within: 'a' })]
  expect(tree(steps).map((s) => `${s.id}${String(s.depth)}`)).toEqual(['a0', 'c1', 'b0'])
})

test('a query that ran often is first', () => {
  const queries = [step('1', { name: 'Once', ms: 90 }), step('2', { name: 'Twice' })]
  queries.push(step('3', { name: 'Twice' }))
  expect(grouped(queries).map((g) => [g.first.name, g.times, g.ms])).toEqual([
    ['Twice', 2, 4],
    ['Once', 1, 90],
  ])
})

test('a request for each row of a list is noticed, and one that is repeated is not', () => {
  const ask = (name: string, address: string) => ({ ...trace('a', { name }), page: '/', address })
  const rows = ['1', '2', '3', '4', '5'].map((id) => ask('GET /people/{id}', `/people/${id}`))
  const again = rows.map(() => ask('GET /pages/{id}', '/pages/1'))
  const searches = rows.map((r) => ask('GET /users', `/users?q=${r.address}`))
  expect(repeated([...rows, ...again, ...searches])).toEqual([
    { name: 'GET /people/{id}', times: 5 },
  ])
})

test('requests are by the page that made them, and not those of another tab', async () => {
  vi.useFakeTimers()
  const store = createSeen(() => Promise.resolve([trace('a'), trace('bb'), trace('ccc')]))
  store.note('request-a', '/api/v1/a')
  window.history.replaceState(null, '', '/app')
  store.note('request-bb', '/api/v1/bb?page=2')
  await vi.advanceTimersByTimeAsync(200)
  const { page, here, earlier } = store.get()
  expect(page).toBe('/app')
  expect(here.map((t) => t.address)).toEqual(['/api/v1/bb?page=2'])
  expect(earlier.map((t) => t.id)).toEqual(['a'])
})

test('the bar opens on the slowest request, with its steps and queries', async () => {
  const slow = trace('users', {
    ms: 40,
    status: 403,
    gate: { needs: 'one of the roles admin', who: 'user 7', holds: ['user'], allowed: false },
    told: [{ by: 'email', title: 'A new user', to: ['ada@example.com', 'bola@example.com'] }],
    logs: [
      {
        from: 3,
        level: 'WARN',
        message: 'the cookie was used',
        fields: [{ name: 'session', value: '12' }],
        file: 'internal/users.go',
        line: 9,
      },
    ],
    steps: [
      step('h', { kind: 'handler', name: 'api.listUsers', file: 'internal/api.go', line: 12 }),
      step('v', {
        kind: 'voter',
        name: 'users.Vote',
        within: 'h',
        asked: 'user.list',
        reason: 'Ask an admin.',
      }),
      ...['1', '2', '3', '4', '5'].map((id) => step(id, { name: 'GetUser', sql: 'SELECT 1' })),
    ],
  })
  const store = createSeen(() => Promise.resolve([trace('me'), slow]))
  store.note('request-me', '/api/v1/me')
  store.note('request-users', '/api/v1/users?q=a')
  render(<Toolbar store={store} />)
  await act(() => store.refresh())

  await userEvent.click(screen.getByRole('button', { name: /2 requests/ }))
  expect(screen.getByText('GET /api/v1/users?q=a')).toBeVisible()
  expect(screen.getByText('internal/api.go:12')).toBeVisible()
  expect(screen.getByText('refused user.list')).toBeVisible()
  await userEvent.click(screen.getByRole('button', { name: 'Queries (5)' }))
  expect(screen.getByText('SELECT 1')).toBeVisible()
  expect(screen.getByText('Is it in a loop?')).toBeVisible()

  await userEvent.click(screen.getByRole('button', { name: 'Security (2)' }))
  expect(screen.getByText(/needs one of the roles admin/)).toBeVisible()
  expect(screen.getByText('Called by user 7, with the roles user')).toBeVisible()
  expect(screen.getByText('Ask an admin.')).toBeVisible()

  await userEvent.click(screen.getByRole('button', { name: 'Notifications (1)' }))
  expect(screen.getByText('A new user')).toBeVisible()
  expect(screen.getByText('To 2 people')).toBeVisible()
  expect(screen.getByText('It failed')).toBeVisible()

  await userEvent.click(screen.getByRole('button', { name: 'Logs (1)' }))
  expect(screen.getByText('the cookie was used')).toBeVisible()
  expect(screen.getByText('session=12')).toBeVisible()
  expect(screen.getByText('internal/users.go:9')).toBeVisible()
  expect(screen.getByRole('button', { name: /2 requests.*N\+1\?.*1 warning/ })).toBeVisible()

  await userEvent.keyboard('{Escape}')
  expect(screen.queryByText('the cookie was used')).toBeNull()
  await userEvent.click(screen.getByRole('button', { name: 'Hide' }))
  expect(screen.queryByRole('region', { name: 'Dev toolbar' })).toBeNull()
})
