<script setup lang="ts">
// A titled list of the results; "bare" for a card that has its own frame
const { title, bare = false } = defineProps<{ title: string; bare?: boolean }>()
</script>

<template>
  <section class="section">
    <h2 class="title">{{ title }}</h2>
    <slot v-if="bare" />
    <ul v-else class="list">
      <slot />
    </ul>
  </section>
</template>

<style scoped>
.section {
  display: flex;
  flex-direction: column;
  gap: var(--fs-space-12);
  min-width: 0;
}

.title {
  font-size: 20px;
  font-weight: 700;
  letter-spacing: -0.02em;
  line-height: 1.2;
}

.list {
  padding: 0;
  overflow: hidden;
  border: 1px solid var(--fs-line);
  border-radius: var(--fs-radius-lg);
  background: var(--fs-surface);
  list-style: none;
}

@media (min-width: 768px) {
  .section {
    gap: var(--fs-space-16);
  }

  .title {
    font-size: 24px;
  }
}
</style>
