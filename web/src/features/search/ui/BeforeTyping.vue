<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import LeagueLeaders from '@/features/follows/ui/LeagueLeaders.vue'
import { usePages } from '@/features/follows/usePages'
import TeamBadge from '@/features/match/ui/TeamBadge.vue'
import { teamPath } from '@/features/team/team'
import { teamLogo } from '@/shared/media/logos'
import AppIcon from '@/shared/ui/AppIcon.vue'
import AppSkeleton from '@/shared/ui/AppSkeleton.vue'

// The search before a word is typed (StubScreensExtended): the clubs the user
// follows and what they opened from here before. Someone new to it all gets
// the leaders of the leagues.
const { teams, recents, settled } = defineProps<{
  teams: string[]
  recents: readonly string[]
  settled: boolean // the follows are known, so an empty list means no follows
}>()
defineEmits<{
  pick: [name: string]
  forget: [name: string]
  clear: []
  follow: [teamId: string]
}>()

const pages = usePages('team', () => teams)
const fresh = computed(() => settled && teams.length + recents.length === 0)
</script>

<template>
  <section v-if="teams.length > 0" class="section fs-in">
    <h2 class="title">Избранное</h2>
    <ul class="clubs">
      <li v-for="id in teams" :key="id">
        <RouterLink :to="teamPath(id)" class="club-link fs-link">
          <TeamBadge
            class="emblem"
            :code="pages.get(id)?.team.code ?? ''"
            :logo="teamLogo(id, 60)"
            size="club"
          />
          <span v-if="pages.get(id)">{{ pages.get(id)!.team.name }}</span>
          <AppSkeleton v-else-if="pages.get(id) === undefined" width="60px" :height="13" />
          <span v-else class="fs-sr-only">Команда из избранного</span>
        </RouterLink>
      </li>
    </ul>
  </section>

  <section v-if="recents.length > 0" class="section fs-in" :style="{ '--fs-i': 1 }">
    <div class="heading">
      <h2 class="title">Недавние</h2>
      <button type="button" class="clear fs-link" @click="$emit('clear')">Очистить</button>
    </div>
    <ul class="list">
      <li v-for="name in recents" :key="name" class="item">
        <button type="button" class="again fs-link" @click="$emit('pick', name)">
          <AppIcon name="clock" :size="20" />
          <span class="name">{{ name }}</span>
        </button>
        <button
          type="button"
          class="forget fs-press"
          :aria-label="`Убрать из недавних: ${name}`"
          @click="$emit('forget', name)"
        >
          <AppIcon name="close" :size="18" />
        </button>
      </li>
    </ul>
  </section>

  <LeagueLeaders v-if="fresh" @follow="$emit('follow', $event)" />
</template>

<style scoped>
.section {
  display: flex;
  flex-direction: column;
  gap: var(--fs-space-12);
}

.heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.title {
  font-size: 20px;
  font-weight: 700;
  letter-spacing: -0.02em;
  line-height: 1.2;
}

/* On the phone they scroll from edge to edge */
.clubs {
  display: flex;
  gap: 20px;
  margin: 0 calc(-1 * var(--fs-screen-padding));
  padding: 0 var(--fs-screen-padding);
  overflow-x: auto;
  list-style: none;
  scrollbar-width: none;
}

.clubs::-webkit-scrollbar {
  display: none;
}

.club-link {
  display: flex;
  flex-direction: column;
  gap: var(--fs-space-8);
  align-items: center;
  width: 76px;
  color: var(--fs-text);
  font-size: var(--fs-text-footnote);
  line-height: 1.25;
  text-align: center;
  text-decoration: none;
}

.club-link .emblem {
  width: 60px;
  height: 60px;
}

/* The text is small, the target is not */
.clear {
  min-height: var(--fs-touch);
  margin: -12px -8px;
  padding: 0 var(--fs-space-8);
  border: 0;
  background: none;
  color: var(--fs-muted);
  font-size: var(--fs-text-footnote);
  cursor: pointer;
}

.list {
  padding: 0;
  overflow: hidden;
  border: 1px solid var(--fs-line);
  border-radius: var(--fs-radius-lg);
  background: var(--fs-surface);
  list-style: none;
}

.item {
  display: flex;
  align-items: center;
  padding: 0 var(--fs-space-16);
}

.item + .item {
  border-top: 1px solid var(--fs-line);
}

.again {
  display: flex;
  flex: 1;
  gap: 14px;
  align-items: center;
  min-width: 0;
  min-height: 52px;
  padding: 0;
  border: 0;
  background: none;
  color: var(--fs-text);
  font-size: var(--fs-text-body);
  text-align: left;
  cursor: pointer;
}

.again svg {
  flex-shrink: 0;
  color: var(--fs-muted);
}

.name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.forget {
  display: grid;
  flex-shrink: 0;
  place-items: center;
  width: var(--fs-touch);
  height: var(--fs-touch);
  margin-right: -13px;
  padding: 0;
  border: 0;
  background: none;
  color: var(--fs-muted);
  cursor: pointer;
}

@media (min-width: 768px) {
  .section {
    gap: var(--fs-space-16);
  }

  .title {
    font-size: 24px;
  }

  .clubs {
    flex-wrap: wrap;
    margin: 0;
    padding: 0;
    overflow: visible;
  }

  .item {
    padding: 0 20px;
  }
}
</style>
