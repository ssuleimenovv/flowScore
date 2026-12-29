<script setup lang="ts">
import { computed } from 'vue'
import { flowText } from '@/features/league/league'
import LiveBadge from '@/features/match/ui/LiveBadge.vue'
import TeamBadge from '@/features/match/ui/TeamBadge.vue'
import { teamAccent } from '@/features/team/clubColor'
import {
  averageFlow,
  form,
  kickoffLine,
  opponentOf,
  scoreFor,
  teamPath,
  upcoming,
  venueOf,
} from '@/features/team/team'
import ResultChip from '@/features/team/ui/ResultChip.vue'
import type { TeamPage } from '@/shared/api/types'
import { teamLogo } from '@/shared/media/logos'
import AppIcon from '@/shared/ui/AppIcon.vue'
import FollowCard from './FollowCard.vue'

// A club the user follows (StubScreensExtended): its crest and colour, the
// season's Flow, the last five results and the next match, or the one under
// way with its score. page is null when it did not come.
const { id, page, now, editing } = defineProps<{
  id: string
  page: TeamPage | null
  now: Date
  editing: boolean
}>()
defineEmits<{ remove: [] }>()

const name = computed(() => page?.team.name ?? 'Нет данных')
const accent = computed(() => (page ? teamAccent(page.colors, page.league?.id ?? null) : null))
const last = computed(() => form(page?.matches ?? []))
const next = computed(() => upcoming(page?.matches ?? [], 1)[0] ?? null)
const live = computed(() => next.value?.state === 'in')
</script>

<template>
  <FollowCard :to="teamPath(id)" :name :accent :editing @remove="$emit('remove')">
    <div class="wash">
      <div class="head">
        <TeamBadge :code="page?.team.code ?? ''" :logo="teamLogo(id, 76)" size="club" />
        <div>
          <h3 class="name">{{ name }}</h3>
          <p v-if="!page" class="sub">Попробуем ещё раз чуть позже</p>
          <p v-else-if="page.league" class="sub">
            {{ page.league.name }}, <span class="place">{{ page.league.rank }}-е место</span>
          </p>
        </div>
        <!-- In the edit mode the minus takes its corner -->
        <div v-if="page" class="flow" :class="{ hidden: editing }">
          <span class="value">{{ flowText(averageFlow(page.matches, id)) }}</span>
          <span class="caption">FLOW</span>
        </div>
      </div>

      <div v-if="last.length > 0" class="form">
        <ResultChip v-for="(r, i) in last" :key="i" :result="r" />
        <span class="note">последние {{ last.length }}</span>
      </div>

      <div v-if="page && next" class="next">
        <TeamBadge
          :code="opponentOf(next, id).code"
          :logo="teamLogo(opponentOf(next, id).id, 32)"
          size="sm"
        />
        <div class="against">
          <span class="opponent">{{ opponentOf(next, id).name }}</span>
          <span class="when">
            <template v-if="!live">{{ kickoffLine(next, now) }} · </template>
            {{ venueOf(next, id) }}
          </span>
        </div>
        <span v-if="live" class="live">
          <span class="score">{{ scoreFor(next, id) }}</span>
          <LiveBadge status="live" :minute="next.clock.replace(/'/g, '′')" short />
        </span>
        <AppIcon v-else class="chevron" name="back" :size="18" />
      </div>
      <p v-else-if="page" class="next none">Ближайших матчей пока нет.</p>
    </div>
  </FollowCard>
</template>

<style scoped>
/* A club wears its colour: a wash from the crest's corner */
.wash {
  display: flex;
  flex-direction: column;
  height: 100%;
  background: linear-gradient(155deg, var(--fs-tint-wash) 0, var(--fs-surface) 62%);
}

.head {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  gap: 14px;
  align-items: center;
  padding: var(--fs-space-16) var(--fs-space-16) 14px;
}

.name {
  font-size: 20px;
  font-weight: 700;
  letter-spacing: -0.02em;
  line-height: 1.15;
}

.sub {
  margin-top: var(--fs-space-4);
  color: var(--fs-muted);
  font-size: var(--fs-text-footnote);
}

/* «2-е место» would break at the hyphen */
.place {
  white-space: nowrap;
}

.flow {
  display: flex;
  flex-direction: column;
  gap: var(--fs-space-8);
  align-items: flex-end;
}

.hidden {
  visibility: hidden;
}

.value {
  color: var(--fs-tint);
  font-family: var(--fs-font-display);
  font-size: 46px;
  font-variant-numeric: tabular-nums;
  font-weight: 800;
  line-height: 0.8;
}

.caption {
  color: var(--fs-muted);
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.12em;
  line-height: 1;
}

.form {
  display: flex;
  gap: 6px;
  align-items: center;
  padding: 0 var(--fs-space-16) 14px;
}

.note {
  margin-left: auto;
  color: var(--fs-muted);
  font-size: var(--fs-text-footnote);
}

.next {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  gap: var(--fs-space-12);
  align-items: center;
  margin-top: auto;
  padding: var(--fs-space-12) var(--fs-space-16);
  border-top: 1px solid var(--fs-line);
}

.none {
  display: block;
  color: var(--fs-muted);
  font-size: var(--fs-text-footnote);
}

.against {
  display: flex;
  flex-direction: column;
}

.opponent {
  font-size: var(--fs-text-subheadline);
  font-weight: 600;
  line-height: 1.3;
}

.when {
  color: var(--fs-muted);
  font-size: var(--fs-text-footnote);
  line-height: 1.4;
}

.live {
  display: flex;
  gap: var(--fs-space-12);
  align-items: center;
}

.score {
  font-family: var(--fs-font-mono);
  font-size: 22px;
  font-variant-numeric: tabular-nums;
  font-weight: 600;
}

/* The board's chevron is the back one looking right */
.chevron {
  color: var(--fs-muted);
  transform: scaleX(-1);
}

@media (min-width: 768px) {
  .head {
    gap: 18px;
    padding: var(--fs-space-24) var(--fs-space-24) 20px;
  }

  .name {
    font-size: 24px;
  }

  .value {
    font-size: 64px;
  }

  .form {
    padding: 0 var(--fs-space-24) 20px;
  }

  .next {
    padding: 14px var(--fs-space-24);
  }
}
</style>
