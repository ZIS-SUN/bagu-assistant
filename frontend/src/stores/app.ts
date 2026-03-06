import { defineStore } from 'pinia'
import { ref, watch } from 'vue'
import { getSettings, updateSettings as apiUpdateSettings } from '@/api'

export const useAppStore = defineStore('app', () => {
  const sidebarCollapsed = ref(false)
  const settings = ref<Record<string, string>>({})
  const theme = ref<'light' | 'dark' | 'system'>('light')
  const isMobile = ref(false)

  function applyTheme() {
    let isDark = false
    if (theme.value === 'dark') {
      isDark = true
    } else if (theme.value === 'system') {
      isDark = window.matchMedia('(prefers-color-scheme: dark)').matches
    }

    if (isDark) {
      document.documentElement.classList.add('dark')
    } else {
      document.documentElement.classList.remove('dark')
    }
  }

  function setTheme(t: 'light' | 'dark' | 'system') {
    theme.value = t
    applyTheme()
  }

  function checkMobile() {
    isMobile.value = window.innerWidth < 768
  }

  async function loadSettings() {
    try {
      const { data } = await getSettings()
      settings.value = data.data
      if (settings.value.theme) {
        const t = settings.value.theme
        if (t === 'light' || t === 'dark' || t === 'system') {
          theme.value = t
        }
        applyTheme()
      }
    } catch {
      // ignore
    }
  }

  async function saveSettings(newSettings: Record<string, string>) {
    await apiUpdateSettings(newSettings)
    Object.assign(settings.value, newSettings)
  }

  function toggleSidebar() {
    sidebarCollapsed.value = !sidebarCollapsed.value
  }

  // Listen for system theme changes
  if (typeof window !== 'undefined') {
    window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => {
      if (theme.value === 'system') applyTheme()
    })
  }

  return {
    sidebarCollapsed, settings, theme, isMobile,
    loadSettings, saveSettings, toggleSidebar, setTheme, applyTheme, checkMobile,
  }
})
