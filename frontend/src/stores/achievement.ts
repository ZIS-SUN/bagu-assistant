import { defineStore } from 'pinia'
import { ref } from 'vue'
import { getAchievements, unlockAchievement } from '@/api'

export interface Achievement {
  id: number
  badge_name: string
  badge_desc: string
  badge_icon: string
  rarity: string
  condition: string
  unlocked_at: string | null
}

export const useAchievementStore = defineStore('achievement', () => {
  const achievements = ref<Achievement[]>([])
  const lastUnlocked = ref<Achievement | null>(null)

  async function loadAchievements() {
    try {
      const { data } = await getAchievements()
      achievements.value = data.data
    } catch {
      // ignore
    }
  }

  async function checkAndUnlock(condition: string): Promise<Achievement | null> {
    const ach = achievements.value.find(a => a.condition === condition && !a.unlocked_at)
    if (!ach) return null

    try {
      const { data } = await unlockAchievement(ach.id)
      const unlocked = data.data as Achievement
      // Update local state
      const idx = achievements.value.findIndex(a => a.id === unlocked.id)
      if (idx >= 0) achievements.value[idx] = unlocked
      lastUnlocked.value = unlocked
      return unlocked
    } catch {
      return null
    }
  }

  function clearLastUnlocked() {
    lastUnlocked.value = null
  }

  return { achievements, lastUnlocked, loadAchievements, checkAndUnlock, clearLastUnlocked }
})
