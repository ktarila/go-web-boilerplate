import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, test, vi } from 'vitest'
import { Toolbar } from './Toolbar'
import type { Ask } from './panels'
import { asText } from './text'
import {
  createSeen,
  filtered,
  grouped,
  repeated,
  tree,
  type Kept,
  type Step,
  type Trace,
} from './traces'

const ask: Ask = {
  exchange: () =>
    Promise.resolve({
      method: 'PUT',
      path: '/api/v1/users/7',
      query: [{ name: 'page', value: '2' }],
      sent: { type: 'application/json', size: 15, text: '{ "active": false }' },
      answered: { type: 'application/pdf', size: 2048, text: '' },
    }),
  explain: (_, id) =>
    id === 'q'
      ? Promise.resolve({
          text: 'Seq Scan on users',
          ran: false,
          advice: [{ table: 'users', says: 'No index fits it.', bad: true }],
        })
      : Promise.reject(new Error('The server has started again since.')),
}

const step = (id: string, more: Partial<Step> = {}): Step => ({
  id,
  kind: 'query',
  name: id,
  from: 0,
  ms: 2,
  rows: 1,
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
  offers: [],
  changes: [],
  started: [],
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
  const ask = (name: string, address: string) => ({
    ...trace('a', { name }),
    page: '/',
    load: 1,
    address,
  })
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
  render(<Toolbar store={store} ask={ask} />)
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

test('the list is filtered by words, and to what was slow or failed', () => {
  const all = [
    trace('users', { ms: 300 }),
    trace('pages', { status: 404 }),
    trace('job', { kind: 'job', name: 'job export', failed: true }),
  ]
  const ids = (text: string, only: 'all' | 'slow' | 'failed') =>
    filtered(all, text, only).map((t) => t.id)
  expect(ids('', 'all')).toHaveLength(3)
  expect(ids('get PAGES', 'all')).toEqual(['pages'])
  expect(ids('404', 'all')).toEqual(['pages'])
  expect(ids('', 'slow')).toEqual(['users'])
  expect(ids('', 'failed')).toEqual(['pages', 'job'])
})

test('a reload keeps the requests, as those of a page before', async () => {
  let saved: ReturnType<Kept['read']> = []
  const kept: Kept = {
    read: () => saved,
    write: (mine) => {
      saved = mine
    },
  }
  const before = createSeen(() => Promise.resolve([trace('a')]), kept, 1)
  before.note('request-a', '/api/v1/a')
  await before.refresh()
  expect(before.get().here.map((t) => t.id)).toEqual(['a'])

  // The server has started again too, and knows only of the new one.
  const after = createSeen(() => Promise.resolve([trace('bb')]), kept, 2)
  after.note('request-bb', '/api/v1/bb')
  await after.refresh()
  expect(after.get().here.map((t) => t.id)).toEqual(['bb'])
  expect(after.get().earlier.map((t) => t.address)).toEqual(['/api/v1/a'])
})

const busy = trace('users', {
  steps: [
    step('q', { name: 'ListUsers', sql: 'SELECT $1', values: ['ada'], rows: 3 }),
    step('r', { name: 'GetUser', sql: 'SELECT 2' }),
  ],
  offers: [
    {
      action: 'user.deactivate',
      record: 'User',
      voter: 'users.Vote',
      yes: 48,
      no: 2,
      reasons: { 'You cannot deactivate yourself.': 2 },
    },
  ],
  changes: [
    {
      action: 'changed',
      table: 'users',
      id: '7',
      changes: { active: [true, false], note: [null, 'x'] },
    },
  ],
  started: [
    { kind: 'export', id: 'job-1' },
    { kind: 'email', id: 'job-2' },
  ],
})

test('it explains a query, and shows changes, buttons, what was sent, and the jobs', async () => {
  // A job has no status.
  const { status: _, ...run } = trace('run', {
    kind: 'job',
    name: 'job export',
    jobId: 'job-1',
    try: 2,
    failed: true,
  })
  const user = userEvent.setup() // which gives the page a clipboard
  const store = createSeen(() => Promise.resolve([busy, run]))
  store.note('request-users', '/api/v1/users')
  render(<Toolbar store={store} ask={ask} />)
  await act(() => store.refresh())
  await user.click(screen.getByRole('button', { name: /1 request/ }))
  const open = (name: string) => user.click(screen.getByRole('button', { name }))

  await open('Queries (2)')
  expect(screen.getByText('$1 = ada')).toBeVisible()
  expect(screen.getByText('3 rows')).toBeVisible()
  const [first, second] = screen.getAllByRole('button', { name: 'Explain' })
  if (!first || !second) throw new Error('each query has a button')
  await user.click(first)
  expect(await screen.findByText('Seq Scan on users')).toBeVisible()
  expect(screen.getByText('No index')).toBeVisible()
  expect(screen.getByText(/It writes, so it was not run again/)).toBeVisible()
  await user.click(second)
  expect(await screen.findByText('The server has started again since.')).toBeVisible()

  await open('Security (1)')
  expect(screen.getByText(/48 yes, 2 no/)).toBeVisible()
  expect(screen.getByText('You cannot deactivate yourself.')).toBeVisible()

  await open('Changes (1)')
  expect(screen.getByText(/^active:/)).toHaveTextContent('active: true false')
  expect(screen.getByText(/^note:/)).toHaveTextContent('note: x')

  await open('Request')
  expect(await screen.findByText('{ "active": false }')).toBeVisible()
  expect(screen.getByText(/2.0 KB of application\/pdf, which is not shown/)).toBeVisible()

  await open('Jobs (2)')
  expect(screen.getByText('It has not run yet, or was not kept.')).toBeVisible()
  await user.click(screen.getByRole('button', { name: /Try 2: failed/ }))
  expect(screen.getByText(/Started by/)).toBeVisible()
  expect(screen.queryByRole('button', { name: 'Request' })).toBeNull()
  await user.click(screen.getByRole('button', { name: 'GET /api/v1/users' }))
  expect(screen.getByRole('button', { name: 'Jobs (2)' })).toBeVisible()

  await open('Copy for Claude')
  expect(await screen.findByRole('button', { name: 'Copied' })).toBeVisible()
  expect(await navigator.clipboard.readText()).toContain('ListUsers')
})

test('the text to copy has the steps, queries, checks, changes and log', async () => {
  const text = asText(busy, await ask.exchange('users'))
  for (const part of [
    '## Steps',
    'ListUsers: 1 time, 2.0 ms, 3 rows',
    '$1 = ada',
    'button user.deactivate on User: 48 yes, 2 no. You cannot deactivate yourself.',
    'changed users 7 {"active":[true,false]',
    'export job-1',
    '{ "active": false }',
  ]) {
    expect(text).toContain(part)
  }
  expect(text).not.toContain('## Log')
})
