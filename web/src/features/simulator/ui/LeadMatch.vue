<script setup lang="ts">
import { computed } from 'vue'
import { liveMinute } from '@/features/home/home'
import LiveBadge from '@/features/match/ui/LiveBadge.vue'
import TeamBadge from '@/features/match/ui/TeamBadge.vue'
import type { MatchSummary } from '@/shared/api/types'
import { matchTeamLogo } from '@/shared/media/logos'
import AppButton from '@/shared/ui/AppButton.vue'
import { useClubColors } from '../useClubColors'
import ChancesBar from './ChancesBar.vue'

// The match under way that opens the picker (StubScreensExtended): the two
// clubs in their colours, the score, the chances now, and the way in
const { match, now } = defineProps<{ match: MatchSummary; now: number }>()

const colors = useClubColors(() => match)
const wash = computed(() => {
  const { home, away } = colors.value
  return {
    ...(home && { '--a-dark': home.dark, '--a-light': home.light }),
    ...(away && { '--b-dark': away.dark, '--b-light': away.light }),
  }
})
</script>

<template>
  <article class="lead fs-in" :style="wash">
    <h2 class="fs-sr-only">{{ match.home.name }} — {{ match.away.name }}</h2>
    <div class="teams">
      <div class="team">
        <TeamBadge
          :code="match.home.code"
          side="home"
          size="duel"
          :logo="matchTeamLogo(match, 'home', 96)"
        />
        <span>{{ match.home.name }}</span>
      </div>
      <div class="middle">
        <LiveBadge :status="match.status" :minute="liveMinute(match, now)" short />
        <span class="score">{{ match.score.home }}:{{ match.score.away }}</span>
      </div>
      <div class="team away">
        <TeamBadge
          :code="match.away.code"
          side="away"
          size="duel"
          :logo="matchTeamLogo(match, 'away', 96)"
        />
        <span>{{ match.away.name }}</span>
      </div>
    </div>

    <div class="odds">
      <template v-if="match.prediction">
        <ChancesBar :chances="match.prediction.current" class="bar" />
        <div class="numbers">
          <span class="number">
            <span class="cut">{{ match.home.name }}</span>
            <b>{{ match.prediction.current.home }}%</b>
          </span>
          <span class="number">
            Ничья <b>{{ match.prediction.current.draw }}%</b>
          </span>
          <span class="number last">
            <span class="cut">{{ match.away.name }}</span>
            <b>{{ match.prediction.current.away }}%</b>
          </span>
        </div>
      </template>
      <AppButton class="go" :to="{ name: 'simulator', params: { matchId: match.id } }">
        Открыть симулятор
      </AppButton>
    </div>
  </article>
</template>

<style scoped>
/* The home club's colour comes from the left, the away club's from the right */
.lead {
  --a: color-mix(in srgb, var(--a-dark, var(--fs-home)) 26%, var(--fs-surface));
  --b: color-mix(in srgb, var(--b-dark, var(--fs-away)) 26%, var(--fs-surface));

  overflow: hidden;
  border: 1px solid var(--fs-line);
  border-radius: var(--fs-radius-lg);
  background: linear-gradient(
    100deg,
    var(--a) 0,
    var(--fs-surface) 42%,
    var(--fs-surface) 58%,
    var(--b) 100%
  );
}

:root[data-theme='light'] .lead {
  --a: color-mix(in srgb, var(--a-light, var(--fs-home)) 16%, var(--fs-surface));
  --b: color-mix(in srgb, var(--b-light, var(--fs-away)) 16%, var(--fs-surface));
}

.teams {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
  gap: 10px;
  align-items: center;
  padding: 22px var(--fs-space-16) 18px;
}

.team {
  display: flex;
  flex-direction: column;
  gap: 10px;
  align-items: center;
  font-size: var(--fs-text-subheadline);
  font-weight: 700;
  line-height: 1.1;
  text-align: center;
}

.middle {
  display: flex;
  flex-direction: column;
  gap: var(--fs-space-16);
  align-items: center;
}

.score {
  font-family: var(--fs-font-display);
  font-size: 60px;
  font-variant-numeric: tabular-nums;
  font-weight: 800;
  line-height: 0.8;
}

.odds {
  padding: 0 var(--fs-space-16) 18px;
}

.bar {
  height: 10px;
}

.numbers {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
  gap: var(--fs-space-12);
  margin-top: 10px;
  color: var(--fs-muted);
  font-size: var(--fs-text-footnote);
}

.number {
  display: flex;
  gap: 5px;
  min-width: 0;
}

.last {
  justify-content: flex-end;
}

.cut {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.numbers b {
  color: var(--fs-text);
  font-family: var(--fs-font-mono);
  font-variant-numeric: tabular-nums;
  font-weight: 600;
}

.go {
  width: 100%;
  margin-top: var(--fs-space-16);
}

@media (min-width: 768px) {
  .teams {
    gap: var(--fs-space-32);
    padding: 36px 44px 30px;
  }

  .team {
    flex-direction: row;
    gap: 22px;
    font-size: 28px;
    letter-spacing: -0.02em;
    text-align: left;
  }

  .away {
    flex-direction: row-reverse;
    text-align: right;
  }

  .score {
    font-size: 104px;
  }

  .odds {
    padding: 0 44px 30px;
  }

  .go {
    width: auto;
    margin-top: 22px;
  }
}
</style>
