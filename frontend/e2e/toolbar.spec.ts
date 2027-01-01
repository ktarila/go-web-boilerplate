import { expect, test } from '@playwright/test'

test('what is built has no Dev toolbar', async ({ page }) => {
  await page.goto('/')
  await expect(page.getByRole('main')).toBeVisible()
  await expect(page.getByRole('region', { name: 'Dev toolbar' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Dev toolbar' })).toHaveCount(0)
})
