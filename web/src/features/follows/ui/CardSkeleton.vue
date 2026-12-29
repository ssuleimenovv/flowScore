<script setup lang="ts">
import AppCard from '@/shared/ui/AppCard.vue'
import AppSkeleton from '@/shared/ui/AppSkeleton.vue'

// A card of "Избранное" on its way: a crest, two lines and a number, then
// the form and the next match
</script>

<template>
  <AppCard class="placeholder">
    <div class="head">
      <AppSkeleton width="52px" :height="52" round />
      <div class="lines">
        <AppSkeleton width="65%" :height="20" />
        <AppSkeleton width="45%" :height="13" />
      </div>
      <AppSkeleton width="48px" :height="42" />
    </div>
    <AppSkeleton width="164px" :height="28" />
    <AppSkeleton width="80%" :height="15" />
  </AppCard>
</template>

<style scoped>
.placeholder {
  display: flex;
  flex-direction: column;
  gap: var(--fs-space-16);
  height: 100%;
  padding: var(--fs-space-16);
}

.head {
  display: flex;
  gap: 14px;
  align-items: center;
}

.lines {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: var(--fs-space-8);
}
</style>
