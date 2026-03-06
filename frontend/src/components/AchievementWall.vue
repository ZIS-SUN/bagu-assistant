<script setup lang="ts">
import { onMounted } from 'vue'
import { useAchievementStore, type Achievement } from '@/stores/achievement'

const achievementStore = useAchievementStore()

const rarityColors: Record<string, string> = {
  '普通': '#8e8e93',
  '稀有': '#0071e3',
  '史诗': '#ff9f0a',
  '传说': '#ff3b30',
}

function isUnlocked(ach: Achievement) {
  return !!ach.unlocked_at
}

onMounted(() => {
  achievementStore.loadAchievements()
})
</script>

<template>
  <div class="achievement-wall">
    <div
      v-for="ach in achievementStore.achievements"
      :key="ach.id"
      :class="['achievement-badge', { locked: !isUnlocked(ach) }]"
    >
      <div class="badge-icon" :style="{ opacity: isUnlocked(ach) ? 1 : 0.3 }">
        {{ ach.badge_icon }}
      </div>
      <div class="badge-name">{{ ach.badge_name }}</div>
      <div class="badge-desc">{{ ach.badge_desc }}</div>
      <el-tag
        :type="isUnlocked(ach) ? undefined : 'info'"
        size="small"
        :style="{ backgroundColor: isUnlocked(ach) ? rarityColors[ach.rarity] : undefined, color: isUnlocked(ach) ? '#fff' : undefined, borderColor: 'transparent' }"
      >
        {{ ach.rarity }}
      </el-tag>
    </div>
  </div>
</template>

<style scoped>
.achievement-wall {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
  gap: var(--space-4);
}

.achievement-badge {
  text-align: center;
  padding: var(--space-4) var(--space-2);
  border-radius: var(--radius-lg);
  background: var(--color-bg-card);
  border: 1px solid var(--color-border);
  transition: transform var(--duration-normal) var(--ease-out), box-shadow var(--duration-normal) var(--ease-out);
}

.achievement-badge:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-md);
}

.achievement-badge.locked {
  opacity: 0.5;
  filter: grayscale(0.8);
}

.badge-icon {
  font-size: 40px;
  margin-bottom: var(--space-2);
}

.badge-name {
  font-weight: var(--font-semibold);
  font-size: var(--text-sm);
  margin-bottom: var(--space-1);
}

.badge-desc {
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  margin-bottom: var(--space-2);
  line-height: var(--leading-normal);
}
</style>
