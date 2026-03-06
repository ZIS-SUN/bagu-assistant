<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { getStats, getReviewQuestions, getTodayChallenges, getRecommendations, getPomodoroStats, getStudyPlan, getQuickQuiz, getSmartDailyGoal, getActiveSprint, getKnowledgeGapStats } from '@/api'
import { useProfileStore } from '@/stores/profile'
import { useAppStore } from '@/stores/app'
import AchievementWall from '@/components/AchievementWall.vue'

const router = useRouter()
const profileStore = useProfileStore()
const appStore = useAppStore()
const stats = ref<any>({})
const dueQuestions = ref<any[]>([])
const challenges = ref<any[]>([])
const recommendations = ref<any[]>([])
const pomodoroStats = ref<any>({})
const loading = ref(true)
const showAchievements = ref(false)

const studyPlan = ref<any>(null)
const planLoading = ref(false)

// Quick quiz
const quickQuizLoading = ref(false)

// Smart goal
const smartGoal = ref<any>(null)

// Sprint
const activeSprint = ref<any>(null)

// Knowledge gaps
const gapStats = ref<any>(null)
const trainingLoading = ref(false)

function startGapTraining(categoryId: number) {
  if (trainingLoading.value) return
  trainingLoading.value = true
  router.push({
    path: '/learn',
    query: {
      category_id: categoryId.toString(),
      learn_mode: 'writing',
      mode: 'unlearned',
      source: 'dashboard_gap_training'
    }
  }).finally(() => {
    trainingLoading.value = false
  })
}

const allowedActionRoutes = new Set(['/learn', '/questions', '/wrong-book', '/sprint', '/ai-chat', '/knowledge'])
type LearnQuery = Record<string, string | number | undefined>

function goLearn(query: LearnQuery = {}) {
  router.push({
    path: '/learn',
    query: {
      source: 'dashboard',
      mode: 'all',
      ...query,
    },
  })
}

async function loadStudyPlan() {
  planLoading.value = true
  try {
    const { data } = await getStudyPlan()
    studyPlan.value = data
  } catch {
    studyPlan.value = null
  } finally {
    planLoading.value = false
  }
}

function startStudyPlan() {
  if (!studyPlan.value?.data?.length) return
  const questionIds = studyPlan.value.data.map((item: any) => item.question_id).join(',')
  goLearn({
    plan_ids: questionIds,
    source: 'dashboard_study_plan',
  })
}

const masteryLabels: Record<number, string> = { 0: '未学', 1: '生疏', 2: '熟悉', 3: '掌握' }

function getMasteryCount(level: number) {
  return stats.value.mastery_stats?.find((s: any) => s.mastery_level === level)?.count ?? 0
}

function masteryRate() {
  const total = stats.value.total_questions || 0
  if (total === 0) return 0
  const mastered = getMasteryCount(2) + getMasteryCount(3)
  return Math.round((mastered / total) * 100)
}

async function startQuickQuiz() {
  quickQuizLoading.value = true
  try {
    const { data } = await getQuickQuiz()
    if (data.data) {
      goLearn({
        retry_question_id: data.data.id,
        mode: 'review',
        source: 'dashboard_quick_quiz',
      })
    } else {
      router.push('/questions')
    }
  } catch {
    goLearn({ source: 'dashboard_quick_quiz_fallback' })
  } finally {
    quickQuizLoading.value = false
  }
}

async function load() {
  loading.value = true
  try {
    const [statsRes, reviewRes, challengeRes, recRes, pomodoroRes, smartGoalRes, sprintRes, gapRes] = await Promise.allSettled([
      getStats(),
      getReviewQuestions(),
      getTodayChallenges(),
      getRecommendations(),
      getPomodoroStats(),
      getSmartDailyGoal(),
      getActiveSprint(),
      getKnowledgeGapStats(),
    ])
    if (statsRes.status === 'fulfilled') stats.value = statsRes.value.data
    if (reviewRes.status === 'fulfilled') dueQuestions.value = reviewRes.value.data.data ?? []
    if (challengeRes.status === 'fulfilled') challenges.value = challengeRes.value.data.data ?? []
    if (recRes.status === 'fulfilled') recommendations.value = recRes.value.data.data ?? []
    if (pomodoroRes.status === 'fulfilled') pomodoroStats.value = pomodoroRes.value.data
    if (smartGoalRes.status === 'fulfilled') smartGoal.value = smartGoalRes.value.data
    if (sprintRes.status === 'fulfilled' && sprintRes.value.data.data) activeSprint.value = sprintRes.value.data
    if (gapRes.status === 'fulfilled') gapStats.value = gapRes.value.data
    await profileStore.loadProfile()
  } finally {
    loading.value = false
  }
}

function goRecommendation(actionURL: string) {
  const target = actionURL?.trim()
  if (target) {
    const resolved = router.resolve(target)
    if (allowedActionRoutes.has(resolved.path)) {
      if (resolved.path === '/learn') {
        router.push({
          path: '/learn',
          query: {
            source: 'dashboard_recommendation',
            mode: 'all',
            ...(resolved.query as Record<string, any>),
          },
          hash: resolved.hash,
        })
        return
      }
      router.push({
        path: resolved.path,
        query: resolved.query,
        hash: resolved.hash,
      })
      return
    }
  }
  ElMessage.warning('推荐链接无效，已跳转到学习页')
  goLearn({ source: 'dashboard_recommendation_fallback' })
}

const dailyGoal = computed(() => parseInt(appStore.settings.daily_goal || '20', 10))
const dailyGoalPercent = computed(() => {
  const goal = dailyGoal.value
  if (goal <= 0) return 0
  return Math.min(100, Math.round(((stats.value.today_count ?? 0) / goal) * 100))
})
const dailyGoalColor = computed(() => {
  const p = dailyGoalPercent.value
  if (p >= 100) return 'var(--color-success)'
  if (p >= 50) return 'var(--color-warning)'
  return 'var(--color-accent)'
})

function challengeProgress(ch: any) {
  if (ch.target <= 0) return 0
  return Math.min(100, Math.round((ch.progress / ch.target) * 100))
}

const greetingMessage = computed(() => {
  const hour = new Date().getHours()
  if (hour < 6) return '夜深了，注意休息'
  if (hour < 12) return '早上好，开始新的一天'
  if (hour < 14) return '中午好，午后学习效率高'
  if (hour < 18) return '下午好，继续加油'
  return '晚上好，今天学了多少'
})

const motivationalMessage = computed(() => {
  const todayCount = stats.value.today_count ?? 0
  const goal = dailyGoal.value
  if (todayCount >= goal) return '今日目标已达成，太棒了!'
  if (todayCount > 0) return `还差 ${goal - todayCount} 道题完成今日目标`
  return '今天还没开始学习，现在开始吧'
})

const nextReviewLabel = computed(() => {
  const t = stats.value.next_review_at
  if (!t) return '暂无'
  const d = new Date(t)
  const now = new Date()
  const diffH = Math.round((d.getTime() - now.getTime()) / 3600000)
  if (diffH <= 0) return '现在'
  if (diffH < 24) return `${diffH}小时后`
  return `${Math.round(diffH / 24)}天后`
})

const statItems = computed(() => [
  { label: '题库总量', value: stats.value.total_questions ?? 0, icon: 'Document', color: 'var(--color-accent)', bgColor: 'var(--color-accent-light)' },
  { label: '今日已学', value: stats.value.today_count ?? 0, icon: 'Check', color: 'var(--color-success)', bgColor: 'var(--color-success-light)' },
  { label: '待复习', value: stats.value.due_count ?? 0, icon: 'RefreshRight', color: 'var(--color-warning)', bgColor: 'var(--color-warning-light)' },
  { label: '周均', value: `${stats.value.weekly_avg ?? 0}/天`, icon: 'TrendCharts', color: 'var(--color-info)', bgColor: 'var(--color-info-light, rgba(64,158,255,0.1))' },
])

onMounted(() => {
  load()
  loadStudyPlan()
})
</script>

<template>
  <div class="page-container">
    <!-- Skeleton loading state -->
    <template v-if="loading">
      <!-- Hero skeleton -->
      <div class="hero-greeting skeleton-card">
        <div style="flex: 1;">
          <div class="skeleton-line" style="width: 200px; height: 28px; margin-bottom: 12px;" />
          <div class="skeleton-line" style="width: 260px; height: 16px; margin-bottom: 8px;" />
          <div class="skeleton-line" style="width: 140px; height: 14px;" />
        </div>
        <div class="skeleton-circle" style="width: 80px; height: 80px; border-radius: 50%; flex-shrink: 0;" />
      </div>
      <!-- CTA skeleton -->
      <div class="skeleton-card" style="display: flex; align-items: center; justify-content: space-between; padding: 20px 24px;">
        <div style="display: flex; gap: 16px; align-items: center;">
          <div class="skeleton-circle" style="width: 48px; height: 48px; border-radius: 12px;" />
          <div>
            <div class="skeleton-line" style="width: 100px; height: 18px; margin-bottom: 8px;" />
            <div class="skeleton-line" style="width: 180px; height: 13px;" />
          </div>
        </div>
        <div class="skeleton-line" style="width: 100px; height: 40px; border-radius: 20px;" />
      </div>
      <!-- Stat cards skeleton -->
      <div class="stat-grid">
        <div class="skeleton-card stat-skeleton" v-for="i in 4" :key="i">
          <div class="skeleton-circle" style="width: 48px; height: 48px; border-radius: 12px; margin-bottom: 12px;" />
          <div class="skeleton-line" style="width: 60px; height: 28px; margin-bottom: 8px;" />
          <div class="skeleton-line" style="width: 50px; height: 14px;" />
        </div>
      </div>
      <!-- Content row skeleton -->
      <div style="display: grid; grid-template-columns: 1fr 1fr; gap: var(--space-5);">
        <div class="skeleton-card" style="height: 200px;" />
        <div class="skeleton-card" style="height: 200px;" />
      </div>
    </template>

    <!-- Real content -->
    <template v-else>
    <!-- Hero Greeting -->
    <div class="hero-greeting">
      <div>
        <h1 class="greeting-title">{{ greetingMessage }}</h1>
        <p class="greeting-subtitle">{{ motivationalMessage }}</p>
        <p v-if="stats.next_review_at" style="font-size: var(--text-sm); color: var(--color-text-tertiary); margin-top: 4px;">
          下次复习：{{ nextReviewLabel }}
        </p>
      </div>
      <div class="streak-ring">
        <svg viewBox="0 0 100 100" width="80" height="80">
          <circle cx="50" cy="50" r="42" fill="none" stroke="var(--color-border)" stroke-width="6" />
          <circle cx="50" cy="50" r="42" fill="none" stroke="var(--color-warning)" stroke-width="6" stroke-linecap="round"
            :stroke-dasharray="264" :stroke-dashoffset="264 - (264 * Math.min(stats.streak ?? 0, 30) / 30)"
            transform="rotate(-90 50 50)" style="transition: stroke-dashoffset 0.8s ease;" />
        </svg>
        <div class="ring-content">
          <span class="ring-value">{{ stats.streak ?? 0 }}</span>
          <span class="ring-label">天</span>
        </div>
      </div>
    </div>

    <!-- Quick Quiz - Hero CTA -->
    <div class="quick-quiz-hero">
      <div class="quick-quiz-left">
        <div style="font-size: 36px;">⚡</div>
        <div>
          <div style="font-size: 18px; font-weight: 700;">闪念速答</div>
          <div style="font-size: 13px; color: var(--color-text-tertiary);">零配置一键开始，AI智能选题</div>
        </div>
      </div>
      <el-button type="primary" size="large" round :loading="quickQuizLoading" @click="startQuickQuiz"
        style="font-size: 16px; padding: 12px 32px; height: auto;">
        来一题
      </el-button>
    </div>

    <!-- Active Sprint Banner -->
    <div v-if="activeSprint?.data" class="sprint-banner" @click="router.push('/sprint')">
      <div style="display: flex; align-items: center; gap: 12px;">
        <span style="font-size: 28px;">🎯</span>
        <div>
          <div style="font-weight: 600;">{{ activeSprint.data.title }}</div>
          <div style="font-size: 13px; color: var(--color-text-tertiary);">
            还剩 {{ activeSprint.days_left }} 天 · 就绪度 {{ activeSprint.readiness }}%
          </div>
        </div>
      </div>
      <el-button type="warning" size="small">查看冲刺</el-button>
    </div>

    <!-- Stat Cards -->
    <div class="stat-grid">
      <div class="stat-card-enhanced" v-for="item in statItems" :key="item.label">
        <div class="stat-icon" :style="{ background: item.bgColor }">
          <el-icon :style="{ color: item.color, fontSize: '24px' }"><component :is="item.icon" /></el-icon>
        </div>
        <div class="stat-value" :style="{ color: item.color }">{{ item.value }}</div>
        <div class="stat-label">{{ item.label }}</div>
      </div>
    </div>

    <!-- Smart Study Plan -->
    <el-card v-if="studyPlan && studyPlan.total > 0" class="study-plan-card" style="margin-bottom: var(--space-6);">
      <div style="display: flex; align-items: center; justify-content: space-between; margin-bottom: 12px;">
        <div>
          <h3 style="margin: 0; font-size: 16px; font-weight: 600;">📚 今日智能学习计划</h3>
          <p style="margin: 4px 0 0; font-size: 13px; color: var(--color-text-tertiary);">
            共 {{ studyPlan.total }} 题：复习 {{ studyPlan.summary?.review_count ?? 0 }} 题 · 错题 {{ studyPlan.summary?.wrong_count ?? 0 }} 题 · 新题 {{ studyPlan.summary?.new_count ?? 0 }} 题
          </p>
        </div>
        <el-button type="primary" size="large" @click="startStudyPlan">
          🚀 一键开始学习
        </el-button>
      </div>
      <div style="display: flex; gap: 8px; flex-wrap: wrap;">
        <el-tag
          v-for="(item, idx) in studyPlan.data.slice(0, 8)"
          :key="idx"
          :type="item.reason === '即将遗忘，需要复习' ? 'warning' : item.reason === '错题重练' ? 'danger' : 'info'"
          size="small"
        >
          {{ item.title.length > 12 ? item.title.slice(0, 12) + '...' : item.title }}
        </el-tag>
        <el-tag v-if="studyPlan.data.length > 8" type="info" size="small">+{{ studyPlan.data.length - 8 }} 更多</el-tag>
      </div>
    </el-card>

    <!-- Daily Goal - SVG Ring -->
    <el-card class="daily-goal-card">
      <div class="goal-layout">
        <div class="goal-ring-wrap">
          <svg viewBox="0 0 120 120" width="120" height="120">
            <circle cx="60" cy="60" r="52" fill="none" stroke="var(--color-border)" stroke-width="8" />
            <circle cx="60" cy="60" r="52" fill="none" :stroke="dailyGoalColor" stroke-width="8" stroke-linecap="round"
              :stroke-dasharray="327" :stroke-dashoffset="327 - (327 * dailyGoalPercent / 100)"
              transform="rotate(-90 60 60)" style="transition: stroke-dashoffset 0.8s ease;" />
          </svg>
          <div class="goal-ring-text">
            <span class="goal-current">{{ stats.today_count ?? 0 }}</span>
            <span class="goal-divider">/</span>
            <span class="goal-target">{{ dailyGoal }}</span>
          </div>
        </div>
        <div class="goal-info">
          <h3>今日目标</h3>
          <p>{{ dailyGoalPercent >= 100 ? '目标达成!' : `还差 ${dailyGoal - (stats.today_count ?? 0)} 道` }}</p>
          <div v-if="smartGoal && smartGoal.suggested_goal !== dailyGoal" style="margin-top: 8px; font-size: 12px; color: var(--color-accent); background: var(--color-accent-light); padding: 6px 10px; border-radius: 6px;">
            💡 {{ smartGoal.reason }}，建议目标：{{ smartGoal.suggested_goal }} 题/天
          </div>
        </div>
      </div>
    </el-card>

    <!-- Level & EXP card -->
    <div style="display: grid; grid-template-columns: 1fr 2fr; gap: 16px; margin-bottom: var(--space-8);">
      <el-card shadow="hover">
        <div style="text-align: center;">
          <div style="font-size: var(--text-sm); color: var(--color-text-tertiary);">等级</div>
          <div style="font-size: 42px; font-weight: var(--font-bold); color: var(--color-purple);">Lv.{{ profileStore.level }}</div>
          <div style="font-size: var(--text-base); color: var(--color-text-secondary); margin-top: var(--space-1);">{{ profileStore.title }}</div>
          <el-progress
            :percentage="profileStore.expProgress"
            :stroke-width="10"
            :show-text="false"
            color="var(--color-purple)"
            style="margin-top: var(--space-3);"
          />
          <div style="font-size: var(--text-xs); color: var(--color-text-tertiary); margin-top: var(--space-1);">
            {{ profileStore.currentLevelExp }} / 200 EXP
          </div>
          <el-button type="primary" link style="margin-top: var(--space-2);" @click="showAchievements = true">
            查看成就
          </el-button>
        </div>
      </el-card>

      <el-card>
        <template #header><span style="font-weight: var(--font-semibold);">每日挑战</span></template>
        <div v-if="challenges.length === 0" style="text-align: center; color: var(--color-text-tertiary); padding: 20px;">
          <div>暂无挑战</div>
          <el-button type="primary" link style="margin-top: 8px;" @click="goLearn({ source: 'dashboard_challenge_unlock' })">去学习解锁挑战</el-button>
        </div>
        <div v-for="ch in challenges" :key="ch.id" style="margin-bottom: 16px;">
          <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 4px;">
            <span style="font-size: var(--text-sm);">{{ ch.description }}</span>
            <el-tag v-if="ch.completed" type="success" size="small">已完成</el-tag>
            <el-tag v-else size="small">+{{ ch.reward_exp }} EXP</el-tag>
          </div>
          <el-progress
            :percentage="challengeProgress(ch)"
            :color="ch.completed ? 'var(--color-success)' : 'var(--color-accent)'"
            :stroke-width="8"
          />
        </div>
      </el-card>
    </div>

    <!-- Achievement wall dialog -->
    <el-dialog v-model="showAchievements" title="成就徽章墙" width="700px">
      <AchievementWall />
    </el-dialog>

    <!-- Mastery overview -->
    <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 16px; margin-bottom: var(--space-8);">
      <el-card>
        <template #header><span style="font-weight: var(--font-semibold);">掌握进度</span></template>
        <div style="text-align: center; margin: 20px 0;">
          <el-progress type="circle" :percentage="masteryRate()" :width="160" :stroke-width="12" />
        </div>
        <div style="display: flex; justify-content: space-around; margin-top: 16px;">
          <div v-for="level in [0,1,2,3]" :key="level" style="text-align: center;">
            <span :class="'mastery-badge mastery-' + level">{{ masteryLabels[level] }}</span>
            <div style="font-size: 20px; font-weight: var(--font-semibold); margin-top: 4px;">{{ getMasteryCount(level) }}</div>
          </div>
        </div>
      </el-card>

      <el-card>
        <template #header>
          <div style="display: flex; justify-content: space-between; align-items: center;">
            <span style="font-weight: var(--font-semibold);">待复习题目</span>
            <el-button type="primary" size="small" @click="goLearn({ mode: 'review', source: 'dashboard_due_review' })" :disabled="dueQuestions.length === 0">
              开始复习
            </el-button>
          </div>
        </template>
        <div v-if="dueQuestions.length === 0" style="text-align: center; color: var(--color-text-tertiary); padding: 40px 0;">
          <div>暂无待复习题目</div>
          <el-button type="primary" link style="margin-top: 8px;" @click="router.push('/questions')">去题库添加题目</el-button>
        </div>
        <div v-else style="max-height: 260px; overflow-y: auto;">
          <div v-for="q in dueQuestions.slice(0, 10)" :key="q.id"
               style="padding: 8px 0; border-bottom: 1px solid var(--color-border); display: flex; justify-content: space-between; align-items: center;">
            <span style="flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;">{{ q.title }}</span>
            <span :class="'mastery-badge mastery-' + q.mastery_level" style="margin-left: 8px;">
              {{ masteryLabels[q.mastery_level] }}
            </span>
          </div>
        </div>
      </el-card>
    </div>

    <!-- Smart Recommendations -->
    <el-card v-if="recommendations.length > 0" style="margin-bottom: var(--space-8);">
      <template #header><span style="font-weight: var(--font-semibold);">AI 智能推荐</span></template>
      <div v-for="rec in recommendations" :key="rec.type" style="padding: 8px 0; border-bottom: 1px solid var(--color-border); display: flex; justify-content: space-between; align-items: center;">
        <div>
          <div style="font-weight: var(--font-medium);">{{ rec.title }}</div>
          <div style="font-size: var(--text-sm); color: var(--color-text-tertiary); margin-top: 2px;">{{ rec.description }}</div>
        </div>
        <el-button type="primary" size="small" @click="goRecommendation(rec.action_url)">
          去学习
        </el-button>
      </div>
    </el-card>

    <!-- Knowledge Gap Stats -->
    <el-card v-if="gapStats && gapStats.total_gaps > 0" style="margin-bottom: var(--space-8);">
      <template #header><span style="font-weight: var(--font-semibold);">知识漏洞追踪</span></template>
      <div style="display: flex; gap: 24px; align-items: center;">
        <div style="text-align: center;">
          <div style="font-size: 32px; font-weight: 700; color: var(--color-danger);">{{ gapStats.total_gaps }}</div>
          <div style="font-size: 12px; color: var(--color-text-tertiary);">待填补漏洞</div>
        </div>
        <div style="text-align: center;">
          <div style="font-size: 32px; font-weight: 700; color: var(--color-success);">{{ gapStats.resolved_this_week }}</div>
          <div style="font-size: 12px; color: var(--color-text-tertiary);">本周已填补</div>
        </div>
        <div style="flex: 1;">
          <div style="font-size: 13px; color: var(--color-text-secondary); margin-bottom: 4px;">薄弱分类分布（点击特训）</div>
          <div style="display: flex; gap: 6px; flex-wrap: wrap;">
            <el-tag 
              v-for="cat in gapStats.top_categories?.slice(0, 3)" 
              :key="cat.category_name" 
              type="danger" 
              size="small"
              @click="startGapTraining(cat.category_id)"
              style="cursor: pointer; transition: transform 0.2s;"
              @mouseenter="($event.target as HTMLElement).style.transform='scale(1.05)'"
              @mouseleave="($event.target as HTMLElement).style.transform='scale(1)'"
            >
              {{ cat.category_name }} ({{ cat.count }})
              <el-icon style="margin-left: 2px; vertical-align: middle;"><VideoPlay /></el-icon>
            </el-tag>
          </div>
        </div>
      </div>
    </el-card>

    <!-- Quick Start - Card-based -->
    <div class="quick-actions">
      <div class="quick-card" @click="goLearn({ source: 'dashboard_quick_start' })">
        <el-icon style="font-size: 28px; color: var(--color-accent);"><Reading /></el-icon>
        <div class="quick-title">开始学习</div>
        <div class="quick-desc">闪卡、默写、口述</div>
      </div>
      <div class="quick-card" @click="router.push('/sprint')">
        <el-icon style="font-size: 28px; color: var(--color-danger);"><Timer /></el-icon>
        <div class="quick-title">考前冲刺</div>
        <div class="quick-desc">倒计时备考计划</div>
      </div>
      <div class="quick-card" @click="router.push('/wrong-book')">
        <el-icon style="font-size: 28px; color: var(--color-warning);"><DocumentDelete /></el-icon>
        <div class="quick-title">错题攻克</div>
        <div class="quick-desc">分析错误模式</div>
      </div>
      <div class="quick-card" @click="router.push('/questions')">
        <el-icon style="font-size: 28px; color: var(--color-purple);"><Document /></el-icon>
        <div class="quick-title">管理题库</div>
        <div class="quick-desc">添加和管理题目</div>
      </div>
      <div class="quick-card" @click="router.push('/ai-chat')">
        <el-icon style="font-size: 28px; color: var(--color-success);"><ChatDotRound /></el-icon>
        <div class="quick-title">AI 对话</div>
        <div class="quick-desc">智能问答助手</div>
      </div>
    </div>
    </template> <!-- end v-else -->
  </div>
</template>

<style scoped>
.hero-greeting {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: var(--space-8);
  margin-bottom: var(--space-8);
  background: var(--glass-bg);
  backdrop-filter: var(--glass-blur);
  -webkit-backdrop-filter: var(--glass-blur);
  border-radius: var(--radius-2xl);
  border: var(--border-width-base) solid var(--color-border);
  box-shadow: var(--shadow-3d-card);
  transition: all var(--duration-fast) var(--ease-out);
}
.hero-greeting:hover {
  transform: translate(-4px, -4px);
  box-shadow: var(--shadow-3d-card-hover);
}

.greeting-title {
  font-size: var(--text-4xl);
  font-weight: var(--font-bold);
  letter-spacing: var(--tracking-tight);
  color: var(--color-text-primary);
  margin-bottom: var(--space-2);
  text-transform: uppercase;
}

.greeting-subtitle {
  font-size: var(--text-xl);
  color: var(--color-text-secondary);
  font-weight: var(--font-medium);
}

.streak-ring {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
}

.ring-content {
  position: absolute;
  text-align: center;
}

.ring-value {
  font-size: var(--text-3xl);
  font-weight: var(--font-bold);
  color: var(--color-warning);
  display: block;
  line-height: 1;
}

.ring-label {
  font-size: var(--text-sm);
  font-weight: var(--font-bold);
  color: var(--color-text-tertiary);
  text-transform: uppercase;
}

.stat-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: var(--space-6);
  margin-bottom: var(--space-8);
}

.stat-card-enhanced {
  background: var(--color-bg-card);
  border-radius: var(--radius-xl);
  padding: var(--space-6);
  border: var(--border-width-base) solid var(--color-border);
  box-shadow: var(--shadow-3d-card);
  text-align: center;
  transition: all var(--duration-fast) var(--ease-out);
}

.stat-card-enhanced:hover {
  transform: translate(-4px, -4px);
  box-shadow: var(--shadow-3d-card-hover);
}

.stat-icon {
  width: 56px;
  height: 56px;
  border-radius: var(--radius-lg);
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0 auto var(--space-4);
  border: 2px solid var(--color-border);
  box-shadow: 2px 2px 0px var(--color-border);
}

.stat-value {
  font-size: var(--text-4xl);
  font-weight: var(--font-bold);
  letter-spacing: var(--tracking-tight);
}

.stat-label {
  font-size: var(--text-base);
  font-weight: var(--font-bold);
  color: var(--color-text-tertiary);
  margin-top: var(--space-2);
  text-transform: uppercase;
}

.daily-goal-card { margin-bottom: var(--space-8); }

.goal-layout {
  display: flex;
  align-items: center;
  gap: var(--space-8);
}

.goal-ring-wrap {
  position: relative;
  flex-shrink: 0;
}

.goal-ring-text {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 2px;
}

.goal-current {
  font-size: var(--text-3xl);
  font-weight: var(--font-bold);
  color: var(--color-text-primary);
}

.goal-divider {
  font-size: var(--text-xl);
  font-weight: var(--font-bold);
  color: var(--color-text-quaternary);
}

.goal-target {
  font-size: var(--text-xl);
  font-weight: var(--font-bold);
  color: var(--color-text-tertiary);
}

.goal-info h3 {
  font-size: var(--text-2xl);
  font-weight: var(--font-bold);
  margin-bottom: var(--space-2);
  text-transform: uppercase;
}

.goal-info p {
  color: var(--color-text-secondary);
  font-size: var(--text-lg);
  font-weight: var(--font-medium);
}

.quick-quiz-hero {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: var(--space-6) var(--space-8);
  margin-bottom: var(--space-6);
  background: var(--color-accent);
  color: white;
  border-radius: var(--radius-2xl);
  border: var(--border-width-base) solid var(--color-border);
  box-shadow: var(--shadow-3d-card);
  transition: all var(--duration-fast) var(--ease-out);
}
.quick-quiz-hero:hover {
  transform: translate(-4px, -4px);
  box-shadow: var(--shadow-3d-card-hover);
}

.quick-quiz-left {
  display: flex;
  align-items: center;
  gap: var(--space-4);
}

.sprint-banner {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: var(--space-5) var(--space-6);
  margin-bottom: var(--space-6);
  background: var(--color-warning);
  border-radius: var(--radius-xl);
  border: var(--border-width-base) solid var(--color-border);
  box-shadow: var(--shadow-3d-card);
  cursor: pointer;
  transition: all var(--duration-fast) var(--ease-out);
}

.sprint-banner:hover {
  transform: translate(-4px, -4px);
  box-shadow: var(--shadow-3d-card-hover);
}

.quick-actions {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: var(--space-6);
}

.quick-card {
  background: var(--color-bg-card);
  border: var(--border-width-base) solid var(--color-border);
  border-radius: var(--radius-xl);
  padding: var(--space-6);
  text-align: center;
  cursor: pointer;
  box-shadow: var(--shadow-3d-card);
  transition: all var(--duration-fast) var(--ease-out);
}

.quick-card:hover {
  transform: translate(-4px, -4px);
  box-shadow: var(--shadow-3d-card-hover);
  background: var(--color-bg-tertiary);
}

.quick-title {
  font-size: var(--text-lg);
  font-weight: var(--font-bold);
  margin-top: var(--space-4);
  color: var(--color-text-primary);
  text-transform: uppercase;
}

.quick-desc {
  font-size: var(--text-sm);
  font-weight: var(--font-medium);
  color: var(--color-text-tertiary);
  margin-top: var(--space-2);
}

@media (max-width: 768px) {
  .stat-grid {
    grid-template-columns: repeat(2, 1fr);
  }
  .quick-actions {
    grid-template-columns: repeat(2, 1fr);
  }
  .quick-quiz-hero {
    flex-direction: column;
    text-align: center;
    gap: var(--space-4);
  }
  .quick-quiz-left {
    flex-direction: column;
  }
  .sprint-banner {
    flex-direction: column;
    gap: var(--space-4);
    text-align: center;
  }
  div[style*="grid-template-columns: 1fr 2fr"] {
    display: flex !important;
    flex-direction: column;
  }
  div[style*="grid-template-columns: 1fr 1fr"] {
    display: flex !important;
    flex-direction: column;
  }
  .goal-layout {
    flex-direction: column;
    text-align: center;
  }
}

/* Skeleton screens */
@keyframes skeleton-shine {
  0% { background-position: -400px 0; }
  100% { background-position: 400px 0; }
}

.skeleton-line,
.skeleton-circle {
  background: linear-gradient(
    90deg,
    var(--color-bg-tertiary) 25%,
    var(--color-text-quaternary) 50%,
    var(--color-bg-tertiary) 75%
  );
  background-size: 800px 100%;
  animation: skeleton-shine 1.6s ease-in-out infinite;
  border-radius: var(--radius-md);
  border: 2px solid var(--color-border);
}

.skeleton-card {
  background: var(--color-bg-card);
  border: var(--border-width-base) solid var(--color-border);
  border-radius: var(--radius-2xl);
  padding: var(--space-6) var(--space-8);
  margin-bottom: var(--space-6);
  display: flex;
  align-items: center;
  gap: var(--space-4);
  box-shadow: var(--shadow-3d-card);
}

.stat-skeleton {
  flex-direction: column;
  align-items: flex-start;
  padding: var(--space-6);
}
</style>
