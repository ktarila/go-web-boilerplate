import { expect, test } from '@playwright/test'
import { checkPage, signIn } from './helpers'

test('a page is written, published and changed', async ({ page, browser }, info) => {
  test.slow()
  const title = `Opening hours ${info.project.name} ${String(Date.now())}`
  const visitor = await (await browser.newContext()).newPage()
  await signIn(page, 'admin@example.com', '/app/website')
  await page.getByRole('button', { name: 'New page' }).click()
  await page.getByRole('dialog').getByLabel('Title').fill(title)
  const address = await page.getByRole('dialog').getByLabel('Address').inputValue()
  await page.getByRole('button', { name: 'Create the page' }).click()
  await expect(page).toHaveURL(/\/app\/website\/.+/)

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
  await expect(page).toHaveURL(/\/preview\/.+/)
  await expect(page.getByText('Closed on Sundays.')).toBeVisible()
  await checkPage(page)
  await visitor.reload()
  await expect(visitor.getByText('Open every day.')).toBeVisible()
  await visitor.context().close()
})

test('the website offers the app to someone signed in', async ({ page }) => {
  await page.goto('/')
  const signInLink = page.getByRole('link', { name: /^sign in$/i })
  const app = page.getByRole('link', { name: 'Go to app' })
  await expect(signInLink.first()).toBeVisible()
  await expect(app).toHaveCount(0)

  // A tab of the website that is already open changes too.
  const open = await page.context().newPage()
  await open.goto('/')
  await expect(open.getByRole('link', { name: 'Go to app' })).toHaveCount(0)
  await signIn(page, 'user@example.com')
  await expect(open.getByRole('link', { name: 'Go to app' }).first()).toBeVisible()
  await page.goto('/')
  await expect(app.first()).toBeVisible()
  await expect(signInLink).toHaveCount(0)
  await checkPage(page)
  await page.getByRole('banner').getByRole('link', { name: 'Go to app' }).click()
  await expect(page).toHaveURL(/\/app$/)

  // The session ends elsewhere: the website says so the next time it loads.
  await page.context().clearCookies()
  await page.goto('/')
  await expect(signInLink.first()).toBeVisible()
  await expect(app).toHaveCount(0)
})

test("someone else's change shows at once, but not over what is being typed", async ({
  page,
  browser,
}, info) => {
  test.skip(info.project.name !== 'desktop', 'the footer is shared, so only one test changes it')
  await signIn(page, 'admin@example.com', '/app/website')
  const line = page.getByLabel('Footer line')
  const was = await line.inputValue()
  const admin = await (await browser.newContext()).newPage()
  await signIn(admin, 'admin@example.com', '/app/website')
  const save = async (text: string) => {
    await admin.getByLabel('Footer line').fill(text)
    await admin.getByRole('button', { name: 'Save header and footer' }).click()
    await expect(admin.getByText('Saved. Every page shows it now.')).toBeVisible()
  }

  await save('The first change.')
  await expect(line).toHaveValue('The first change.')
  await line.fill('Half a sentence')
  await save('The second change.')
  await expect(page.getByText('Someone else has changed the header or footer')).toBeVisible()
  await expect(line).toHaveValue('Half a sentence')
  // From the top: scrolled, the bar over the page covers part of a link.
  await page.evaluate(() => {
    window.scrollTo(0, 0)
  })
  await checkPage(page)

  await save(was)
  await admin.context().close()
})
