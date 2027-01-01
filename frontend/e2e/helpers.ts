import AxeBuilder from '@axe-core/playwright'
import { expect, type Page } from '@playwright/test'

/** Every sample user's, from db:seed. */
export const PASSWORD = 'sample-password'

const MAILPIT = 'http://127.0.0.1:8040'

/** Anything the browser complains about, such as the content policy refusing a file. */
export const complaints = (page: Page): string[] => {
  const found: string[] = []
  page.on('console', (m) => m.type() === 'error' && found.push(m.text()))
  page.on('pageerror', (e) => found.push(e.message))
  return found
}

export const signIn = async (
  page: Page,
  email: string,
  to = '/app',
  password = PASSWORD,
): Promise<void> => {
  await page.goto(`/login?to=${encodeURIComponent(to)}`)
  await page.getByLabel('Email').fill(email)
  await page.getByLabel('Password').fill(password)
  await page.getByRole('button', { name: 'Sign in' }).click()
  await page.waitForURL((url) => url.pathname !== '/login')
}

/** On a phone the whole menu is a sheet, opened from the bar along the bottom. */
export const openMenu = async (page: Page): Promise<void> => {
  if ((page.viewportSize()?.width ?? 0) < 1024)
    await page
      .getByRole('navigation', { name: 'Shortcuts' })
      .getByRole('button', { name: 'Menu' })
      .click()
}

export const switchTheme = (page: Page): Promise<void> =>
  page.evaluate(() => {
    document.documentElement.classList.toggle('dark')
  })

/** WCAG 2.2 AA in both themes, and nothing wider than the screen or cut off by its card. */
export const checkPage = async (page: Page): Promise<void> => {
  // From the top: a page that is scrolled has things under its bar, which count as too small.
  await page.evaluate(() => {
    scrollTo(0, 0)
  })
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
  await expect(page.getByText('Loading…')).toHaveCount(0)
  for (const theme of ['first', 'second']) {
    const axe = await new AxeBuilder({ page })
      .withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'])
      .analyze()
    expect(axe.violations, `${page.url()}, ${theme} theme`).toEqual([])
    await switchTheme(page)
    await page.waitForTimeout(250) // colours change over a moment
  }
  const overflow = await page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
  )
  expect(overflow, `${page.url()} is wider than the screen`).toBe(0)
  // A card cuts off a table that is too wide, and with it the buttons at the end.
  const cut = await page
    .getByRole('table')
    .evaluateAll((tables) =>
      tables
        .filter((t) => t.scrollWidth > (t.parentElement?.clientWidth ?? 0) + 1)
        .map((t) => t.getAttribute('aria-label')),
    )
  expect(cut, `${page.url()} has a table wider than its card`).toEqual([])
}

/** The newest email to someone with these words in its subject, from mailpit. */
export const emailTo = async (page: Page, to: string, subject: string): Promise<string> => {
  let text = ''
  await expect(async () => {
    const query = encodeURIComponent(`to:${to} subject:"${subject}"`)
    const found = await page.request.get(`${MAILPIT}/api/v1/search?query=${query}&limit=1`)
    const { messages } = (await found.json()) as { messages: { ID: string }[] }
    const id = messages[0]?.ID
    expect(id).toBeDefined()
    const email = await page.request.get(`${MAILPIT}/api/v1/message/${id ?? ''}`)
    text = ((await email.json()) as { Text: string }).Text
  }).toPass({ timeout: 20_000 })
  return text
}
