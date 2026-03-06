import { test, expect } from '@playwright/test'
import { setupApiMocks } from './mockApi'

test('learning mastery submit is idempotent for rapid click and keyboard', async ({ page }) => {
  await setupApiMocks(page)

  let learningRecordRequestCount = 0
  await page.route('**/api/learning/record', async (route) => {
    learningRecordRequestCount++
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ success: true }),
    })
  })

  await page.goto('/learn?plan_ids=101,102')
  await page.getByText('默认顺序').click()
  await page.getByRole('button', { name: '开始学习' }).click()

  await expect(page.getByText('HashMap 的底层原理是什么？')).toBeVisible()
  await page.locator('.flashcard').click()
  await page.getByRole('button', { name: '🤔 熟悉 (2)' }).dblclick()
  await expect.poll(() => learningRecordRequestCount).toBe(1)

  await expect(page.getByText('TCP 三次握手过程')).toBeVisible()
  await page.keyboard.press('Space')
  await page.keyboard.press('3')
  await page.keyboard.press('3')
  await page.keyboard.press('3')
  await expect.poll(() => learningRecordRequestCount).toBe(2)
})
