<script setup lang="ts">
// A row of filters, one picked at a time (StubScreensExtended). On the phone
// it scrolls from edge to edge, on the desktop it wraps.
const picked = defineModel<string>({ required: true })
const { options, label } = defineProps<{
  options: { value: string; label: string }[]
  label: string
}>()
</script>

<template>
  <div class="chips" role="group" :aria-label="label">
    <button
      v-for="o in options"
      :key="o.value"
      type="button"
      class="chip fs-press"
      :aria-pressed="picked === o.value"
      @click="picked = o.value"
    >
      {{ o.label }}
    </button>
  </div>
</template>

<style scoped>
.chips {
  display: flex;
  gap: var(--fs-space-8);
  margin: 0 calc(-1 * var(--fs-screen-padding));
  padding: 0 var(--fs-screen-padding);
  overflow-x: auto;
  scrollbar-width: none;
}

.chips::-webkit-scrollbar {
  display: none;
}

.chip {
  flex-shrink: 0;
  height: 40px;
  padding: 0 var(--fs-space-16);
  border: 1px solid var(--fs-line);
  border-radius: var(--fs-radius-full);
  background: var(--fs-surface);
  color: var(--fs-text);
  font-size: var(--fs-text-subheadline);
  font-weight: 600;
  white-space: nowrap;
  cursor: pointer;
}

.chip[aria-pressed='true'] {
  border-color: var(--fs-text);
  background: var(--fs-text);
  color: var(--fs-bg);
}

@media (min-width: 768px) {
  .chips {
    flex-wrap: wrap;
    margin: 0;
    padding: 0;
    overflow: visible;
  }
}
</style>
