<script setup lang="ts">
import { ref } from 'vue'
import type { PlayerPhoto } from '@/shared/api/types'

// A player's photo from Wikimedia Commons, over the whole of its box. The
// slot stands in for a player without one, and for a photo that did not load;
// "over" lies on the photo.
const { photo, small = false } = defineProps<{ photo: PlayerPhoto | null; small?: boolean }>()
const failed = ref(false)
</script>

<template>
  <!-- The name is always beside it, so a screen reader needs no alt -->
  <template v-if="photo && !failed">
    <img
      class="image"
      :src="small ? photo.thumb : photo.url"
      alt=""
      loading="lazy"
      decoding="async"
      @error="failed = true"
    />
    <slot name="over" />
  </template>
  <slot v-else />
</template>

<style scoped>
/* Most are portraits: cut from the bottom, never the head */
.image {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  object-position: 50% 0;
}
</style>
