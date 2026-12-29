<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { liveMinute } from '@/features/home/home'
import LiveBadge from '@/features/match/ui/LiveBadge.vue'
import TeamBadge from '@/features/match/ui/TeamBadge.vue'
import { kickoffLine } from '@/features/team/team'
import type { MatchSummary } from '@/shared/api/types'
import { matchTeamLogo } from '@/shared/media/logos'
import ChancesBar from './ChancesBar.vue'

// A match to pick (StubScreensExtended): when it is, or the score of one
// under way, and each side's chance. The whole card opens the simulator.
const { match, now } = defineProps<{ match: MatchSummary; now: number }>()

const live = computed(() => match.status !== 'scheduled')
const sides = computed(() =>
  (['home', 'away'] as const).map((side) => ({
    side,
    team: match[side],
    chance: match.prediction?.current[side],
  })),
)
</script>

<template>
  <RouterLink :to="{ name: 'simulator', params: { matchId: match.id } }" class="pick">
    <span class="when">
      <span>{{ match.competition.name }}</span>
      <span v-if="live" class="live">
        <span class="score">{{ match.score.home }}:{{ match.score.away }}</span>
        <LiveBadge :status="match.status" :minute="liveMinute(match, now)" short />
      </span>
      <span v-else>{{ kickoffLine(match, new Date(now)) }}</span>
    </span>
    <span v-for="s in sides" :key="s.side" class="team">
      <TeamBadge
        :code="s.team.code"
        :side="s.side"
        size="sm"
        :logo="matchTeamLogo(match, s.side, 32)"
      />
      <span class="name">{{ s.team.name }}</span>
      <span class="chance">{{ s.chance }}%</span>
    </span>
    <ChancesBar v-if="match.prediction" :chances="match.prediction.current" />
  </RouterLink>
</template>

<style scoped>
.pick {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding: var(--fs-space-16);
  border: 1px solid var(--fs-line);
  border-radius: var(--fs-radius-lg);
  background: var(--fs-surface);
  color: var(--fs-text);
  text-decoration: none;
  transition: transform var(--fs-duration-lift) var(--fs-ease);
}

.pick:active {
  transform: scale(0.985);
}

.when {
  display: flex;
  gap: var(--fs-space-12);
  align-items: center;
  justify-content: space-between;
  min-height: 24px;
  color: var(--fs-muted);
  font-size: var(--fs-text-footnote);
}

.live {
  display: flex;
  gap: 10px;
  align-items: center;
}

.score {
  color: var(--fs-text);
  font-family: var(--fs-font-mono);
  font-size: var(--fs-text-headline);
  font-variant-numeric: tabular-nums;
  font-weight: 600;
}

.team {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  gap: var(--fs-space-12);
  align-items: center;
}

.name {
  overflow: hidden;
  font-size: var(--fs-text-headline);
  font-weight: 600;
  line-height: 1.2;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.chance {
  font-family: var(--fs-font-mono);
  font-size: var(--fs-text-subheadline);
  font-variant-numeric: tabular-nums;
  font-weight: 600;
}

@media (min-width: 768px) {
  .pick {
    gap: var(--fs-space-16);
    padding: 20px var(--fs-space-24);
  }
}

@media (hover: hover) and (min-width: 768px) {
  .pick:hover:not(:active) {
    transform: translateY(-3px);
  }
}

@media (prefers-reduced-motion: reduce) {
  .pick {
    transform: none !important;
  }
}
</style>
