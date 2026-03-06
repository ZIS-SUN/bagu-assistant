<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getWrongQuestions, deleteWrongQuestion, getCategories, getWrongQuestionStats, analyzeWrongPatterns, getTrainingBatch } from '@/api'

const router = useRouter()

const wrongQuestions = ref<any[]>([])
const categories = ref<any[]>([])
const total = ref(0)
const loading = ref(false)
const filters = ref({
  category_id: '',
  score_range: '',
  sort: 'added_desc',
  page: 1,
  page_size: 20
})
const stats = ref({
  total: 0,
  avg_score: 0,
  weakest_category: '',
  weakest_count: 0
})
const expandedFeedback = ref<number[]>([])

// Error pattern analysis
const showPatternDialog = ref(false)
const patternAnalysis = ref<any>(null)
const patternLoading = ref(false)

// Training dialog
const showTrainingDialog = ref(false)
const trainingLoading = ref(false)
const trainingForm = ref({
  category_id: '',
  limit: 10
})

function openTrainingDialog() {
  // If there's a weakest category, try to auto-select it
  const weakestCat = categories.value.find((c: any) => c.name === stats.value.weakest_category)
  trainingForm.value.category_id = weakestCat ? weakestCat.id : ''
  showTrainingDialog.value = true
}

async function startTraining() {
  trainingLoading.value = true
  try {
    const { data } = await getTrainingBatch({
      category_id: trainingForm.value.category_id,
      limit: trainingForm.value.limit
    })
    const questionIds = data.data || []
    if (questionIds.length === 0) {
      ElMessage.warning('没有找到符合条件的特训题目')
      return
    }
    showTrainingDialog.value = false
    router.push({
      path: '/learn',
      query: {
        plan_ids: questionIds.join(','),
        learn_mode: 'writing',
        source: 'wrong_book_training'
      }
    })
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '获取特训题目失败')
  } finally {
    trainingLoading.value = false
  }
}

async function loadPatternAnalysis() {
  patternLoading.value = true
  showPatternDialog.value = true
  try {
    const { data } = await analyzeWrongPatterns()
    if (data.analysis) {
      try {
        patternAnalysis.value = JSON.parse(data.analysis)
      } catch {
        patternAnalysis.value = { summary: data.analysis }
      }
    }
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error ?? '分析失败')
  } finally {
    patternLoading.value = false
  }
}

async function load() {
  loading.value = true
  try {
    const [wqRes, catRes, statsRes] = await Promise.allSettled([
      getWrongQuestions(filters.value),
      getCategories(),
      getWrongQuestionStats(),
    ])
    if (wqRes.status === 'fulfilled') {
      wrongQuestions.value = wqRes.value.data.data ?? []
      total.value = wqRes.value.data.total ?? 0
    }
    if (catRes.status === 'fulfilled') {
      categories.value = catRes.value.data.data ?? []
    }
    if (statsRes.status === 'fulfilled') {
      const d = statsRes.value.data
      stats.value = {
        total: d.total ?? 0,
        avg_score: d.avg_score ?? 0,
        weakest_category: d.weakest_category ?? '',
        weakest_count: d.weakest_count ?? 0,
      }
    }
  } catch (error) {
    console.error('Failed to load wrong book data:', error)
  } finally {
    loading.value = false
  }
}

async function reloadStats() {
  try {
    const res = await getWrongQuestionStats()
    const d = res.data
    stats.value = {
      total: d.total ?? 0,
      avg_score: d.avg_score ?? 0,
      weakest_category: d.weakest_category ?? '',
      weakest_count: d.weakest_count ?? 0,
    }
  } catch (error) {
    console.error('Failed to reload stats:', error)
  }
}

async function handleRemove(id: number) {
  try {
    await ElMessageBox.confirm('确定将此题从错题本移除？', '确认', { type: 'warning' })
  } catch { return }
  try {
    await deleteWrongQuestion(id)
    ElMessage.success('已移除')
    load()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error ?? '移除失败')
  }
}

function handleRetry(wq: any) {
  router.push({
    path: '/learn',
    query: {
      retry_question_id: wq.question_id,
      source: 'wrong_book',
      mode: 'review',
    },
  })
}

function applyFilters() {
  filters.value.page = 1
  load()
}

function handlePageChange(page: number) {
  filters.value.page = page
  load()
}

function toggleFeedback(id: number) {
  const idx = expandedFeedback.value.indexOf(id)
  if (idx >= 0) {
    expandedFeedback.value.splice(idx, 1)
  } else {
    expandedFeedback.value.push(id)
  }
}

function isFeedbackExpanded(id: number) {
  return expandedFeedback.value.includes(id)
}

function scoreColor(score: number): string {
  if (score >= 60) return 'var(--color-warning)'
  return 'var(--color-danger)'
}

onMounted(() => {
  load()
})
</script>

<template>
  <div class="page-container">
    <div class="page-header">
      <h2>错题本</h2>
      <div style="display: flex; gap: 12px; align-items: center;">
        <el-button type="primary" @click="openTrainingDialog" :disabled="total === 0">
          🔥 开启专项特训
        </el-button>
        <el-button type="warning" plain @click="loadPatternAnalysis" :disabled="total === 0">
          🔍 AI 错误模式分析
        </el-button>
        <el-tag type="danger" size="large">{{ total }} 道待攻克</el-tag>
      </div>
    </div>

    <!-- Stats summary -->
    <div class="stats-row">
      <div class="stats-item">
        <div class="stats-label">总错题数</div>
        <div class="stats-value danger">{{ stats.total }}</div>
      </div>
      <div class="stats-item">
        <div class="stats-label">平均得分</div>
        <div class="stats-value warning">{{ stats.avg_score.toFixed(1) }}分</div>
      </div>
      <div class="stats-item">
        <div class="stats-label">最薄弱分类</div>
        <div class="stats-value accent">
          {{ stats.weakest_category || '暂无' }}
          <span v-if="stats.weakest_count > 0" class="stats-sub">
            ({{ stats.weakest_count }}题)
          </span>
        </div>
      </div>
    </div>

    <!-- Filters -->
    <div class="filter-card">
      <div class="filter-bar">
        <el-select v-model="filters.category_id" placeholder="按分类筛选" clearable class="filter-select" @change="applyFilters">
          <el-option v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
        </el-select>
        <el-select v-model="filters.score_range" placeholder="按分数筛选" clearable class="filter-select" @change="applyFilters">
          <el-option label="0-30分" value="0-30" />
          <el-option label="30-60分" value="30-60" />
          <el-option label="60-80分" value="60-80" />
        </el-select>
        <el-select v-model="filters.sort" placeholder="排序方式" class="filter-select" @change="applyFilters">
          <el-option label="最近收录" value="added_desc" />
          <el-option label="得分最低" value="score_asc" />
        </el-select>
      </div>
    </div>

    <!-- Empty state -->
    <div v-if="wrongQuestions.length === 0 && !loading" class="empty-state">
      <div class="empty-emoji">&#127881;</div>
      <div class="empty-text">错题本为空，继续保持！</div>
    </div>

    <!-- Question list -->
    <div v-else>
      <div v-for="wq in wrongQuestions" :key="wq.id" class="wrong-card hover-lift">
        <div class="wrong-card-body">
          <div class="wrong-card-content">
            <div class="wrong-title">
              {{ wq.question?.title }}
            </div>
            <el-tag v-if="wq.question?.category" size="small" class="wrong-category-tag">
              {{ wq.question.category.name }}
            </el-tag>

            <div v-if="wq.last_user_answer" class="answer-section">
              <div class="answer-label">上次回答：</div>
              <div class="answer-preview">
                {{ wq.last_user_answer.slice(0, 200) }}{{ wq.last_user_answer.length > 200 ? '...' : '' }}
              </div>
            </div>

            <div v-if="wq.last_ai_feedback" class="feedback-section">
              <div class="feedback-header">
                <span class="answer-label">AI 反馈：</span>
                <el-button
                  link
                  size="small"
                  @click="toggleFeedback(wq.id)"
                  class="feedback-toggle"
                >
                  {{ isFeedbackExpanded(wq.id) ? '收起' : '展开全文' }}
                </el-button>
              </div>
              <div
                class="feedback-content"
                :class="{ 'feedback-expanded': isFeedbackExpanded(wq.id) }"
              >
                {{ isFeedbackExpanded(wq.id) ? wq.last_ai_feedback : (wq.last_ai_feedback.slice(0, 150) + (wq.last_ai_feedback.length > 150 ? '...' : '')) }}
              </div>
            </div>

            <div class="wrong-meta">
              收录时间：{{ wq.added_at?.slice(0, 10) }}
              <span v-if="wq.last_score > 0" class="wrong-score">
                上次得分：<span :style="{ color: scoreColor(wq.last_score) }">{{ wq.last_score }}分</span>
              </span>
            </div>
          </div>

          <div class="wrong-actions">
            <el-button type="primary" size="small" @click="handleRetry(wq)">
              重新挑战
            </el-button>
            <el-button size="small" @click="handleRemove(wq.id)">
              移除
            </el-button>
          </div>
        </div>
      </div>

      <div class="pagination-wrapper">
        <el-pagination
          :current-page="filters.page"
          :page-size="filters.page_size"
          :total="total"
          layout="total, prev, pager, next"
          @current-change="handlePageChange"
        />
      </div>
    </div>

    <!-- Error Pattern Analysis Dialog -->
    <el-dialog v-model="showPatternDialog" title="AI 错误模式分析" width="650px">
      <div v-if="patternLoading" style="text-align: center; padding: 40px;">
        <el-icon class="is-loading" style="font-size: 32px;"><Loading /></el-icon>
        <div style="margin-top: 8px; color: var(--color-text-tertiary);">AI 正在分析你的错误模式...</div>
      </div>
      <div v-else-if="patternAnalysis" style="padding: 8px 0;">
        <!-- Summary -->
        <div v-if="patternAnalysis.summary" style="background: var(--color-bg-tertiary); padding: 16px; border-radius: 8px; margin-bottom: 16px; line-height: 1.6;">
          {{ patternAnalysis.summary }}
        </div>

        <!-- Top weakness -->
        <div v-if="patternAnalysis.top_weakness" style="margin-bottom: 16px; padding: 12px; border-left: 4px solid var(--color-danger); background: rgba(var(--color-danger-rgb, 245, 108, 108), 0.05); border-radius: 0 8px 8px 0;">
          <div style="font-weight: 600; color: var(--color-danger); margin-bottom: 4px;">最需加强</div>
          <div>{{ patternAnalysis.top_weakness }}</div>
        </div>

        <!-- Error patterns -->
        <div v-if="patternAnalysis.patterns?.length" style="margin-bottom: 16px;">
          <h4>错误类型分布</h4>
          <div v-for="p in patternAnalysis.patterns" :key="p.type" style="padding: 12px; border: 1px solid var(--color-border); border-radius: 8px; margin-bottom: 8px;">
            <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 4px;">
              <el-tag type="danger" size="small">{{ p.type }}</el-tag>
              <span style="font-size: 13px; color: var(--color-text-tertiary);">{{ p.count }} 次</span>
            </div>
            <div style="font-size: 13px; color: var(--color-text-secondary);">{{ p.description }}</div>
            <div v-if="p.examples?.length" style="margin-top: 6px; display: flex; gap: 4px; flex-wrap: wrap;">
              <el-tag v-for="ex in p.examples.slice(0, 3)" :key="ex" type="info" size="small">{{ ex }}</el-tag>
            </div>
          </div>
        </div>

        <!-- Confused pairs -->
        <div v-if="patternAnalysis.confused_pairs?.length">
          <h4>易混淆概念对</h4>
          <div v-for="pair in patternAnalysis.confused_pairs" :key="pair.concept_a + pair.concept_b"
            style="padding: 12px; border: 1px solid var(--color-warning); border-radius: 8px; margin-bottom: 8px; background: rgba(var(--color-warning-rgb, 230, 162, 60), 0.05);">
            <div style="display: flex; gap: 8px; align-items: center; margin-bottom: 6px;">
              <el-tag type="warning">{{ pair.concept_a }}</el-tag>
              <span style="color: var(--color-text-tertiary);">vs</span>
              <el-tag type="warning">{{ pair.concept_b }}</el-tag>
            </div>
            <div style="font-size: 13px; color: var(--color-text-secondary);">{{ pair.suggestion }}</div>
          </div>
        </div>
      </div>
    </el-dialog>

    <!-- Training Setup Dialog -->
    <el-dialog v-model="showTrainingDialog" title="🔥 错题专项特训" width="400px">
      <el-form label-width="80px">
        <el-form-item label="特训范围">
          <el-select v-model="trainingForm.category_id" placeholder="全部错题" clearable style="width: 100%;">
            <el-option v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="题目数量">
          <el-radio-group v-model="trainingForm.limit">
            <el-radio-button :value="5">5题</el-radio-button>
            <el-radio-button :value="10">10题</el-radio-button>
            <el-radio-button :value="20">20题</el-radio-button>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <div style="color: var(--color-text-tertiary); font-size: 12px; margin-top: 16px; text-align: center;">
        说明：特训模式默认使用"默写"形式，根据得分优先抽取最薄弱的题目。答对后会自动从错题本移除。
      </div>
      <template #footer>
        <el-button @click="showTrainingDialog = false">取消</el-button>
        <el-button type="primary" :loading="trainingLoading" @click="startTraining">开始特训</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.stats-row {
  display: flex;
  gap: var(--space-4);
  flex-wrap: wrap;
  background: var(--color-bg-card);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  padding: var(--space-5);
  margin-bottom: var(--space-4);
  box-shadow: var(--shadow-sm);
}

.stats-item {
  flex: 1;
  min-width: 200px;
}

.stats-label {
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
  margin-bottom: var(--space-1);
}

.stats-value {
  font-size: var(--text-2xl);
  font-weight: var(--font-semibold);
  letter-spacing: var(--tracking-tight);
}

.stats-value.danger {
  color: var(--color-danger);
}

.stats-value.warning {
  color: var(--color-warning);
}

.stats-value.accent {
  color: var(--color-accent);
  font-size: var(--text-lg);
}

.stats-sub {
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
  margin-left: var(--space-1);
}

.filter-card {
  background: var(--color-bg-card);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  padding: var(--space-5);
  margin-bottom: var(--space-4);
  box-shadow: var(--shadow-sm);
}

.filter-bar {
  display: flex;
  gap: var(--space-3);
  align-items: center;
  flex-wrap: wrap;
}

.filter-select {
  width: 180px;
}

.empty-state {
  text-align: center;
  color: var(--color-text-tertiary);
  padding: var(--space-16) 0;
}

.empty-emoji {
  font-size: 48px;
  margin-bottom: var(--space-3);
}

.empty-text {
  font-size: var(--text-lg);
  color: var(--color-text-secondary);
}

.wrong-card {
  background: var(--color-bg-card);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  padding: var(--space-5);
  margin-bottom: var(--space-3);
  box-shadow: var(--shadow-sm);
}

.wrong-card-body {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
}

.wrong-card-content {
  flex: 1;
}

.wrong-title {
  font-weight: var(--font-semibold);
  font-size: var(--text-base);
  color: var(--color-text-primary);
  margin-bottom: var(--space-2);
}

.wrong-category-tag {
  margin-bottom: var(--space-2);
}

.answer-section {
  margin-top: var(--space-2);
}

.answer-label {
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  margin-bottom: var(--space-1);
}

.answer-preview {
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
  background: var(--color-bg-tertiary);
  padding: var(--space-2) var(--space-3);
  border-radius: var(--radius-sm);
  max-height: 80px;
  overflow: hidden;
}

.feedback-section {
  margin-top: var(--space-2);
}

.feedback-header {
  display: flex;
  align-items: center;
  gap: var(--space-2);
}

.feedback-toggle {
  padding: 0;
  height: auto;
  font-size: var(--text-xs);
}

.feedback-content {
  font-size: var(--text-sm);
  color: var(--color-danger);
  white-space: pre-wrap;
  max-height: 60px;
  overflow: hidden;
  transition: max-height var(--duration-normal) var(--ease-out);
}

.feedback-content.feedback-expanded {
  max-height: none;
  overflow: visible;
}

.wrong-meta {
  margin-top: var(--space-2);
  font-size: var(--text-xs);
  color: var(--color-text-quaternary);
}

.wrong-score {
  margin-left: var(--space-3);
}

.wrong-actions {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
  margin-left: var(--space-4);
}

.pagination-wrapper {
  margin-top: var(--space-4);
  display: flex;
  justify-content: flex-end;
}

@media (max-width: 768px) {
  .stats-row {
    flex-direction: column;
  }
  .filter-bar {
    flex-direction: column;
  }
  .filter-select {
    width: 100%;
  }
  .wrong-card-body {
    flex-direction: column;
  }
  .wrong-actions {
    flex-direction: row;
    margin-left: 0;
    margin-top: var(--space-3);
  }
  .pagination-wrapper {
    justify-content: center;
  }
}
</style>
