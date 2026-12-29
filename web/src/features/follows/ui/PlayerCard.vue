<script setup lang="ts">
import { computed } from 'vue'
import TeamBadge from '@/features/match/ui/TeamBadge.vue'
import { clubLeague, playerPath, totals } from '@/features/player/player'
import { teamAccent } from '@/features/team/clubColor'
import type { PlayerPage } from '@/shared/api/types'
import { teamLogo } from '@/shared/media/logos'
import PlayerImage from '@/shared/ui/PlayerImage.vue'
import { clubLine, lastMatch, numberOf } from '../favorites'
import FollowCard from './FollowCard.vue'

// A player the user follows (StubScreensExtended): known by the photo with
// the number, or by the number alone in the club's colour, with the season's
// goals, assists and matches and what they did in the last one. page is null
// when it did not come.
const { id, page, editing } = defineProps<{
  id: string
  page: PlayerPage | null
  editing: boolean
}>()
defineEmits<{ remove: [] }>()

const name = computed(() => page?.player.name ?? 'Нет данных')
const accent = computed(() => (page ? teamAccent(page.colors, clubLeague(page.matches)) : null))
const last = computed(() => lastMatch(page?.matches ?? []))
const stats = computed(() => {
  const t = totals(page?.matches ?? [])
  return [
    { label: 'Голы', value: t.goals },
    { label: 'Ассисты', value: t.assists },
    { label: 'Матчи', value: t.matches },
  ]
})
</script>

<template>
  <FollowCard :to="playerPath(id)" :name :accent :editing @remove="$emit('remove')">
    <div class="columns">
      <div class="number" aria-hidden="true">
        <PlayerImage :photo="page?.player.photo ?? null">
          {{ page ? numberOf(page.player) : '' }}
          <template #over>
            <span v-if="page?.player.number" class="shirt">{{ page.player.number }}</span>
          </template>
        </PlayerImage>
      </div>
      <div class="about">
        <div>
          <h3 class="name" :class="{ short: editing }">{{ name }}</h3>
          <p v-if="page" class="club-line">
            <TeamBadge
              v-if="page.player.team"
              :code="page.player.team.code"
              :logo="teamLogo(page.player.team.id, 18)"
              size="mini"
            />
            {{ clubLine(page.player) }}
          </p>
          <p v-else class="club-line">Попробуем ещё раз чуть позже</p>
        </div>
        <template v-if="page">
          <dl class="stats">
            <div v-for="s in stats" :key="s.label" class="stat">
              <dt>{{ s.label }}</dt>
              <dd>{{ s.value }}</dd>
            </div>
          </dl>
          <p class="last">
            <template v-if="last">
              <b>{{ last.did }}</b> {{ last.where }}
            </template>
            <template v-else>В этом сезоне матчей пока нет</template>
          </p>
        </template>
      </div>
    </div>
  </FollowCard>
</template>

<style scoped>
.columns {
  display: grid;
  grid-template-columns: 88px minmax(0, 1fr);
  height: 100%;
}

.number {
  position: relative;
  display: grid;
  place-items: center;
  min-height: 88px;
  background: var(--fs-tint-wash);
  color: var(--fs-tint);
  font-family: var(--fs-font-display);
  font-size: 68px;
  font-variant-numeric: tabular-nums;
  font-weight: 800;
  letter-spacing: -0.02em;
  line-height: 0.8;
}

/* On the photo the number goes into its corner, as in a squad */
.shirt {
  position: absolute;
  right: 6px;
  bottom: 6px;
  display: grid;
  place-items: center;
  min-width: 27px;
  height: 27px;
  padding: 0 var(--fs-space-4);
  border-radius: 7px;
  background: var(--fs-tint);
  color: var(--fs-bg);
  font-size: 17px;
  letter-spacing: 0;
  line-height: 1;
}

.about {
  display: flex;
  flex-direction: column;
  gap: var(--fs-space-12);
  padding: 14px var(--fs-space-16);
}

.name {
  font-size: 20px;
  font-weight: 700;
  letter-spacing: -0.015em;
  line-height: 1.2;
}

/* Room for the minus in the corner */
.short {
  padding-right: 24px;
}

.club-line {
  display: flex;
  gap: 7px;
  align-items: center;
  margin-top: 5px;
  color: var(--fs-muted);
  font-size: var(--fs-text-footnote);
}

.stats {
  display: flex;
  gap: 22px;
  margin: 0;
}

.stat {
  display: flex;
  flex-direction: column-reverse;
  gap: 7px;
}

.stat dt {
  color: var(--fs-muted);
  font-size: var(--fs-text-caption);
  line-height: 1;
}

.stat dd {
  margin: 0;
  font-family: var(--fs-font-display);
  font-size: 28px;
  font-variant-numeric: tabular-nums;
  font-weight: 800;
  line-height: 0.8;
}

.last {
  margin-top: auto;
  padding-top: var(--fs-space-12);
  border-top: 1px solid var(--fs-line);
  color: var(--fs-muted);
  font-size: var(--fs-text-footnote);
  line-height: 1.4;
}

.last b {
  color: var(--fs-text);
  font-weight: 600;
}

@media (min-width: 768px) {
  .columns {
    grid-template-columns: 128px minmax(0, 1fr);
  }

  .number {
    font-size: 104px;
  }

  .about {
    gap: 14px;
    padding: 20px var(--fs-space-24);
  }

  .stats {
    gap: 26px;
  }

  .stat dd {
    font-size: 34px;
  }
}
</style>
