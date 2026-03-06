<script setup lang="ts">
import { ref, onMounted, onUnmounted, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getLearningPath, createLearningPathNode, deleteLearningPathNode, createLearningPathEdge, deleteLearningPathEdge, generateLearningPath, getCategories } from '@/api'
import echarts, { type EChartsType } from '@/utils/echarts'

const router = useRouter()
const chartRef = ref<HTMLElement | null>(null)
let chart: EChartsType | null = null

interface PathNode {
  id: number
  name: string
  description: string
  category_id: number
  pos_x: number
  pos_y: number
  mastery_rate: number
  total_questions: number
  mastered_questions: number
  category?: { id: number; name: string }
}

interface PathEdge {
  id: number
  from_id: number
  to_id: number
}

const nodes = ref<PathNode[]>([])
const edges = ref<PathEdge[]>([])
const recommended = ref<number[]>([])
const categories = ref<any[]>([])
const loading = ref(false)

const showAddNode = ref(false)
const newNode = ref({ name: '', description: '', category_id: 0 })

const showAddEdge = ref(false)
const newEdge = ref({ from_id: 0, to_id: 0 })

function escapeHtml(value: string): string {
  return value
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

async function loadData() {
  loading.value = true
  try {
    const [pathRes, catRes] = await Promise.all([getLearningPath(), getCategories()])
    nodes.value = pathRes.data.nodes || []
    edges.value = pathRes.data.edges || []
    recommended.value = pathRes.data.recommended || []
    categories.value = catRes.data.data || []
    await nextTick()
    renderChart()
  } catch {
    ElMessage.error('加载学习路径失败')
  } finally {
    loading.value = false
  }
}

function getNodeColor(node: PathNode): string {
  if (recommended.value.includes(node.id)) return '#E6A23C'
  if (node.mastery_rate >= 80) return '#67C23A'
  if (node.mastery_rate >= 40) return '#409EFF'
  if (node.mastery_rate > 0) return '#F56C6C'
  return '#909399'
}

function getNodeSize(node: PathNode): number {
  return Math.max(30, Math.min(60, 30 + node.total_questions))
}

function renderChart() {
  if (!chartRef.value) return
  if (chart) chart.dispose()
  chart = echarts.init(chartRef.value)

  const echartsNodes = nodes.value.map((n) => ({
    id: String(n.id),
    name: n.name,
    x: n.pos_x || Math.random() * 800,
    y: n.pos_y || Math.random() * 600,
    symbolSize: getNodeSize(n),
    itemStyle: { color: getNodeColor(n), borderColor: recommended.value.includes(n.id) ? '#E6A23C' : '#fff', borderWidth: recommended.value.includes(n.id) ? 3 : 1 },
    label: { show: true, fontSize: 12, fontWeight: recommended.value.includes(n.id) ? 'bold' : 'normal' as any },
    tooltip: { formatter: `<b>${escapeHtml(n.name)}</b><br/>掌握率: ${n.mastery_rate.toFixed(0)}%<br/>题目: ${n.mastered_questions}/${n.total_questions}${recommended.value.includes(n.id) ? '<br/><span style="color:#E6A23C">⭐ 推荐学习</span>' : ''}` },
  }))

  const echartsEdges = edges.value.map((e) => ({
    source: String(e.from_id),
    target: String(e.to_id),
  }))

  chart.setOption({
    tooltip: { trigger: 'item' },
    animationDuration: 600,
    series: [{
      type: 'graph',
      layout: 'none',
      roam: true,
      draggable: true,
      edgeSymbol: ['none', 'arrow'],
      edgeSymbolSize: [0, 12],
      data: echartsNodes,
      links: echartsEdges,
      lineStyle: { color: '#aaa', width: 2, curveness: 0.1 },
      emphasis: { focus: 'adjacency', lineStyle: { width: 4 } },
    }],
  })

  chart.on('click', (params: any) => {
    if (params.dataType === 'node') {
      const node = nodes.value.find(n => String(n.id) === params.data.id)
      if (node?.category_id) {
        router.push({ path: '/learn', query: { category_id: String(node.category_id) } })
      }
    }
  })
}

function handleResize() {
  chart?.resize()
}

async function addNode() {
  if (!newNode.value.name.trim()) {
    ElMessage.warning('请输入节点名称')
    return
  }
  try {
    await createLearningPathNode(newNode.value)
    showAddNode.value = false
    newNode.value = { name: '', description: '', category_id: 0 }
    ElMessage.success('节点已创建')
    loadData()
  } catch {
    ElMessage.error('创建节点失败')
  }
}

async function removeNode(id: number) {
  try {
    await ElMessageBox.confirm('确定删除此节点？关联的边也会被删除。', '确认')
    await deleteLearningPathNode(id)
    ElMessage.success('已删除')
    loadData()
  } catch { /* cancelled */ }
}

async function addEdge() {
  if (!newEdge.value.from_id || !newEdge.value.to_id) {
    ElMessage.warning('请选择起始和目标节点')
    return
  }
  try {
    await createLearningPathEdge(newEdge.value)
    showAddEdge.value = false
    newEdge.value = { from_id: 0, to_id: 0 }
    ElMessage.success('依赖关系已创建')
    loadData()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error ?? '创建失败')
  }
}

async function removeEdge(id: number) {
  try {
    await deleteLearningPathEdge(id)
    ElMessage.success('已删除')
    loadData()
  } catch { /* ignore */ }
}

async function autoGenerate() {
  try {
    await ElMessageBox.confirm('将根据现有分类自动生成学习路径节点（不会影响已有节点）', '自动生成')
    const { data } = await generateLearningPath()
    ElMessage.success(`已生成 ${data.created} 个节点`)
    loadData()
  } catch { /* cancelled */ }
}

onMounted(() => {
  loadData()
  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  chart?.dispose()
  chart = null
})
</script>

<template>
  <div class="page-container" v-loading="loading">
    <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px;">
      <h2 style="margin: 0;">学习路径</h2>
      <div style="display: flex; gap: 8px;">
        <el-button type="success" @click="autoGenerate">🪄 自动生成</el-button>
        <el-button type="primary" @click="showAddNode = true">+ 添加节点</el-button>
        <el-button @click="showAddEdge = true">+ 添加依赖</el-button>
      </div>
    </div>

    <!-- Legend -->
    <div style="display: flex; gap: 16px; margin-bottom: 12px; font-size: 13px; color: var(--color-text-secondary); flex-wrap: wrap;">
      <span><span style="display: inline-block; width: 12px; height: 12px; border-radius: 50%; background: #67C23A; vertical-align: middle;"></span> 已掌握 (≥80%)</span>
      <span><span style="display: inline-block; width: 12px; height: 12px; border-radius: 50%; background: #409EFF; vertical-align: middle;"></span> 学习中 (40-80%)</span>
      <span><span style="display: inline-block; width: 12px; height: 12px; border-radius: 50%; background: #F56C6C; vertical-align: middle;"></span> 薄弱 (&lt;40%)</span>
      <span><span style="display: inline-block; width: 12px; height: 12px; border-radius: 50%; background: #909399; vertical-align: middle;"></span> 未开始</span>
      <span><span style="display: inline-block; width: 14px; height: 14px; border-radius: 50%; background: #E6A23C; border: 2px solid #E6A23C; vertical-align: middle;"></span> 推荐学习</span>
    </div>

    <!-- Graph -->
    <el-card style="margin-bottom: 16px;">
      <div v-if="nodes.length === 0" style="text-align: center; padding: 40px; color: var(--color-text-tertiary);">
        <p style="font-size: 16px; margin-bottom: 12px;">还没有学习路径节点</p>
        <p>点击"自动生成"从现有分类创建，或手动添加节点</p>
      </div>
      <div v-else ref="chartRef" style="width: 100%; height: 500px;"></div>
    </el-card>

    <!-- Recommended Next -->
    <el-card v-if="recommended.length > 0" style="margin-bottom: 16px;">
      <template #header><span style="font-weight: 600;">⭐ 推荐下一步学习</span></template>
      <div style="display: flex; gap: 12px; flex-wrap: wrap;">
        <el-card
          v-for="nodeId in recommended"
          :key="nodeId"
          shadow="hover"
          style="width: 200px; cursor: pointer;"
          @click="() => { const n = nodes.find(x => x.id === nodeId); if (n?.category_id) router.push({ path: '/learn', query: { category_id: String(n.category_id) } }) }"
        >
          <div style="font-weight: 600; margin-bottom: 4px;">{{ nodes.find(n => n.id === nodeId)?.name }}</div>
          <el-progress
            :percentage="Math.round(nodes.find(n => n.id === nodeId)?.mastery_rate ?? 0)"
            :color="'#E6A23C'"
            :stroke-width="6"
          />
        </el-card>
      </div>
    </el-card>

    <!-- Node & Edge Management -->
    <el-card>
      <template #header><span style="font-weight: 600;">节点管理</span></template>
      <el-table :data="nodes" size="small" max-height="300">
        <el-table-column prop="name" label="名称" />
        <el-table-column label="关联分类">
          <template #default="{ row }">{{ row.category?.name ?? '无' }}</template>
        </el-table-column>
        <el-table-column label="掌握率">
          <template #default="{ row }">
            <el-progress :percentage="Math.round(row.mastery_rate)" :stroke-width="6" style="width: 100px;" />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="80">
          <template #default="{ row }">
            <el-button type="danger" link size="small" @click="removeNode(row.id)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div v-if="edges.length > 0" style="margin-top: 16px;">
        <h4 style="margin: 0 0 8px;">依赖关系</h4>
        <div style="display: flex; gap: 8px; flex-wrap: wrap;">
          <el-tag
            v-for="e in edges"
            :key="e.id"
            closable
            @close="removeEdge(e.id)"
          >
            {{ nodes.find(n => n.id === e.from_id)?.name ?? e.from_id }} → {{ nodes.find(n => n.id === e.to_id)?.name ?? e.to_id }}
          </el-tag>
        </div>
      </div>
    </el-card>

    <!-- Add Node Dialog -->
    <el-dialog v-model="showAddNode" title="添加知识节点" width="420px">
      <el-form label-width="80px">
        <el-form-item label="节点名称">
          <el-input v-model="newNode.name" placeholder="如：Java 集合框架" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="newNode.description" placeholder="可选" />
        </el-form-item>
        <el-form-item label="关联分类">
          <el-select v-model="newNode.category_id" clearable placeholder="选择关联的题库分类" style="width: 100%;">
            <el-option v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAddNode = false">取消</el-button>
        <el-button type="primary" @click="addNode">创建</el-button>
      </template>
    </el-dialog>

    <!-- Add Edge Dialog -->
    <el-dialog v-model="showAddEdge" title="添加前置依赖" width="420px">
      <el-form label-width="80px">
        <el-form-item label="前置知识">
          <el-select v-model="newEdge.from_id" placeholder="先学..." style="width: 100%;">
            <el-option v-for="n in nodes" :key="n.id" :label="n.name" :value="n.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="目标知识">
          <el-select v-model="newEdge.to_id" placeholder="后学..." style="width: 100%;">
            <el-option v-for="n in nodes" :key="n.id" :label="n.name" :value="n.id" />
          </el-select>
        </el-form-item>
        <p style="font-size: 12px; color: var(--color-text-tertiary); margin: 0;">表示"前置知识"应该在"目标知识"之前学习</p>
      </el-form>
      <template #footer>
        <el-button @click="showAddEdge = false">取消</el-button>
        <el-button type="primary" @click="addEdge">创建</el-button>
      </template>
    </el-dialog>
  </div>
</template>
