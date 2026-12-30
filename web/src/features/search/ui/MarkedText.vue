<script setup lang="ts">
import { computed } from 'vue'
import { marked } from '../search'

// A name with what was typed in the accent colour
const { text, query } = defineProps<{ text: string; query: string }>()
const parts = computed(() => marked(text, query))
</script>

<template>
  <template v-for="(p, i) in parts" :key="i">
    <mark v-if="p.hit" class="hit">{{ p.text }}</mark>
    <template v-else>{{ p.text }}</template>
  </template>
</template>

<style scoped>
.hit {
  background: none;
  color: var(--fs-home);
}
</style>
