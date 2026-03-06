import { test, expect } from '@playwright/test'
import { setupApiMocks } from './mockApi'

test('wrong book retry jump carries retry query params', async ({ page }) => {
  await setupApiMocks(page)

  await page.goto('/wrong-book')

  await expect(page.locator('.page-header h2')).toHaveText('错题本')
  await expect(page.getByText('HashMap 的底层原理是什么？')).toBeVisible()
  await page.getByRole('button', { name: '重新挑战' }).first().click()

  await expect(page).toHaveURL(/\/learn/)
  const url = new URL(page.url())
  expect(url.pathname).toBe('/learn')
  expect(url.searchParams.get('retry_question_id')).toBe('101')
  expect(url.searchParams.get('source')).toBe('wrong_book')
  expect(url.searchParams.get('mode')).toBe('review')
})
