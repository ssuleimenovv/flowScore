<script setup lang="ts">
import type { Probabilities } from '@/shared/api/types'

// The three chances as one bar: home, draw, away. The numbers stand beside it
const { chances } = defineProps<{ chances: Probabilities }>()
</script>

<template>
  <div class="bar" aria-hidden="true">
    <span class="home" :style="{ flexGrow: chances.home }" />
    <span class="draw" :style="{ flexGrow: chances.draw }" />
    <span class="away" :style="{ flexGrow: chances.away }" />
  </div>
</template>

<style scoped>
.bar {
  display: flex;
  gap: 3px;
  height: 8px;
  overflow: hidden;
  border-radius: var(--fs-radius-full);
}

.bar span {
  flex-basis: 0;
  transition: flex-grow var(--fs-duration-grow) var(--fs-ease);
}

.home {
  background: var(--fs-home);
}

.draw {
  background: var(--fs-faint);
}

.away {
  background: var(--fs-away);
}
</style>
