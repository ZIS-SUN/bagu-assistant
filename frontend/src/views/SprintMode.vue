<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getActiveSprint, createSprint, getSprintReport, deleteSprint } from '@/api'

const router = useRouter()
const sprint = ref<any>(null)
const sprintDays = ref<any[]>([])
const sprintReport = ref<any>(null)
const loading = ref(false)
const reportLoading = ref(false)
const showCreateDialog = ref(false)
const showReportDialog = ref(false)

const form = ref({
  title: '',
  direction: 'Java后端',
  exam_date: '',
  daily_goal: 20,
})

const directions = ['Java后端', '前端开发', '计算机网络', 'MySQL数据库', '操作系统', 'Redis', '分布式系统', '算法与数据结构', '综合']

const daysLeft = ref(0)
const readiness = ref(0)
const completedDays = ref(0)
const todayPlan = ref<any>(null)
type LearnQueryValue = string | number | undefined
type LearnQuery = Record<string, LearnQueryValue>

const todayProgress = computed(() => {
  if (!todayPlan.value || todayPlan.value.target_count <= 0) return 0
  return Math.min(100, Math.round((todayPlan.value.done_count / todayPlan.value.target_count) * 100))
})

function inferInterviewDifficulty() {
  if (readiness.value >= 80) return 'senior'
  if (readiness.value >= 60) return 'mid'
  return 'junior'
}

function buildSprintLearnQuery(extra: LearnQuery = {}): LearnQuery {
  const query: LearnQuery = { source: 'sprint' }

  if (sprint.value?.id) query.sprint_id = sprint.value.id

  const direction = typeof sprint.value?.direction === 'string' ? sprint.value.direction.trim() : ''
  if (direction) {
    query.direction = direction
    query.interview_direction = direction
  }

  const categoryId = Number(todayPlan.value?.category_id)
  if (Number.isInteger(categoryId) && categoryId > 0) {
    query.category_id = categoryId
  }

  const categoryName = todayPlan.value?.category?.name ?? todayPlan.value?.category_name
  if (typeof categoryName === 'string' && categoryName.trim()) {
    query.category = categoryName.trim()
  }

  const difficulty = todayPlan.value?.difficulty
  if (typeof difficulty === 'number' && difficulty > 0) {
    query.difficulty = difficulty
  } else if (typeof difficulty === 'string' && difficulty.trim()) {
    query.difficulty = difficulty.trim()
  }

  const focus = todayPlan.value?.focus
  if (typeof focus === 'string' && focus.trim()) {
    query.focus = focus.trim()
  }

  return {
    ...query,
    ...extra,
  }
}

async function load() {
  loading.value = true
  try {
    const { data } = await getActiveSprint()
    if (data.data) {
      sprint.value = data.data
      sprintDays.value = data.days || []
      daysLeft.value = data.days_left
      readiness.value = data.readiness
      completedDays.value = data.completed_days
      todayPlan.value = data.today
    } else {
      sprint.value = null
    }
  } catch {
    sprint.value = null
  } finally {
    loading.value = false
  }
}

async function handleCreate() {
  if (!form.value.title || !form.value.exam_date) {
    ElMessage.warning('请填写完整信息')
    return
  }
  loading.value = true
  try {
    await createSprint(form.value)
    ElMessage.success('冲刺计划已创建！')
    showCreateDialog.value = false
    load()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error ?? '创建失败')
  } finally {
    loading.value = false
  }
}

async function handleDelete() {
  if (!sprint.value) return
  try {
    await ElMessageBox.confirm('确定删除当前冲刺计划？', '确认', { type: 'warning' })
  } catch { return }
  try {
    await deleteSprint(sprint.value.id)
    ElMessage.success('已删除')
    sprint.value = null
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error ?? '删除失败')
  }
}

async function loadReport() {
  reportLoading.value = true
  try {
    const { data } = await getSprintReport()
    sprintReport.value = data
    showReportDialog.value = true
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error ?? '获取报告失败')
  } finally {
    reportLoading.value = false
  }
}

function goStudy() {
  router.push({
    path: '/learn',
    query: buildSprintLearnQuery({
      mode: 'all',
      learn_mode: 'flashcard',
      entry: 'sprint_study',
    }),
  })
}

function goInterview() {
  const interviewDifficulty = inferInterviewDifficulty()
  router.push({
    path: '/learn',
    query: buildSprintLearnQuery({
      mode: 'all',
      learn_mode: 'interview',
      entry: 'sprint_interview',
      interview_difficulty: interviewDifficulty,
      difficulty: interviewDifficulty,
    }),
  })
}

function dayStatusClass(day: any) {
  const now = new Date()
  const localDate = new Date(now.getTime() - now.getTimezoneOffset() * 60000)
  const today = localDate.toISOString().slice(0, 10)
  if (day.date === today) return 'day-today'
  if (day.completed) return 'day-done'
  if (day.date < today) return 'day-missed'
  return 'day-future'
}

onMounted(() => {
  load()
})
</script>

<template>
  <div class="page-container" v-loading="loading">
    <div class="page-header">
      <h2>考前冲刺</h2>
      <div v-if="sprint">
        <el-button type="danger" size="small" plain @click="handleDelete">删除计划</el-button>
      </div>
    </div>

    <!-- No active sprint -->
    <div v-if="!sprint && !loading" class="empty-sprint">
      <div style="font-size: 64px; margin-bottom: 16px;">🎯</div>
      <h3>开启考前冲刺模式</h3>
      <p style="color: var(--color-text-tertiary); margin-bottom: 24px;">设定面试日期，系统将自动生成每日学习计划</p>
      <el-button type="primary" size="large" @click="showCreateDialog = true">创建冲刺计划</el-button>
    </div>

    <!-- Active sprint -->
    <template v-if="sprint">
      <!-- Countdown hero -->
      <div class="sprint-hero">
        <div class="sprint-countdown">
          <div class="countdown-number">{{ daysLeft }}</div>
          <div class="countdown-label">天后面试</div>
        </div>
        <div class="sprint-info">
          <h3>{{ sprint.title }}</h3>
          <p>方向：{{ sprint.direction }} · 面试日期：{{ sprint.exam_date }}</p>
          <div class="sprint-stats">
            <div class="sprint-stat">
              <span class="stat-num" style="color: var(--color-success);">{{ readiness }}%</span>
              <span class="stat-text">面试就绪度</span>
            </div>
            <div class="sprint-stat">
              <span class="stat-num" style="color: var(--color-accent);">{{ completedDays }}/{{ sprintDays.length }}</span>
              <span class="stat-text">完成天数</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Today's plan -->
      <el-card v-if="todayPlan" class="today-card">
        <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 12px;">
          <div>
            <h3 style="margin: 0;">今日任务</h3>
            <p style="margin: 4px 0 0; color: var(--color-text-tertiary); font-size: 13px;">{{ todayPlan.focus }}</p>
          </div>
          <el-tag :type="todayPlan.completed ? 'success' : 'warning'" size="large">
            {{ todayPlan.completed ? '已完成' : `${todayPlan.done_count}/${todayPlan.target_count} 题` }}
          </el-tag>
        </div>
        <el-progress :percentage="todayProgress" :stroke-width="12"
          :color="todayPlan.completed ? 'var(--color-success)' : 'var(--color-accent)'" />
        <div style="display: flex; gap: 12px; margin-top: 16px;">
          <el-button type="primary" size="large" @click="goStudy" style="flex: 1;">开始学习</el-button>
          <el-button size="large" @click="goInterview" style="flex: 1;">模拟面试</el-button>
          <el-button type="success" size="large" @click="loadReport" :loading="reportLoading" style="flex: 1;">就绪度报告</el-button>
        </div>
      </el-card>

      <!-- Day-by-day timeline -->
      <el-card style="margin-top: 16px;">
        <template #header><span style="font-weight: 600;">冲刺日历</span></template>
        <div class="sprint-calendar">
          <div v-for="day in sprintDays" :key="day.id" :class="['sprint-day', dayStatusClass(day)]">
            <div class="day-number">D{{ day.day_number }}</div>
            <div class="day-date">{{ (day.date ?? '').slice(5) }}</div>
            <div class="day-focus">{{ (day.focus ?? '').slice(0, 8) }}{{ (day.focus?.length ?? 0) > 8 ? '...' : '' }}</div>
            <div class="day-progress">
              <span v-if="day.completed">✅</span>
              <span v-else-if="day.done_count > 0">{{ day.done_count }}/{{ day.target_count }}</span>
              <span v-else>{{ day.target_count }}题</span>
            </div>
          </div>
        </div>
      </el-card>
    </template>

    <!-- Create dialog -->
    <el-dialog v-model="showCreateDialog" title="创建冲刺计划" width="500px">
      <el-form label-width="100px">
        <el-form-item label="计划名称">
          <el-input v-model="form.title" placeholder="如：字节跳动后端面试" />
        </el-form-item>
        <el-form-item label="面试方向">
          <el-select v-model="form.direction" style="width: 100%;">
            <el-option v-for="d in directions" :key="d" :label="d" :value="d" />
          </el-select>
        </el-form-item>
        <el-form-item label="面试日期">
          <el-input v-model="form.exam_date" type="date" />
        </el-form-item>
        <el-form-item label="每日目标">
          <el-input-number v-model="form.daily_goal" :min="5" :max="100" />
          <span style="margin-left: 8px; color: var(--color-text-tertiary); font-size: 13px;">题/天</span>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" :loading="loading" @click="handleCreate">创建计划</el-button>
      </template>
    </el-dialog>

    <!-- Report dialog -->
    <el-dialog v-model="showReportDialog" title="面试就绪度报告" width="600px">
      <div v-if="sprintReport" style="padding: 8px 0;">
        <div style="text-align: center; margin-bottom: 24px;">
          <div :style="{ fontSize: '56px', fontWeight: 700, color: sprintReport.readiness >= 80 ? 'var(--color-success)' : sprintReport.readiness >= 60 ? 'var(--color-warning)' : 'var(--color-danger)' }">
            {{ sprintReport.readiness }}%
          </div>
          <div style="color: var(--color-text-tertiary);">面试就绪度</div>
          <div style="margin-top: 8px; font-size: 18px; font-weight: 600;">
            预测通过率：{{ sprintReport.pass_probability }}%
          </div>
        </div>

        <div v-if="sprintReport.weak_areas?.length" style="margin-bottom: 16px;">
          <h4 style="color: var(--color-danger);">薄弱分类（&lt;60%）</h4>
          <div v-for="area in sprintReport.weak_areas" :key="area.category_name" style="display: flex; justify-content: space-between; padding: 8px 0; border-bottom: 1px solid var(--color-border);">
            <span>{{ area.category_name }}</span>
            <el-tag type="danger" size="small">{{ area.rate.toFixed(0) }}%</el-tag>
          </div>
        </div>

        <div v-if="sprintReport.category_mastery?.length" style="margin-bottom: 16px;">
          <h4>各分类掌握率</h4>
          <div v-for="cm in sprintReport.category_mastery" :key="cm.category_name" style="margin-bottom: 8px;">
            <div style="display: flex; justify-content: space-between; font-size: 13px; margin-bottom: 2px;">
              <span>{{ cm.category_name }}</span>
              <span>{{ cm.rate.toFixed(0) }}%</span>
            </div>
            <el-progress :percentage="Math.round(cm.rate)" :stroke-width="8" :show-text="false"
              :color="cm.rate >= 80 ? 'var(--color-success)' : cm.rate >= 60 ? 'var(--color-warning)' : 'var(--color-danger)'" />
          </div>
        </div>

        <div v-if="sprintReport.suggestion" style="background: var(--color-bg-tertiary); padding: 16px; border-radius: 8px; line-height: 1.6;">
          <strong>建议：</strong>{{ sprintReport.suggestion }}
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<style scoped>
.empty-sprint {
  text-align: center;
  padding: 80px 0;
}

.sprint-hero {
  display: flex;
  align-items: center;
  gap: 32px;
  padding: 32px;
  background: var(--glass-bg);
  backdrop-filter: var(--glass-blur);
  -webkit-backdrop-filter: var(--glass-blur);
  border-radius: var(--radius-2xl);
  border: var(--border-width-base) solid var(--color-border);
  box-shadow: var(--shadow-3d-card);
  margin-bottom: var(--space-6);
  transition: all var(--duration-fast) var(--ease-out);
}

.sprint-hero:hover {
  transform: translate(-4px, -4px);
  box-shadow: var(--shadow-3d-card-hover);
}

.sprint-countdown {
  text-align: center;
  flex-shrink: 0;
}

.countdown-number {
  font-size: 72px;
  font-weight: var(--font-bold);
  color: var(--color-danger);
  line-height: 1;
}

.countdown-label {
  font-size: 16px;
  font-weight: var(--font-bold);
  color: var(--color-text-tertiary);
  margin-top: 8px;
  text-transform: uppercase;
}

.sprint-info h3 {
  font-size: 28px;
  font-weight: var(--font-bold);
  margin: 0 0 8px;
  text-transform: uppercase;
}

.sprint-info p {
  color: var(--color-text-secondary);
  font-size: 16px;
  margin: 0;
}

.sprint-stats {
  display: flex;
  gap: 32px;
  margin-top: 24px;
}

.sprint-stat {
  display: flex;
  flex-direction: column;
}

.stat-num {
  font-size: 32px;
  font-weight: var(--font-bold);
}

.stat-text {
  font-size: 13px;
  font-weight: var(--font-bold);
  color: var(--color-text-tertiary);
  text-transform: uppercase;
}

.today-card {
  border-left: 6px solid var(--color-accent) !important;
}

.sprint-calendar {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(100px, 1fr));
  gap: 12px;
}

.sprint-day {
  padding: 12px 8px;
  border-radius: var(--radius-md);
  text-align: center;
  border: 2px solid var(--color-border);
  transition: all 0.2s;
  box-shadow: 2px 2px 0px var(--color-border);
  background: var(--color-bg-card);
}

.sprint-day:hover {
  transform: translate(-2px, -2px);
  box-shadow: 4px 4px 0px var(--color-border);
}

.day-today {
  border-color: var(--color-accent);
  background: var(--color-accent-light);
  box-shadow: 2px 2px 0px var(--color-accent);
}

.day-done {
  background: rgba(var(--color-success-rgb, 103, 194, 58), 0.1);
  border-color: var(--color-success);
}

.day-missed {
  background: rgba(var(--color-danger-rgb, 245, 108, 108), 0.1);
  border-color: var(--color-danger);
  opacity: 0.8;
}

.day-future {
  opacity: 0.6;
}

.day-number {
  font-weight: var(--font-bold);
  font-size: 16px;
  color: var(--color-text-primary);
}

.day-date {
  font-size: 11px;
  font-weight: var(--font-bold);
  color: var(--color-text-tertiary);
  margin-top: 2px;
}

.day-focus {
  font-size: 11px;
  font-weight: var(--font-medium);
  color: var(--color-text-secondary);
  margin: 6px 0;
}

.day-progress {
  font-size: 14px;
  font-weight: var(--font-bold);
}

@media (max-width: 768px) {
  .sprint-hero {
    flex-direction: column;
    text-align: center;
  }
  .sprint-stats {
    justify-content: center;
  }
  .sprint-calendar {
    grid-template-columns: repeat(3, 1fr);
  }
}
</style>
