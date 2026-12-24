/* eslint-disable no-restricted-globals -- the yes or no that session.ts keeps, not a credential */
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { SiteAnchor } from './Blocks'

/** The link an editor wrote, at an address, to someone whose cookie the server takes or not. */
const show = (path: string, { before, now }: { before: boolean; now: boolean }) => {
  localStorage.clear()
  if (before) localStorage.setItem('signed-in', '1')
  const fetch = vi
    .spyOn(globalThis, 'fetch')
    .mockImplementation((input) =>
      Promise.resolve(
        input === '/api/v1/auth/refresh'
          ? Response.json({ session: now ? { token: 'token' } : null })
          : Response.json({ can: [] }),
      ),
    )
  render(
    <QueryClientProvider client={new QueryClient()}>
      <MemoryRouter initialEntries={[path]}>
        <SiteAnchor link={{ label: 'Staff sign in', href: '/login' }} />
        <SiteAnchor link={{ label: 'About', href: '/about' }} />
      </MemoryRouter>
    </QueryClientProvider>,
  )
  return fetch
}

afterEach(() => {
  vi.restoreAllMocks()
  localStorage.clear()
})

it('offers signing in to a visitor, without asking the server who they are', () => {
  const fetch = show('/', { before: false, now: false })
  expect(screen.getByRole('link', { name: 'Staff sign in' })).toHaveAttribute('href', '/login')
  expect(fetch).not.toHaveBeenCalled()
})

it('offers signing in again once the session has ended', async () => {
  show('/', { before: true, now: false })
  expect(await screen.findByRole('link', { name: 'Staff sign in' })).toBeInTheDocument()
})

it('goes to the app for someone signed in, and leaves other links alone', async () => {
  const fetch = show('/', { before: true, now: true })
  await vi.waitFor(() => {
    expect(fetch).toHaveBeenCalledTimes(2)
  })
  expect(screen.getByRole('link', { name: 'Go to app' })).toHaveAttribute('href', '/app')
  expect(screen.getByRole('link', { name: 'About' })).toHaveAttribute('href', '/about')
})

it('shows an editor what they wrote in a preview', () => {
  show('/preview/1', { before: true, now: true })
  expect(screen.getByRole('link', { name: 'Staff sign in' })).toBeInTheDocument()
})
