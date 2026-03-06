<script setup lang="ts">
import { computed, ref, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { useProfileStore } from '@/stores/profile'
import { useAchievementStore } from '@/stores/achievement'
import { setFeedbackOptions } from '@/utils/feedback'
import AchievementNotify from '@/components/AchievementNotify.vue'
import GlobalSearch from '@/components/GlobalSearch.vue'

const route = useRoute()
const router = useRouter()
const globalSearchRef = ref<InstanceType<typeof GlobalSearch> | null>(null)

const appStore = useAppStore()
const profileStore = useProfileStore()
const achievementStore = useAchievementStore()

const menuItems = [
  { path: '/dashboard', title: '仪表盘', icon: 'Odometer' },
  { path: '/questions', title: '题库管理', icon: 'Document' },
  { path: '/learn', title: '开始学习', icon: 'Reading' },
  { path: '/wrong-book', title: '错题本', icon: 'DocumentDelete' },
  { path: '/knowledge', title: '知识区', icon: 'Collection' },
  { path: '/learning-path', title: '学习路径', icon: 'Share' },
  { path: '/ai-chat', title: 'AI 对话', icon: 'ChatDotRound' },
  { path: '/stats', title: '学习统计', icon: 'DataAnalysis' },
  { path: '/settings', title: '设置', icon: 'Setting' },
]

const activeMenu = computed(() => route.path)
const pageTitle = computed(() => {
  const item = menuItems.find(m => m.path === route.path)
  return item?.title ?? ''
})

function handleMenuSelect(path: string) {
  router.push(path)
}

function handleTabChange(path: string) {
  router.push(path)
}

function handleResize() {
  appStore.checkMobile()
}

onMounted(async () => {
  appStore.checkMobile()
  window.addEventListener('resize', handleResize)
  await appStore.loadSettings()
  appStore.applyTheme()
  setFeedbackOptions(
    appStore.settings.sound_enabled !== 'false',
    appStore.settings.vibration_enabled !== 'false'
  )
  profileStore.loadProfile()
  achievementStore.loadAchievements()
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
})
</script>

<template>
  <div class="app-layout">
    <!-- Desktop sidebar -->
    <aside
      v-if="!appStore.isMobile"
      class="app-sidebar"
      :class="{ collapsed: appStore.sidebarCollapsed }"
    >
      <div class="sidebar-logo">
        <span v-if="!appStore.sidebarCollapsed" class="logo-text">八股助手</span>
        <span v-else class="logo-letter">B</span>
      </div>

      <nav class="sidebar-nav">
        <div
          v-for="item in menuItems"
          :key="item.path"
          :class="['nav-item', { active: activeMenu === item.path }]"
          @click="handleMenuSelect(item.path)"
        >
          <el-icon class="nav-icon"><component :is="item.icon" /></el-icon>
          <span v-if="!appStore.sidebarCollapsed" class="nav-label">{{ item.title }}</span>
        </div>
      </nav>
    </aside>

    <div class="app-body">
      <!-- Desktop header -->
      <header v-if="!appStore.isMobile" class="app-header">
        <div class="header-left">
          <el-icon class="toggle-btn" @click="appStore.toggleSidebar">
            <Fold v-if="!appStore.sidebarCollapsed" />
            <Expand v-else />
          </el-icon>
          <h3 class="header-title">{{ pageTitle }}</h3>
        </div>
        <div class="user-info-bar">
          <button class="search-trigger-btn" @click="globalSearchRef?.open()" title="全局搜索 (Ctrl+K)">
            <el-icon><Search /></el-icon>
            <span>搜索题目</span>
            <kbd>Ctrl K</kbd>
          </button>
          <div class="user-level-badge">
            <span style="opacity: 0.8;">Lv.{{ profileStore.level }}</span> {{ profileStore.title }}
          </div>
          <div class="user-exp-bar">
            <el-progress
              :percentage="profileStore.expProgress"
              :stroke-width="6"
              :show-text="false"
              color="#ff9f0a"
              style="width: 80px;"
            />
            <span>{{ profileStore.totalExp }} EXP</span>
          </div>
          <div class="user-streak-badge" v-if="profileStore.streakDays > 0">
            {{ profileStore.streakDays }}天连续
          </div>
        </div>
      </header>

      <!-- Mobile header -->
      <header v-if="appStore.isMobile" class="app-header mobile-header">
        <h3 class="header-title">{{ pageTitle }}</h3>
      </header>

      <main class="app-main" :style="{ paddingBottom: appStore.isMobile ? '72px' : '0' }">
        <router-view />
      </main>
    </div>

    <AchievementNotify />
    <GlobalSearch ref="globalSearchRef" />

    <!-- Mobile bottom tabbar -->
    <div v-if="appStore.isMobile" class="mobile-tabbar">
      <div
        v-for="item in menuItems.slice(0, 5)"
        :key="item.path"
        :class="['tab-item', { active: activeMenu === item.path }]"
        @click="handleTabChange(item.path)"
      >
        <el-icon><component :is="item.icon" /></el-icon>
        <span>{{ item.title }}</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
/* ── Layout Shell ── */
.app-layout {
  display: flex;
  height: 100vh;
  overflow: hidden;
  background: var(--color-bg-primary);
}

.app-body {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

/* ── Sidebar ── */
.app-sidebar {
  width: var(--sidebar-width);
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  background: var(--glass-bg);
  backdrop-filter: var(--glass-blur);
  -webkit-backdrop-filter: var(--glass-blur);
  border-right: var(--border-width-base) solid var(--color-border);
  transition: width var(--duration-fast) var(--ease-out);
  overflow: hidden;
  box-shadow: var(--shadow-sm);
}

.app-sidebar.collapsed {
  width: var(--sidebar-collapsed);
}

/* Logo */
.sidebar-logo {
  height: var(--header-height);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0 var(--space-4);
  flex-shrink: 0;
  border-bottom: var(--border-width-base) solid var(--color-border);
  background: var(--color-accent);
  color: white;
}

.logo-text {
  font-size: var(--text-2xl);
  font-weight: var(--font-bold);
  white-space: nowrap;
  letter-spacing: var(--tracking-tight);
  text-transform: uppercase;
}

.logo-letter {
  font-size: var(--text-3xl);
  font-weight: var(--font-bold);
  letter-spacing: -0.04em;
}

/* Nav */
.sidebar-nav {
  flex: 1;
  padding: var(--space-4) var(--space-3);
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
  overflow-y: auto;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  padding: 12px var(--space-4);
  border-radius: var(--radius-full);
  cursor: pointer;
  color: var(--color-text-secondary);
  font-size: var(--text-base);
  font-weight: var(--font-bold);
  white-space: nowrap;
  transition: all var(--duration-fast) var(--ease-out);
  user-select: none;
  border: 2px solid transparent;
}

.nav-item:hover {
  background: var(--color-bg-secondary);
  color: var(--color-text-primary);
  border-color: var(--color-border);
}

.nav-item.active {
  background: var(--color-accent);
  color: white;
  border-color: var(--color-border);
  box-shadow: 2px 2px 0px var(--color-border);
  transform: translate(-2px, -2px);
}

.nav-icon {
  font-size: 20px;
  flex-shrink: 0;
}

.nav-label {
  overflow: hidden;
  text-overflow: ellipsis;
  text-transform: uppercase;
}

/* Collapsed: center icons */
.app-sidebar.collapsed .nav-item {
  justify-content: center;
  padding: 12px;
}

.app-sidebar.collapsed .sidebar-nav {
  padding: var(--space-4) var(--space-2);
}

/* ── Header ── */
.app-header {
  height: var(--header-height);
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 var(--space-5);
  background: var(--glass-bg);
  backdrop-filter: var(--glass-blur);
  -webkit-backdrop-filter: var(--glass-blur);
  border-bottom: var(--border-width-base) solid var(--color-border);
  box-shadow: var(--shadow-sm);
  z-index: 10;
}

.mobile-header {
  justify-content: center;
}

.header-left {
  display: flex;
  align-items: center;
  gap: var(--space-4);
}

.toggle-btn {
  font-size: var(--text-2xl);
  cursor: pointer;
  color: var(--color-text-primary);
  transition: transform var(--duration-fast) var(--ease-out);
}

.toggle-btn:hover {
  transform: scale(1.1);
}

.header-title {
  font-size: var(--text-xl);
  font-weight: var(--font-bold);
  color: var(--color-text-primary);
  letter-spacing: var(--tracking-tight);
  text-transform: uppercase;
}

/* User info bar styles are in style.css (global), but we keep the badge gradient here */
.user-level-badge {
  background: var(--color-text-primary);
  color: var(--color-bg-primary);
  border: 2px solid var(--color-border);
  box-shadow: 2px 2px 0px var(--color-border);
  font-weight: var(--font-bold);
  padding: 4px 12px;
}

.search-trigger-btn {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  padding: 6px var(--space-4);
  border-radius: var(--radius-full);
  border: 2px solid var(--color-border);
  background: var(--color-bg-card);
  color: var(--color-text-primary);
  font-size: var(--text-sm);
  font-weight: var(--font-bold);
  cursor: pointer;
  transition: all var(--duration-fast) var(--ease-out);
  white-space: nowrap;
  box-shadow: 2px 2px 0px var(--color-border);
}

.search-trigger-btn:hover {
  transform: translate(-2px, -2px);
  box-shadow: 4px 4px 0px var(--color-border);
  background: var(--color-accent-light);
}

.search-trigger-btn kbd {
  font-size: 11px;
  background: var(--color-bg-tertiary);
  border: 2px solid var(--color-border);
  border-radius: var(--radius-sm);
  padding: 2px 6px;
  font-family: var(--font-mono);
  font-weight: var(--font-bold);
}

/* ── Main Content ── */
.app-main {
  flex: 1;
  overflow-y: auto;
  background: transparent;
}


/* ── Mobile Tabbar ── */
.mobile-tabbar {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  display: flex;
  justify-content: space-around;
  align-items: center;
  height: 64px;
  padding-bottom: env(safe-area-inset-bottom);
  background: var(--glass-bg);
  backdrop-filter: var(--glass-blur);
  -webkit-backdrop-filter: var(--glass-blur);
  border-top: var(--border-width-base) solid var(--color-border);
  z-index: 1000;
}

.tab-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  font-size: var(--text-xs);
  font-weight: var(--font-bold);
  color: var(--color-text-tertiary);
  cursor: pointer;
  padding: var(--space-2);
  transition: all var(--duration-fast) var(--ease-out);
  text-transform: uppercase;
}

.tab-item.active {
  color: var(--color-accent);
  transform: translateY(-2px);
}

.tab-item .el-icon {
  font-size: 24px;
}
</style>
