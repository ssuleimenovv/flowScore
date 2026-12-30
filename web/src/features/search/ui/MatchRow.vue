<script setup lang="ts">
import TeamBadge from '@/features/match/ui/TeamBadge.vue'
import type { SearchMatch } from '@/shared/api/types'
import { teamLogo } from '@/shared/media/logos'
import AppIcon from '@/shared/ui/AppIcon.vue'
import { matchLine } from '../search'
import MarkedText from './MarkedText.vue'
import ResultRow from './ResultRow.vue'

// A match: the two crests, one over the other, and the score once there is
// one. The gateway follows only the matches near today, and only they have a
// page: "followed" says this is one of them.
const { match, query, now, followed } = defineProps<{
  match: SearchMatch
  query: string
  now: Date
  followed: boolean
}>()
defineEmits<{ open: [] }>()
</script>

<template>
  <ResultRow
    :to="followed ? `/matches/${encodeURIComponent(match.id)}` : undefined"
    @open="$emit('open')"
  >
    <template #lead>
      <span class="pair" aria-hidden="true">
        <TeamBadge :code="match.home.code" :logo="teamLogo(match.home.id, 32)" size="sm" />
        <TeamBadge
          class="second"
          :code="match.away.code"
          :logo="teamLogo(match.away.id, 32)"
          size="sm"
        />
      </span>
    </template>
    <MarkedText :text="`${match.home.name} — ${match.away.name}`" :query />
    <template #sub>{{ matchLine(match, now) }}</template>
    <template #end>
      <span v-if="match.score" class="score" :class="{ live: match.state === 'in' }">
        {{ match.score.home }}:{{ match.score.away }}
      </span>
      <AppIcon v-else-if="followed" class="chevron" name="back" :size="18" />
    </template>
  </ResultRow>
</template>

<style scoped>
.pair {
  position: relative;
  flex-shrink: 0;
  width: 52px;
  height: 44px;
}

.pair .second {
  position: absolute;
  right: 0;
  bottom: 0;
}

.score {
  flex-shrink: 0;
  font-family: var(--fs-font-mono);
  font-size: 17px;
  font-variant-numeric: tabular-nums;
  font-weight: 600;
}

.live {
  color: var(--fs-live);
}

.chevron {
  flex-shrink: 0;
  color: var(--fs-muted);
  transform: scaleX(-1);
}
</style>
