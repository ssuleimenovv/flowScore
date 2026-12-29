<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { Side } from '@/shared/api/types'
import { darkTeamLogo } from '@/shared/media/logos'

// A team's crest, or its three letters when there is none: a demo match's
// teams have no crest, and a crest that fails to load falls back as well.
// "lg" is the desktop scoreboard, "md" the phone one, "sm" a card on the home
// screen, "xs" a row of the league table, "mini" a team's name in a list.
// Without a side the tile is neutral.
// "hero" the team page's card, "club" a club's card in "Избранное", "list"
// a row of clubs to follow
const {
  code,
  side,
  logo = null,
  size = 'lg',
} = defineProps<{
  code: string
  side?: Side
  logo?: string | null
  size?: 'hero' | 'duel' | 'club' | 'lg' | 'md' | 'list' | 'sm' | 'xs' | 'mini'
}>()

const failed = ref(false)
const onDark = computed(() => (logo ? darkTeamLogo(logo) : null))
watch(
  () => logo,
  () => (failed.value = false),
)
</script>

<template>
  <span
    class="badge"
    :class="[side ?? 'neutral', size, { crest: logo && !failed }]"
    aria-hidden="true"
  >
    <template v-if="logo && !failed">
      <img
        class="logo"
        :class="{ 'light-only': onDark }"
        :src="logo"
        alt=""
        loading="lazy"
        decoding="async"
        @error="failed = true"
      />
      <!-- The theme hides one of the two; a hidden lazy image is not loaded -->
      <img
        v-if="onDark"
        class="logo dark-only"
        :src="onDark"
        alt=""
        loading="lazy"
        decoding="async"
        @error="failed = true"
      />
    </template>
    <template v-else>{{ code }}</template>
  </span>
</template>

<style scoped>
.badge {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  font-family: var(--fs-font-display);
  font-weight: 800;
  letter-spacing: 0.04em;
}

/* The team page: 64px on MobileTeam, 112px on Team */
.hero {
  width: 64px;
  height: 64px;
  border-radius: 18px;
  font-size: 20px;
}

@media (min-width: 768px) {
  .hero {
    width: 112px;
    height: 112px;
    border-radius: 31px;
    font-size: 36px;
  }
}

/* "Избранное": 52px on the phone, 76px on the desktop */
.club {
  width: 52px;
  height: 52px;
  border-radius: 15px;
  font-size: var(--fs-text-headline);
}

@media (min-width: 768px) {
  .club {
    width: 76px;
    height: 76px;
    border-radius: 21px;
    font-size: 24px;
  }
}

.lg {
  width: 72px;
  height: 72px;
  border-radius: var(--fs-radius-lg);
  font-size: 23px;
}

.md {
  width: 52px;
  height: 52px;
  border-radius: 15px;
  font-size: var(--fs-text-headline);
}

.list {
  width: 40px;
  height: 40px;
  border-radius: 11px;
  font-size: 13px;
}

.sm {
  width: 32px;
  height: 32px;
  border-radius: 9px;
  font-size: 10px;
}

.xs {
  width: 30px;
  height: 30px;
  border-radius: var(--fs-radius-sm);
  font-size: 11px;
}

.mini {
  width: 18px;
  height: 18px;
  border-radius: 5px;
  font-size: 7px;
}

.home {
  background: var(--fs-home-soft);
  color: var(--fs-home);
}

.away {
  background: var(--fs-away-soft);
  color: var(--fs-away);
}

.neutral {
  background: var(--fs-surface-2);
  color: var(--fs-text);
}

/* A crest stands on its own, as in FotMob: no colored tile behind it */
.badge.crest {
  background: transparent;
}

.logo {
  width: 88%;
  height: 88%;
  object-fit: contain;
}

/* Dark is the theme without a mark on the root, as in tokens.css */
.light-only,
:root[data-theme='light'] .dark-only {
  display: none;
}

:root[data-theme='light'] .light-only {
  display: block;
}

/* The picker's match: 56px on the phone, 96px on the desktop */
.duel {
  width: 56px;
  height: 56px;
  border-radius: 16px;
  font-size: 18px;
}

@media (min-width: 768px) {
  .duel {
    width: 96px;
    height: 96px;
    border-radius: 27px;
    font-size: 30px;
  }
}
</style>
