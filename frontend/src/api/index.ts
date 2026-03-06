import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  timeout: 60000,
})
const clientApiKey = String(import.meta.env.VITE_API_KEY ?? '').trim()

function withAuthHeaders(headers: Record<string, string>): Record<string, string> {
  if (!clientApiKey) return headers
  return {
    ...headers,
    'X-API-Key': clientApiKey,
  }
}

api.interceptors.request.use((config) => {
  if (clientApiKey) {
    config.headers = config.headers ?? {}
    config.headers['X-API-Key'] = clientApiKey
  }
  return config
})

// Categories
export const getCategories = () => api.get('/categories')
export const getCategoryTree = () => api.get('/categories/tree')
export const createCategory = (data: any) => api.post('/categories', data)
export const updateCategory = (id: number, data: any) => api.put(`/categories/${id}`, data)
export const deleteCategory = (id: number) => api.delete(`/categories/${id}`)

// Questions
export const getQuestions = (params?: any) => api.get('/questions', { params })
export const getQuestion = (id: number) => api.get(`/questions/${id}`)
export const createQuestion = (data: any) => api.post('/questions', data)
export const updateQuestion = (id: number, data: any) => api.put(`/questions/${id}`, data)
export const deleteQuestion = (id: number) => api.delete(`/questions/${id}`)
export const importQuestions = (data: any) => api.post('/questions/import', data)
export const getReviewQuestions = () => api.get('/questions/review')
export const getSmartOrderQuestions = (params?: any) => api.get('/questions/smart-order', { params })

// Learning
export const createLearningRecord = (data: any, idempotencyKey?: string) => api.post('/learning/record', data, {
  headers: idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : undefined,
})
export const getLearningRecords = (params?: any) => api.get('/learning/records', { params })
export const getStats = () => api.get('/learning/stats')
export const getWeeklyReport = () => api.get('/learning/report/weekly')
export const getMonthlyReport = () => api.get('/learning/report/monthly')

// Knowledge
export const getArticles = (params?: any) => api.get('/knowledge', { params })
export const getArticle = (id: number) => api.get(`/knowledge/${id}`)
export const createArticle = (data: any) => api.post('/knowledge', data)
export const updateArticle = (id: number, data: any) => api.put(`/knowledge/${id}`, data)
export const deleteArticle = (id: number) => api.delete(`/knowledge/${id}`)
export const importArticles = (data: any) => api.post('/knowledge/import', data)

// AI
export const aiChat = (data: any) => api.post('/ai/chat', data)
export const aiGrade = (data: any) => api.post('/ai/grade', data)
export const extractHints = (answer: string, question?: string, mode?: string) =>
  api.post('/ai/extract-hints', { answer, question, mode: mode || 'hints' })

export async function aiChatStream(
  data: any,
  onChunk: (content: string) => void,
  onSessionId: (id: number) => void,
  onDone: () => void,
  onError: (err: string) => void,
) {
  const resp = await fetch('/api/ai/chat/stream', {
    method: 'POST',
    headers: withAuthHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify(data),
  })
  if (!resp.ok || !resp.body) {
    onError('请求失败')
    return
  }
  const reader = resp.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''

  while (true) {
    const { done, value } = await reader.read()
    if (done) break
    buffer += decoder.decode(value, { stream: true })
    const lines = buffer.split('\n')
    buffer = lines.pop() ?? ''
    for (const line of lines) {
      if (!line.startsWith('data: ')) continue
      const payload = line.slice(6).trim()
      if (payload === '[DONE]') { onDone(); return }
      try {
        const parsed = JSON.parse(payload)
        if (parsed.session_id) onSessionId(parsed.session_id)
        if (parsed.content) onChunk(parsed.content.replace(/\\n/g, '\n'))
        if (parsed.error) onError(parsed.error)
      } catch { /* skip malformed */ }
    }
  }
  onDone()
}
export const getChatSessions = () => api.get('/ai/sessions')
export const getChatMessages = (id: number) => api.get(`/ai/sessions/${id}/messages`)
export const deleteChatSession = (id: number) => api.delete(`/ai/sessions/${id}`)

// Settings
export const getSettings = () => api.get('/settings')
export const updateSettings = (data: any) => api.put('/settings', data)
export const clearAllData = () => api.post('/settings/clear')

// Profile
export const getProfile = () => api.get('/profile')
export const updateProfile = (data: any) => api.put('/profile', data)

// Achievements
export const getAchievements = () => api.get('/achievements')
export const unlockAchievement = (id: number) => api.post(`/achievements/${id}/unlock`)

// Daily Challenges
export const getTodayChallenges = () => api.get('/challenges/today')
export const updateChallengeProgress = (id: number, data: any) => api.put(`/challenges/${id}`, data)

// Feynman
export const feynmanTeach = (data: any) => api.post('/ai/feynman/teach', data)
export const feynmanDiagnose = (data: any) => api.post('/ai/feynman/diagnose', data)

// AI Generate Questions
export const generateQuestions = (data: any) => api.post('/ai/generate-questions', data)
export const generateMnemonic = (data: any) => api.post('/ai/mnemonic', data)

// Wrong Questions
export const getWrongQuestions = (params?: any) => api.get('/wrong-questions', { params })
export const getWrongQuestionStats = () => api.get('/wrong-questions/stats')
export const deleteWrongQuestion = (id: number) => api.delete(`/wrong-questions/${id}`)
export const retryWrongQuestion = (id: number) => api.post(`/wrong-questions/${id}/retry`)
export const getWrongQuestionByQuestionId = (questionId: number) => api.get(`/wrong-questions/by-question/${questionId}`)
export const getTrainingBatch = (params?: any) => api.get('/wrong-questions/training-batch', { params })

// Recommendations
export const getRecommendations = () => api.get('/recommendations')
export const getStudyPlan = () => api.get('/study-plan')
export const getQuickQuiz = () => api.get('/quick-quiz')
export const getSmartDailyGoal = () => api.get('/smart-goal')

// Pomodoro
export const startPomodoroRecord = (data: any) => api.post('/pomodoro/start', data)
export const completePomodoroRecord = (id: number) => api.put(`/pomodoro/${id}/complete`)
export const getPomodoroStats = () => api.get('/pomodoro/stats')

// LLM Configs
export const getLLMConfigs = () => api.get('/llm/configs')
export const createLLMConfig = (data: any) => api.post('/llm/configs', data)
export const updateLLMConfig = (id: number, data: any) => api.put(`/llm/configs/${id}`, data)
export const deleteLLMConfig = (id: number) => api.delete(`/llm/configs/${id}`)
export const testLLMConfig = (data: any) => api.post('/llm/test', data)

// Learning Path
export const getLearningPath = () => api.get('/learning-path')
export const createLearningPathNode = (data: any) => api.post('/learning-path/nodes', data)
export const updateLearningPathNode = (id: number, data: any) => api.put(`/learning-path/nodes/${id}`, data)
export const deleteLearningPathNode = (id: number) => api.delete(`/learning-path/nodes/${id}`)
export const createLearningPathEdge = (data: any) => api.post('/learning-path/edges', data)
export const deleteLearningPathEdge = (id: number) => api.delete(`/learning-path/edges/${id}`)
export const generateLearningPath = () => api.post('/learning-path/generate')

// Knowledge Gaps
export const getKnowledgeGaps = (params?: any) => api.get('/knowledge-gaps', { params })
export const getKnowledgeGapStats = () => api.get('/knowledge-gaps/stats')
export const addKnowledgeGaps = (data: any) => api.post('/knowledge-gaps', data)
export const resolveKnowledgeGap = (id: number) => api.put(`/knowledge-gaps/${id}/resolve`)

// Sprint
export const getActiveSprint = () => api.get('/sprint')
export const createSprint = (data: any) => api.post('/sprint', data)
export const getSprintReport = () => api.get('/sprint/report')
export const deleteSprint = (id: number) => api.delete(`/sprint/${id}`)

// Learning Sessions
export const startLearningSession = (data: any) => api.post('/sessions', data)
export const endLearningSession = (id: number, data: any) => api.put(`/sessions/${id}/end`, data)
export const addSessionItem = (id: number, data: any) => api.post(`/sessions/${id}/items`, data)
export const getSessionTimeline = (id: number) => api.get(`/sessions/${id}/timeline`)
export const getRecentSessions = () => api.get('/sessions/recent')

// Wrong Question Patterns
export const analyzeWrongPatterns = () => api.get('/wrong-questions/patterns')

export default api
