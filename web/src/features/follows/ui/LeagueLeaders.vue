<script setup lang="ts">
import { RouterLink } from 'vue-router'
import TeamBadge from '@/features/match/ui/TeamBadge.vue'
import { teamPath } from '@/features/team/team'
import { teamLogo } from '@/shared/media/logos'
import AppIcon from '@/shared/ui/AppIcon.vue'
import AppSkeleton from '@/shared/ui/AppSkeleton.vue'
import { useLeaders } from '../useLeaders'

// "Лидеры лиг" under the empty "Избранное" (StubScreensExtended): one tap on
// a star and the page has its first team
defineEmits<{ follow: [teamId: string] }>()

const leaders = useLeaders()
</script>

<template>
  <section v-if="leaders === null || leaders.length > 0" class="leaders fs-in">
    <h2 class="title">Лидеры лиг</h2>
    <ul v-if="leaders" class="rows">
      <li v-for="l in leaders" :key="l.team.id" class="item">
        <RouterLink :to="teamPath(l.team.id)" class="link fs-link">
          <TeamBadge :code="l.team.code" :logo="teamLogo(l.team.id, 40)" size="list" />
          <span class="what">
            <span class="name">{{ l.team.name }}</span>
            <span class="place">{{ l.league }}, 1-е место</span>
          </span>
        </RouterLink>
        <button
          type="button"
          class="star fs-press"
          :aria-label="`Добавить в избранное: ${l.team.name}`"
          @click="$emit('follow', l.team.id)"
        >
          <AppIcon name="star" :size="22" />
        </button>
      </li>
    </ul>
    <div v-else class="rows" aria-busy="true" aria-label="Загрузка лидеров лиг">
      <div v-for="i in 5" :key="i" class="item">
        <AppSkeleton width="40px" :height="40" round />
        <AppSkeleton width="50%" />
      </div>
    </div>
  </section>
</template>

<style scoped>
.leaders {
  display: flex;
  flex-direction: column;
  gap: var(--fs-space-12);
}

.title {
  font-size: 20px;
  font-weight: 700;
  letter-spacing: -0.02em;
  line-height: 1.2;
}

.rows {
  padding: 0;
  overflow: hidden;
  border: 1px solid var(--fs-line);
  border-radius: var(--fs-radius-lg);
  background: var(--fs-surface);
  list-style: none;
}

.item {
  display: flex;
  gap: 14px;
  align-items: center;
  min-height: 68px;
  padding: 0 var(--fs-space-16);
}

.item + .item {
  border-top: 1px solid var(--fs-line);
}

.link {
  display: flex;
  flex: 1;
  gap: 14px;
  align-items: center;
  min-width: 0;
  padding: var(--fs-space-12) 0;
  color: var(--fs-text);
  text-decoration: none;
}

.what {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.name {
  font-size: 16px;
  font-weight: 600;
  line-height: 1.3;
}

.place {
  color: var(--fs-muted);
  font-size: var(--fs-text-footnote);
  line-height: 1.4;
}

.star {
  display: grid;
  place-items: center;
  width: var(--fs-touch);
  height: var(--fs-touch);
  margin-right: -10px;
  padding: 0;
  border: 0;
  background: none;
  color: var(--fs-muted);
  cursor: pointer;
}

@media (min-width: 768px) {
  .leaders {
    gap: var(--fs-space-16);
  }

  .title {
    font-size: 24px;
  }

  .item {
    padding: 0 20px;
  }
}
</style>
