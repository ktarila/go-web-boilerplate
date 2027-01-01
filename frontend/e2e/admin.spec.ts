import { expect, test } from '@playwright/test'
import { checkPage, emailTo, signIn } from './helpers'

test('someone is invited, and an admin acts as them', async ({ page, browser }) => {
  test.slow()
  const email = `new-${String(Date.now())}@example.com`
  await signIn(page, 'admin@example.com', '/admin/users/add')
  await page.getByLabel('Name').fill('Ngozi Bello')
  await page.getByLabel('Email').fill(email)
  await page.getByRole('button', { name: 'Add the user' }).click()
  await expect(page.getByRole('heading', { name: 'Ngozi Bello' })).toBeVisible()

  const link = /http:\/\/localhost:8095\/set-password#\S+/.exec(await emailTo(page, email, ''))?.[0]
  const other = await browser.newContext()
  const theirs = await other.newPage()
  await theirs.goto(link ?? '')
  await theirs.getByLabel('New password').fill('a-password-of-my-own')
  await theirs.getByRole('button', { name: 'Set password' }).click()
  await expect(theirs.getByText('Your password is set.')).toBeVisible()
  await signIn(theirs, email, '/app', 'a-password-of-my-own')
  await expect(theirs.getByRole('heading', { level: 1 })).toContainText('Ngozi')
  await other.close()

  await page.getByRole('button', { name: 'Act as this person' }).click()
  await page.getByRole('dialog').getByRole('button', { name: 'Act as Ngozi Bello' }).click()
  await expect(page.getByText('you are acting as')).toBeVisible()
  await page.getByRole('button', { name: 'Stop' }).click()
  await expect(page.getByRole('heading', { name: 'Ngozi Bello' })).toBeVisible()
  await expect(page).toHaveURL(/\/admin\/users\/.+/)
  await checkPage(page)
  await expect(page.getByText('you are acting as')).toHaveCount(0)
})
