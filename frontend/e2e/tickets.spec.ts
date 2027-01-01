import { expect, test } from '@playwright/test'
import { checkPage, emailTo, signIn } from './helpers'

test('a ticket is opened, answered and closed', async ({ page, browser }, info) => {
  test.slow()
  const title = `The printer is on fire, ${info.project.name} ${String(Date.now())}`
  await signIn(page, 'user@example.com', '/app/tickets')

  await page.getByRole('button', { name: 'Open a ticket' }).click()
  const form = page.getByRole('dialog')
  // What is wrong is said beside each field.
  await form.getByRole('button', { name: 'Open the ticket' }).click()
  await expect(form.getByLabel('Title')).toHaveAttribute('aria-invalid', 'true')
  await form.getByLabel('Title').fill(title)
  await form.getByLabel('Details').fill('Only a little, so far.')
  await form.getByRole('button', { name: 'Open the ticket' }).click()
  await expect(page.getByRole('heading', { level: 1, name: title })).toBeVisible()
  await expect(page).toHaveURL(/\/app\/tickets\/.+/)
  await checkPage(page)

  // The job told the admins. The email leads to the ticket.
  const email = await emailTo(page, 'admin@example.com', title)
  expect(email).toContain(new URL(page.url()).pathname)

  const other = await browser.newContext()
  const admin = await other.newPage()
  await signIn(admin, 'admin@example.com', new URL(page.url()).pathname)
  await admin.getByLabel('Your reply').fill('Have you tried water?')
  await admin.getByRole('button', { name: 'Send reply' }).click()

  // The user's page is still open, and brings the reply by itself.
  await expect(page.getByText('Have you tried water?')).toBeVisible()
  await expect(page.getByText('Answered', { exact: true })).toBeVisible()

  // The user's first reply reopens the ticket. The second changes nothing about it, and as
  // nobody has the ticket nobody is notified, but the admin's open page brings that one too.
  for (const text of ['It is out now.', 'No, it is back.']) {
    await page.getByLabel('Your reply').fill(text)
    await page.getByRole('button', { name: 'Send reply' }).click()
    await expect(admin.getByText(text)).toBeVisible()
    await expect(page.getByLabel('Your reply')).toHaveValue('')
  }

  await admin.getByRole('button', { name: 'Close ticket' }).click()
  await expect(admin.getByText('The ticket is now closed.')).toBeVisible()
  await expect(page.getByText('Closed', { exact: true })).toBeVisible()
  await other.close()
})

test('the list becomes a spreadsheet', async ({ page }) => {
  await signIn(page, 'admin@example.com', '/app/tickets')
  await page.getByRole('button', { name: 'Export to Excel' }).click()
  const waiting = page.waitForEvent('download')
  await page.getByRole('button', { name: 'Download' }).first().click({ timeout: 20_000 })
  expect((await waiting).suggestedFilename()).toMatch(/\.xlsx$/)
})

test('the dashboard shows the latest five', async ({ page }) => {
  await signIn(page, 'user@example.com', '/app/tickets')
  // With the three samples, that is one more than it shows.
  for (const n of ['first', 'second', 'third']) {
    await page.getByRole('button', { name: 'Open a ticket' }).click()
    const form = page.getByRole('dialog')
    await form.getByLabel('Title').fill(`The ${n} of several`)
    await form.getByLabel('Details').fill('To fill the list.')
    await form.getByRole('button', { name: 'Open the ticket' }).click()
    await expect(page.getByRole('heading', { level: 1, name: `The ${n} of several` })).toBeVisible()
    await page.goto('/app/tickets')
  }
  await page.goto('/app')
  const latest = page.locator('section', {
    has: page.getByRole('heading', { name: 'Latest tickets' }),
  })
  await expect(latest.getByRole('listitem')).toHaveCount(5)
})
