import { test, expect } from '@playwright/test'
import { setupApiMocks } from './mockApi'

test('opening knowledge graph does not auto-open tree dialog', async ({ page }) => {
  await setupApiMocks(page)

  await page.goto('/knowledge')
  await page.getByRole('button', { name: '知识图谱' }).click()

  await expect(page.getByRole('dialog', { name: '知识图谱' })).toBeVisible()
  await expect(page.getByRole('dialog', { name: '知识树' })).toHaveCount(0)
})
