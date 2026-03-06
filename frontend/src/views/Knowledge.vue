<script setup lang="ts">
import { ref, onMounted, onUnmounted, nextTick } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getArticles, getCategories, createCategory, createArticle, updateArticle, deleteArticle, importArticles, getCategoryTree, getStats, generateQuestions, importQuestions } from '@/api'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import hljs from 'highlight.js/lib/core'
import bash from 'highlight.js/lib/languages/bash'
import cpp from 'highlight.js/lib/languages/cpp'
import go from 'highlight.js/lib/languages/go'
import java from 'highlight.js/lib/languages/java'
import javascript from 'highlight.js/lib/languages/javascript'
import json from 'highlight.js/lib/languages/json'
import python from 'highlight.js/lib/languages/python'
import sql from 'highlight.js/lib/languages/sql'
import typescript from 'highlight.js/lib/languages/typescript'
import xml from 'highlight.js/lib/languages/xml'
import 'highlight.js/styles/github.css'
import echarts, { type EChartsType } from '@/utils/echarts'

function cssVar(name: string): string {
  return getComputedStyle(document.documentElement).getPropertyValue(name).trim()
}

function escapeHtml(value: string): string {
  return value
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

const renderer = new marked.Renderer()
hljs.registerLanguage('bash', bash)
hljs.registerLanguage('sh', bash)
hljs.registerLanguage('shell', bash)
hljs.registerLanguage('cpp', cpp)
hljs.registerLanguage('go', go)
hljs.registerLanguage('java', java)
hljs.registerLanguage('javascript', javascript)
hljs.registerLanguage('js', javascript)
hljs.registerLanguage('json', json)
hljs.registerLanguage('python', python)
hljs.registerLanguage('py', python)
hljs.registerLanguage('sql', sql)
hljs.registerLanguage('typescript', typescript)
hljs.registerLanguage('ts', typescript)
hljs.registerLanguage('xml', xml)
hljs.registerLanguage('html', xml)

renderer.code = function ({ text, lang }: { text: string; lang?: string }) {
  let highlighted: string
  if (lang && hljs.getLanguage(lang)) {
    highlighted = hljs.highlight(text, { language: lang }).value
  } else {
    highlighted = hljs.highlightAuto(text).value
  }
  return `<pre><code class="hljs${lang ? ` language-${lang}` : ''}">${highlighted}</code></pre>`
}
marked.setOptions({ renderer })

interface Article {
  id: number
  category_id: number
  title: string
  content: string
  tags: string
  category?: { id: number; name: string }
}

const articles = ref<Article[]>([])
const categories = ref<any[]>([])
const categoryTree = ref<any[]>([])
const total = ref(0)
const loading = ref(false)
const dialogVisible = ref(false)
const importDialogVisible = ref(false)
const detailVisible = ref(false)
const treeVisible = ref(false)
const graphVisible = ref(false)
const isEdit = ref(false)
const currentArticle = ref<Article | null>(null)

// Knowledge graph
const graphChartRef = ref<HTMLElement | null>(null)
let graphChartInstance: EChartsType | null = null
const graphNodeQuestions = ref<any[]>([])
const graphNodeDialogVisible = ref(false)
const graphNodeName = ref('')

const filters = ref({ keyword: '', category_id: '', page: 1, page_size: 20 })

const form = ref({ id: 0, category_id: 0 as number | string, title: '', content: '', tags: '' })
const importJson = ref('')
const importPreview = ref<any>(null)

// AI auto question generation
const autoGenVisible = ref(false)
const autoGenArticle = ref<any>(null)
const autoGenCount = ref(5)
const autoGenMinDiff = ref(1)
const autoGenMaxDiff = ref(5)
const autoGenLoading = ref(false)
const autoGenResult = ref<any[]>([])
const confirmingAutoGen = ref(false)

async function openAutoGen(article: any) {
  autoGenArticle.value = article
  autoGenResult.value = []
  autoGenVisible.value = true
}

async function doAutoGen() {
  if (!autoGenArticle.value) return
  autoGenLoading.value = true
  autoGenResult.value = []
  try {
    const { data } = await generateQuestions({
      content: autoGenArticle.value.content,
      count: autoGenCount.value,
      min_difficulty: autoGenMinDiff.value,
      max_difficulty: autoGenMaxDiff.value,
    })
    try {
      autoGenResult.value = JSON.parse(data.questions)
    } catch {
      ElMessage.error('AI 返回格式异常，请重试')
    }
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error ?? 'AI 出题失败')
  } finally {
    autoGenLoading.value = false
  }
}

async function confirmAutoGen() {
  if (autoGenResult.value.length === 0) return
  confirmingAutoGen.value = true
  try {
    const category = autoGenArticle.value?.category?.name ?? '未分类'
    await importQuestions({
      category,
      questions: autoGenResult.value,
    })
    ElMessage.success(`已导入 ${autoGenResult.value.length} 道题到题库`)
    autoGenVisible.value = false
    autoGenResult.value = []
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error ?? '导入失败')
  } finally {
    confirmingAutoGen.value = false
  }
}

function renderMarkdown(content: string): string {
  const html = marked(content) as string
  return DOMPurify.sanitize(html)
}

async function loadArticles() {
  loading.value = true
  try {
    const { data } = await getArticles(filters.value)
    articles.value = data.data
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
  loadArticles()
}

async function loadTree(openDialog = true) {
  const { data } = await getCategoryTree()
  categoryTree.value = data.data
  if (openDialog) treeVisible.value = true
}

function openCreate() {
  isEdit.value = false
  form.value = { id: 0, category_id: 0, title: '', content: '', tags: '' }
  dialogVisible.value = true
}

function openEdit(a: Article) {
  isEdit.value = true
  form.value = { ...a }
  dialogVisible.value = true
}

function openDetail(a: Article) {
  currentArticle.value = a
  detailVisible.value = true
}

async function submitForm() {
  if (!form.value.title.trim() || !form.value.content.trim()) {
    ElMessage.warning('标题和内容不能为空')
    return
  }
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
      await updateArticle(form.value.id, payload)
      ElMessage.success('更新成功')
    } else {
      await createArticle(payload)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    loadArticles()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error ?? '保存失败')
  }
}

async function handleDelete(id: number) {
  try {
    await ElMessageBox.confirm('确定删除此文章？', '删除确认', { type: 'warning' })
  } catch { return }
  try {
    await deleteArticle(id)
    ElMessage.success('删除成功')
    loadArticles()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error ?? '删除失败')
  }
}

function parseImportJson() {
  try {
    const parsed = JSON.parse(importJson.value)
    importPreview.value = parsed
    ElMessage.success(`解析成功，共 ${parsed.articles?.length ?? 0} 篇文章`)
  } catch {
    ElMessage.error('JSON 格式错误')
  }
}

async function submitImport() {
  if (!importPreview.value) return
  try {
    const { data } = await importArticles(importPreview.value)
    ElMessage.success(`导入成功：${data.imported} 篇文章`)
    importDialogVisible.value = false
    importJson.value = ''
    importPreview.value = null
    loadArticles()
    loadCategories()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error ?? '导入失败')
  }
}

function handleFileUpload(file: any) {
  const reader = new FileReader()
  reader.onload = (e) => {
    importJson.value = e.target?.result as string
    parseImportJson()
  }
  reader.readAsText(file.raw)
}

async function openGraph() {
  graphVisible.value = true
  await nextTick()
  renderKnowledgeGraph()
}

async function renderKnowledgeGraph() {
  if (!graphChartRef.value) return
  // Dispose previous instance to prevent memory leak
  if (graphChartInstance) {
    graphChartInstance.dispose()
    graphChartInstance = null
  }
  const chart = echarts.init(graphChartRef.value)
  graphChartInstance = chart

  // Get stats for category mastery data
  let catMastery: any[] = []
  try {
    const { data } = await getStats()
    catMastery = data.category_mastery ?? []
  } catch { /* ignore */ }

  const tree = categoryTree.value.length > 0 ? categoryTree.value : []
  if (tree.length === 0) {
    await loadTree(false)
  }
  const treeData = categoryTree.value

  // Build nodes from categories
  const nodes: any[] = []
  const masteryMap: Record<string, number> = {}
  catMastery.forEach((cm: any) => {
    masteryMap[cm.category_name] = cm.rate
  })

  function getMasteryColor(rate: number) {
    if (rate >= 70) return cssVar('--color-success')
    if (rate >= 40) return cssVar('--color-warning')
    return cssVar('--color-danger')
  }

  function addNodes(items: any[]) {
    for (const item of items) {
      const rate = masteryMap[item.name] ?? 0
      const size = Math.max(20, Math.min(60, (item.question_count || 1) * 5))
      nodes.push({
        name: item.name,
        symbolSize: size,
        itemStyle: { color: getMasteryColor(rate) },
        value: item.question_count || 0,
        label: { show: true, fontSize: 11 },
        category: item.name,
      })
      if (item.children?.length) {
        addNodes(item.children)
      }
    }
  }
  addNodes(treeData)

  // Build edges: parent-child relationships
  const edges: any[] = []
  function addEdges(items: any[]) {
    for (const item of items) {
      if (item.children?.length) {
        for (const child of item.children) {
          edges.push({ source: item.name, target: child.name })
        }
        addEdges(item.children)
      }
    }
  }
  addEdges(treeData)

  chart.setOption({
    tooltip: {
      formatter(params: any) {
        if (params.dataType === 'node') {
          const rate = masteryMap[params.name] ?? 0
          return `${escapeHtml(String(params.name ?? ''))}<br/>题目数: ${params.value}<br/>掌握率: ${Math.round(rate)}%`
        }
        return ''
      },
    },
    series: [{
      type: 'graph',
      layout: 'force',
      roam: true,
      draggable: true,
      data: nodes,
      links: edges,
      force: {
        repulsion: 300,
        edgeLength: [80, 200],
        gravity: 0.1,
      },
      lineStyle: { color: cssVar('--color-text-quaternary'), width: 1.5, curveness: 0.1 },
      emphasis: {
        focus: 'adjacency',
        lineStyle: { width: 3 },
      },
    }],
  })

  chart.on('click', (params: any) => {
    if (params.dataType === 'node') {
      graphNodeName.value = params.name
      // Find questions for this category
      const cat = categories.value.find(c => c.name === params.name)
      if (cat) {
        getArticles({ category_id: cat.id, page_size: 50 }).then(({ data }) => {
          graphNodeQuestions.value = data.data
          graphNodeDialogVisible.value = true
        }).catch(() => {
          graphNodeQuestions.value = []
          graphNodeDialogVisible.value = true
        })
      }
    }
  })
}

onMounted(() => {
  loadArticles()
  loadCategories()
})

onUnmounted(() => {
  if (graphChartInstance) {
    graphChartInstance.dispose()
    graphChartInstance = null
  }
})
</script>

<template>
  <div class="page-container">
    <div class="page-header">
      <h2>知识区</h2>
      <div class="header-actions">
        <el-button @click="loadTree()">
          <el-icon><Share /></el-icon> 知识树
        </el-button>
        <el-button type="info" @click="openGraph">
          <el-icon><Connection /></el-icon> 知识图谱
        </el-button>
        <el-button type="primary" @click="openCreate">
          <el-icon><Plus /></el-icon> 添加文章
        </el-button>
        <el-button type="success" @click="importDialogVisible = true">
          <el-icon><Upload /></el-icon> 批量导入
        </el-button>
      </div>
    </div>

    <!-- Filters -->
    <div class="filter-card">
      <div class="filter-bar">
        <el-input v-model="filters.keyword" placeholder="搜索文章..." clearable class="filter-input" @clear="applyFilters" @keyup.enter="applyFilters" />
        <el-select v-model="filters.category_id" placeholder="分类" clearable class="filter-select" @change="applyFilters">
          <el-option v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
        </el-select>
        <el-button type="primary" @click="applyFilters">搜索</el-button>
      </div>
    </div>

    <!-- Articles Grid -->
    <div class="card-grid">
      <div v-for="a in articles" :key="a.id" class="article-card hover-lift" @click="openDetail(a)">
        <div class="article-header">
          <span class="article-title">{{ a.title }}</span>
          <div class="article-actions" @click.stop>
            <el-button type="primary" link size="small" @click="openEdit(a)">编辑</el-button>
            <el-button type="danger" link size="small" @click="handleDelete(a.id)">删除</el-button>
          </div>
        </div>
        <div class="article-excerpt">
          {{ a.content.slice(0, 150) }}...
        </div>
        <div class="article-tags">
          <el-tag v-if="a.category" size="small">{{ a.category.name }}</el-tag>
          <el-tag v-for="tag in (a.tags || '').split(',').filter(Boolean)" :key="tag" size="small" type="info" class="tag-item">
            {{ tag }}
          </el-tag>
        </div>
      </div>
    </div>

    <div v-if="articles.length === 0 && !loading" class="empty-state">
      暂无知识文章，点击右上角添加
    </div>

    <!-- Detail Drawer -->
    <el-drawer v-model="detailVisible" :title="currentArticle?.title" size="60%">
      <div class="drawer-content">
        <div class="drawer-toolbar">
          <el-button type="success" @click="openAutoGen(currentArticle)">
            <el-icon><MagicStick /></el-icon> AI 自动出题
          </el-button>
        </div>
        <div v-if="currentArticle" v-html="renderMarkdown(currentArticle.content)" class="markdown-body" />
      </div>
    </el-drawer>

    <!-- AI Auto Generate Questions Dialog -->
    <el-dialog v-model="autoGenVisible" title="AI 自动出题" width="700px">
      <div v-if="autoGenResult.length === 0">
        <el-alert type="info" :closable="false" class="dialog-alert">
          AI 将从文章"{{ autoGenArticle?.title }}"中提取知识点并生成面试题
        </el-alert>
        <el-form label-width="80px">
          <el-form-item label="出题数量">
            <el-input-number v-model="autoGenCount" :min="1" :max="20" />
          </el-form-item>
          <el-form-item label="难度范围">
            <el-input-number v-model="autoGenMinDiff" :min="1" :max="5" /> —
            <el-input-number v-model="autoGenMaxDiff" :min="autoGenMinDiff" :max="5" class="diff-input-right" />
          </el-form-item>
        </el-form>
        <div class="gen-action">
          <el-button type="primary" :loading="autoGenLoading" @click="doAutoGen" size="large">
            开始生成
          </el-button>
        </div>
      </div>
      <div v-else>
        <el-alert type="success" :closable="false" class="dialog-alert">
          成功生成 {{ autoGenResult.length }} 道题，可编辑后确认导入
        </el-alert>
        <el-table :data="autoGenResult" max-height="400" style="width: 100%;">
          <el-table-column label="题目" min-width="250">
            <template #default="{ row }">{{ row.title }}</template>
          </el-table-column>
          <el-table-column label="难度" width="70" align="center">
            <template #default="{ row }">{{ row.difficulty }}</template>
          </el-table-column>
          <el-table-column label="标签" width="150">
            <template #default="{ row }">
              <el-tag v-for="t in (row.tags || [])" :key="t" size="small" class="gen-tag">{{ t }}</el-tag>
            </template>
          </el-table-column>
        </el-table>
      </div>
      <template #footer>
        <el-button @click="autoGenVisible = false">取消</el-button>
        <el-button v-if="autoGenResult.length > 0" type="primary" :loading="confirmingAutoGen" @click="confirmAutoGen">
          确认导入题库
        </el-button>
      </template>
    </el-dialog>

    <!-- Knowledge Tree Dialog -->
    <el-dialog v-model="treeVisible" title="知识树" width="700px">
      <div v-if="categoryTree.length === 0" class="tree-empty">
        暂无分类数据，请先导入题库或创建分类
      </div>
      <el-tree
        v-else
        :data="categoryTree"
        :props="{ children: 'children', label: 'name' }"
        default-expand-all
        node-key="id"
      >
        <template #default="{ data }">
          <span class="tree-node">
            <el-icon><Folder /></el-icon>
            <span>{{ data.name }}</span>
            <el-tag size="small" type="info">{{ data.question_count }} 题</el-tag>
          </span>
        </template>
      </el-tree>
    </el-dialog>

    <!-- Create/Edit Dialog -->
    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑文章' : '添加文章'" width="800px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="分类">
          <el-select v-model="form.category_id" placeholder="选择分类" filterable allow-create style="width: 100%;">
            <el-option v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="标题">
          <el-input v-model="form.title" placeholder="文章标题" />
        </el-form-item>
        <el-form-item label="内容">
          <el-input v-model="form.content" type="textarea" :rows="15" placeholder="Markdown 格式内容" />
        </el-form-item>
        <el-form-item label="标签">
          <el-input v-model="form.tags" placeholder="多个标签用逗号分隔" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitForm">{{ isEdit ? '保存' : '创建' }}</el-button>
      </template>
    </el-dialog>

    <!-- Import Dialog -->
    <el-dialog v-model="importDialogVisible" title="批量导入知识文章" width="700px">
      <el-alert type="info" :closable="false" class="dialog-alert">
        <template #title>JSON 格式</template>
        <pre class="json-preview">{{ `{
  "category": "分类名称",
  "articles": [
    { "title": "标题", "content": "Markdown内容", "tags": ["标签"] }
  ]
}` }}</pre>
      </el-alert>
      <el-upload :auto-upload="false" accept=".json" :show-file-list="false" @change="handleFileUpload">
        <el-button type="primary">选择 JSON 文件</el-button>
      </el-upload>
      <el-divider>或直接粘贴</el-divider>
      <el-input v-model="importJson" type="textarea" :rows="10" placeholder="粘贴 JSON..." />
      <div class="import-parse-row">
        <el-button @click="parseImportJson">解析预览</el-button>
      </div>
      <div v-if="importPreview" class="import-preview-result">
        <el-alert type="success" :closable="false">
          分类：{{ importPreview.category }} | 文章数量：{{ importPreview.articles?.length ?? 0 }}
        </el-alert>
      </div>
      <template #footer>
        <el-button @click="importDialogVisible = false">取消</el-button>
        <el-button type="primary" :disabled="!importPreview" @click="submitImport">确认导入</el-button>
      </template>
    </el-dialog>

    <!-- Knowledge Graph Dialog -->
    <el-dialog v-model="graphVisible" title="知识图谱" width="900px" @opened="renderKnowledgeGraph">
      <div ref="graphChartRef" class="graph-chart" />
      <div class="graph-legend">
        节点大小 = 题目数量 | 颜色: 绿色(掌握) / 黄色(一般) / 红色(薄弱) | 点击节点查看详情
      </div>
    </el-dialog>

    <!-- Graph Node Detail Dialog -->
    <el-dialog v-model="graphNodeDialogVisible" :title="`${graphNodeName} - 相关文章`" width="600px">
      <div v-if="graphNodeQuestions.length === 0" class="node-empty">
        该分类下暂无文章
      </div>
      <div v-for="a in graphNodeQuestions" :key="a.id" class="node-article" @click="openDetail(a); graphNodeDialogVisible = false">
        <div class="node-article-title">{{ a.title }}</div>
        <div class="node-article-excerpt">{{ a.content?.slice(0, 80) }}...</div>
      </div>
    </el-dialog>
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
  box-shadow: var(--shadow-sm);
}

.filter-bar {
  display: flex;
  gap: var(--space-3);
  align-items: center;
}

.filter-input {
  width: 240px;
}

.filter-select {
  width: 150px;
}

.article-card {
  background: var(--color-bg-card);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  padding: var(--space-5);
  cursor: pointer;
  box-shadow: var(--shadow-sm);
}

.article-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: var(--space-2);
}

.article-title {
  font-weight: var(--font-semibold);
  color: var(--color-text-primary);
}

.article-actions {
  flex-shrink: 0;
}

.article-excerpt {
  color: var(--color-text-secondary);
  font-size: var(--text-sm);
  line-height: var(--leading-relaxed);
  max-height: 80px;
  overflow: hidden;
}

.article-tags {
  margin-top: var(--space-2);
}

.tag-item {
  margin-left: var(--space-1);
}

.empty-state {
  text-align: center;
  color: var(--color-text-tertiary);
  padding: var(--space-16) 0;
}

.drawer-content {
  padding: 0 var(--space-4);
}

.drawer-toolbar {
  margin-bottom: var(--space-4);
  text-align: right;
}

.markdown-body {
  line-height: var(--leading-relaxed);
}

.dialog-alert {
  margin-bottom: var(--space-4);
}

.diff-input-right {
  margin-left: var(--space-2);
}

.gen-action {
  text-align: center;
  margin-top: var(--space-4);
}

.gen-tag {
  margin: 1px;
}

.tree-empty {
  text-align: center;
  color: var(--color-text-tertiary);
  padding: var(--space-5);
}

.tree-node {
  display: flex;
  align-items: center;
  gap: var(--space-2);
}

.json-preview {
  font-size: var(--text-xs);
  margin-top: var(--space-2);
  font-family: var(--font-mono);
}

.import-parse-row {
  margin-top: var(--space-3);
}

.import-preview-result {
  margin-top: var(--space-4);
}

.graph-chart {
  height: 500px;
  background: var(--color-bg-card);
  border-radius: var(--radius-lg);
}

.graph-legend {
  text-align: center;
  color: var(--color-text-tertiary);
  font-size: var(--text-xs);
  margin-top: var(--space-2);
}

.node-empty {
  text-align: center;
  color: var(--color-text-tertiary);
  padding: var(--space-5);
}

.node-article {
  padding: var(--space-2) 0;
  border-bottom: 1px solid var(--color-divider);
  cursor: pointer;
  transition: background var(--duration-fast) var(--ease-out);
}

.node-article:hover {
  background: var(--color-accent-light);
}

.node-article-title {
  font-weight: var(--font-medium);
  color: var(--color-text-primary);
}

.node-article-excerpt {
  color: var(--color-text-tertiary);
  font-size: var(--text-sm);
  margin-top: 2px;
}
</style>
