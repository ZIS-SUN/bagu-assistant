<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getQuestions, getCategories, createCategory, createQuestion, updateQuestion, deleteQuestion, importQuestions } from '@/api'

interface Question {
  id: number
  category_id: number
  title: string
  answer: string
  difficulty: number
  tags: string
  source: string
  mastery_level: number
  category?: { id: number; name: string }
}

interface Category {
  id: number
  name: string
}

const questions = ref<Question[]>([])
const categories = ref<Category[]>([])
const total = ref(0)
const loading = ref(false)
const dialogVisible = ref(false)
const importDialogVisible = ref(false)
const isEdit = ref(false)

const filters = ref({
  keyword: '',
  category_id: '',
  difficulty: '',
  mastery_level: '',
  page: 1,
  page_size: 20,
})

const form = ref({
  id: 0,
  category_id: 0 as number | string,
  title: '',
  answer: '',
  difficulty: 1,
  tags: '',
  source: '',
})

const importJson = ref('')
const importPreview = ref<any>(null)
const importStep = ref(0) // 0=select file, 1=preview/edit, 2=result
const importResult = ref<any>(null)
const importDuplicates = ref<string[]>([])
const submitting = ref(false)
const importing = ref(false)

const masteryLabels: Record<number, string> = { 0: '未学', 1: '生疏', 2: '熟悉', 3: '掌握' }
const difficultyLabels: Record<number, string> = { 1: '简单', 2: '较易', 3: '中等', 4: '较难', 5: '困难' }

// Undo delete mechanism
interface UndoItem {
  question: Question
  timer: ReturnType<typeof setTimeout> | undefined
}
const undoQueue = ref<UndoItem[]>([])
const undoVisible = ref(false)
const undoPendingTitle = ref('')

function showUndoToast(question: Question) {
  // Clear any previous undo for same item
  const existingIdx = undoQueue.value.findIndex(u => u.question.id === question.id)
  if (existingIdx >= 0) {
    const item = undoQueue.value[existingIdx]
    if (item && item.timer) clearTimeout(item.timer)
    undoQueue.value.splice(existingIdx, 1)
  }

  const timer = setTimeout(async () => {
    // Time expired — actually delete
    const idx = undoQueue.value.findIndex(u => u.question.id === question.id)
    if (idx >= 0) {
      undoQueue.value.splice(idx, 1)
    }
    try {
      await deleteQuestion(question.id)
      loadQuestions()
    } catch (e: any) {
      ElMessage.error(e.response?.data?.error ?? '删除失败')
      // Restore question into list
      questions.value.unshift(question)
    }
    if (undoQueue.value.length === 0) undoVisible.value = false
  }, 4000)

  undoQueue.value.push({ question, timer })
  undoPendingTitle.value = question.title
  undoVisible.value = true

  // Optimistically remove from displayed list
  const idx = questions.value.findIndex(q => q.id === question.id)
  if (idx >= 0) questions.value.splice(idx, 1)
  total.value = Math.max(0, total.value - 1)
}

function undoDelete() {
  const item = undoQueue.value.pop()
  if (!item) return
  clearTimeout(item.timer)
  // Restore question to list
  questions.value.unshift(item.question)
  total.value++
  if (undoQueue.value.length === 0) undoVisible.value = false
  ElMessage.success('已撤销删除')
}

onUnmounted(() => {
  // Execute all pending deletes immediately on unmount
  undoQueue.value.forEach(async (item) => {
    clearTimeout(item.timer)
    try { await deleteQuestion(item.question.id) } catch { /* ignore */ }
  })
  undoQueue.value = []
})

async function loadQuestions() {
  loading.value = true
  try {
    const { data } = await getQuestions(filters.value)
    questions.value = data.data
    total.value = data.total
  } finally {
    loading.value = false
  }
}

async function loadCategories() {
  const { data } = await getCategories()
  categories.value = data.data
}

function applyFilters() {
  filters.value.page = 1
  loadQuestions()
}

function openCreate() {
  isEdit.value = false
  form.value = { id: 0, category_id: 0, title: '', answer: '', difficulty: 1, tags: '', source: '' }
  dialogVisible.value = true
}

function openEdit(q: Question) {
  isEdit.value = true
  form.value = { ...q }
  dialogVisible.value = true
}

async function submitForm() {
  if (!form.value.title.trim() || !form.value.answer.trim()) {
    ElMessage.warning('题目和答案不能为空')
    return
  }
  submitting.value = true
  try {
    let categoryId = form.value.category_id
    if (typeof categoryId === 'string') {
      const name = categoryId.trim()
      if (name) {
        const existing = categories.value.find(c => c.name === name)
        if (existing) {
          categoryId = existing.id
        } else {
          const { data } = await createCategory({ name })
          categoryId = data.data.id
          await loadCategories()
        }
      } else {
        categoryId = 0
      }
    }

    const payload = { ...form.value, category_id: categoryId }
    if (isEdit.value) {
      await updateQuestion(form.value.id, payload)
      ElMessage.success('更新成功')
    } else {
      await createQuestion(payload)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    loadQuestions()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error ?? '操作失败')
  } finally {
    submitting.value = false
  }
}

function handleDelete(id: number) {
  const question = questions.value.find(q => q.id === id)
  if (!question) return
  showUndoToast(question)
}

async function loadAllQuestionTitles(): Promise<string[]> {
  const pageSize = 100
  const titles: string[] = []
  let page = 1
  let total = 0

  while (page <= 200) {
    const { data } = await getQuestions({ page, page_size: pageSize })
    const list = data.data ?? []
    total = data.total ?? total
    titles.push(...list.map((q: any) => String(q.title ?? '').trim().toLowerCase()))
    if (list.length < pageSize || titles.length >= total) break
    page++
  }

  return titles
}

async function parseImportJson() {
  try {
    const parsed = JSON.parse(importJson.value)
    importPreview.value = parsed

    // Dedup detection: fetch all questions to compare (not just current page)
    let existingTitles: string[] = []
    try {
      existingTitles = await loadAllQuestionTitles()
    } catch {
      existingTitles = questions.value.map(q => String(q.title ?? '').trim().toLowerCase())
    }
    const dupes: string[] = []
    for (const q of (parsed.questions ?? [])) {
      const title = String(q?.title ?? '').trim()
      if (title && existingTitles.some(t => t === title.toLowerCase())) {
        dupes.push(title)
      }
    }
    importDuplicates.value = dupes

    importStep.value = 1
    ElMessage.success(`解析成功，共 ${parsed.questions?.length ?? 0} 道题`)
  } catch {
    ElMessage.error('JSON 格式错误')
    importPreview.value = null
  }
}

async function submitImport() {
  if (!importPreview.value) {
    ElMessage.warning('请先解析 JSON')
    return
  }
  importing.value = true
  try {
    const { data } = await importQuestions(importPreview.value)
    importResult.value = data
    importStep.value = 2
    ElMessage.success(`导入成功：${data.imported} 道题`)
    loadQuestions()
    loadCategories()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error ?? '导入失败')
  } finally {
    importing.value = false
  }
}

function resetImport() {
  importStep.value = 0
  importJson.value = ''
  importPreview.value = null
  importResult.value = null
  importDuplicates.value = []
}

function openImportDialog() {
  resetImport()
  importDialogVisible.value = true
}

function handleFileUpload(file: any) {
  const reader = new FileReader()
  reader.onload = (e) => {
    importJson.value = e.target?.result as string
    parseImportJson()
  }
  reader.readAsText(file.raw)
}

function handlePageChange(page: number) {
  filters.value.page = page
  loadQuestions()
}

onMounted(() => {
  loadQuestions()
  loadCategories()
})
</script>

<template>
  <div class="page-container">
    <div class="page-header">
      <h2>题库管理</h2>
      <div class="header-actions">
        <el-button type="primary" @click="openCreate">
          <el-icon><Plus /></el-icon> 添加题目
        </el-button>
        <el-button type="success" @click="openImportDialog">
          <el-icon><Upload /></el-icon> 批量导入
        </el-button>
      </div>
    </div>

    <!-- Filters -->
    <div class="filter-card">
      <div class="filter-bar">
        <el-input v-model="filters.keyword" placeholder="搜索题目..." clearable class="filter-input" @clear="applyFilters" @keyup.enter="applyFilters" />
        <el-select v-model="filters.category_id" placeholder="分类" clearable class="filter-select" @change="applyFilters">
          <el-option v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
        </el-select>
        <el-select v-model="filters.difficulty" placeholder="难度" clearable class="filter-select-sm" @change="applyFilters">
          <el-option v-for="i in 5" :key="i" :label="difficultyLabels[i]" :value="i" />
        </el-select>
        <el-select v-model="filters.mastery_level" placeholder="掌握度" clearable class="filter-select-sm" @change="applyFilters">
          <el-option label="未学" :value="0" />
          <el-option label="生疏" :value="1" />
          <el-option label="熟悉" :value="2" />
          <el-option label="掌握" :value="3" />
        </el-select>
        <el-button type="primary" @click="applyFilters">搜索</el-button>
      </div>
    </div>

    <!-- Table -->
    <div class="table-card">
      <el-table :data="questions" v-loading="loading" stripe style="width: 100%">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column label="题目" min-width="300">
          <template #default="{ row }">
            <div class="question-title">{{ row.title }}</div>
          </template>
        </el-table-column>
        <el-table-column label="分类" width="120">
          <template #default="{ row }">
            <el-tag v-if="row.category" size="small">{{ row.category.name }}</el-tag>
            <span v-else class="text-muted">-</span>
          </template>
        </el-table-column>
        <el-table-column label="难度" width="80" align="center">
          <template #default="{ row }">
            <el-rate v-model="row.difficulty" disabled :max="5" size="small" />
          </template>
        </el-table-column>
        <el-table-column label="掌握度" width="80" align="center">
          <template #default="{ row }">
            <span :class="'mastery-badge mastery-' + row.mastery_level">
              {{ masteryLabels[row.mastery_level] }}
            </span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150" align="center">
          <template #default="{ row }">
            <el-button size="small" type="primary" link @click="openEdit(row)">编辑</el-button>
            <el-button size="small" type="danger" link @click="handleDelete(row.id)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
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

    <!-- Create/Edit Dialog -->
    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑题目' : '添加题目'" width="700px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="分类">
          <el-select v-model="form.category_id" placeholder="选择分类" filterable allow-create style="width: 100%;">
            <el-option v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="题目">
          <el-input v-model="form.title" type="textarea" :rows="3" placeholder="输入题目" />
        </el-form-item>
        <el-form-item label="答案">
          <el-input v-model="form.answer" type="textarea" :rows="8" placeholder="输入标准答案（支持 Markdown）" />
        </el-form-item>
        <el-form-item label="难度">
          <el-rate v-model="form.difficulty" :max="5" show-text :texts="['简单', '较易', '中等', '较难', '困难']" />
        </el-form-item>
        <el-form-item label="标签">
          <el-input v-model="form.tags" placeholder="多个标签用逗号分隔，如：集合,HashMap" />
        </el-form-item>
        <el-form-item label="来源">
          <el-input v-model="form.source" placeholder="题目来源（可选）" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submitForm">{{ isEdit ? '保存' : '创建' }}</el-button>
      </template>
    </el-dialog>

    <!-- Import Dialog - 3 Step Flow -->
    <el-dialog v-model="importDialogVisible" title="批量导入题库" width="750px" :close-on-click-modal="false">
      <el-steps :active="importStep" finish-status="success" class="import-steps">
        <el-step title="选择文件" />
        <el-step title="预览确认" />
        <el-step title="导入结果" />
      </el-steps>

      <!-- Step 0: Select file -->
      <div v-if="importStep === 0">
        <el-alert type="info" :closable="false" class="import-alert">
          <template #title>JSON 格式说明</template>
          <pre class="json-preview">{{ `{
  "category": "分类名称",
  "questions": [
    { "title": "题目", "answer": "答案", "difficulty": 3, "tags": ["标签1"] }
  ]
}` }}</pre>
        </el-alert>
        <el-upload :auto-upload="false" accept=".json" :show-file-list="false" @change="handleFileUpload" drag class="import-upload">
          <el-icon class="upload-icon"><Upload /></el-icon>
          <div class="upload-text">拖拽文件到此处，或点击选择</div>
        </el-upload>
        <el-divider>或直接粘贴 JSON</el-divider>
        <el-input v-model="importJson" type="textarea" :rows="8" placeholder="粘贴 JSON 内容..." />
        <div class="import-action-row">
          <el-button type="primary" @click="parseImportJson" :disabled="!importJson.trim()">解析预览</el-button>
        </div>
      </div>

      <!-- Step 1: Preview & Edit -->
      <div v-if="importStep === 1 && importPreview">
        <el-alert type="success" :closable="false" class="import-alert">
          分类：{{ importPreview.category }} | 题目数量：{{ importPreview.questions?.length ?? 0 }}
        </el-alert>

        <el-alert v-if="importDuplicates.length > 0" type="warning" :closable="false" class="import-alert">
          <template #title>检测到 {{ importDuplicates.length }} 道可能重复的题目</template>
          <div class="duplicate-list">
            <span v-for="(d, i) in importDuplicates.slice(0, 5)" :key="i">{{ d }}{{ i < importDuplicates.length - 1 ? '、' : '' }}</span>
            <span v-if="importDuplicates.length > 5"> 等...</span>
          </div>
        </el-alert>

        <el-table :data="importPreview.questions" class="import-table" max-height="350">
          <el-table-column type="index" label="#" width="50" />
          <el-table-column label="题目" min-width="250">
            <template #default="{ row }">
              <el-input v-model="row.title" size="small" />
            </template>
          </el-table-column>
          <el-table-column label="难度" width="100">
            <template #default="{ row }">
              <el-input-number v-model="row.difficulty" :min="1" :max="5" size="small" controls-position="right" />
            </template>
          </el-table-column>
          <el-table-column label="操作" width="70" align="center">
            <template #default="{ $index }">
              <el-button type="danger" link size="small" @click="importPreview.questions.splice($index, 1)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>

        <div class="import-nav-row">
          <el-button @click="importStep = 0">上一步</el-button>
          <el-button type="primary" :loading="importing" @click="submitImport" :disabled="!importPreview.questions?.length">确认导入 ({{ importPreview.questions?.length ?? 0 }} 题)</el-button>
        </div>
      </div>

      <!-- Step 2: Result -->
      <div v-if="importStep === 2">
        <el-result icon="success" title="导入完成">
          <template #sub-title>
            <div class="import-result-info">
              <div>成功导入: <strong>{{ importResult?.imported ?? 0 }}</strong> 道题</div>
              <div>目标分类: <strong>{{ importResult?.category ?? '-' }}</strong></div>
            </div>
          </template>
          <template #extra>
            <el-button type="primary" @click="importDialogVisible = false">完成</el-button>
            <el-button @click="resetImport">继续导入</el-button>
          </template>
        </el-result>
      </div>
    </el-dialog>

    <!-- Undo Delete Toast -->
    <transition name="undo-slide">
      <div v-if="undoVisible" class="undo-toast">
        <span class="undo-text">已删除「{{ undoPendingTitle.slice(0, 20) }}{{ undoPendingTitle.length > 20 ? '...' : '' }}」</span>
        <button class="undo-btn" @click="undoDelete">撤销</button>
      </div>
    </transition>
  </div>
</template>

<style scoped>
.header-actions {
  display: flex;
  gap: var(--space-2);
}

.filter-card {
  background: var(--color-bg-card);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  padding: var(--space-5);
  margin-bottom: var(--space-4);
  box-shadow: var(--shadow-3d-card);
  transition: transform var(--duration-normal) cubic-bezier(0.34, 1.56, 0.64, 1), box-shadow var(--duration-normal) cubic-bezier(0.34, 1.56, 0.64, 1);
}
.filter-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 16px 40px rgba(0,0,0,0.08), 0 4px 12px rgba(0,0,0,0.03);
}

.filter-bar {
  display: flex;
  gap: var(--space-3);
  flex-wrap: wrap;
  align-items: center;
}

.filter-input {
  width: 240px;
}

.filter-select {
  width: 150px;
}

.filter-select-sm {
  width: 120px;
}

.table-card {
  background: var(--color-bg-card);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  padding: var(--space-6);
  box-shadow: var(--shadow-3d-card);
}

.question-title {
  font-weight: var(--font-medium);
  color: var(--color-text-primary);
}

.text-muted {
  color: var(--color-text-tertiary);
}

.pagination-wrapper {
  margin-top: var(--space-4);
  display: flex;
  justify-content: flex-end;
}

.import-steps {
  margin-bottom: var(--space-6);
}

.import-alert {
  margin-bottom: var(--space-4);
}

.json-preview {
  font-size: var(--text-xs);
  margin-top: var(--space-2);
  font-family: var(--font-mono);
}

.import-upload {
  margin-bottom: var(--space-4);
}

.upload-icon {
  font-size: 40px;
  color: var(--color-text-tertiary);
}

.upload-text {
  margin-top: var(--space-2);
  color: var(--color-text-secondary);
}

.import-action-row {
  margin-top: var(--space-3);
  text-align: right;
}

.duplicate-list {
  font-size: var(--text-xs);
  margin-top: var(--space-1);
}

.import-table {
  margin-top: var(--space-2);
}

.import-nav-row {
  margin-top: var(--space-4);
  display: flex;
  justify-content: space-between;
}

.import-result-info {
  line-height: 2;
}

/* Undo Toast */
.undo-toast {
  position: fixed;
  bottom: 32px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 9000;
  display: flex;
  align-items: center;
  gap: var(--space-4);
  padding: var(--space-3) var(--space-5);
  background: var(--color-text-primary);
  color: var(--color-bg-primary);
  border-radius: var(--radius-lg);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.2);
  font-size: var(--text-sm);
  white-space: nowrap;
}

.undo-text {
  opacity: 0.85;
}

.undo-btn {
  background: transparent;
  border: none;
  color: var(--color-warning);
  font-weight: var(--font-semibold);
  font-size: var(--text-sm);
  cursor: pointer;
  padding: 0;
  text-decoration: underline;
}

.undo-slide-enter-active,
.undo-slide-leave-active {
  transition: opacity 0.3s ease, transform 0.3s ease;
}

.undo-slide-enter-from,
.undo-slide-leave-to {
  opacity: 0;
  transform: translateX(-50%) translateY(16px);
}
</style>
