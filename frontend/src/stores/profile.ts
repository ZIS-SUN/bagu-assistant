import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { getProfile, updateProfile } from '@/api'

export const useProfileStore = defineStore('profile', () => {
  const level = ref(1)
  const totalExp = ref(0)
  const streakDays = ref(0)
  const lastActiveDate = ref('')

  // Level title mapping
  const levelTitles: Record<number, string> = {
    1: '八股萌新',
    5: '知识学徒',
    10: '面试菜鸟',
    20: '八股达人',
    30: '知识大师',
    50: '面霸',
  }

  const title = computed(() => {
    let t = '八股萌新'
    for (const [lv, name] of Object.entries(levelTitles)) {
      if (level.value >= Number(lv)) t = name
    }
    return t
  })

  // Exp needed for next level (every 200 exp = 1 level)
  const expForNextLevel = computed(() => level.value * 200)
  const currentLevelExp = computed(() => totalExp.value - (level.value - 1) * 200)
  const expProgress = computed(() => {
    const needed = expForNextLevel.value
    if (needed <= 0) return 100
    return Math.min(100, Math.round((currentLevelExp.value / 200) * 100))
  })

  async function loadProfile() {
    try {
      const { data } = await getProfile()
      level.value = data.data.level
      totalExp.value = data.data.total_exp
      streakDays.value = data.data.streak_days
      lastActiveDate.value = data.data.last_active_date
    } catch {
      // ignore
    }
  }

  async function gainExp(amount: number, reason: string = '') {
    try {
      const { data } = await updateProfile({ exp_gain: amount, reason })
      const oldLevel = level.value
      level.value = data.data.level
      totalExp.value = data.data.total_exp
      streakDays.value = data.data.streak_days
      lastActiveDate.value = data.data.last_active_date
      return { leveledUp: data.data.level > oldLevel, newLevel: data.data.level }
    } catch {
      return { leveledUp: false, newLevel: level.value }
    }
  }

  return {
    level, totalExp, streakDays, lastActiveDate,
    title, expForNextLevel, currentLevelExp, expProgress,
    loadProfile, gainExp,
  }
})
