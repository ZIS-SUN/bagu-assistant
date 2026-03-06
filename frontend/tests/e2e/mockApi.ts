import type { Page, Route } from '@playwright/test'

function json(route: Route, body: unknown, status = 200) {
  return route.fulfill({
    status,
    contentType: 'application/json',
    body: JSON.stringify(body),
  })
}

export async function setupApiMocks(page: Page) {
  const mockProfile = {
    level: 3,
    total_exp: 560,
    streak_days: 5,
    last_active_date: '2026-02-26',
  }

  await page.route('**/*', async (route) => {
    const req = route.request()
    const url = new URL(req.url())
    const path = url.pathname
    const method = req.method().toUpperCase()
    if (!path.startsWith('/api/')) {
      return route.continue()
    }

    if (path === '/api/ai/chat/stream' && method === 'POST') {
      const body = [
        'data: {"session_id": 42}',
        '',
        'data: {"content":"这是**流式**回复"}',
        '',
        'data: {"content":"，用于自动化测试。"}',
        '',
        'data: [DONE]',
        '',
      ].join('\n')
      return route.fulfill({
        status: 200,
        contentType: 'text/event-stream',
        body,
      })
    }

    if (path === '/api/settings' && method === 'GET') {
      return json(route, {
        data: {
          theme: 'light',
          sound_enabled: 'false',
          vibration_enabled: 'false',
          daily_goal: '20',
        },
      })
    }

    if (path === '/api/profile' && method === 'GET') {
      return json(route, {
        data: mockProfile,
      })
    }

    if (path === '/api/profile' && method === 'PUT') {
      const body = req.postDataJSON() as { exp_gain?: number } | null
      const expGain = Math.max(0, Number(body?.exp_gain ?? 0))
      mockProfile.total_exp += expGain
      mockProfile.level = Math.max(1, Math.floor(mockProfile.total_exp / 200) + 1)
      return json(route, { data: mockProfile })
    }

    if (path === '/api/achievements' && method === 'GET') {
      return json(route, { data: [] })
    }

    if (path === '/api/learning/stats' && method === 'GET') {
      return json(route, {
        total_questions: 20,
        today_count: 6,
        due_count: 3,
        weekly_avg: 5,
        streak: 5,
        next_review_at: null,
        mastery_stats: [],
        category_mastery: [],
        heatmap_data: [],
        forgetting_curve: [],
      })
    }

    if (path === '/api/learning/report/weekly' && method === 'GET') {
      return json(route, {
        total_learned: 20,
        daily_average: 3,
        mastery_rate: 62,
        ai_score_average: 78,
        weak_categories: [],
      })
    }

    if (path === '/api/learning/report/monthly' && method === 'GET') {
      return json(route, {
        total_learned: 68,
        daily_average: 2,
        mastery_rate: 65,
        ai_score_average: 79,
        weak_categories: [],
      })
    }

    if (path === '/api/questions/review' && method === 'GET') {
      return json(route, { data: [] })
    }

    if (path === '/api/challenges/today' && method === 'GET') {
      return json(route, { data: [] })
    }

    if (path === '/api/recommendations' && method === 'GET') {
      return json(route, { data: [] })
    }

    if (path === '/api/pomodoro/stats' && method === 'GET') {
      return json(route, {
        today_count: 0,
        total_minutes: 0,
      })
    }

    if (path === '/api/study-plan' && method === 'GET') {
      return json(route, {
        total: 2,
        summary: {
          review_count: 1,
          wrong_count: 1,
          new_count: 0,
        },
        data: [
          { question_id: 101, title: 'HashMap 原理', reason: '错题重练' },
          { question_id: 102, title: 'TCP 三次握手', reason: '即将遗忘，需要复习' },
        ],
      })
    }

    if (path === '/api/learning/record' && method === 'POST') {
      return json(route, { success: true })
    }

    if (path === '/api/sessions' && method === 'POST') {
      return json(route, { data: { id: 901 } })
    }

    if (/^\/api\/sessions\/\d+\/items$/.test(path) && method === 'POST') {
      return json(route, { success: true })
    }

    if (/^\/api\/sessions\/\d+\/end$/.test(path) && method === 'PUT') {
      return json(route, { success: true })
    }

    if (path === '/api/ai/sessions' && method === 'GET') {
      return json(route, { data: [] })
    }

    if (/^\/api\/ai\/sessions\/\d+\/messages$/.test(path) && method === 'GET') {
      return json(route, { data: [] })
    }

    if (/^\/api\/ai\/sessions\/\d+$/.test(path) && method === 'DELETE') {
      return json(route, { success: true })
    }

    if (path === '/api/categories' && method === 'GET') {
      return json(route, {
        data: [
          { id: 1, name: '计算机网络' },
          { id: 2, name: 'Java后端' },
        ],
      })
    }

    if (path === '/api/categories/tree' && method === 'GET') {
      return json(route, {
        data: [
          {
            id: 1,
            name: '计算机网络',
            question_count: 6,
            children: [
              {
                id: 2,
                name: 'TCP',
                question_count: 3,
                children: [],
              },
            ],
          },
        ],
      })
    }

    if (path === '/api/knowledge' && method === 'GET') {
      return json(route, {
        data: [
          {
            id: 1,
            title: 'TCP 三次握手',
            content: '## 三次握手\n用于建立连接。',
            tags: 'TCP,网络',
            category_id: 1,
            category: { id: 1, name: '计算机网络' },
          },
        ],
        total: 1,
      })
    }

    if (path === '/api/questions/101' && method === 'GET') {
      return json(route, {
        data: {
          id: 101,
          title: 'HashMap 的底层原理是什么？',
          answer: '数组 + 链表 + 红黑树',
          mastery_level: 1,
        },
      })
    }

    if (path === '/api/questions/102' && method === 'GET') {
      return json(route, {
        data: {
          id: 102,
          title: 'TCP 三次握手过程',
          answer: 'SYN -> SYN/ACK -> ACK',
          mastery_level: 1,
        },
      })
    }

    if (path === '/api/wrong-questions' && method === 'GET') {
      return json(route, {
        data: [
          {
            id: 301,
            question_id: 101,
            added_at: '2026-02-20T10:00:00Z',
            last_score: 42,
            last_user_answer: '我把红黑树触发条件说错了',
            last_ai_feedback: '你遗漏了阈值与树化/退化条件。',
            question: {
              id: 101,
              title: 'HashMap 的底层原理是什么？',
              category: { id: 2, name: 'Java后端' },
            },
          },
        ],
        total: 1,
      })
    }

    if (path === '/api/wrong-questions/stats' && method === 'GET') {
      return json(route, {
        total: 1,
        avg_score: 42,
        weakest_category: 'Java后端',
        weakest_count: 1,
      })
    }

    if (/^\/api\/wrong-questions\/by-question\/\d+$/.test(path) && method === 'GET') {
      return json(route, {
        data: {
          id: 301,
          question_id: 101,
          last_user_answer: '我把红黑树触发条件说错了',
          last_ai_feedback: '你遗漏了阈值与树化/退化条件。',
          last_score: 42,
        },
      })
    }

    return route.fulfill({
      status: 404,
      contentType: 'application/json',
      body: JSON.stringify({ error: `Unexpected mock API request: ${method} ${path}` }),
    })
  })
}
