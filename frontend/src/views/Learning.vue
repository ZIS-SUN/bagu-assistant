<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, nextTick, watch } from 'vue'
import { useRouter, useRoute, onBeforeRouteLeave } from 'vue-router'
import { ElMessage } from 'element-plus'
import { getQuestions, getQuestion, getCategories, getReviewQuestions, getSmartOrderQuestions, createLearningRecord, aiGrade, aiChat, aiChatStream, extractHints, feynmanTeach, feynmanDiagnose, startPomodoroRecord, completePomodoroRecord, getWrongQuestionByQuestionId, startLearningSession, endLearningSession, addSessionItem, addKnowledgeGaps, generateMnemonic } from '@/api'
import { playCorrect, playWrong, playLevelUp } from '@/utils/feedback'
import { startVoiceRecording, stopAndTranscribe, speakText, cancelRecording, isRecordingActive, stopSpeaking, isSpeaking } from '@/utils/voice'
import { useProfileStore } from '@/stores/profile'
import { useAchievementStore } from '@/stores/achievement'
import { useAppStore } from '@/stores/app'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import ExpFloating from '@/components/ExpFloating.vue'
import AchievementNotify from '@/components/AchievementNotify.vue'

const router = useRouter()
const route = useRoute()

function renderMd(content: string): string {
  return DOMPurify.sanitize(marked(content) as string)
}
const profileStore = useProfileStore()
const achievementStore = useAchievementStore()
const appStore = useAppStore()

type Mode = 'flashcard' | 'writing' | 'oral' | 'interview' | 'feynman'
const mode = ref<Mode>('flashcard')

const modeOptions = [
  { value: 'flashcard' as Mode, label: '闪卡', emoji: '🃏', desc: '快速翻卡复习' },
  { value: 'writing' as Mode, label: '默写', emoji: '✍️', desc: 'AI 智能批改' },
  { value: 'oral' as Mode, label: '口述', emoji: '🎙️', desc: '语音识别练习' },
  { value: 'interview' as Mode, label: '模拟面试', emoji: '👔', desc: 'AI 面试官对练' },
  { value: 'feynman' as Mode, label: '费曼学习', emoji: '🧠', desc: '教学式深度掌握' },
]
const questions = ref<any[]>([])
const categories = ref<any[]>([])
const currentIndex = ref(0)
const flipped = ref(false)
const feedbackClass = ref('')
const loading = ref(false)
const sessionStarted = ref(false)
const sessionLifecycleToken = ref(0)
const sessionFinalized = ref(false)
const sessionFinalizePromise = ref<Promise<void> | null>(null)

// EXP animation
const expAmount = ref(0)
const showExp = ref(false)

// Session stats
const sessionCorrect = ref(0)
const sessionTotal = ref(0)
const sessionStartTime = ref(0)
const sessionExpGained = ref(0)

// Completion report
const showReport = ref(false)

// Writing mode
const userAnswer = ref('')
const grading = ref(false)
const gradeResult = ref<any>(null)
const gradeDetailExpanded = ref(false)
const masterySubmitting = ref(false)
const draftSaved = ref(false)

function draftKey(questionId: number) {
  return `draft_q_${questionId}`
}

function saveDraft() {
  if (!currentQuestion.value || mode.value !== 'writing' || gradeResult.value) return
  const key = draftKey(currentQuestion.value.id)
  const text = userAnswer.value
  if (text.trim()) {
    localStorage.setItem(key, text)
    draftSaved.value = true
    setTimeout(() => { draftSaved.value = false }, 1500)
  } else {
    localStorage.removeItem(key)
  }
}

function loadDraft(questionId: number) {
  const saved = localStorage.getItem(draftKey(questionId))
  if (saved) {
    userAnswer.value = saved
  }
}

function clearDraft(questionId: number) {
  localStorage.removeItem(draftKey(questionId))
}

let draftTimer: ReturnType<typeof setInterval> | null = null

function startDraftAutosave() {
  stopDraftAutosave()
  draftTimer = setInterval(saveDraft, 2000)
}

function stopDraftAutosave() {
  if (draftTimer) {
    clearInterval(draftTimer)
    draftTimer = null
  }
}

// Oral mode
const isRecording = ref(false)
const transcript = ref('')
const recognition = ref<any>(null)

// Interview mode
const interviewDirection = ref('Java后端')
const interviewDifficulty = ref<'junior' | 'mid' | 'senior'>('mid')
const interviewMessages = ref<{ role: string; content: string }[]>([])
const interviewInput = ref('')
const interviewSending = ref(false)
const interviewSessionId = ref(0)
const interviewFinished = ref(false)
const interviewChatContainer = ref<HTMLElement | null>(null)

const interviewDirections = ['Java后端', '前端开发', '计算机网络', 'MySQL数据库', '操作系统', 'Redis', '分布式系统', '算法与数据结构']
const interviewDifficultyOptions = [
  { value: 'junior' as const, label: '初级', desc: '基础概念，追问较少' },
  { value: 'mid' as const, label: '中级', desc: '原理分析，适度追问' },
  { value: 'senior' as const, label: '高级', desc: '深入底层，高压追问' },
]

// Feynman mode
// Feynman voice mode
const feynmanVoiceMode = ref(false)
const feynmanRecording = ref(false)
const feynmanSpeaking = ref(false)

// Interview voice mode
const interviewVoiceMode = ref(false)
const interviewRecording = ref(false)
const interviewSpeaking = ref(false)

const feynmanPhase = ref<'learn' | 'teach' | 'diagnose' | 'gaps' | 'reteach'>('learn')
const feynmanMessages = ref<{ role: string; content: string }[]>([])
const feynmanInput = ref('')
const feynmanSending = ref(false)
const feynmanSessionId = ref(0)
const feynmanDiagnosisResult = ref<any>(null)
const feynmanChatContainer = ref<HTMLElement | null>(null)
const feynmanAttempt = ref(1)

// Pomodoro
const pomodoroMinutes = ref(0)
const pomodoroSecondsLeft = ref(0)
const pomodoroActive = ref(false)
const pomodoroTimer = ref<ReturnType<typeof setInterval> | null>(null)
const pomodoroCompleted = ref(0)
const pomodoroRecordId = ref<number | null>(null)
const showRestReminder = ref(false)

// Filters
const selectedCategory = ref<number | ''>('')
type StudyMode = 'all' | 'review' | 'unlearned'
const studyMode = ref<StudyMode>('all')
const retryQuestionId = ref<number | null>(null)
const planQuestionIds = ref<number[]>([])
const retryHistory = ref<{ lastAnswer: string; lastFeedback: string; lastScore: number } | null>(null)
const showRetryHistory = ref(true)
type QuestionOrder = 'default' | 'random' | 'smart'
const questionOrder = ref<QuestionOrder>('random')

function shuffleArray<T>(arr: T[]): T[] {
  for (let i = arr.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1))
    const tmp = arr[i]!
    arr[i] = arr[j]!
    arr[j] = tmp
  }
  return arr
}

const currentQuestion = computed(() => questions.value[currentIndex.value] ?? null)
const progress = computed(() => questions.value.length > 0 ? Math.round(((currentIndex.value + 1) / questions.value.length) * 100) : 0)

const masteryLabels: Record<number, string> = { 0: '未学', 1: '生疏', 2: '熟悉', 3: '掌握' }

// Session tracking
const learningSessionId = ref<number | null>(null)
const sessionTimeline = ref<any[]>([])
const questionStartTime = ref(0)

// Writing mode progressive hints
const hintsList = ref<string[]>([])
const hintsRevealed = ref(0)
const hintsLoading = ref(false)
const hintsUsedForCurrentQuestion = ref(0)
const hintMode = ref<'hints' | 'socratic'>('socratic')

const mnemonicText = ref('')
const mnemonicLoading = ref(false)

async function loadMnemonic() {
  if (!currentQuestion.value || mnemonicLoading.value) return
  mnemonicLoading.value = true
  try {
    const { data } = await generateMnemonic({
      question_id: currentQuestion.value.id,
      answer: currentQuestion.value.answer
    })
    mnemonicText.value = data.mnemonic
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '生成记忆口诀失败')
  } finally {
    mnemonicLoading.value = false
  }
}

async function loadHints() {
  if (!currentQuestion.value?.answer) return
  if (hintsList.value.length > 0) {
    revealNextHint()
    return
  }
  hintsLoading.value = true
  try {
    const { data } = await extractHints(
      currentQuestion.value.answer,
      currentQuestion.value.title,
      hintMode.value,
    )
    hintsList.value = data.hints || []
    hintsRevealed.value = 1
    hintsUsedForCurrentQuestion.value = 1
  } catch {
    ElMessage.warning('提示加载失败，请稍后再试')
  } finally {
    hintsLoading.value = false
  }
}

function revealNextHint() {
  if (hintsRevealed.value < hintsList.value.length) {
    hintsRevealed.value++
    hintsUsedForCurrentQuestion.value++
  }
}

function resetHints() {
  hintsList.value = []
  hintsRevealed.value = 0
  hintsUsedForCurrentQuestion.value = 0
}

function getMasteryCap(): number {
  if (hintsUsedForCurrentQuestion.value === 0) return 3
  if (hintsUsedForCurrentQuestion.value === 1) return 2
  return 1 // 2+ hints -> max mastery is 1 (生疏)
}

// Session report computed
const sessionDuration = computed(() => {
  if (!sessionStartTime.value) return '0分0秒'
  const seconds = Math.round((Date.now() - sessionStartTime.value) / 1000)
  const min = Math.floor(seconds / 60)
  const sec = seconds % 60
  return `${min}分${sec}秒`
})
const sessionRate = computed(() => {
  if (sessionTotal.value === 0) return 0
  return Math.round((sessionCorrect.value / sessionTotal.value) * 100)
})

async function loadCategories() {
  const { data } = await getCategories()
  categories.value = data.data
}

function parsePositiveIntQuery(value: unknown): number | null {
  if (typeof value !== 'string') return null
  const n = Number(value)
  if (!Number.isInteger(n) || n <= 0) return null
  return n
}

function applyRouteFilters() {
  studyMode.value = 'all'
  const qMode = route.query.mode
  if (typeof qMode === 'string' && ['all', 'review', 'unlearned'].includes(qMode)) {
    studyMode.value = qMode as StudyMode
  }

  const qLearnMode = route.query.learn_mode
  if (typeof qLearnMode === 'string' && ['flashcard', 'writing', 'oral', 'interview', 'feynman'].includes(qLearnMode)) {
    mode.value = qLearnMode as Mode
  }

  const qInterviewDirection = route.query.interview_direction ?? route.query.direction
  if (typeof qInterviewDirection === 'string' && qInterviewDirection.trim()) {
    interviewDirection.value = qInterviewDirection.trim()
  }

  const qInterviewDifficulty = route.query.interview_difficulty
  if (typeof qInterviewDifficulty === 'string' && ['junior', 'mid', 'senior'].includes(qInterviewDifficulty)) {
    interviewDifficulty.value = qInterviewDifficulty as 'junior' | 'mid' | 'senior'
  }

  const categoryFromQuery = parsePositiveIntQuery(route.query.category_id)
  selectedCategory.value = categoryFromQuery ?? ''

  retryQuestionId.value = parsePositiveIntQuery(route.query.retry_question_id)

  const planIdsStr = route.query.plan_ids
  if (typeof planIdsStr === 'string' && planIdsStr) {
    planQuestionIds.value = planIdsStr.split(',').map(Number).filter(n => n > 0)
  } else {
    planQuestionIds.value = []
  }
}

async function startSession() {
  sessionLifecycleToken.value++
  resetFinalizeState()
  learningSessionId.value = null
  masterySubmitting.value = false
  if (mode.value === 'interview') {
    startInterview()
    return
  }
  if (mode.value === 'feynman') {
    // Feynman still needs questions loaded
  }

  loading.value = true
  retryHistory.value = null
  showRetryHistory.value = true
  try {
    if (planQuestionIds.value.length > 0) {
      const loaded = await Promise.all(planQuestionIds.value.map(async (qid) => {
        try {
          const { data } = await getQuestion(qid)
          return data?.data ?? null
        } catch {
          return null
        }
      }))
      questions.value = loaded.filter(Boolean)
    } else if (retryQuestionId.value) {
      const { data } = await getQuestion(retryQuestionId.value)
      questions.value = data?.data ? [data.data] : []
      try {
        const wqRes = await getWrongQuestionByQuestionId(retryQuestionId.value)
        const wq = wqRes.data?.data
        if (wq) {
          retryHistory.value = {
            lastAnswer: wq.last_user_answer || '',
            lastFeedback: wq.last_ai_feedback || '',
            lastScore: wq.last_score ?? 0,
          }
        }
      } catch { /* no history available */ }
    } else {
      let res
      if (questionOrder.value === 'smart') {
        const params: any = {}
        if (selectedCategory.value) params.category_id = selectedCategory.value
        res = await getSmartOrderQuestions(params)
        questions.value = res.data.data
      } else if (studyMode.value === 'review') {
        res = await getReviewQuestions()
        questions.value = res.data.data
      } else {
        const params: any = { page_size: 50 }
        if (selectedCategory.value) params.category_id = selectedCategory.value
        if (studyMode.value === 'unlearned') params.mastery_level = 0
        res = await getQuestions(params)
        questions.value = res.data.data
      }
    }

    if (questions.value.length === 0) {
      ElMessage.info(retryQuestionId.value ? '该错题不存在或已被删除' : '没有符合条件的题目')
      return
    }

    if (questionOrder.value === 'random' && questions.value.length > 1) {
      shuffleArray(questions.value)
    }

    currentIndex.value = 0
    flipped.value = false
    userAnswer.value = ''
    gradeResult.value = null
    mnemonicText.value = ''
    sessionStarted.value = true
    sessionStartTime.value = Date.now()
    sessionCorrect.value = 0
    sessionTotal.value = 0
    sessionExpGained.value = 0
    sessionTimeline.value = []
    questionStartTime.value = Date.now()

    // Load draft for writing mode
    if (mode.value === 'writing' && questions.value[0]?.id) {
      loadDraft(questions.value[0].id)
      startDraftAutosave()
    }

    // Start session tracking
    try {
      const { data } = await startLearningSession({ mode: mode.value })
      learningSessionId.value = data.data.id
    } catch { /* non-critical */ }

    if (mode.value === 'feynman') {
      startFeynmanLearn()
    }
    if (pomodoroMinutes.value > 0) {
      startPomodoro(pomodoroMinutes.value)
    }
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error ?? '加载题目失败')
  } finally {
    loading.value = false
  }
}

// Interview mode functions
async function startInterview() {
  sessionStarted.value = true
  sessionStartTime.value = Date.now()
  interviewMessages.value = []
  interviewSessionId.value = 0
  interviewFinished.value = false
  interviewInput.value = ''

  interviewSending.value = true
  const diffLabel = interviewDifficultyOptions.find(d => d.value === interviewDifficulty.value)?.label ?? '中级'

  const assistantMessage = { role: 'assistant', content: '' }
  interviewMessages.value.push(assistantMessage)

  try {
    await aiChatStream(
      {
        message: `请开始${interviewDirection.value}方向的${diffLabel}难度模拟面试，直接提出第一个问题。`,
        mode: 'interview',
        difficulty: interviewDifficulty.value,
      },
      (content: string) => {
        assistantMessage.content += content
        scrollInterviewToBottom()
      },
      (sessionId: number) => {
        interviewSessionId.value = sessionId
      },
      () => {
        if (interviewVoiceMode.value) speakInterviewReply(assistantMessage.content)
        interviewSending.value = false
        scrollInterviewToBottom()
      },
      (err: string) => {
        assistantMessage.content = `[错误] ${err}`
        ElMessage.error(err)
        interviewSending.value = false
        scrollInterviewToBottom()
      },
    )
  } catch (e: any) {
    ElMessage.error(e.message ?? 'AI 调用失败')
    interviewSending.value = false
    scrollInterviewToBottom()
  }
}

async function sendInterviewMessage() {
  const msg = interviewInput.value.trim()
  if (!msg || interviewSending.value) return

  interviewMessages.value.push({ role: 'user', content: msg })
  interviewInput.value = ''
  interviewSending.value = true
  scrollInterviewToBottom()

  const assistantMessage = { role: 'assistant', content: '' }
  interviewMessages.value.push(assistantMessage)

  try {
    await aiChatStream(
      {
        session_id: interviewSessionId.value,
        message: msg,
        mode: 'interview',
        difficulty: interviewDifficulty.value,
      },
      (content: string) => {
        assistantMessage.content += content
        scrollInterviewToBottom()
      },
      (sessionId: number) => {
        if (!interviewSessionId.value) interviewSessionId.value = sessionId
      },
      async () => {
        const fullReply = assistantMessage.content
        if (interviewVoiceMode.value) speakInterviewReply(fullReply)

        if (fullReply.includes('面试评估报告') || fullReply.includes('综合评级')) {
          interviewFinished.value = true
          const exp = 50
          expAmount.value = exp
          showExp.value = true
          sessionExpGained.value += exp
          await profileStore.gainExp(exp, 'interview')
          achievementStore.checkAndUnlock('interview_a')
        }
        interviewSending.value = false
        scrollInterviewToBottom()
      },
      (err: string) => {
        assistantMessage.content = `[错误] ${err}`
        ElMessage.error(err)
        interviewSending.value = false
        scrollInterviewToBottom()
      },
    )
  } catch (e: any) {
    ElMessage.error(e.message ?? 'AI 调用失败')
    interviewSending.value = false
    scrollInterviewToBottom()
  }
}

async function endInterview() {
  interviewInput.value = '结束面试'
  await sendInterviewMessage()
}

function scrollInterviewToBottom() {
  nextTick(() => {
    if (interviewChatContainer.value) {
      interviewChatContainer.value.scrollTop = interviewChatContainer.value.scrollHeight
    }
  })
}

// Interview voice functions
function toggleInterviewVoice() {
  interviewVoiceMode.value = !interviewVoiceMode.value
}

async function startInterviewRecording() {
  interviewRecording.value = true
  try {
    await startVoiceRecording()
  } catch {
    interviewRecording.value = false
    ElMessage.error('无法开始录音，请检查麦克风权限')
  }
}

async function stopInterviewRecording() {
  interviewRecording.value = false
  const tokenAtStart = sessionLifecycleToken.value
  try {
    const text = await stopAndTranscribe()
    if (tokenAtStart !== sessionLifecycleToken.value || !sessionStarted.value) return
    if (text && text.trim()) {
      interviewInput.value = text
      await sendInterviewMessage()
    }
  } catch (e) {
    ElMessage.error('语音识别失败')
  }
}

async function speakInterviewReply(text: string) {
  interviewSpeaking.value = true
  try {
    await speakText(text)
  } catch {
    // ignore TTS errors
  } finally {
    interviewSpeaking.value = false
  }
}

function flipCard() {
  flipped.value = !flipped.value
}

function buildLearningRecordIdempotencyKey(questionId: number, masteryLevel: number): string {
  const sessionPart = learningSessionId.value ?? 'nosession'
  const answerLen = mode.value === 'writing'
    ? userAnswer.value.trim().length
    : mode.value === 'oral'
      ? transcript.value.trim().length
      : 0
  const scorePart = gradeResult.value?.score ?? 0
  const turnPart = sessionTotal.value + 1
  return `${sessionPart}:${mode.value}:${questionId}:${currentIndex.value}:${turnPart}:${masteryLevel}:${scorePart}:${answerLen}`
}

async function rateMastery(level: number) {
  if (!currentQuestion.value || masterySubmitting.value) return
  masterySubmitting.value = true
  let advanced = false

  try {
    // Cap mastery based on hints used in writing mode
    if (mode.value === 'writing' && hintsUsedForCurrentQuestion.value > 0) {
      level = Math.min(level, getMasteryCap())
    }

    const oldLevel = currentQuestion.value.mastery_level
    try {
      const idempotencyKey = buildLearningRecordIdempotencyKey(currentQuestion.value.id, level)
      await createLearningRecord({
        question_id: currentQuestion.value.id,
        mode: mode.value,
        user_answer: mode.value === 'writing' ? userAnswer.value : (mode.value === 'oral' ? transcript.value : ''),
        ai_score: gradeResult.value?.score ?? 0,
        ai_feedback: gradeResult.value?.suggestions ?? gradeResult.value?.coverage ?? gradeResult.value?.feedback ?? '',
        mastery_level: level,
      }, idempotencyKey)
    } catch (e: any) {
      ElMessage.error(e.response?.data?.error ?? '保存学习记录失败，请重试')
      return
    }

    sessionTotal.value++
    if (level >= 2) sessionCorrect.value++

    // Track session timeline item
    const timeSec = Math.round((Date.now() - questionStartTime.value) / 1000)
    const timelineItem = {
      question_id: currentQuestion.value.id,
      title: currentQuestion.value.title,
      user_answer: mode.value === 'writing' ? userAnswer.value : (mode.value === 'oral' ? transcript.value : ''),
      ai_score: gradeResult.value?.score ?? 0,
      mastery_level: level,
      time_sec: timeSec,
      exp_gained: 0,
    }
    sessionTimeline.value.push(timelineItem)

    // Track knowledge gaps from AI feedback
    if (gradeResult.value?.key_points_missed && level < 2) {
      try {
        const missed = gradeResult.value.key_points_missed
        const gapPoints = typeof missed === 'string' ? missed.split(/[,，;；\n]/).map((s: string) => s.trim()).filter(Boolean) : []
        if (gapPoints.length > 0) {
          addKnowledgeGaps({ question_id: currentQuestion.value.id, gap_points: gapPoints, source: 'ai_grade' }).catch(() => {})
        }
      } catch { /* non-critical */ }
    }

    if (level >= 2) {
      playCorrect()
      feedbackClass.value = 'feedback-correct'
    } else {
      playWrong()
      feedbackClass.value = 'feedback-wrong'
    }

    if (level > oldLevel) {
      playLevelUp()
      feedbackClass.value = 'feedback-levelup'
    }

    // Calculate and award EXP
    let exp = 0
    if (mode.value === 'flashcard') {
      exp = 5
    } else if (mode.value === 'writing') {
      const score = gradeResult.value?.score ?? 0
      if (score >= 80) exp = 15
      else if (score >= 60) exp = 10
      else exp = 5
    } else if (mode.value === 'oral') {
      exp = 12
    }

    if (exp > 0) {
      expAmount.value = exp
      showExp.value = true
      sessionExpGained.value += exp
      // Update timeline item exp
      if (sessionTimeline.value.length > 0) {
        sessionTimeline.value[sessionTimeline.value.length - 1].exp_gained = exp
      }
      const result = await profileStore.gainExp(exp, mode.value)
      if (result.leveledUp) {
        playLevelUp()
      }
    }

    // Track session item to backend
    if (learningSessionId.value) {
      addSessionItem(learningSessionId.value, timelineItem).catch(() => {})
    }

    // Check achievements
    if (sessionTotal.value === 1) {
      achievementStore.checkAndUnlock('first_question')
    }
    if (gradeResult.value?.score === 100) {
      achievementStore.checkAndUnlock('perfect_score')
    }
    // Streak achievements
    if (profileStore.streakDays >= 30) {
      achievementStore.checkAndUnlock('streak_30')
    }
    // Total questions milestones
    if (sessionTotal.value >= 20) {
      achievementStore.checkAndUnlock('speed_20')
    }
    // Check total learned (use profile total exp as proxy)
    if (profileStore.totalExp >= 500) {
      achievementStore.checkAndUnlock('total_100')
    }
    if (profileStore.totalExp >= 5000) {
      achievementStore.checkAndUnlock('total_1000')
    }

    advanced = true
    window.setTimeout(() => {
      feedbackClass.value = ''
      nextQuestion()
      masterySubmitting.value = false
    }, 800)
  } finally {
    if (!advanced) {
      masterySubmitting.value = false
    }
  }
}

function nextQuestion() {
  if (currentIndex.value < questions.value.length - 1) {
    // Clear draft for question just answered
    if (mode.value === 'writing' && currentQuestion.value?.id) {
      clearDraft(currentQuestion.value.id)
    }
    currentIndex.value++
    flipped.value = false
    userAnswer.value = ''
    gradeResult.value = null
    transcript.value = ''
    mnemonicText.value = ''
    resetHints()
    questionStartTime.value = Date.now()
    // Load draft for new question in writing mode
    if (mode.value === 'writing' && currentQuestion.value?.id) {
      loadDraft(currentQuestion.value.id)
    }
  } else {
    if (mode.value === 'writing' && currentQuestion.value?.id) {
      clearDraft(currentQuestion.value.id)
    }
    stopDraftAutosave()
    void finalizeSession('completed')
    showReport.value = true
  }
}

function closeReport() {
  showReport.value = false
  exitSession()
  sessionCorrect.value = 0
  sessionTotal.value = 0
  sessionExpGained.value = 0
}

function restartSession() {
  showReport.value = false
  startSession()
}

async function submitWriting() {
  if (!userAnswer.value.trim()) {
    ElMessage.warning('请先输入你的回答')
    return
  }
  grading.value = true
  try {
    const { data } = await aiGrade({
      question_id: currentQuestion.value.id,
      user_answer: userAnswer.value,
    })
    gradeDetailExpanded.value = false
    // Try to parse structured JSON from AI feedback
    try {
      // Strip markdown code fences if present
      const raw = (data.feedback ?? '').replace(/^```json\s*/i, '').replace(/```\s*$/, '').trim()
      const parsed = JSON.parse(raw)
      gradeResult.value = {
        ...data,
        feedback: null, // clear raw JSON so it doesn't display
        score: parsed.score ?? 0,
        coverage: parsed.coverage ?? '',
        suggestions: parsed.suggestions ?? '',
        key_points_missed: parsed.key_points_missed ?? '',
      }
    } catch {
      // AI returned non-JSON feedback; extract score with regex fallback
      const scoreMatch = data.feedback?.match(/"score"\s*:\s*(\d+)/)
      gradeResult.value = {
        ...data,
        feedback: null,
        score: scoreMatch ? parseInt(scoreMatch[1], 10) : 0,
        suggestions: data.feedback ?? '',
      }
    }
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error ?? 'AI 评分失败')
  } finally {
    grading.value = false
  }
}

function startRecording() {
  transcript.value = ''
  isRecording.value = true
  startVoiceRecording().catch(() => {
    isRecording.value = false
    ElMessage.error('无法开始录音，请检查麦克风权限')
  })
}

async function stopRecording() {
  isRecording.value = false
  try {
    const text = await stopAndTranscribe()
    if (text && text.trim()) {
      transcript.value = text
      userAnswer.value = text
    }
  } catch {
    ElMessage.error('语音识别失败，请检查语音配置')
  }
}

// ── Feynman mode functions ──
async function toggleFeynmanVoice() {
  feynmanVoiceMode.value = !feynmanVoiceMode.value
}

async function startFeynmanRecording() {
  feynmanRecording.value = true
  try {
    await startVoiceRecording()
  } catch {
    feynmanRecording.value = false
    ElMessage.error('无法开始录音，请检查麦克风权限')
  }
}

async function stopFeynmanRecording() {
  feynmanRecording.value = false
  const tokenAtStart = sessionLifecycleToken.value
  try {
    const text = await stopAndTranscribe()
    if (tokenAtStart !== sessionLifecycleToken.value || !sessionStarted.value) return
    if (text && text.trim()) {
      feynmanInput.value = text
      await sendFeynmanMessage()
    }
  } catch (e) {
    ElMessage.error('语音识别失败')
  }
}

async function speakFeynmanReply(text: string) {
  feynmanSpeaking.value = true
  try {
    await speakText(text)
  } catch {
    // ignore TTS errors
  } finally {
    feynmanSpeaking.value = false
  }
}

function startFeynmanLearn() {
  feynmanPhase.value = 'learn'
  feynmanMessages.value = []
  feynmanSessionId.value = 0
  feynmanDiagnosisResult.value = null
  feynmanInput.value = ''
  feynmanAttempt.value = 1
}

function beginFeynmanTeach() {
  feynmanPhase.value = 'teach'
  feynmanMessages.value = []
  feynmanSessionId.value = 0
  feynmanInput.value = ''
}

async function sendFeynmanMessage() {
  const msg = feynmanInput.value.trim()
  if (!msg || feynmanSending.value || !currentQuestion.value) return

  feynmanMessages.value.push({ role: 'user', content: msg })
  feynmanInput.value = ''
  feynmanSending.value = true
  scrollFeynmanToBottom()

  try {
    const { data } = await feynmanTeach({
      session_id: feynmanSessionId.value || undefined,
      question_id: currentQuestion.value.id,
      message: msg,
    })
    feynmanMessages.value.push({ role: 'assistant', content: data.reply })
    if (!feynmanSessionId.value) feynmanSessionId.value = data.session_id
    // Auto-speak AI reply in voice mode
    if (feynmanVoiceMode.value) {
      speakFeynmanReply(data.reply)
    }
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error ?? 'AI 调用失败')
  } finally {
    feynmanSending.value = false
    scrollFeynmanToBottom()
  }
}

async function requestFeynmanDiagnosis() {
  if (!feynmanSessionId.value || !currentQuestion.value) return
  feynmanSending.value = true
  feynmanPhase.value = 'diagnose'
  try {
    const { data } = await feynmanDiagnose({
      session_id: feynmanSessionId.value,
      question_id: currentQuestion.value.id,
    })
    try {
      feynmanDiagnosisResult.value = JSON.parse(data.diagnosis)
    } catch {
      feynmanDiagnosisResult.value = { raw: data.diagnosis }
    }

    const score = feynmanDiagnosisResult.value?.feynman_score ?? 0
    if (score >= 90) {
      playCorrect()
      playLevelUp()
      const exp = 20
      expAmount.value = exp
      showExp.value = true
      sessionExpGained.value += exp
      await profileStore.gainExp(exp, 'feynman')
    }
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error ?? '诊断失败')
  } finally {
    feynmanSending.value = false
  }
}

function showFeynmanGaps() {
  feynmanPhase.value = 'gaps'
}

function feynmanReteach() {
  feynmanAttempt.value++
  beginFeynmanTeach()
  feynmanPhase.value = 'teach'
}

function feynmanDone() {
  if (currentQuestion.value) {
    const score = feynmanDiagnosisResult.value?.feynman_score ?? 0
    const mastery = score >= 90 ? 3 : score >= 70 ? 2 : 1
    rateMastery(mastery)
  }
}

function scrollFeynmanToBottom() {
  nextTick(() => {
    if (feynmanChatContainer.value) {
      feynmanChatContainer.value.scrollTop = feynmanChatContainer.value.scrollHeight
    }
  })
}

// ── Pomodoro functions ──
async function startPomodoro(minutes: number) {
  pomodoroMinutes.value = minutes
  pomodoroSecondsLeft.value = minutes * 60
  pomodoroActive.value = true

  try {
    const { data } = await startPomodoroRecord({ duration_minutes: minutes })
    pomodoroRecordId.value = data.data.id
  } catch { /* ignore */ }

  pomodoroTimer.value = setInterval(() => {
    if (pomodoroSecondsLeft.value <= 0) {
      stopPomodoro(true)
      return
    }
    pomodoroSecondsLeft.value--
  }, 1000)
}

async function stopPomodoro(completed: boolean) {
  if (pomodoroTimer.value) clearInterval(pomodoroTimer.value)
  pomodoroTimer.value = null
  pomodoroActive.value = false
  if (completed) {
    pomodoroCompleted.value++
    playLevelUp()
    if (pomodoroRecordId.value) {
      try { await completePomodoroRecord(pomodoroRecordId.value) } catch { /* ignore */ }
    }
    showRestReminder.value = true
  }
  pomodoroRecordId.value = null
}

function exitSession(reasonOrEvent: SessionFinalizeReason | Event = 'back') {
  const reason: SessionFinalizeReason = typeof reasonOrEvent === 'string' ? reasonOrEvent : 'back'
  void finalizeSession(reason)
  cleanupSessionState()
}

const pomodoroDisplay = computed(() => {
  const m = Math.floor(pomodoroSecondsLeft.value / 60)
  const s = pomodoroSecondsLeft.value % 60
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
})

const pomodoroColor = computed(() => {
  if (pomodoroSecondsLeft.value <= 60) return 'var(--color-danger)'
  if (pomodoroSecondsLeft.value <= 300) return 'var(--color-warning)'
  return 'var(--color-accent)'
})

const pomodoroProgress = computed(() => {
  if (pomodoroMinutes.value <= 0) return 0
  return Math.round(((pomodoroMinutes.value * 60 - pomodoroSecondsLeft.value) / (pomodoroMinutes.value * 60)) * 100)
})

type SessionFinalizeReason = 'completed' | 'back' | 'escape' | 'route-change' | 'unmount'

function resetFinalizeState() {
  sessionFinalized.value = false
  sessionFinalizePromise.value = null
}

async function finalizeSession(reason: SessionFinalizeReason) {
  void reason
  if (sessionFinalized.value) return
  if (sessionFinalizePromise.value) {
    await sessionFinalizePromise.value
    return
  }
  if (!sessionStarted.value && !showReport.value) return

  const sessionId = learningSessionId.value
  const durationSec = sessionStartTime.value
    ? Math.max(0, Math.round((Date.now() - sessionStartTime.value) / 1000))
    : 0
  const payload = {
    total_questions: sessionTotal.value,
    correct_count: sessionCorrect.value,
    total_exp: sessionExpGained.value,
    duration_sec: durationSec,
  }

  const task = (async () => {
    if (sessionId) {
      try {
        await endLearningSession(sessionId, payload)
      } catch {
        // Keep user flow resilient; session end submission is best-effort.
      }
    }
    sessionFinalized.value = true
  })()
  sessionFinalizePromise.value = task

  try {
    await task
  } finally {
    if (sessionFinalizePromise.value === task) {
      sessionFinalizePromise.value = null
    }
  }
}

function cleanupSessionState() {
  sessionLifecycleToken.value++
  sessionStarted.value = false
  learningSessionId.value = null
  masterySubmitting.value = false
  stopDraftAutosave()

  if (pomodoroActive.value) {
    void stopPomodoro(false)
  } else if (pomodoroTimer.value) {
    clearInterval(pomodoroTimer.value)
    pomodoroTimer.value = null
  }

  if (isRecordingActive() || isRecording.value || interviewRecording.value || feynmanRecording.value) {
    cancelRecording()
  }
  isRecording.value = false
  interviewRecording.value = false
  feynmanRecording.value = false

  if (isSpeaking() || interviewSpeaking.value || feynmanSpeaking.value) {
    stopSpeaking()
  }
  interviewSpeaking.value = false
  feynmanSpeaking.value = false
}

// Keyboard shortcuts
function handleKeydown(e: KeyboardEvent) {
  if (!sessionStarted.value) return

  const isInTextInput = (e.target as HTMLElement)?.tagName === 'INPUT' || (e.target as HTMLElement)?.tagName === 'TEXTAREA'

  // Writing mode: Ctrl+Enter submits answer
  if (mode.value === 'writing') {
    if (e.key === 'Enter' && (e.ctrlKey || e.metaKey)) {
      e.preventDefault()
      if (!gradeResult.value && userAnswer.value.trim() && !grading.value) {
        submitWriting()
      }
    }
    if (e.key === 'Escape') {
      exitSession('escape')
    }
    return
  }

  if (mode.value !== 'flashcard') return
  // Don't capture if user is typing in an input
  if (isInTextInput) return

  switch (e.key) {
    case ' ':
    case 'Enter':
      e.preventDefault()
      flipCard()
      break
    case '1':
      if (flipped.value) rateMastery(1)
      break
    case '2':
      if (flipped.value) rateMastery(2)
      break
    case '3':
      if (flipped.value) rateMastery(3)
      break
    case 'ArrowLeft':
      if (currentIndex.value > 0) {
        currentIndex.value--
        flipped.value = false
      }
      break
    case 'ArrowRight':
      if (currentIndex.value < questions.value.length - 1) {
        currentIndex.value++
        flipped.value = false
      }
      break
    case 'Escape':
      exitSession('escape')
      break
  }
}

onMounted(async () => {
  applyRouteFilters()
  if (!appStore.settings.default_mode) {
    await appStore.loadSettings()
  }
  const defaultMode = appStore.settings.default_mode
  const hasRouteLearnMode = typeof route.query.learn_mode === 'string'
    && ['flashcard', 'writing', 'oral', 'interview', 'feynman'].includes(route.query.learn_mode)
  if (!hasRouteLearnMode && (defaultMode === 'flashcard' || defaultMode === 'writing' || defaultMode === 'oral')) {
    mode.value = defaultMode
  }
  loadCategories()
  profileStore.loadProfile()
  achievementStore.loadAchievements()
  window.addEventListener('keydown', handleKeydown)
})

watch(() => route.query, () => {
  applyRouteFilters()
})

onBeforeRouteLeave(() => {
  if (!sessionStarted.value && !showReport.value) return
  void finalizeSession('route-change')
  cleanupSessionState()
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
  void finalizeSession('unmount')
  cleanupSessionState()
})
</script>

<template>
  <div class="page-container">
    <!-- Session config -->
    <div v-if="!sessionStarted">
      <div class="page-header">
        <h2>开始学习</h2>
      </div>

      <el-card style="max-width: 600px; margin: 0 auto;">
        <el-form label-width="100px">
          <el-form-item label="学习模式">
            <div class="mode-grid">
              <div v-for="m in modeOptions" :key="m.value"
                :class="['mode-card', { selected: mode === m.value }]"
                @click="mode = m.value">
                <div class="mode-emoji">{{ m.emoji }}</div>
                <div class="mode-name">{{ m.label }}</div>
                <div class="mode-desc">{{ m.desc }}</div>
              </div>
            </div>
          </el-form-item>

          <!-- Interview direction selector -->
          <el-form-item v-if="mode === 'interview'" label="面试方向">
            <el-select v-model="interviewDirection" style="width: 100%;">
              <el-option v-for="d in interviewDirections" :key="d" :label="d" :value="d" />
            </el-select>
          </el-form-item>

          <el-form-item v-if="mode === 'interview'" label="面试难度">
            <el-radio-group v-model="interviewDifficulty">
              <el-radio-button v-for="opt in interviewDifficultyOptions" :key="opt.value" :value="opt.value">
                {{ opt.label }}
              </el-radio-button>
            </el-radio-group>
            <div style="font-size: 12px; color: var(--color-text-tertiary); margin-top: 4px;">
              {{ interviewDifficultyOptions.find(d => d.value === interviewDifficulty)?.desc }}
            </div>
          </el-form-item>

          <!-- Normal mode filters -->
          <template v-if="mode !== 'interview'">
            <el-form-item label="题目范围">
              <el-radio-group v-model="studyMode">
                <el-radio value="all">全部题目</el-radio>
                <el-radio value="review">待复习</el-radio>
                <el-radio value="unlearned">未学习</el-radio>
              </el-radio-group>
            </el-form-item>

            <el-form-item label="选择分类">
              <el-select v-model="selectedCategory" placeholder="全部分类" clearable style="width: 100%;">
                <el-option v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
              </el-select>
            </el-form-item>
          </template>

          <el-form-item v-if="mode !== 'interview'" label="题目顺序">
            <el-radio-group v-model="questionOrder" size="small">
              <el-radio-button value="random">随机打乱</el-radio-button>
              <el-radio-button value="smart">智能混排</el-radio-button>
              <el-radio-button value="default">默认顺序</el-radio-button>
            </el-radio-group>
          </el-form-item>

          <el-form-item v-if="mode !== 'interview'" label="计时模式">
            <el-radio-group v-model="pomodoroMinutes" size="small">
              <el-radio-button :value="0">无限时</el-radio-button>
              <el-radio-button :value="15">15分钟</el-radio-button>
              <el-radio-button :value="25">25分钟</el-radio-button>
              <el-radio-button :value="45">45分钟</el-radio-button>
            </el-radio-group>
          </el-form-item>

          <el-form-item>
            <el-button type="primary" size="large" :loading="loading" @click="startSession" style="width: 100%;">
              {{ mode === 'interview' ? '开始面试' : mode === 'feynman' ? '开始费曼学习' : '开始学习' }}
            </el-button>
          </el-form-item>

          <!-- Keyboard shortcut hint for flashcard -->
          <div v-if="mode === 'flashcard'" style="text-align: center; color: var(--color-text-tertiary); font-size: 12px; margin-top: -8px;">
            快捷键: Space翻转 | 1生疏 2熟悉 3掌握 | 左右切换 | Esc退出
          </div>
          <div v-if="mode === 'writing'" style="text-align: center; color: var(--color-text-tertiary); font-size: 12px; margin-top: -8px;">
            快捷键: Ctrl+Enter 提交批改 | Esc 退出
          </div>
        </el-form>
      </el-card>
    </div>

    <!-- Interview Mode Session -->
    <div v-else-if="mode === 'interview'" style="max-width: 800px; margin: 0 auto;">
      <div style="display: flex; align-items: center; gap: 16px; margin-bottom: 16px;">
        <el-button @click="exitSession" circle>
          <el-icon><ArrowLeft /></el-icon>
        </el-button>
        <span style="font-weight: 600; font-size: 16px;">模拟面试 - {{ interviewDirection }}</span>
        <el-tag type="info" size="small">{{ interviewMessages.filter(m => m.role === 'user').length }} 轮</el-tag>
        <div style="flex: 1;" />
        <el-button v-if="!interviewFinished" type="warning" size="small" @click="endInterview">
          结束面试
        </el-button>
      </div>

      <el-card style="height: calc(100vh - 220px); display: flex; flex-direction: column; padding: 0;">
        <div ref="interviewChatContainer" style="flex: 1; overflow-y: auto; padding: 16px;">
          <div v-for="(msg, i) in interviewMessages" :key="i" :class="['chat-bubble', msg.role]">
            <div v-if="msg.role === 'assistant'" class="markdown-body" v-html="renderMd(msg.content)" />
            <div v-else style="white-space: pre-wrap;">{{ msg.content }}</div>
            <el-button v-if="msg.role === 'assistant'" link size="small" @click="speakInterviewReply(msg.content)" style="margin-top: 4px; opacity: 0.5;">
              <el-icon><Microphone /></el-icon> 播放
            </el-button>
          </div>
          <div v-if="interviewSending" class="chat-bubble assistant">
            <div class="typing-indicator"><span></span><span></span><span></span></div>
          </div>
        </div>

        <div v-if="!interviewFinished" style="padding: 12px 16px; border-top: 1px solid var(--color-border); display: flex; gap: 8px; align-items: center;">
          <el-button
            :type="interviewVoiceMode ? 'primary' : 'default'"
            circle
            @click="toggleInterviewVoice"
            style="flex-shrink: 0;"
          >
            <el-icon><Microphone /></el-icon>
          </el-button>
          <template v-if="interviewVoiceMode">
            <el-button
              :type="interviewRecording ? 'danger' : 'primary'"
              size="large"
              style="flex: 1;"
              @click="interviewRecording ? stopInterviewRecording() : startInterviewRecording()"
              :disabled="interviewSending"
            >
              {{ interviewRecording ? '停止录音' : '点击说话' }}
            </el-button>
            <el-button
              v-if="interviewSpeaking"
              circle
              type="warning"
              @click="stopSpeaking(); interviewSpeaking = false"
              style="flex-shrink: 0;"
            >
              <el-icon><VideoPause /></el-icon>
            </el-button>
          </template>
          <template v-else>
            <el-input
              v-model="interviewInput"
              placeholder="输入你的回答..."
              :disabled="interviewSending"
              @keyup.enter.exact="sendInterviewMessage"
              size="large"
            />
            <el-button type="primary" size="large" :loading="interviewSending" @click="sendInterviewMessage" :disabled="!interviewInput.trim()">
              回答
            </el-button>
          </template>
        </div>

        <div v-else style="padding: 16px; border-top: 1px solid var(--color-border); text-align: center;">
          <el-button type="primary" @click="exitSession">返回首页</el-button>
          <el-button @click="startInterview()">再来一轮</el-button>
        </div>
      </el-card>
    </div>

    <!-- Normal Learning session -->
    <div v-else>
      <!-- Progress bar + Pomodoro -->
      <div style="display: flex; align-items: center; gap: 16px; margin-bottom: 16px;">
        <el-button @click="exitSession" circle>
          <el-icon><ArrowLeft /></el-icon>
        </el-button>
        <el-progress :percentage="progress" :format="() => `${currentIndex + 1} / ${questions.length}`" style="flex: 1;" />
        <span v-if="pomodoroActive" :style="{ color: pomodoroColor, fontWeight: 700, fontSize: '16px', fontFamily: 'monospace' }">
          {{ pomodoroDisplay }}
        </span>
        <el-progress
          v-if="pomodoroActive"
          :percentage="pomodoroProgress"
          :color="pomodoroColor"
          :stroke-width="6"
          style="width: 100px;"
        />
        <span :class="'mastery-badge mastery-' + (currentQuestion?.mastery_level ?? 0)">
          {{ masteryLabels[currentQuestion?.mastery_level ?? 0] }}
        </span>
      </div>

      <!-- Retry History Panel -->
      <div v-if="retryHistory && showRetryHistory" style="max-width: 700px; margin: 0 auto 16px;">
        <el-collapse>
          <el-collapse-item title="📋 上次错误回顾" name="retryHistory">
            <div style="padding: 8px 0;">
              <div style="margin-bottom: 12px;">
                <div style="font-weight: 600; margin-bottom: 4px; color: var(--color-text-secondary);">上次得分</div>
                <el-tag :type="retryHistory.lastScore >= 60 ? 'warning' : 'danger'" size="large">
                  {{ retryHistory.lastScore }} 分
                </el-tag>
              </div>
              <div v-if="retryHistory.lastAnswer" style="margin-bottom: 12px;">
                <div style="font-weight: 600; margin-bottom: 4px; color: var(--color-text-secondary);">上次回答</div>
                <div style="background: var(--el-fill-color-light); padding: 12px; border-radius: 8px; white-space: pre-wrap; font-size: 14px; line-height: 1.6;">{{ retryHistory.lastAnswer }}</div>
              </div>
              <div v-if="retryHistory.lastFeedback">
                <div style="font-weight: 600; margin-bottom: 4px; color: var(--color-text-secondary);">AI 反馈</div>
                <div class="markdown-body" style="background: var(--el-fill-color-light); padding: 12px; border-radius: 8px; font-size: 14px;" v-html="renderMd(retryHistory.lastFeedback)" />
              </div>
            </div>
          </el-collapse-item>
        </el-collapse>
      </div>

      <!-- Flashcard Mode -->
      <div v-if="mode === 'flashcard'" :class="['flashcard-container', feedbackClass]" style="max-width: 700px; margin: 0 auto;">
        <div :class="['flashcard', { flipped }]" @click="flipCard">
          <div class="flashcard-front">
            <div style="font-size: 14px; opacity: 0.8; margin-bottom: 12px;">点击翻转查看答案 (Space)</div>
            <div style="font-size: 20px; line-height: 1.6; text-align: center;">{{ currentQuestion?.title }}</div>
          </div>
          <div class="flashcard-back">
            <div style="font-size: 13px; color: var(--color-text-tertiary); margin-bottom: 8px;">标准答案</div>
            <div class="markdown-body" style="font-size: 15px; line-height: 1.8; width: 100%;" v-html="renderMd(currentQuestion?.answer ?? '')" />
            
            <div style="margin-top: 16px; padding-top: 16px; border-top: 1px dashed var(--color-border); width: 100%;">
              <el-button v-if="!mnemonicText" type="primary" plain size="small" :loading="mnemonicLoading" @click.stop="loadMnemonic">
                🧠 生成记忆口诀
              </el-button>
              <div v-else @click.stop>
                <div style="font-size: 13px; color: var(--color-text-tertiary); margin-bottom: 8px; font-weight: 600;">🧠 记忆口诀</div>
                <div class="markdown-body" style="font-size: 14px; background: var(--el-fill-color-light); padding: 12px; border-radius: 8px; text-align: left;" v-html="renderMd(mnemonicText)" />
              </div>
            </div>
          </div>
        </div>

        <div v-if="flipped" style="margin-top: 24px; text-align: center;">
          <p style="margin-bottom: var(--space-3); color: var(--color-text-secondary);">你觉得掌握得如何？</p>
          <div style="display: flex; gap: var(--space-4); justify-content: center;">
            <el-button type="danger" size="large" :disabled="masterySubmitting" @click="rateMastery(1)">😰 生疏 (1)</el-button>
            <el-button type="warning" size="large" :disabled="masterySubmitting" @click="rateMastery(2)">🤔 熟悉 (2)</el-button>
            <el-button type="success" size="large" :disabled="masterySubmitting" @click="rateMastery(3)">😎 掌握 (3)</el-button>
          </div>
        </div>
        <div class="shortcut-hints">
          <span>Space/Enter 翻转</span>
          <span>1/2/3 评分</span>
          <span>← → 切换</span>
          <span>Esc 退出</span>
        </div>
      </div>

      <!-- Writing Mode -->
      <div v-if="mode === 'writing'" :class="feedbackClass" style="max-width: 700px; margin: 0 auto;">
        <el-card>
          <template #header><span style="font-weight: 600; font-size: 18px;">{{ currentQuestion?.title }}</span></template>
          <el-input
            v-model="userAnswer"
            type="textarea"
            :rows="8"
            placeholder="在此输入你的回答..."
            :disabled="!!gradeResult"
          />
          <transition name="fade">
            <div v-if="draftSaved" style="font-size: 12px; color: var(--color-text-tertiary); margin-top: 4px; text-align: right;">
              草稿已自动保存
            </div>
          </transition>
          <!-- Progressive Hints / Socratic Guide -->
          <div v-if="!gradeResult" style="margin-top: 12px;">
            <div style="display: flex; gap: 12px; align-items: center; flex-wrap: wrap;">
              <el-button type="primary" :loading="grading" @click="submitWriting">提交批改</el-button>
              <el-button
                type="warning"
                plain
                :loading="hintsLoading"
                @click="loadHints"
              >
                {{ hintMode === 'socratic' ? '🤔' : '💡' }} {{ hintsList.length === 0 ? (hintMode === 'socratic' ? '引导思考' : '给我提示') : hintsRevealed < hintsList.length ? '再来一条' : '已全部揭示' }}
                <span v-if="hintsList.length > 0" style="margin-left: 4px; font-size: 12px; opacity: 0.7;">({{ hintsRevealed }}/{{ hintsList.length }})</span>
              </el-button>
              <el-radio-group v-model="hintMode" size="small" v-if="hintsList.length === 0">
                <el-radio-button value="socratic">苏格拉底引导</el-radio-button>
                <el-radio-button value="hints">直接提示</el-radio-button>
              </el-radio-group>
            </div>
            <div v-if="hintsUsedForCurrentQuestion > 0" style="font-size: 12px; color: var(--el-color-warning); margin-top: 6px;">
              ⚠️ 使用提示会降低本题最高掌握度评级（当前上限：{{ masteryLabels[getMasteryCap()] }}）
            </div>
            <div v-if="hintsList.length > 0 && hintsRevealed > 0" style="margin-top: 12px;">
              <el-timeline>
                <el-timeline-item
                  v-for="(hint, idx) in hintsList.slice(0, hintsRevealed)"
                  :key="idx"
                  :color="idx === hintsRevealed - 1 ? 'var(--el-color-warning)' : 'var(--el-color-success)'"
                  :timestamp="hintMode === 'socratic' ? '引导 ' + (idx + 1) : '要点 ' + (idx + 1)"
                >
                  {{ hint }}
                </el-timeline-item>
              </el-timeline>
            </div>
          </div>
        </el-card>

        <el-card v-if="gradeResult" class="grade-result-card" style="margin-top: 16px;">
          <template #header>
            <div style="display: flex; align-items: center; justify-content: space-between;">
              <span style="font-weight: 600;">AI 评分结果</span>
              <el-button link size="small" @click="gradeDetailExpanded = !gradeDetailExpanded">
                {{ gradeDetailExpanded ? '收起' : '查看标准答案' }}
                <el-icon style="margin-left: 4px;"><ArrowDown v-if="!gradeDetailExpanded" /><ArrowUp v-else /></el-icon>
              </el-button>
            </div>
          </template>

          <!-- Score ring + grade label -->
          <div class="grade-score-row">
            <div class="grade-score-circle"
              :class="gradeResult.score >= 80 ? 'grade-excellent' : gradeResult.score >= 60 ? 'grade-pass' : 'grade-fail'">
              <span class="grade-score-num">{{ gradeResult.score ?? 0 }}</span>
              <span class="grade-score-unit">分</span>
            </div>
            <div class="grade-meta">
              <el-tag
                :type="gradeResult.score >= 80 ? 'success' : gradeResult.score >= 60 ? 'warning' : 'danger'"
                effect="dark" size="large" style="font-size: 15px; padding: 4px 14px; margin-bottom: 8px;">
                {{ gradeResult.score >= 80 ? '优秀 🎉' : gradeResult.score >= 60 ? '及格 👍' : '需努力 💪' }}
              </el-tag>
              <el-progress
                :percentage="gradeResult.score ?? 0"
                :color="gradeResult.score >= 80 ? '#67c23a' : gradeResult.score >= 60 ? '#e6a23c' : '#f56c6c'"
                :stroke-width="10"
                style="width: 200px;"
              />
            </div>
          </div>

          <!-- Coverage summary -->
          <div v-if="gradeResult.coverage" class="grade-coverage-box">
            <span class="grade-section-icon">📊</span>
            <span style="font-size: 14px; color: var(--color-text-primary);">{{ gradeResult.coverage }}</span>
          </div>

          <!-- Key points missed -->
          <div v-if="gradeResult.key_points_missed" class="grade-missed-box">
            <div class="grade-section-title">
              <span class="grade-section-icon">❌</span> 遗漏要点
            </div>
            <div style="margin-top: 8px; display: flex; flex-wrap: wrap; gap: 6px;">
              <el-tag
                v-for="point in gradeResult.key_points_missed.split(/[,，、；;]+/).map((s: string) => s.trim()).filter(Boolean)"
                :key="point"
                type="danger" effect="light" size="small"
              >{{ point }}</el-tag>
            </div>
          </div>

          <!-- Suggestions -->
          <div v-if="gradeResult.suggestions" class="grade-suggestions-box">
            <div class="grade-section-title">
              <span class="grade-section-icon">💡</span> 改进建议
            </div>
            <div style="margin-top: 8px; font-size: 14px; line-height: 1.8; color: var(--color-text-secondary); white-space: pre-wrap;">
              {{ gradeResult.suggestions }}
            </div>
          </div>

          <!-- Collapsible standard answer -->
          <transition name="grade-expand">
            <div v-if="gradeDetailExpanded" style="margin-top: 12px;">
              <el-divider style="margin: 12px 0;" />
              <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px;">
                <strong>📖 标准答案</strong>
                <el-button v-if="!mnemonicText" type="primary" plain size="small" :loading="mnemonicLoading" @click="loadMnemonic">
                  🧠 生成记忆口诀
                </el-button>
              </div>
              <div style="white-space: pre-wrap; color: var(--color-text-secondary); font-size: 14px; line-height: 1.8; background: var(--el-fill-color-light); padding: 12px; border-radius: 8px;">{{ gradeResult.standard_answer || currentQuestion?.answer || '' }}</div>
              <div v-if="mnemonicText" style="margin-top: 12px;">
                <div style="font-weight: 600; margin-bottom: 6px;">🧠 记忆口诀</div>
                <div class="markdown-body" style="font-size: 14px; background: var(--el-fill-color-light); padding: 12px; border-radius: 8px;" v-html="renderMd(mnemonicText)" />
              </div>
            </div>
          </transition>

          <!-- Mastery rating -->
          <div style="margin-top: 16px; text-align: center; padding-top: 12px; border-top: 1px solid var(--color-border);">
            <p style="margin-bottom: 10px; font-size: 13px; color: var(--color-text-secondary);">评价你的掌握度：</p>
            <el-button type="danger" :disabled="masterySubmitting" @click="rateMastery(1)">😰 生疏</el-button>
            <el-button type="warning" :disabled="masterySubmitting" @click="rateMastery(2)">🤔 熟悉</el-button>
            <el-button type="success" :disabled="masterySubmitting" @click="rateMastery(3)">✅ 掌握</el-button>
          </div>
        </el-card>
      </div>

      <!-- Oral Mode -->
      <div v-if="mode === 'oral'" :class="feedbackClass" style="max-width: 700px; margin: 0 auto;">
        <el-card>
          <template #header><span style="font-weight: 600; font-size: 18px;">{{ currentQuestion?.title }}</span></template>

          <div style="text-align: center; padding: 20px 0;">
            <el-button
              :type="isRecording ? 'danger' : 'primary'"
              size="large"
              circle
              style="width: 80px; height: 80px; font-size: 32px;"
              @click="isRecording ? stopRecording() : startRecording()"
            >
              <el-icon><Microphone /></el-icon>
            </el-button>
            <div style="margin-top: 8px; color: var(--color-text-tertiary);">
              {{ isRecording ? '录音中...点击停止' : '点击开始口述' }}
            </div>
          </div>

          <div v-if="transcript" style="margin-top: 12px;">
            <div style="font-weight: 500; margin-bottom: 4px;">识别结果：</div>
            <el-input v-model="transcript" type="textarea" :rows="4" />
          </div>

          <div style="margin-top: 12px;" v-if="transcript && !gradeResult">
            <el-button type="primary" :loading="grading" @click="userAnswer = transcript; submitWriting()">提交 AI 批改</el-button>
          </div>
        </el-card>

        <el-card v-if="gradeResult" style="margin-top: 16px;">
          <template #header><span style="font-weight: 600;">AI 评分结果 {{ gradeResult.score != null ? `(${gradeResult.score}分)` : '' }}</span></template>
          <div v-if="gradeResult.coverage" style="margin-bottom: 8px; font-size: 14px;">📊 {{ gradeResult.coverage }}</div>
          <div v-if="gradeResult.key_points_missed" style="margin-bottom: 8px; font-size: 14px; color: var(--el-color-danger);">❌ 遗漏：{{ gradeResult.key_points_missed }}</div>
          <div style="white-space: pre-wrap; line-height: 1.8;">{{ gradeResult.suggestions || gradeResult.feedback || '' }}</div>
          <div style="margin-top: 16px; text-align: center;">
            <el-button type="danger" :disabled="masterySubmitting" @click="rateMastery(1)">生疏</el-button>
            <el-button type="warning" :disabled="masterySubmitting" @click="rateMastery(2)">熟悉</el-button>
            <el-button type="success" :disabled="masterySubmitting" @click="rateMastery(3)">掌握</el-button>
          </div>
        </el-card>
      </div>

      <!-- Feynman Mode -->
      <div v-if="mode === 'feynman'" style="max-width: 700px; margin: 0 auto;">
        <!-- Phase Progress Indicator -->
        <div class="feynman-steps">
          <div :class="['feynman-step', { active: feynmanPhase === 'learn', done: ['teach','diagnose','gaps','reteach'].includes(feynmanPhase) }]">
            <div class="step-dot">1</div>
            <div class="step-label">学习理解</div>
          </div>
          <div class="step-line" :class="{ filled: ['teach','diagnose','gaps','reteach'].includes(feynmanPhase) }" />
          <div :class="['feynman-step', { active: feynmanPhase === 'teach' || feynmanPhase === 'reteach', done: ['diagnose','gaps'].includes(feynmanPhase) }]">
            <div class="step-dot">2</div>
            <div class="step-label">教学讲解</div>
          </div>
          <div class="step-line" :class="{ filled: ['diagnose','gaps'].includes(feynmanPhase) }" />
          <div :class="['feynman-step', { active: feynmanPhase === 'diagnose' }]">
            <div class="step-dot">3</div>
            <div class="step-label">AI 诊断</div>
          </div>
          <div class="step-line" :class="{ filled: feynmanPhase === 'gaps' }" />
          <div :class="['feynman-step', { active: feynmanPhase === 'gaps' }]">
            <div class="step-dot">4</div>
            <div class="step-label">查漏补缺</div>
          </div>
        </div>

        <!-- Phase 1: Learn -->
        <div v-if="feynmanPhase === 'learn'">
          <el-card>
            <template #header>
              <div style="display: flex; justify-content: space-between; align-items: center;">
                <span style="font-weight: 600; font-size: 16px;">Phase 1: 学习理解</span>
                <el-tag type="info">第 {{ feynmanAttempt }} 轮</el-tag>
              </div>
            </template>
            <div style="font-size: 18px; font-weight: 600; margin-bottom: 16px; color: var(--color-accent);">{{ currentQuestion?.title }}</div>
            <div style="background: var(--color-bg-tertiary); padding: 16px; border-radius: 8px; line-height: 1.8; white-space: pre-wrap;">{{ currentQuestion?.answer }}</div>
            <div style="margin-top: 20px; text-align: center;">
              <el-button type="primary" size="large" @click="beginFeynmanTeach">
                我学会了，开始教学
              </el-button>
            </div>
          </el-card>
        </div>

        <!-- Phase 2: Teach -->
        <div v-if="feynmanPhase === 'teach'">
          <el-card style="margin-bottom: 12px;">
            <div style="display: flex; justify-content: space-between; align-items: center;">
              <span style="font-weight: 600;">Phase 2: 教学讲解</span>
              <el-button type="warning" size="small" @click="requestFeynmanDiagnosis" :loading="feynmanSending">
                讲完了，AI诊断
              </el-button>
            </div>
            <div style="margin-top: 8px; color: var(--color-text-tertiary); font-size: 13px;">
              请用自己的话向"AI小白学生"讲解：{{ currentQuestion?.title }}
            </div>
          </el-card>

          <el-card style="height: 400px; display: flex; flex-direction: column; padding: 0;">
            <div ref="feynmanChatContainer" style="flex: 1; overflow-y: auto; padding: 16px;">
              <div v-if="feynmanMessages.length === 0" style="text-align: center; color: var(--color-text-tertiary); padding: 40px;">
                开始用自己的话讲解吧！AI会扮演不懂技术的小白学生来追问你。
              </div>
              <div v-for="(msg, i) in feynmanMessages" :key="i" :class="['chat-bubble', msg.role === 'user' ? 'user' : 'assistant']">
                <div v-if="msg.role === 'assistant'" class="markdown-body" v-html="renderMd(msg.content)" />
                <div v-else style="white-space: pre-wrap;">{{ msg.content }}</div>
                <el-button v-if="msg.role === 'assistant'" link size="small" @click="speakFeynmanReply(msg.content)" style="margin-top: 4px; opacity: 0.6;">
                  <el-icon><Microphone /></el-icon> 播放
                </el-button>
              </div>
              <div v-if="feynmanSending" class="chat-bubble assistant">
                <div class="typing-indicator"><span></span><span></span><span></span></div>
              </div>
            </div>
            <div class="chat-input-area">
              <el-button
                :type="feynmanVoiceMode ? 'primary' : 'default'"
                circle
                @click="toggleFeynmanVoice"
                style="flex-shrink: 0;"
              >
                <el-icon><Microphone /></el-icon>
              </el-button>
              <template v-if="feynmanVoiceMode">
                <el-button
                  :type="feynmanRecording ? 'danger' : 'primary'"
                  size="large"
                  style="flex: 1;"
                  @click="feynmanRecording ? stopFeynmanRecording() : startFeynmanRecording()"
                  :disabled="feynmanSending"
                >
                  {{ feynmanRecording ? '停止录音' : '按住说话' }}
                </el-button>
                <el-button
                  v-if="feynmanSpeaking"
                  circle
                  type="warning"
                  @click="stopSpeaking(); feynmanSpeaking = false"
                  style="flex-shrink: 0;"
                >
                  <el-icon><VideoPause /></el-icon>
                </el-button>
              </template>
              <template v-else>
                <el-input v-model="feynmanInput" placeholder="向AI小白讲解..." :disabled="feynmanSending" @keyup.enter.exact="sendFeynmanMessage" size="large" />
                <el-button type="primary" size="large" :loading="feynmanSending" @click="sendFeynmanMessage" :disabled="!feynmanInput.trim()">
                  讲解
                </el-button>
              </template>
            </div>
          </el-card>
        </div>

        <!-- Phase 3: Diagnosis -->
        <div v-if="feynmanPhase === 'diagnose'">
          <el-card>
            <template #header><span style="font-weight: 600;">Phase 3: 费曼诊断报告</span></template>
            <div v-if="feynmanSending" style="text-align: center; padding: 40px;">
              <el-icon class="is-loading" style="font-size: 32px;"><Loading /></el-icon>
              <div style="margin-top: 8px; color: var(--color-text-tertiary);">AI 正在分析你的讲解...</div>
            </div>
            <div v-else-if="feynmanDiagnosisResult">
              <div v-if="feynmanDiagnosisResult.feynman_score !== undefined" style="text-align: center; margin-bottom: 20px;">
                <div :style="{ fontSize: '56px', fontWeight: 700, color: feynmanDiagnosisResult.feynman_score >= 90 ? 'var(--color-success)' : feynmanDiagnosisResult.feynman_score >= 70 ? 'var(--color-warning)' : 'var(--color-danger)' }">
                  {{ feynmanDiagnosisResult.feynman_score }}
                </div>
                <div style="color: var(--color-text-tertiary);">费曼掌握度</div>
                <el-tag v-if="feynmanDiagnosisResult.feynman_score >= 90" type="success" style="margin-top: 8px;">费曼掌握！</el-tag>
              </div>

              <div v-if="feynmanDiagnosisResult.understood_points?.length" style="margin-bottom: 16px;">
                <div style="font-weight: 600; color: var(--color-success); margin-bottom: 4px;">正确理解的知识点：</div>
                <el-tag v-for="p in feynmanDiagnosisResult.understood_points" :key="p" type="success" size="small" style="margin: 2px;">{{ p }}</el-tag>
              </div>

              <div v-if="feynmanDiagnosisResult.gaps?.length" style="margin-bottom: 16px;">
                <div style="font-weight: 600; color: var(--color-danger); margin-bottom: 4px;">知识漏洞：</div>
                <el-tag v-for="g in feynmanDiagnosisResult.gaps" :key="g" type="danger" size="small" style="margin: 2px;">{{ g }}</el-tag>
              </div>

              <div v-if="feynmanDiagnosisResult.suggestion" style="margin-bottom: 16px;">
                <div style="font-weight: 600; margin-bottom: 4px;">改进建议：</div>
                <div style="color: var(--color-text-secondary); line-height: 1.6;">{{ feynmanDiagnosisResult.suggestion }}</div>
              </div>

              <div v-if="feynmanDiagnosisResult.raw" style="white-space: pre-wrap; line-height: 1.6;">{{ feynmanDiagnosisResult.raw }}</div>

              <el-divider />
              <div style="text-align: center; display: flex; gap: 12px; justify-content: center;">
                <el-button v-if="feynmanDiagnosisResult.feynman_score < 90" type="warning" @click="showFeynmanGaps">
                  查看漏洞并补充学习
                </el-button>
                <el-button v-if="feynmanDiagnosisResult.feynman_score >= 90" type="success" @click="feynmanDone">
                  费曼掌握！下一题
                </el-button>
                <el-button v-else @click="feynmanDone">跳过此题</el-button>
              </div>
            </div>
          </el-card>
        </div>

        <!-- Phase 4: Gaps review -->
        <div v-if="feynmanPhase === 'gaps'">
          <el-card>
            <template #header><span style="font-weight: 600;">Phase 4: 补充学习</span></template>
            <div style="font-size: 16px; font-weight: 600; margin-bottom: 12px;">{{ currentQuestion?.title }}</div>
            <div style="background: var(--color-danger-light); padding: 12px; border-radius: 8px; margin-bottom: 12px;" v-if="feynmanDiagnosisResult?.gaps?.length">
              <div style="font-weight: 600; color: var(--color-danger); margin-bottom: 4px;">你需要重点补充：</div>
              <ul style="margin: 0; padding-left: 20px; color: var(--color-text-secondary);">
                <li v-for="g in feynmanDiagnosisResult.gaps" :key="g">{{ g }}</li>
              </ul>
            </div>
            <div style="background: var(--color-bg-tertiary); padding: 16px; border-radius: 8px; line-height: 1.8; white-space: pre-wrap;">{{ currentQuestion?.answer }}</div>
            <div style="margin-top: 20px; text-align: center;">
              <el-button type="primary" size="large" @click="feynmanReteach">
                我补充好了，再讲一遍
              </el-button>
            </div>
          </el-card>
        </div>
      </div>

      <!-- Quick AI help -->
      <div style="text-align: center; margin-top: 24px;" v-if="currentQuestion && mode !== 'feynman'">
        <el-button type="info" link @click="router.push(`/ai-chat?question_id=${currentQuestion.id}`)">
          <el-icon><ChatDotRound /></el-icon> 不理解？问 AI
        </el-button>
      </div>
    </div>

    <!-- Learning Completion Report Dialog -->
    <el-dialog v-model="showReport" title="学习报告" width="600px" :close-on-click-modal="false">
      <div style="text-align: center; padding: 8px 0;">
        <div style="font-size: 64px; margin-bottom: 8px;">
          {{ sessionRate >= 80 ? '🎉' : sessionRate >= 50 ? '👍' : '💪' }}
        </div>
        <div style="font-size: var(--text-xl); font-weight: var(--font-semibold); margin-bottom: var(--space-5);">本轮学习完成!</div>

        <div style="display: grid; grid-template-columns: 1fr 1fr; gap: var(--space-4); text-align: center; margin-bottom: var(--space-5);">
          <div>
            <div style="font-size: var(--text-3xl); font-weight: var(--font-bold); color: var(--color-accent);">{{ sessionTotal }}</div>
            <div style="color: var(--color-text-tertiary); font-size: var(--text-sm);">学习题数</div>
          </div>
          <div>
            <div style="font-size: var(--text-3xl); font-weight: var(--font-bold); color: var(--color-success);">{{ sessionDuration }}</div>
            <div style="color: var(--color-text-tertiary); font-size: var(--text-sm);">用时</div>
          </div>
          <div>
            <div style="font-size: var(--text-3xl); font-weight: var(--font-bold);" :style="{ color: sessionRate >= 60 ? 'var(--color-success)' : 'var(--color-danger)' }">{{ sessionRate }}%</div>
            <div style="color: var(--color-text-tertiary); font-size: var(--text-sm);">正确率</div>
          </div>
          <div>
            <div style="font-size: var(--text-3xl); font-weight: var(--font-bold); color: var(--color-warning);">+{{ sessionExpGained }}</div>
            <div style="color: var(--color-text-tertiary); font-size: var(--text-sm);">获得经验</div>
          </div>
        </div>

        <!-- Session Timeline -->
        <div v-if="sessionTimeline.length > 0" style="text-align: left; margin-top: 16px;">
          <el-divider content-position="left">答题回顾</el-divider>
          <div class="session-timeline">
            <div v-for="(item, idx) in sessionTimeline" :key="idx" class="timeline-item"
              :class="{
                'timeline-best': sessionTimeline.length > 1 && item.ai_score > 0 && item.ai_score === Math.max(...sessionTimeline.filter(t => t.ai_score > 0).map(t => t.ai_score)),
                'timeline-worst': sessionTimeline.length > 1 && item.ai_score > 0 && item.ai_score === Math.min(...sessionTimeline.filter(t => t.ai_score > 0).map(t => t.ai_score)),
              }">
              <div style="display: flex; justify-content: space-between; align-items: center;">
                <span class="timeline-title">{{ idx + 1 }}. {{ item.title?.slice(0, 30) }}{{ (item.title?.length ?? 0) > 30 ? '...' : '' }}</span>
                <div style="display: flex; gap: 8px; align-items: center;">
                  <el-tag v-if="item.ai_score > 0" :type="item.ai_score >= 80 ? 'success' : item.ai_score >= 60 ? 'warning' : 'danger'" size="small">
                    {{ item.ai_score }}分
                  </el-tag>
                  <span :class="'mastery-badge mastery-' + item.mastery_level" style="font-size: 11px;">
                    {{ masteryLabels[item.mastery_level] }}
                  </span>
                  <span style="font-size: 11px; color: var(--color-text-quaternary);">{{ item.time_sec }}s</span>
                  <span v-if="item.exp_gained > 0" style="font-size: 11px; color: var(--color-warning);">+{{ item.exp_gained }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
      <template #footer>
        <el-button @click="closeReport">回到首页</el-button>
        <el-button type="primary" @click="restartSession">再来一轮</el-button>
      </template>
    </el-dialog>

    <!-- Pomodoro Rest Reminder -->
    <el-dialog v-model="showRestReminder" title="番茄钟完成" width="400px" :close-on-click-modal="false">
      <div style="text-align: center; padding: var(--space-5);">
        <div style="font-size: 64px;">🍅</div>
        <div style="font-size: var(--text-xl); font-weight: var(--font-semibold); margin: var(--space-3) 0;">
          专注 {{ pomodoroMinutes }} 分钟完成！
        </div>
        <div style="color: var(--color-text-tertiary);">建议休息 5 分钟后继续学习</div>
        <div style="margin-top: var(--space-3); color: var(--color-warning);">今日已完成 {{ pomodoroCompleted }} 个番茄钟</div>
      </div>
      <template #footer>
        <el-button @click="showRestReminder = false">继续学习</el-button>
      </template>
    </el-dialog>

    <!-- EXP floating animation -->
    <ExpFloating :amount="expAmount" :visible="showExp" @done="showExp = false" />
    <!-- Achievement notification -->
    <AchievementNotify />
  </div>
</template>

<style scoped>
.mode-grid {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: var(--space-4);
}

.mode-card {
  border: var(--border-width-base) solid var(--color-border);
  border-radius: var(--radius-xl);
  padding: var(--space-5);
  text-align: center;
  cursor: pointer;
  background: var(--color-bg-card);
  box-shadow: var(--shadow-3d-card);
  transition: all var(--duration-fast) var(--ease-out);
}

.mode-card:hover {
  transform: translate(-4px, -4px);
  box-shadow: var(--shadow-3d-card-hover);
  background: var(--color-bg-tertiary);
}

.mode-card.selected {
  border: var(--border-width-thick) solid var(--color-accent);
  background: var(--color-accent-light);
  transform: translate(-4px, -4px);
  box-shadow: 6px 6px 0px var(--color-accent);
}

.mode-emoji {
  font-size: var(--text-4xl);
  margin-bottom: var(--space-3);
}

.mode-name {
  font-size: var(--text-lg);
  font-weight: var(--font-bold);
  color: var(--color-text-primary);
  text-transform: uppercase;
}

.mode-desc {
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
  margin-top: var(--space-2);
  font-weight: var(--font-medium);
}

@media (max-width: 768px) {
  .mode-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}

.chat-input-area {
  padding: 16px;
  border-top: var(--border-width-base) solid var(--color-border);
  display: flex;
  gap: 12px;
  align-items: center;
}

.feynman-steps {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0;
  margin-bottom: var(--space-6);
  padding: var(--space-4) var(--space-2);
}

.feynman-step {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--space-2);
  opacity: 0.4;
  transition: opacity 0.3s, transform 0.3s;
}

.feynman-step.active {
  opacity: 1;
  transform: scale(1.1);
}

.feynman-step.done {
  opacity: 0.7;
}

.step-dot {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  border: 2px solid var(--color-border);
  background: var(--color-bg-card);
  color: var(--color-text-tertiary);
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: var(--font-bold);
  font-size: var(--text-base);
  transition: all 0.3s;
  box-shadow: 2px 2px 0px var(--color-border);
}

.feynman-step.active .step-dot {
  background: var(--color-accent);
  color: #fff;
  border-color: var(--color-border);
}

.feynman-step.done .step-dot {
  background: var(--color-success);
  color: #fff;
  border-color: var(--color-border);
}

.step-label {
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  white-space: nowrap;
  font-weight: var(--font-bold);
  text-transform: uppercase;
}

.feynman-step.active .step-label {
  color: var(--color-accent);
  font-weight: var(--font-bold);
}

.step-line {
  width: 40px;
  height: 3px;
  background: var(--color-border);
  margin: 0 var(--space-2);
  margin-bottom: 24px;
  transition: background 0.3s;
}

.step-line.filled {
  background: var(--color-success);
}

.shortcut-hints {
  display: flex;
  justify-content: center;
  gap: var(--space-4);
  margin-top: var(--space-6);
  padding: var(--space-2);
  opacity: 0.6;
  font-size: var(--text-xs);
  color: var(--color-text-secondary);
  font-weight: var(--font-bold);
  text-transform: uppercase;
}

.shortcut-hints span {
  padding: 4px 10px;
  border: 2px solid var(--color-border);
  border-radius: var(--radius-sm);
  box-shadow: 2px 2px 0px var(--color-border);
  background: var(--color-bg-card);
}

.session-timeline {
  max-height: 300px;
  overflow-y: auto;
}

.timeline-item {
  padding: 12px 16px;
  border-left: 4px solid var(--color-border);
  border-top: 2px solid var(--color-border);
  border-right: 2px solid var(--color-border);
  border-bottom: 2px solid var(--color-border);
  margin-bottom: 8px;
  border-radius: var(--radius-md);
  transition: background 0.2s;
  box-shadow: 2px 2px 0px var(--color-border);
  background: var(--color-bg-card);
}

.timeline-item:hover {
  background: var(--color-bg-tertiary);
  transform: translate(-2px, -2px);
  box-shadow: 4px 4px 0px var(--color-border);
}

.timeline-best {
  border-left-color: var(--color-success);
  background: rgba(var(--color-success-rgb, 103, 194, 58), 0.05);
}

.timeline-worst {
  border-left-color: var(--color-danger);
  background: rgba(var(--color-danger-rgb, 245, 108, 108), 0.05);
}

.timeline-title {
  font-size: 14px;
  font-weight: var(--font-bold);
  color: var(--color-text-primary);
}

/* Grade detail expand/collapse transition */
.grade-expand-enter-active,
.grade-expand-leave-active {
  transition: opacity var(--duration-fast) var(--ease-out),
              max-height var(--duration-fast) var(--ease-out);
  max-height: 600px;
  overflow: hidden;
}

.grade-expand-enter-from,
.grade-expand-leave-to {
  opacity: 0;
  max-height: 0;
}

/* Fade utility */
.fade-enter-active,
.fade-leave-active {
  transition: opacity var(--duration-fast) var(--ease-out);
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

/* ── Grade Result Card ── */
.grade-result-card {
  border: var(--border-width-base) solid var(--color-border) !important;
  box-shadow: var(--shadow-3d-card) !important;
}

.grade-score-row {
  display: flex;
  align-items: center;
  gap: 24px;
  margin-bottom: 20px;
  flex-wrap: wrap;
}

.grade-score-circle {
  width: 100px;
  height: 100px;
  border-radius: 50%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  border: 4px solid var(--color-border);
  box-shadow: 4px 4px 0px var(--color-border);
}

.grade-score-circle.grade-excellent {
  background: var(--color-success);
  color: white;
}

.grade-score-circle.grade-pass {
  background: var(--color-warning);
  color: black;
}

.grade-score-circle.grade-fail {
  background: var(--color-danger);
  color: white;
}

.grade-score-num {
  font-size: 36px;
  font-weight: var(--font-bold);
  line-height: 1;
}

.grade-score-unit {
  font-size: 14px;
  font-weight: var(--font-bold);
  margin-top: 4px;
}

.grade-excellent .grade-score-num, .grade-excellent .grade-score-unit { color: white; }
.grade-pass     .grade-score-num, .grade-pass .grade-score-unit { color: black; }
.grade-fail     .grade-score-num, .grade-fail .grade-score-unit { color: white; }

.grade-meta {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.grade-coverage-box {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 12px 16px;
  background: var(--color-bg-tertiary);
  border: 2px solid var(--color-border);
  border-radius: var(--radius-md);
  margin-bottom: 16px;
  font-size: 15px;
  font-weight: var(--font-medium);
  line-height: 1.7;
  box-shadow: 2px 2px 0px var(--color-border);
}

.grade-missed-box {
  padding: 12px 16px;
  background: var(--color-danger-light);
  border: 2px solid var(--color-danger);
  border-radius: var(--radius-md);
  margin-bottom: 16px;
  box-shadow: 2px 2px 0px var(--color-danger);
}

.grade-suggestions-box {
  padding: 12px 16px;
  background: var(--color-accent-light);
  border: 2px solid var(--color-accent);
  border-radius: var(--radius-md);
  margin-bottom: 16px;
  box-shadow: 2px 2px 0px var(--color-accent);
}

.grade-section-title {
  font-weight: var(--font-bold);
  font-size: 15px;
  color: var(--color-text-primary);
  text-transform: uppercase;
}

.grade-section-icon {
  margin-right: 6px;
}
</style>
