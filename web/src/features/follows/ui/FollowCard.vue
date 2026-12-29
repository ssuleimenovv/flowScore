<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { tintStyle, type Accent } from '@/features/league/accents'

// What a club's card and a player's share: the whole card is the way to the
// page, it wears the club's colour, and in the edit mode it has a red minus.
const { to, name, accent, editing } = defineProps<{
  to: string
  name: string
  accent: Accent | null
  editing: boolean
}>()
defineEmits<{ remove: [] }>()
</script>

<template>
  <article class="follow fs-tinted" :class="{ editing }" :style="tintStyle(accent)">
    <slot />
    <RouterLink v-if="!editing" :to class="cover" :aria-label="name" />
    <button
      v-else
      type="button"
      class="remove fs-press"
      :aria-label="`Убрать из избранного: ${name}`"
      @click="$emit('remove')"
    />
  </article>
</template>

<style scoped>
.follow {
  position: relative;
  height: 100%;
  overflow: hidden;
  border: 1px solid var(--fs-line);
  border-radius: var(--fs-radius-lg);
  background: var(--fs-surface);
  transition: transform var(--fs-duration-lift) var(--fs-ease);
}

.cover {
  position: absolute;
  inset: 0;
  border-radius: inherit;
}

/* The card clips what sticks out of it, so the ring is drawn inside */
.cover:focus-visible {
  outline-offset: -3px;
}

/* A 24 px circle in a 44 px target */
.remove {
  position: absolute;
  top: 0;
  right: 0;
  display: grid;
  place-items: center;
  width: var(--fs-touch);
  height: var(--fs-touch);
  padding: 0;
  border: 0;
  background: none;
  cursor: pointer;
}

.remove::before,
.remove::after {
  grid-area: 1 / 1;
  content: '';
}

.remove::before {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: var(--fs-accent);
}

.remove::after {
  z-index: 1;
  width: 10px;
  height: 2px;
  border-radius: 1px;
  background: var(--fs-on-accent);
}

.follow:active:not(.editing) {
  transform: scale(0.985);
}

@media (hover: hover) and (min-width: 768px) {
  .follow:hover:not(.editing, :active) {
    transform: translateY(-3px);
  }
}

@media (prefers-reduced-motion: reduce) {
  .follow {
    transform: none !important;
  }
}
</style>
