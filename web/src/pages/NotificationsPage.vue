<script setup lang="ts">
// "Уведомления" (StubScreensExtended): what happened to the clubs and the
// players the user follows, day by day, and beside it what to show. Leaving
// the page marks everything on it as read.
import { storeToRefs } from 'pinia'
import { useHistory } from '@/features/notifications/useHistory'
import { computed, onBeforeUnmount, onScopeDispose, ref, watch } from 'vue'
import { useNavTitle } from '@/app/layout/navigation'
import CardSkeleton from '@/features/follows/ui/CardSkeleton.vue'
import { usePages } from '@/features/follows/usePages'
import { useMatchList } from '@/features/home/useMatchList'
import {
  byDay,
  filtered,
  FILTERS,
  noticesOf,
  ownMatches,
  type Filter,
} from '@/features/notifications/notices'
import NoticeRow from '@/features/notifications/ui/NoticeRow.vue'
import NoticeSettings from '@/features/notifications/ui/NoticeSettings.vue'
import PushSwitch from '@/features/notifications/ui/PushSwitch.vue'
import { useKept } from '@/features/notifications/useKept'
import { useMatchEvents } from '@/features/notifications/useMatchEvents'
import { resolveScreenState } from '@/shared/state/screenState'
import { useNetwork } from '@/shared/state/useNetwork'
import AppButton from '@/shared/ui/AppButton.vue'
import AppCard from '@/shared/ui/AppCard.vue'
import ErrorState from '@/shared/ui/ErrorState.vue'
import FilterChips from '@/shared/ui/FilterChips.vue'
import OfflineBanner from '@/shared/ui/OfflineBanner.vue'
import StateMessage from '@/shared/ui/StateMessage.vue'
import WakingNote from '@/shared/ui/WakingNote.vue'
import { useFollowsStore } from '@/stores/follows'
import { useSessionStore } from '@/stores/session'

const session = useSessionStore()
const follows = useFollowsStore()
const { online } = useNetwork()
watch([() => session.signedIn, online], () => void follows.load(), { immediate: true })

const teamPages = usePages('team', () => follows.teams)
const playerPages = usePages('player', () => follows.players)
const { items: matches, request } = useMatchList()
const own = computed(() => ownMatches(matches.value, follows.teams))
const events = useMatchEvents(() => own.value)

const now = ref(Date.now())
const timer = setInterval(() => (now.value = Date.now()), 30_000)
onScopeDispose(() => clearInterval(timer))

const history = useHistory()
void history.load()

const kept = useKept()
const { settings, seen } = storeToRefs(kept)
const notices = computed(() =>
  noticesOf(
    {
      teams: follows.teams,
      matches: matches.value,
      history: history.matches,
      events,
      teamPages: (id) => teamPages.get(id),
      players: follows.players.map((id) => playerPages.get(id)),
    },
    settings.value,
    now.value,
  ),
)
const unread = computed(() => notices.value.some((n) => n.at > seen.value))

const filter = ref<Filter>('all')
const picked = computed({
  get: () => filter.value as string,
  set: (f) => (filter.value = f as Filter),
})
const days = computed(() => byDay(filtered(notices.value, filter.value), now.value))

// Some pages may still be on their way: "тихо" is said only once all are here
const waiting = computed(
  () =>
    request.value === 'pending' ||
    follows.teams.some((id) => teamPages.get(id) === undefined) ||
    follows.players.some((id) => playerPages.get(id) === undefined),
)
const noFollows = computed(() => follows.teams.length + follows.players.length === 0)
const screen = computed(() =>
  resolveScreenState({
    status: follows.request,
    hasData:
      follows.request === 'success' &&
      (notices.value.length > 0 || noFollows.value || !waiting.value),
    isEmpty: noFollows.value,
    online: online.value,
  }),
)

const { setTitle } = useNavTitle()
setTitle({ title: 'Уведомления' })
onBeforeUnmount(() => {
  setTitle(null)
  if (session.signedIn && notices.value.length > 0) kept.readAll()
})
</script>

<template>
  <div class="page">
    <OfflineBanner v-if="session.signedIn && screen.banner === 'offline'" :updated-at="null" />
    <div class="top">
      <h1 class="h1">Уведомления</h1>
      <AppButton
        v-if="session.signedIn && unread"
        variant="secondary"
        icon="check"
        @click="kept.readAll"
      >
        Прочитать все
      </AppButton>
    </div>

    <AppCard v-if="!session.signedIn">
      <StateMessage
        icon="lock"
        title="Войди, чтобы получать уведомления"
        text="Они приходят по твоим избранным командам и игрокам."
      >
        <AppButton :to="{ path: '/login', query: { redirect: '/notifications' } }">Войти</AppButton>
      </StateMessage>
    </AppCard>

    <template v-else-if="screen.view === 'content'">
      <FilterChips v-model="picked" :options="FILTERS" label="Какие уведомления" />
      <div class="feed">
        <div v-if="days.length > 0" class="days">
          <section v-for="d in days" :key="d.day" class="section">
            <h2 class="day">{{ d.day }}</h2>
            <ul class="list">
              <NoticeRow v-for="n in d.items" :key="n.id" :notice="n" :unread="n.at > seen" :now />
            </ul>
          </section>
        </div>
        <AppCard v-else>
          <StateMessage
            icon="bell"
            title="Здесь пока тихо"
            text="Напишем, когда у избранных команд скакнёт Flow или случится гол."
          >
            <AppButton v-if="filter !== 'all'" variant="secondary" @click="filter = 'all'">
              Показать все
            </AppButton>
          </StateMessage>
        </AppCard>
        <aside class="side">
          <PushSwitch />
          <NoticeSettings v-model="settings" />
        </aside>
      </div>
    </template>

    <AppCard v-else-if="screen.view === 'empty'">
      <StateMessage
        icon="bell"
        title="Здесь пока тихо"
        text="Напишем, когда у избранных команд скакнёт Flow или случится гол."
      >
        <AppButton to="/favorites">Открыть избранное</AppButton>
      </StateMessage>
    </AppCard>

    <AppCard v-else-if="screen.view === 'offline'">
      <StateMessage
        icon="offline"
        title="Нет подключения"
        text="Покажем уведомления, когда сеть вернётся."
      />
    </AppCard>

    <AppCard v-else-if="screen.view === 'error'">
      <ErrorState
        title="Не удалось загрузить уведомления"
        :error="follows.error"
        @retry="follows.load()"
      />
    </AppCard>

    <template v-else>
      <WakingNote />
      <div class="waiting" aria-busy="true" aria-label="Загрузка уведомлений">
        <CardSkeleton v-for="i in 3" :key="i" />
      </div>
    </template>
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: 26px;
  padding: 18px var(--fs-screen-padding) 28px;
}

/* On the phone the nav bar has the title */
.top {
  display: none;
}

.feed {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 26px;
  align-items: start;
}

.days {
  display: flex;
  flex-direction: column;
  gap: var(--fs-space-24);
}

.side {
  display: grid;
  gap: var(--fs-space-24);
}

.section {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.day {
  color: var(--fs-muted);
  font-size: var(--fs-text-subheadline);
  font-weight: 600;
  line-height: 1.2;
}

.list {
  padding: 0;
  overflow: hidden;
  border: 1px solid var(--fs-line);
  border-radius: var(--fs-radius-lg);
  background: var(--fs-surface);
  list-style: none;
}

.waiting {
  display: grid;
  gap: var(--fs-space-12);
}

@media (min-width: 768px) {
  .page {
    gap: 36px;
    padding: var(--fs-space-32) var(--fs-page-padding) 48px;
  }

  .top {
    display: flex;
    gap: var(--fs-space-24);
    align-items: center;
    justify-content: space-between;
    min-height: 50px;
  }

  .h1 {
    font-size: 48px;
    font-weight: 700;
    letter-spacing: -0.025em;
    line-height: 1.05;
  }
}

@media (min-width: 1200px) {
  .feed {
    grid-template-columns: minmax(0, 1fr) var(--fs-sidebar-max);
    gap: var(--fs-space-24);
  }
}
</style>
