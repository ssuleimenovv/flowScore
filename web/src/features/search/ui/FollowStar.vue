<script setup lang="ts">
import AppIcon from '@/shared/ui/AppIcon.vue'

// Follows from the list, without opening the page
const { on, name } = defineProps<{ on: boolean; name: string }>()
</script>

<template>
  <button
    type="button"
    class="star fs-press"
    :class="{ on }"
    :aria-pressed="on"
    :aria-label="`В избранном: ${name}`"
  >
    <AppIcon name="star" :size="22" />
  </button>
</template>

<style scoped>
.star {
  display: grid;
  flex-shrink: 0;
  place-items: center;
  width: var(--fs-touch);
  height: var(--fs-touch);
  margin-right: -10px;
  padding: 0;
  border: 0;
  background: none;
  color: var(--fs-muted);
  cursor: pointer;
}

.star.on {
  color: var(--fs-home);
}

.star.on :deep(path) {
  fill: currentColor;
}
</style>
