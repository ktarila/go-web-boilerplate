import { expect, test } from '@playwright/test'
import { checkPage, signIn } from './helpers'

test('a page is written, published and changed', async ({ page, browser }, info) => {
  test.slow()
  const title = `Opening hours ${info.project.name} ${String(Date.now())}`
  const visitor = await (await browser.newContext()).newPage()
  await signIn(page, 'editor@example.com', '/app/website')
  await page.getByRole('button', { name: 'New page' }).click()
  await page.getByRole('dialog').getByLabel('Title').fill(title)
  const address = await page.getByRole('dialog').getByLabel('Address').inputValue()
  await page.getByRole('button', { name: 'Create the page' }).click()

  await page.getByRole('button', { name: /^Note/ }).click()
  const note = page.locator('section', { has: page.getByRole('heading', { name: '1. Note' }) })
  await note.getByRole('textbox', { name: 'Text', exact: true }).fill('Open every day.')
  await checkPage(page)
  await page.getByRole('button', { name: 'Save draft' }).click()
  await expect(page.getByText('Draft saved.')).toBeVisible()
  await visitor.goto(`/${address}`)
  await expect(visitor.getByRole('heading', { name: 'Page not found' })).toBeVisible()

  await page.getByRole('button', { name: 'Publish' }).click()
  await expect(page.getByText('Published. It is on the website now.')).toBeVisible()
  await visitor.reload()
  await expect(visitor.getByText('Open every day.')).toBeVisible()
  await checkPage(visitor)

  // A change is a draft until it is published too.
  await note.getByRole('textbox', { name: 'Text', exact: true }).fill('Closed on Sundays.')
  await page.getByRole('button', { name: 'Preview' }).click()
  await expect(page.getByText('Closed on Sundays.')).toBeVisible()
  await visitor.reload()
  await expect(visitor.getByText('Open every day.')).toBeVisible()
  await visitor.context().close()
})
