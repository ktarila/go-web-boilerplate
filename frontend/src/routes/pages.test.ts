import type { RouteObject } from 'react-router'
import { Navigate } from 'react-router'
import { isValidElement } from 'react'
import { expect, it } from 'vitest'
import { routes } from '.'

const specs = Object.values(
  import.meta.glob<string>('../../e2e/*.spec.ts', {
    query: '?raw',
    import: 'default',
    eager: true,
  }),
)
  .join('\n')
  // An address in a regular expression has its slashes escaped.
  .replaceAll('\\/', '/')

/** The address of every page, such as /admin/users/:id. */
const addresses = (of: RouteObject[], above = ''): string[] =>
  of.flatMap((r) => {
    const at = r.path ? `${above}/${r.path}` : above
    if (r.children) return addresses(r.children, at)
    const moves = isValidElement(r.element) && r.element.type === Navigate
    return r.path === '*' || moves ? [] : [at || '/']
  })

/** Whether a browser test names the address, with anything in place of a :parameter, and so
 * that /users/add is no test of /users/:id. */
const named = (address: string, all: string[]): boolean => {
  const parts = address.split('/').map((p) => (p.startsWith(':') ? '[^/\'"`]+' : p))
  const found = specs.matchAll(new RegExp(`['"\`/^](${parts.join('/')})(?![\\w/-])`, 'g'))
  return [...found].some(([, at = '']) => at === address || !all.includes(at))
}

it('has a browser test for every page', () => {
  const all = [...new Set(addresses(routes))]
  const missing = all.filter((a) => !named(a, all))
  // Open it in frontend/e2e and call checkPage. One that is reached by a click is named with
  // expect(page).toHaveURL(…).
  expect(missing).toEqual([])
})
