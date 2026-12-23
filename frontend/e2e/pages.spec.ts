import { expect, test } from '@playwright/test'
import { checkPage, complaints, openMenu, signIn } from './helpers'

test('the public pages', async ({ page }) => {
  const wrong = complaints(page)
  for (const path of ['/', '/login', '/forgot-password']) {
    await page.goto(path)
    await checkPage(page)
  }
  expect(wrong).toEqual([])
  await page.goto('/no-such-page')
  await expect(page.getByRole('heading', { name: 'Page not found' })).toBeVisible()
})

const EVERYONE = ['/app', '/app/tickets', '/app/account', '/app/design']
const ADMIN = [
  '/app/website',
  '/admin/users',
  '/admin/users/add',
  '/admin/settings',
  '/admin/jobs',
  '/admin/emails',
  '/admin/audit',
  '/admin/impersonations',
  '/admin/connections',
]

for (const path of [...EVERYONE, ...ADMIN])
  test(`an admin opens ${path}`, async ({ page }) => {
    const wrong = complaints(page)
    await signIn(page, 'admin@example.com', path)
    await checkPage(page)
    expect(wrong).toEqual([])
  })

for (const [role, sees, not] of [
  ['editor', ['Tickets', 'Website'], ['Users']],
  ['agent', ['Tickets'], ['Website', 'Users']],
  ['member', ['Tickets'], ['Website', 'Users']],
] as const)
  test(`the menu of the ${role}`, async ({ page }) => {
    await signIn(page, `${role}@example.com`)
    await checkPage(page)
    await openMenu(page)
    const menu = page.getByRole('navigation', { name: 'Main' })
    for (const name of sees) await expect(menu.getByRole('link', { name })).toBeVisible()
    for (const name of not) await expect(menu.getByRole('link', { name })).toHaveCount(0)
    await page.goto('/admin/users')
    await expect(page.getByRole('heading', { name: 'Not allowed' })).toBeVisible()
  })
