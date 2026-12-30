<script setup lang="ts">
import { RouterLink } from 'vue-router'

// One row of the results: a picture, a name with a line under it, and what
// stands at the end. Without "to" there is no page to open. The slot "action"
// is for a button of its own, beside the link and not inside it.
const { to } = defineProps<{ to?: string }>()
defineEmits<{ open: [] }>()
</script>

<template>
  <li class="row">
    <component
      :is="to ? RouterLink : 'div'"
      v-bind="to ? { to } : {}"
      class="main"
      :class="{ 'fs-link': to }"
      @click="to && $emit('open')"
    >
      <slot name="lead" />
      <span class="what">
        <span class="name"><slot /></span>
        <span v-if="$slots.sub" class="sub"><slot name="sub" /></span>
      </span>
      <slot name="end" />
    </component>
    <slot name="action" />
  </li>
</template>

<style scoped>
.row {
  display: flex;
  align-items: center;
  padding: 0 var(--fs-space-16);
}

.row + .row {
  border-top: 1px solid var(--fs-line);
}

.main {
  display: flex;
  flex: 1;
  gap: 14px;
  align-items: center;
  min-width: 0;
  min-height: 68px;
  padding: var(--fs-space-12) 0;
  color: var(--fs-text);
  text-decoration: none;
}

.what {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
}

.name {
  font-size: 16px;
  font-weight: 600;
  line-height: 1.3;
}

.sub {
  color: var(--fs-muted);
  font-size: var(--fs-text-footnote);
  line-height: 1.4;
}

@media (min-width: 768px) {
  .row {
    padding: 0 20px;
  }
}

@media (hover: hover) {
  .row:has(.fs-link:hover) {
    background: color-mix(in srgb, var(--fs-surface-2) 50%, transparent);
  }
}
</style>
