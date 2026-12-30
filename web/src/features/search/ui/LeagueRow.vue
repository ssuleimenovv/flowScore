<script setup lang="ts">
import { competitionKind } from '@/features/league/league'
import type { SearchLeague } from '@/shared/api/types'
import { leagueLogo, needsPlate } from '@/shared/media/logos'
import AppIcon from '@/shared/ui/AppIcon.vue'
import MarkedText from './MarkedText.vue'
import ResultRow from './ResultRow.vue'

const { league, query } = defineProps<{ league: SearchLeague; query: string }>()
defineEmits<{ open: [] }>()

const KIND = { league: 'Чемпионат', euro: 'Еврокубок', cup: 'Кубок' } as const
</script>

<template>
  <ResultRow :to="`/leagues?league=${encodeURIComponent(league.id)}`" @open="$emit('open')">
    <template #lead>
      <span class="emblem" aria-hidden="true">
        <template v-if="leagueLogo(league.id, 32)">
          <img class="on-light" :src="leagueLogo(league.id, 32)!" alt="" />
          <img
            class="on-dark"
            :class="{ plate: needsPlate(league.id) }"
            :src="leagueLogo(league.id, 32, 'dark')!"
            alt=""
          />
        </template>
        <AppIcon v-else name="trophy" />
      </span>
    </template>
    <MarkedText :text="league.name" :query />
    <template #sub>{{ KIND[competitionKind(league.id)] }}</template>
    <template #end><AppIcon class="chevron" name="back" :size="18" /></template>
  </ResultRow>
</template>

<style scoped>
.emblem {
  display: grid;
  flex-shrink: 0;
  place-items: center;
  width: 40px;
  height: 40px;
  color: var(--fs-muted);
}

.emblem img {
  width: 32px;
  height: 32px;
  object-fit: contain;
}

/* ESPN draws each logo twice, one for each theme */
.on-light {
  display: none;
}

:root[data-theme='light'] .on-light {
  display: block;
}

:root[data-theme='light'] .on-dark {
  display: none;
}

.plate {
  padding: 3px;
  border-radius: var(--fs-radius-sm);
  background: var(--fs-on-art);
}

.chevron {
  flex-shrink: 0;
  color: var(--fs-muted);
  transform: scaleX(-1);
}
</style>
