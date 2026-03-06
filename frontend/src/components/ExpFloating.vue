<script setup lang="ts">
import { ref, watch } from 'vue'

const props = defineProps<{
  amount: number
  visible: boolean
}>()

const emit = defineEmits<{
  done: []
}>()

const show = ref(false)

watch(() => props.visible, (val) => {
  if (val && props.amount > 0) {
    show.value = true
    setTimeout(() => {
      show.value = false
      emit('done')
    }, 1500)
  }
})
</script>

<template>
  <Transition name="exp-float">
    <div v-if="show" class="exp-floating">
      +{{ amount }} EXP
    </div>
  </Transition>
</template>

<style scoped>
.exp-floating {
  position: fixed;
  top: 40%;
  left: 50%;
  transform: translateX(-50%);
  font-size: var(--text-xl);
  font-weight: var(--font-bold);
  color: var(--color-warning);
  text-shadow: 0 2px 8px rgba(255, 159, 10, 0.4);
  z-index: 9999;
  pointer-events: none;
}

.exp-float-enter-active {
  animation: floatUp 1.5s var(--ease-spring);
}

.exp-float-leave-active {
  opacity: 0;
}

@keyframes floatUp {
  0% {
    opacity: 0;
    transform: translateX(-50%) translateY(20px) scale(0.8);
  }
  30% {
    opacity: 1;
    transform: translateX(-50%) translateY(0) scale(1.1);
  }
  50% {
    transform: translateX(-50%) translateY(-10px) scale(1.0);
  }
  100% {
    opacity: 0;
    transform: translateX(-50%) translateY(-60px) scale(0.9);
  }
}
</style>
