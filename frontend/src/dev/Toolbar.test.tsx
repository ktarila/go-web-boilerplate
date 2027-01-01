import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, test, vi } from 'vitest'
import { Toolbar } from './Toolbar'
import { createSeen, grouped, tree, type Step, type Trace } from './traces'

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
    steps: [
      step('h', { kind: 'handler', name: 'api.listUsers', file: 'internal/api.go', line: 12 }),
      step('v', { kind: 'voter', name: 'users.Vote', within: 'h', asked: 'user.list' }),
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

  await userEvent.keyboard('{Escape}')
  expect(screen.queryByText('SELECT 1')).toBeNull()
  await userEvent.click(screen.getByRole('button', { name: 'Hide' }))
  expect(screen.queryByRole('region', { name: 'Dev toolbar' })).toBeNull()
})
