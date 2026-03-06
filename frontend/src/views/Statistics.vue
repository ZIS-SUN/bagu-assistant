<script setup lang="ts">
import { ref, onMounted, nextTick, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import echarts, { type EChartsType } from '@/utils/echarts'
import { getStats, getWeeklyReport, getMonthlyReport } from '@/api'

function cssVar(name: string): string {
  return getComputedStyle(document.documentElement).getPropertyValue(name).trim()
}

const stats = ref<any>({})
const weeklyReport = ref<any>(null)
const monthlyReport = ref<any>(null)
const loading = ref(true)
const dailyChartRef = ref<HTMLElement | null>(null)
const radarChartRef = ref<HTMLElement | null>(null)
const heatmapChartRef = ref<HTMLElement | null>(null)
const forgettingChartRef = ref<HTMLElement | null>(null)
const timeDimension = ref(30)

const charts: EChartsType[] = []
const router = useRouter()

async function load() {
  loading.value = true
  try {
    const [statsRes, weeklyRes, monthlyRes] = await Promise.allSettled([
      getStats(),
      getWeeklyReport(),
      getMonthlyReport(),
    ])
    if (statsRes.status === 'fulfilled') stats.value = statsRes.value.data
    if (weeklyRes.status === 'fulfilled') weeklyReport.value = weeklyRes.value.data
    if (monthlyRes.status === 'fulfilled') monthlyReport.value = monthlyRes.value.data
    await nextTick()
    // Dispose old chart instances before re-rendering
    charts.forEach(c => c.dispose())
    charts.length = 0
    renderHeatmap()
    renderDailyChart()
    renderRadarChart()
    renderForgettingCurve()
  } finally {
    loading.value = false
  }
}

function initChart(el: HTMLElement): EChartsType {
  let chart = echarts.getInstanceByDom(el)
  if (!chart) {
    chart = echarts.init(el)
    charts.push(chart)
  }
  return chart
}

function renderHeatmap() {
  if (!heatmapChartRef.value) return
  const chart = initChart(heatmapChartRef.value)

  const heatmapData = stats.value.heatmap_data ?? []
  const data = heatmapData.map((d: any) => [d.date, d.count])

  const now = new Date()
  const yearAgo = new Date(now.getFullYear() - 1, now.getMonth(), now.getDate())

  chart.setOption({
    title: { text: '学习热力图 (近一年)', left: 'center', textStyle: { fontSize: 16 } },
    tooltip: {
      formatter(params: any) {
        return `${params.value[0]}<br/>学习了 ${params.value[1]} 道题`
      },
    },
    visualMap: {
      min: 0,
      max: 20,
      calculable: false,
      orient: 'horizontal',
      left: 'center',
      bottom: 0,
      inRange: { color: ['#ebedf0', '#9be9a8', '#40c463', '#30a14e', '#216e39'] },
    },
    calendar: {
      top: 60,
      left: 40,
      right: 40,
      cellSize: [14, 14],
      range: [yearAgo.toISOString().slice(0, 10), now.toISOString().slice(0, 10)],
      itemStyle: { borderWidth: 2, borderColor: cssVar('--color-bg-primary') },
      yearLabel: { show: false },
      dayLabel: { nameMap: 'ZH', fontSize: 10 },
      monthLabel: { nameMap: 'ZH', fontSize: 11 },
    },
    series: [{
      type: 'heatmap',
      coordinateSystem: 'calendar',
      data,
    }],
  })
}

function renderDailyChart() {
  if (!dailyChartRef.value) return
  const chart = initChart(dailyChartRef.value)

  const allData = stats.value.heatmap_data ?? []
  let filtered = allData
  if (timeDimension.value > 0) {
    const cutoff = new Date()
    cutoff.setDate(cutoff.getDate() - timeDimension.value)
    const cutoffStr = cutoff.toISOString().slice(0, 10)
    filtered = allData.filter((d: any) => d.date >= cutoffStr)
  }

  const dates = filtered.map((d: any) => d.date)
  const counts = filtered.map((d: any) => d.count)

  const titleMap: Record<number, string> = { 7: '近7天', 30: '近30天', 90: '近90天', 0: '全部' }

  chart.setOption({
    title: { text: `每日学习量 (${titleMap[timeDimension.value]})`, left: 'center', textStyle: { fontSize: 16 } },
    tooltip: { trigger: 'axis' },
    xAxis: { type: 'category', data: dates, axisLabel: { rotate: 45 } },
    yAxis: { type: 'value', name: '题数' },
    series: [{
      data: counts,
      type: 'line',
      smooth: true,
      areaStyle: { opacity: 0.3 },
      itemStyle: { color: cssVar('--color-accent') },
    }],
    grid: { left: 60, right: 20, bottom: 60, top: 50 },
  })
}

function renderRadarChart() {
  if (!radarChartRef.value) return
  const chart = initChart(radarChartRef.value)

  const catMastery = stats.value.category_mastery ?? []
  if (catMastery.length === 0) {
    chart.setOption({
      title: { text: '分类掌握率', left: 'center', textStyle: { fontSize: 16 } },
      graphic: { type: 'text', left: 'center', top: 'center', style: { text: '暂无数据', fill: cssVar('--color-text-tertiary'), fontSize: 14 } },
    })
    return
  }

  const indicator = catMastery.map((c: any) => ({ name: c.category_name, max: 100 }))
  const values = catMastery.map((c: any) => Math.round(c.rate))

  chart.setOption({
    title: { text: '分类掌握率', left: 'center', textStyle: { fontSize: 16 } },
    tooltip: {},
    radar: { indicator, radius: '60%' },
    series: [{
      type: 'radar',
      data: [{ value: values, name: '掌握率' }],
      areaStyle: { opacity: 0.3 },
      itemStyle: { color: cssVar('--color-success') },
    }],
  })
}

function renderForgettingCurve() {
  if (!forgettingChartRef.value) return
  const chart = initChart(forgettingChartRef.value)

  const curveData = stats.value.forgetting_curve ?? []
  if (curveData.length === 0) {
    chart.setOption({
      title: { text: '遗忘曲线', left: 'center', textStyle: { fontSize: 16 } },
      graphic: { type: 'text', left: 'center', top: 'center', style: { text: '暂无数据', fill: cssVar('--color-text-tertiary'), fontSize: 14 } },
    })
    return
  }

  const days = curveData.map((d: any) => `第${d.days_since_review}天`)
  const rates = curveData.map((d: any) => Math.round(d.retention_rate))

  chart.setOption({
    title: { text: '遗忘曲线 (记忆保持率)', left: 'center', textStyle: { fontSize: 16 } },
    tooltip: { trigger: 'axis', formatter: '{b}<br/>保持率: {c}%' },
    xAxis: { type: 'category', data: days, name: '复习后天数' },
    yAxis: { type: 'value', name: '保持率 (%)', max: 100 },
    series: [{
      data: rates,
      type: 'line',
      smooth: true,
      areaStyle: { opacity: 0.2, color: cssVar('--color-danger') },
      itemStyle: { color: cssVar('--color-danger') },
      lineStyle: { width: 3 },
    }],
    grid: { left: 60, right: 20, bottom: 40, top: 50 },
  })
}

function switchTimeDimension(days: string | number | boolean | undefined) {
  timeDimension.value = Number(days) || 0
  nextTick(renderDailyChart)
}

function getMasteryCount(level: number) {
  return stats.value.mastery_stats?.find((s: any) => s.mastery_level === level)?.count ?? 0
}

function goWeakCategoryReview(categoryId: number | string | undefined) {
  const parsed = Number(categoryId)
  router.push({
    path: '/learn',
    query: {
      mode: 'review',
      source: 'stats_weak_category',
      ...(Number.isInteger(parsed) && parsed > 0 ? { category_id: parsed } : {}),
    },
  })
}

function masteryRate() {
  const total = stats.value.total_questions || 0
  if (total === 0) return 0
  return Math.round(((getMasteryCount(2) + getMasteryCount(3)) / total) * 100)
}

function handleResize() {
  charts.forEach(c => c.resize())
}

onMounted(() => {
  load()
  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  charts.forEach(c => c.dispose())
})
</script>

<template>
  <div class="page-container" v-loading="loading">
    <div class="page-header">
      <h2>学习统计</h2>
    </div>

    <!-- Summary cards -->
    <div class="summary-grid">
      <div class="stat-card">
        <div class="stat-number accent">{{ stats.total_questions ?? 0 }}</div>
        <div class="stat-label">题库总量</div>
      </div>
      <div class="stat-card">
        <div class="stat-number success">{{ masteryRate() }}%</div>
        <div class="stat-label">总掌握率</div>
      </div>
      <div class="stat-card">
        <div class="stat-number warning">{{ stats.today_count ?? 0 }}</div>
        <div class="stat-label">今日已学</div>
      </div>
      <div class="stat-card">
        <div class="streak-display" style="justify-content: center;">
          {{ stats.streak ?? 0 }}
        </div>
        <div class="stat-label">连续学习天数</div>
      </div>
    </div>

    <!-- Heatmap -->
    <div class="chart-card">
      <div ref="heatmapChartRef" class="chart-container chart-heatmap" />
    </div>

    <!-- Mastery breakdown -->
    <div class="chart-card">
      <div class="card-title">掌握度分布</div>
      <div class="mastery-grid">
        <div v-for="(label, level) in { 0: '未学', 1: '生疏', 2: '熟悉', 3: '掌握' }" :key="level" class="mastery-item">
          <el-progress type="circle" :percentage="stats.total_questions ? Math.round(getMasteryCount(Number(level)) / stats.total_questions * 100) : 0" :width="100">
            <template #default>
              <div class="mastery-count">{{ getMasteryCount(Number(level)) }}</div>
            </template>
          </el-progress>
          <div :class="'mastery-badge mastery-' + level" class="mastery-label">{{ label }}</div>
        </div>
      </div>
    </div>

    <!-- Daily chart with time dimension switcher -->
    <div class="charts-row">
      <div class="chart-card chart-half">
        <div class="chart-switcher">
          <el-radio-group v-model="timeDimension" size="small" @change="switchTimeDimension">
            <el-radio-button :value="7">7天</el-radio-button>
            <el-radio-button :value="30">30天</el-radio-button>
            <el-radio-button :value="90">90天</el-radio-button>
            <el-radio-button :value="0">全部</el-radio-button>
          </el-radio-group>
        </div>
        <div ref="dailyChartRef" class="chart-container chart-medium" />
      </div>
      <div class="chart-card chart-half">
        <div ref="radarChartRef" class="chart-container chart-tall" />
      </div>
    </div>

    <!-- Forgetting curve -->
    <div class="chart-card">
      <div ref="forgettingChartRef" class="chart-container chart-medium" />
    </div>

    <!-- Weekly / Monthly report -->
    <div class="reports-row" v-if="weeklyReport || monthlyReport">
      <div v-if="weeklyReport" class="report-card">
        <div class="card-title">周报</div>
        <div class="report-body">
          <div>本周学习: <strong>{{ weeklyReport.total_learned }}</strong> 题</div>
          <div>日均: <strong>{{ weeklyReport.daily_average }}</strong> 题</div>
          <div>掌握率: <strong>{{ weeklyReport.mastery_rate }}%</strong></div>
          <div>AI 评分均值: <strong>{{ weeklyReport.ai_score_average }}</strong></div>
          <div v-if="weeklyReport.weak_categories?.length" class="weak-section">
            <div class="weak-label">薄弱分类 Top 5:</div>
            <el-tag
              v-for="wc in weeklyReport.weak_categories"
              :key="wc.category_name"
              type="danger"
              size="small"
              class="weak-tag"
              style="cursor: pointer;"
              @click="goWeakCategoryReview(wc.category_id)"
            >
              {{ wc.category_name }} ({{ Math.round(wc.rate) }}%)
            </el-tag>
          </div>
        </div>
      </div>
      <div v-if="monthlyReport" class="report-card">
        <div class="card-title">月报</div>
        <div class="report-body">
          <div>本月学习: <strong>{{ monthlyReport.total_learned }}</strong> 题</div>
          <div>日均: <strong>{{ monthlyReport.daily_average }}</strong> 题</div>
          <div>掌握率: <strong>{{ monthlyReport.mastery_rate }}%</strong></div>
          <div>AI 评分均值: <strong>{{ monthlyReport.ai_score_average }}</strong></div>
          <div v-if="monthlyReport.weak_categories?.length" class="weak-section">
            <div class="weak-label">薄弱分类 Top 5:</div>
            <el-tag
              v-for="wc in monthlyReport.weak_categories"
              :key="wc.category_name"
              type="danger"
              size="small"
              class="weak-tag"
              style="cursor: pointer;"
              @click="goWeakCategoryReview(wc.category_id)"
            >
              {{ wc.category_name }} ({{ Math.round(wc.rate) }}%)
            </el-tag>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.summary-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: var(--space-4);
  margin-bottom: var(--space-6);
}

.stat-card {
  background: var(--color-bg-card);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  padding: var(--space-6);
  text-align: center;
  box-shadow: var(--shadow-sm);
  transition: box-shadow var(--duration-normal) var(--ease-out),
              transform var(--duration-normal) var(--ease-out);
}

.stat-card:hover {
  box-shadow: var(--shadow-md);
  transform: translateY(-1px);
}

.stat-number {
  font-size: var(--text-3xl);
  font-weight: var(--font-bold);
  letter-spacing: var(--tracking-tight);
  line-height: var(--leading-tight);
}

.stat-number.accent {
  color: var(--color-accent);
}

.stat-number.success {
  color: var(--color-success);
}

.stat-number.warning {
  color: var(--color-warning);
}

.stat-label {
  color: var(--color-text-tertiary);
  margin-top: var(--space-1);
  font-size: var(--text-sm);
}

.chart-card {
  background: var(--color-bg-card);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  padding: var(--space-6);
  margin-bottom: var(--space-6);
  box-shadow: var(--shadow-sm);
}

.card-title {
  font-weight: var(--font-semibold);
  font-size: var(--text-lg);
  color: var(--color-text-primary);
  margin-bottom: var(--space-4);
}

.chart-container {
  width: 100%;
}

.chart-heatmap {
  height: 200px;
}

.chart-medium {
  height: 320px;
}

.chart-tall {
  height: 350px;
}

.mastery-grid {
  display: flex;
  justify-content: space-around;
  padding: var(--space-5) 0;
}

.mastery-item {
  text-align: center;
}

.mastery-count {
  font-size: var(--text-xl);
  font-weight: var(--font-semibold);
  color: var(--color-text-primary);
}

.mastery-label {
  margin-top: var(--space-2);
}

.charts-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: var(--space-4);
  margin-bottom: var(--space-6);
}

.chart-half {
  margin-bottom: 0;
}

.chart-switcher {
  text-align: right;
  margin-bottom: var(--space-2);
}

.reports-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: var(--space-4);
}

.report-card {
  background: var(--color-bg-card);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  padding: var(--space-6);
  box-shadow: var(--shadow-sm);
}

.report-body {
  line-height: 2;
  color: var(--color-text-primary);
}

.weak-section {
  margin-top: var(--space-2);
}

.weak-label {
  color: var(--color-text-tertiary);
  font-size: var(--text-sm);
}

.weak-tag {
  margin: 2px;
}

@media (max-width: 768px) {
  .charts-row {
    grid-template-columns: 1fr;
  }
  .reports-row {
    grid-template-columns: 1fr;
  }
  .summary-grid {
    grid-template-columns: repeat(2, 1fr);
  }
  .mastery-grid {
    flex-wrap: wrap;
    gap: var(--space-4);
  }
}
</style>
