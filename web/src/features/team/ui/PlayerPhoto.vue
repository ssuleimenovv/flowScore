<script setup lang="ts">
import type { PlayerPhoto } from '@/shared/api/types'
import PlayerImage from '@/shared/ui/PlayerImage.vue'

// A player's photo square from the Team board; the board's silhouette for a
// player without one. "number" pins the shirt number to its corner, as on
// MobileTeam; the desktop has a column for it.
// "hero" is the player page's: 104 px on MobilePlayer, 200 px on Player
const {
  photo,
  number = '',
  size = 'row',
} = defineProps<{ photo: PlayerPhoto | null; number?: string; size?: 'row' | 'hero' }>()
</script>

<template>
  <span class="photo" :class="size" aria-hidden="true">
    <PlayerImage :photo :small="size === 'row'">
      <svg viewBox="0 0 48 48" preserveAspectRatio="xMidYMax meet">
        <circle cx="24" cy="19" r="8.5" />
        <path d="M7 48c1.5-10 8.5-15.5 17-15.5S39.5 38 41 48z" />
      </svg>
    </PlayerImage>
    <span v-if="number" class="number">{{ number }}</span>
  </span>
</template>

<style scoped>
/* Phone, as on MobileTeam */
.photo {
  position: relative;
  display: block;
  flex-shrink: 0;
  width: 48px;
  height: 48px;
  overflow: hidden;
  border-radius: 10px;
  background: var(--fs-surface-2);
}

svg {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  fill: var(--fs-faint);
}

.number {
  position: absolute;
  right: 3px;
  bottom: 3px;
  display: flex;
  align-items: center;
  justify-content: center;
  min-width: 16px;
  height: 16px;
  padding: 0 var(--fs-space-4);
  border-radius: 5px;
  background: var(--fs-tint);
  color: var(--fs-bg);
  font-family: var(--fs-font-display);
  font-size: 11px;
  font-weight: 800;
}

.hero {
  width: 104px;
  height: 104px;
  border-radius: 21px;
}

.hero .number {
  right: 6px;
  bottom: 6px;
  min-width: 27px;
  height: 27px;
  border-radius: 7px;
  font-size: 17px;
}

/* Desktop, as on Team: smaller, the number has its own column */
@media (min-width: 768px) {
  .row {
    width: 44px;
    height: 44px;
    border-radius: 9px;
  }

  .row .number {
    display: none;
  }

  .hero {
    width: 200px;
    height: 200px;
    border-radius: 40px;
  }

  .hero .number {
    right: 12px;
    bottom: 12px;
    min-width: 52px;
    height: 52px;
    border-radius: 14px;
    font-size: 32px;
  }
}
</style>
