import { test, expect } from '@playwright/test'
import { setupApiMocks } from './mockApi'

test('ai chat renders streaming assistant content', async ({ page }) => {
  await setupApiMocks(page)

  await page.goto('/ai-chat')

  const input = page.getByPlaceholder('输入消息...')
  await input.fill('请解释 TCP 三次握手')
  await page.getByRole('button', { name: '发送' }).click()

  await expect(page.locator('.chat-bubble.user')).toContainText('请解释 TCP 三次握手')
  await expect(page.locator('.chat-bubble.assistant').last()).toContainText('这是流式回复，用于自动化测试。')
})
