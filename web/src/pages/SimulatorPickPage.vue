<script setup lang="ts">
// The simulator's first screen (StubScreensExtended): a match to play "what
// if" with. The one under way comes first, then the next ones with their
// chances, so it shows where the result is still open.
import { computed, onScopeDispose, ref, watch } from 'vue'
import { useMatchList } from '@/features/home/useMatchList'
import { ALL, filtered, filters, picks } from '@/features/simulator/picker'
import LeadMatch from '@/features/simulator/ui/LeadMatch.vue'
import PickCard from '@/features/simulator/ui/PickCard.vue'
import { resolveScreenState } from '@/shared/state/screenState'
import { useNetwork } from '@/shared/state/useNetwork'
import AppCard from '@/shared/ui/AppCard.vue'
import AppSkeleton from '@/shared/ui/AppSkeleton.vue'
import ErrorState from '@/shared/ui/ErrorState.vue'
import FilterChips from '@/shared/ui/FilterChips.vue'
import OfflineBanner from '@/shared/ui/OfflineBanner.vue'
import StateMessage from '@/shared/ui/StateMessage.vue'
import WakingNote from '@/shared/ui/WakingNote.vue'
import { useFollowsStore } from '@/stores/follows'
import { useSessionStore } from '@/stores/session'

const { items, request, error, retry } = useMatchList()
const { online } = useNetwork()

// One clock for every card: the minutes tick on between polls
const now = ref(Date.now())
const timer = setInterval(() => (now.value = Date.now()), 1000)
onScopeDispose(() => clearInterval(timer))

// The followed teams put their matches first; a guest has none
const session = useSessionStore()
const follows = useFollowsStore()
watch(
  () => session.signedIn,
  () => void follows.load(),
  { immediate: true },
)

const shown = computed(() => picks(items.value, follows.teams))
const options = computed(() => filters(shown.value.upcoming, follows.teams))
const picked = ref(ALL)
// A filter gone from the list (its last match has begun) gives way to «Все»
const filter = computed({
  get: () => (options.value.some((o) => o.value === picked.value) ? picked.value : ALL),
  set: (next) => (picked.value = next),
})
const upcoming = computed(() => filtered(shown.value.upcoming, filter.value, follows.teams))

const screen = computed(() => {
  const { lead, upcoming, demo } = shown.value
  return resolveScreenState({
    status: request.value,
    hasData: request.value === 'success',
    isEmpty: !lead && upcoming.length + demo.length === 0,
    online: online.value,
  })
})
</script>

<template>
  <div class="page">
    <OfflineBanner v-if="screen.banner === 'offline'" :updated-at="null" />
    <header class="top">
      <h1 class="h1">Что, если<span class="accent">…?</span></h1>
      <p class="intro">Выбери матч, назначь удаление и посмотри, как изменится исход.</p>
    </header>

    <template v-if="screen.view === 'content'">
      <LeadMatch v-if="shown.lead" :match="shown.lead" :now />

      <section v-if="shown.live.length" class="section fs-in" :style="{ '--fs-i': 1 }">
        <h2 class="h2">Тоже идут сейчас</h2>
        <div class="grid">
          <PickCard v-for="m in shown.live" :key="m.id" :match="m" :now />
        </div>
      </section>

      <section v-if="shown.upcoming.length" class="section fs-in" :style="{ '--fs-i': 2 }">
        <div class="heading">
          <h2 class="h2">Ближайшие</h2>
          <span class="note">шансы по нашей модели</span>
        </div>
        <FilterChips v-if="options.length > 2" v-model="filter" :options label="Турниры" />
        <div class="grid">
          <PickCard v-for="m in upcoming" :key="m.id" :match="m" :now />
        </div>
      </section>

      <section v-if="shown.demo.length" class="section fs-in" :style="{ '--fs-i': 3 }">
        <div class="heading">
          <h2 class="h2">Демо-повторы</h2>
          <span class="note">АПЛ 2015/16 · x40</span>
        </div>
        <div class="grid">
          <PickCard v-for="m in shown.demo" :key="m.id" :match="m" :now />
        </div>
      </section>
    </template>

    <AppCard v-else-if="screen.view === 'empty'">
      <StateMessage
        icon="sliders"
        title="Матчей пока нет"
        text="Когда появится расписание, здесь можно будет выбрать матч."
      />
    </AppCard>

    <div
      v-else-if="screen.view === 'loading'"
      class="section"
      aria-busy="true"
      aria-label="Загрузка матчей"
    >
      <WakingNote />
      <div class="grid">
        <AppCard v-for="i in 3" :key="i" class="placeholder">
          <AppSkeleton width="60%" :height="14" />
          <AppSkeleton :height="32" />
          <AppSkeleton :height="32" />
          <AppSkeleton :height="8" />
        </AppCard>
      </div>
    </div>

    <AppCard v-else-if="screen.view === 'offline'">
      <StateMessage
        icon="offline"
        title="Нет подключения"
        text="Покажем матчи, когда сеть вернётся."
      />
    </AppCard>

    <AppCard v-else>
      <ErrorState title="Не удалось загрузить матчи" :error @retry="retry" />
    </AppCard>
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: 26px;
  padding: var(--fs-space-8) var(--fs-screen-padding) 28px;
}

.h1 {
  font-size: 34px;
  font-weight: 700;
  letter-spacing: -0.025em;
  line-height: 1.05;
}

.accent {
  color: var(--fs-home);
}

.intro {
  margin-top: var(--fs-space-12);
  color: var(--fs-muted);
  font-size: var(--fs-text-subheadline);
}

.section {
  display: flex;
  flex-direction: column;
  gap: var(--fs-space-12);
}

.heading {
  display: flex;
  gap: var(--fs-space-12);
  align-items: baseline;
  justify-content: space-between;
}

.h2 {
  font-size: 20px;
  font-weight: 700;
  letter-spacing: -0.02em;
  line-height: 1.2;
}

.note {
  color: var(--fs-muted);
  font-size: var(--fs-text-footnote);
}

.grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: var(--fs-space-12);
}

.placeholder {
  display: flex;
  flex-direction: column;
  gap: var(--fs-space-16);
  padding: var(--fs-space-16);
}

@media (min-width: 768px) {
  .page {
    gap: 36px;
    padding: var(--fs-space-32) var(--fs-page-padding) 48px;
  }

  .h1 {
    font-size: 48px;
  }

  .intro {
    font-size: var(--fs-text-body);
  }

  .section {
    gap: var(--fs-space-16);
  }

  .h2 {
    font-size: 24px;
  }

  .grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--fs-space-24);
  }
}

@media (min-width: 1200px) {
  .grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}
</style>
