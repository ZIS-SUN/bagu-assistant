import { test, expect } from '@playwright/test'
import { setupApiMocks } from './mockApi'

test('dashboard study plan can jump to learning with plan ids', async ({ page }) => {
  await setupApiMocks(page)

  await page.goto('/dashboard')

  await expect(page.getByText('今日智能学习计划')).toBeVisible()
  await page.getByRole('button', { name: '🚀 一键开始学习' }).click()

  await expect(page).toHaveURL(/\/learn/)
  const url = new URL(page.url())
  expect(url.pathname).toBe('/learn')
  expect(url.searchParams.get('plan_ids')).toBe('101,102')
  expect(url.searchParams.get('source')).toBe('dashboard_study_plan')
  expect(url.searchParams.get('mode')).toBe('all')
})

test('dashboard due-review start button carries review query params', async ({ page }) => {
  await setupApiMocks(page)

  await page.route('**/api/questions/review', async (route) => {
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({
        data: [
          {
            id: 102,
            title: 'TCP 三次握手过程',
            mastery_level: 1,
          },
        ],
      }),
    })
  })

  await page.goto('/dashboard')

  const startReviewBtn = page.getByRole('button', { name: '开始复习' })
  await expect(startReviewBtn).toBeEnabled()
  await startReviewBtn.click()

  await expect(page).toHaveURL(/\/learn/)
  const url = new URL(page.url())
  expect(url.pathname).toBe('/learn')
  expect(url.searchParams.get('source')).toBe('dashboard_due_review')
  expect(url.searchParams.get('mode')).toBe('review')
})
