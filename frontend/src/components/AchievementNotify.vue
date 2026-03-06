<script setup lang="ts">
import { watch, ref, onUnmounted } from 'vue'
import { useAchievementStore } from '@/stores/achievement'

const achievementStore = useAchievementStore()
const showConfetti = ref(false)
let confettiTimer: ReturnType<typeof setTimeout> | null = null
let clearTimer: ReturnType<typeof setTimeout> | null = null

watch(() => achievementStore.lastUnlocked, (ach) => {
  if (ach) {
    if (confettiTimer) clearTimeout(confettiTimer)
    if (clearTimer) clearTimeout(clearTimer)
    showConfetti.value = true
    confettiTimer = setTimeout(() => {
      showConfetti.value = false
    }, 2000)
    clearTimer = setTimeout(() => {
      achievementStore.clearLastUnlocked()
    }, 3000)
  }
})

onUnmounted(() => {
  if (confettiTimer) clearTimeout(confettiTimer)
  if (clearTimer) clearTimeout(clearTimer)
})
</script>

<template>
  <!-- Confetti overlay -->
  <Teleport to="body">
    <div v-if="showConfetti" class="confetti-container">
      <span
        v-for="i in 12"
        :key="i"
        class="confetti-piece"
        :class="`confetti-${i}`"
      />
    </div>
  </Teleport>

  <Transition name="ach-slide">
    <div v-if="achievementStore.lastUnlocked" class="achievement-notify">
      <div class="ach-icon">{{ achievementStore.lastUnlocked.badge_icon }}</div>
      <div class="ach-info">
        <div class="ach-title">成就解锁!</div>
        <div class="ach-name">{{ achievementStore.lastUnlocked.badge_name }}</div>
        <div class="ach-desc">{{ achievementStore.lastUnlocked.badge_desc }}</div>
      </div>
    </div>
  </Transition>
</template>

<style scoped>
.achievement-notify {
  position: fixed;
  top: 20px;
  right: 20px;
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 16px 20px;
  background: var(--glass-bg);
  backdrop-filter: var(--glass-blur);
  -webkit-backdrop-filter: var(--glass-blur);
  border: 1px solid var(--glass-border);
  color: var(--color-text-primary);
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-lg);
  z-index: 10000;
}

.ach-icon {
  font-size: 40px;
}

.ach-title {
  font-size: 12px;
  opacity: 0.6;
  text-transform: uppercase;
  letter-spacing: 1px;
  color: var(--color-text-secondary);
}

.ach-name {
  font-size: 18px;
  font-weight: 700;
  color: var(--color-text-primary);
}

.ach-desc {
  font-size: 13px;
  color: var(--color-text-secondary);
}

/* Slide animation with spring easing */
.ach-slide-enter-active {
  animation: slideIn 0.5s var(--ease-spring);
}

.ach-slide-leave-active {
  animation: slideOut 0.3s ease-in;
}

@keyframes slideIn {
  from {
    transform: translateX(120%);
    opacity: 0;
  }
  to {
    transform: translateX(0);
    opacity: 1;
  }
}

@keyframes slideOut {
  from {
    transform: translateX(0);
    opacity: 1;
  }
  to {
    transform: translateX(120%);
    opacity: 0;
  }
}

/* Confetti */
.confetti-container {
  position: fixed;
  top: 0;
  left: 0;
  width: 100vw;
  height: 100vh;
  pointer-events: none;
  z-index: 10001;
  overflow: hidden;
}

.confetti-piece {
  position: absolute;
  top: -10px;
  width: 8px;
  height: 8px;
  animation: confetti-fall 2s ease-out forwards;
}

@keyframes confetti-fall {
  0% {
    transform: translateY(0) rotate(0deg);
    opacity: 1;
  }
  100% {
    transform: translateY(100vh) rotate(720deg);
    opacity: 0;
  }
}

/* 12 confetti pieces with varied positions, colors, delays */
.confetti-1  { left: 5%;  background: var(--color-accent);  animation-delay: 0s;    }
.confetti-2  { left: 15%; background: var(--color-success);  animation-delay: 0.1s;  }
.confetti-3  { left: 25%; background: var(--color-warning);  animation-delay: 0.05s; }
.confetti-4  { left: 35%; background: var(--color-danger);   animation-delay: 0.15s; }
.confetti-5  { left: 45%; background: var(--color-purple);   animation-delay: 0.08s; }
.confetti-6  { left: 55%; background: var(--color-accent);   animation-delay: 0.2s;  }
.confetti-7  { left: 65%; background: var(--color-success);  animation-delay: 0.12s; }
.confetti-8  { left: 75%; background: var(--color-warning);  animation-delay: 0.03s; }
.confetti-9  { left: 85%; background: var(--color-danger);   animation-delay: 0.18s; }
.confetti-10 { left: 10%; background: var(--color-purple);   animation-delay: 0.07s; }
.confetti-11 { left: 50%; background: var(--color-accent);   animation-delay: 0.14s; }
.confetti-12 { left: 90%; background: var(--color-success);  animation-delay: 0.22s; }
</style>
