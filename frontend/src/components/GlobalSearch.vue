<script setup lang="ts">
import { ref, watch, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { getQuestions } from '@/api'

const router = useRouter()
const visible = ref(false)
const keyword = ref('')
const results = ref<any[]>([])
const searching = ref(false)
const activeIndex = ref(0)
const inputRef = ref<HTMLInputElement | null>(null)
const searchToken = ref(0)

let debounceTimer: ReturnType<typeof setTimeout> | null = null

function open() {
  visible.value = true
  keyword.value = ''
  results.value = []
  activeIndex.value = 0
}

function close() {
  searchToken.value++
  visible.value = false
  keyword.value = ''
  searching.value = false
  results.value = []
}

async function search(kw: string) {
  const token = ++searchToken.value
  if (!kw.trim()) {
    searching.value = false
    results.value = []
    return
  }
  searching.value = true
  try {
    const { data } = await getQuestions({ keyword: kw, page_size: 10, page: 1 })
    if (token !== searchToken.value) return
    results.value = data.data ?? []
    activeIndex.value = 0
  } catch {
    if (token !== searchToken.value) return
    results.value = []
  } finally {
    if (token === searchToken.value) {
      searching.value = false
    }
  }
}

watch(keyword, (val) => {
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => search(val), 300)
})

watch(visible, (val) => {
  if (val) {
    setTimeout(() => inputRef.value?.focus(), 50)
  }
})

function selectResult(q: any) {
  router.push({
    path: '/learn',
    query: { retry_question_id: q.id, source: 'global_search' },
  })
  close()
}

function handleKeydown(e: KeyboardEvent) {
  if (!visible.value) return
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    activeIndex.value = Math.min(activeIndex.value + 1, results.value.length - 1)
  } else if (e.key === 'ArrowUp') {
    e.preventDefault()
    activeIndex.value = Math.max(activeIndex.value - 1, 0)
  } else if (e.key === 'Enter') {
    const q = results.value[activeIndex.value]
    if (q) selectResult(q)
  } else if (e.key === 'Escape') {
    close()
  }
}

function handleGlobalKeydown(e: KeyboardEvent) {
  if ((e.metaKey || e.ctrlKey) && e.key === 'k') {
    e.preventDefault()
    if (visible.value) close()
    else open()
  }
}

const masteryLabels: Record<number, string> = { 0: '未学', 1: '生疏', 2: '熟悉', 3: '掌握' }
const difficultyLabels: Record<number, string> = { 1: '简单', 2: '较易', 3: '中等', 4: '较难', 5: '困难' }

onMounted(() => {
  window.addEventListener('keydown', handleGlobalKeydown)
})

onUnmounted(() => {
  if (debounceTimer) {
    clearTimeout(debounceTimer)
    debounceTimer = null
  }
  searchToken.value++
  window.removeEventListener('keydown', handleGlobalKeydown)
})

defineExpose({ open, close })
</script>

<template>
  <teleport to="body">
    <transition name="search-fade">
      <div v-if="visible" class="search-overlay" @click.self="close">
        <div class="search-modal" @keydown="handleKeydown" tabindex="-1">
          <div class="search-input-wrap">
            <el-icon class="search-icon"><Search /></el-icon>
            <input
              ref="inputRef"
              v-model="keyword"
              class="search-input"
              placeholder="搜索题目关键词..."
              autocomplete="off"
            />
            <span class="search-esc-hint" @click="close">Esc</span>
          </div>

          <div v-if="searching" class="search-loading">
            <el-icon class="is-loading"><Loading /></el-icon>
            <span>搜索中...</span>
          </div>

          <div v-else-if="results.length > 0" class="search-results">
            <div
              v-for="(q, idx) in results"
              :key="q.id"
              :class="['search-result-item', { active: idx === activeIndex }]"
              @click="selectResult(q)"
              @mouseenter="activeIndex = idx"
            >
              <div class="result-title">{{ q.title }}</div>
              <div class="result-meta">
                <el-tag v-if="q.category?.name" size="small" type="info">{{ q.category.name }}</el-tag>
                <el-tag size="small" type="warning">{{ difficultyLabels[q.difficulty] ?? '中等' }}</el-tag>
                <el-tag size="small" :type="q.mastery_level >= 2 ? 'success' : q.mastery_level === 1 ? 'warning' : 'info'">
                  {{ masteryLabels[q.mastery_level ?? 0] }}
                </el-tag>
              </div>
            </div>
          </div>

          <div v-else-if="keyword.trim() && !searching" class="search-empty">
            未找到相关题目
          </div>

          <div v-else class="search-hint">
            <span>输入题目关键词搜索</span>
            <div class="search-shortcuts">
              <span><kbd>↑↓</kbd> 切换</span>
              <span><kbd>Enter</kbd> 打开练习</span>
              <span><kbd>Esc</kbd> 关闭</span>
            </div>
          </div>
        </div>
      </div>
    </transition>
  </teleport>
</template>

<style scoped>
.search-overlay {
  position: fixed;
  inset: 0;
  z-index: 9999;
  background: rgba(0, 0, 0, 0.5);
  backdrop-filter: blur(4px);
  display: flex;
  align-items: flex-start;
  justify-content: center;
  padding-top: 15vh;
}

.search-modal {
  width: 600px;
  max-width: 90vw;
  background: var(--color-bg-card);
  border-radius: var(--radius-xl);
  border: 1px solid var(--color-border);
  box-shadow: 0 24px 48px rgba(0, 0, 0, 0.2);
  overflow: hidden;
  outline: none;
}

.search-input-wrap {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-4) var(--space-5);
  border-bottom: 1px solid var(--color-border);
}

.search-icon {
  font-size: 20px;
  color: var(--color-text-tertiary);
  flex-shrink: 0;
}

.search-input {
  flex: 1;
  border: none;
  outline: none;
  background: transparent;
  font-size: var(--text-base);
  color: var(--color-text-primary);
  caret-color: var(--color-accent);
}

.search-input::placeholder {
  color: var(--color-text-tertiary);
}

.search-esc-hint {
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  background: var(--color-bg-tertiary);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-sm);
  padding: 2px 6px;
  cursor: pointer;
  user-select: none;
  flex-shrink: 0;
}

.search-loading {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  padding: var(--space-5);
  color: var(--color-text-tertiary);
  font-size: var(--text-sm);
}

.search-results {
  max-height: 360px;
  overflow-y: auto;
  padding: var(--space-2);
}

.search-result-item {
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
  padding: var(--space-3) var(--space-4);
  border-radius: var(--radius-md);
  cursor: pointer;
  transition: background var(--duration-fast) var(--ease-out);
}

.search-result-item:hover,
.search-result-item.active {
  background: var(--color-accent-light);
}

.result-title {
  font-size: var(--text-sm);
  font-weight: var(--font-medium);
  color: var(--color-text-primary);
  line-height: 1.5;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.result-meta {
  display: flex;
  gap: var(--space-2);
  flex-wrap: wrap;
}

.search-empty {
  padding: var(--space-8);
  text-align: center;
  color: var(--color-text-tertiary);
  font-size: var(--text-sm);
}

.search-hint {
  padding: var(--space-5);
  display: flex;
  align-items: center;
  justify-content: space-between;
  color: var(--color-text-tertiary);
  font-size: var(--text-sm);
}

.search-shortcuts {
  display: flex;
  gap: var(--space-4);
  font-size: var(--text-xs);
}

.search-shortcuts span {
  display: flex;
  align-items: center;
  gap: var(--space-1);
}

kbd {
  font-size: var(--text-xs);
  background: var(--color-bg-tertiary);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-sm);
  padding: 1px 5px;
  font-family: monospace;
}

/* Transition */
.search-fade-enter-active,
.search-fade-leave-active {
  transition: opacity var(--duration-fast) var(--ease-out);
}

.search-fade-enter-active .search-modal,
.search-fade-leave-active .search-modal {
  transition: transform var(--duration-fast) var(--ease-out), opacity var(--duration-fast) var(--ease-out);
}

.search-fade-enter-from,
.search-fade-leave-to {
  opacity: 0;
}

.search-fade-enter-from .search-modal,
.search-fade-leave-to .search-modal {
  transform: translateY(-16px);
  opacity: 0;
}
</style>
