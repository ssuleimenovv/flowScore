<script setup lang="ts">
import { watch } from 'vue'
import { RouterLink } from 'vue-router'
import AppIcon from '@/shared/ui/AppIcon.vue'
import { useFollowsStore } from '@/stores/follows'
import { useSessionStore } from '@/stores/session'
import BellDot from './BellDot.vue'

// The bell of both headers. What the dot needs is asked for by BellDot, so a
// guest, or someone who follows no club, costs no requests.
const { size } = defineProps<{ size: number }>()

const session = useSessionStore()
const follows = useFollowsStore()
watch(
  () => session.signedIn,
  () => void follows.load(),
  { immediate: true },
)
</script>

<template>
  <RouterLink to="/notifications" class="bell fs-link">
    <AppIcon name="bell" :size />
    <span class="fs-sr-only">Уведомления</span>
    <BellDot v-if="session.signedIn && follows.teams.length > 0" />
  </RouterLink>
</template>

<style scoped>
.bell {
  position: relative;
}
</style>
