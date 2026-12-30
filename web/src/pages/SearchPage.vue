<script setup lang="ts">
// "Поиск" (StubScreensExtended): the club that fits best stands first, as a
// whole card with its players beside it, then the players by name, the
// leagues and the matches. The query lives in the address, so a result can be
// opened and come back from.
import { computed, onScopeDispose, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import CardSkeleton from '@/features/follows/ui/CardSkeleton.vue'
import TeamCard from '@/features/follows/ui/TeamCard.vue'
import { usePages } from '@/features/follows/usePages'
import { useToggle } from '@/features/follows/useToggle'
import { useMatchList } from '@/features/home/useMatchList'
import { cleaned, fewMatches, kindOf, KINDS, nothingFound } from '@/features/search/search'
import BeforeTyping from '@/features/search/ui/BeforeTyping.vue'
import LeagueRow from '@/features/search/ui/LeagueRow.vue'
import MatchRow from '@/features/search/ui/MatchRow.vue'
import PlayerRow from '@/features/search/ui/PlayerRow.vue'
import ResultSection from '@/features/search/ui/ResultSection.vue'
import SearchField from '@/features/search/ui/SearchField.vue'
import TeamRow from '@/features/search/ui/TeamRow.vue'
import { useRecents } from '@/features/search/useRecents'
import { useSearch } from '@/features/search/useSearch'
import { resolveScreenState } from '@/shared/state/screenState'
import { useNetwork } from '@/shared/state/useNetwork'
import AppButton from '@/shared/ui/AppButton.vue'
import AppCard from '@/shared/ui/AppCard.vue'
import ErrorState from '@/shared/ui/ErrorState.vue'
import FilterChips from '@/shared/ui/FilterChips.vue'
import OfflineBanner from '@/shared/ui/OfflineBanner.vue'
import SessionExpiredDialog from '@/shared/ui/SessionExpiredDialog.vue'
import StateMessage from '@/shared/ui/StateMessage.vue'
import WakingNote from '@/shared/ui/WakingNote.vue'
import { useFollowsStore, type FollowKind } from '@/stores/follows'
import { useSessionStore } from '@/stores/session'

const route = useRoute()
const router = useRouter()
const { online } = useNetwork()

const inAddress = () => (typeof route.query.q === 'string' ? route.query.q : '')
const query = ref(inAddress())
const { active, answer, status, error, reading, retry } = useSearch(query)

// The address follows the field without filling the history with letters. An
// address changed from outside, by the header's link, sets the field
watch(query, (q) => {
  if (cleaned(q) === inAddress()) return
  void router.replace({ query: { ...route.query, q: cleaned(q) || undefined } })
})
watch(inAddress, (q) => {
  if (q !== cleaned(query.value)) query.value = q
})

const kind = computed({
  get: () => kindOf(route.query.kind),
  set: (k: string) =>
    void router.replace({ query: { ...route.query, kind: k === 'all' ? undefined : k } }),
})

const screen = computed(() =>
  resolveScreenState({
    status: status.value,
    hasData: answer.value !== null,
    isEmpty: answer.value !== null && nothingFound(answer.value.results),
    online: online.value,
  }),
)

// What is on screen answers this query, which is a moment behind the field
const shown = computed(() => answer.value?.query ?? '')
const found = computed(() => answer.value?.results ?? null)
const matches = computed(() => found.value?.matches ?? [])
const toCome = computed(() => matches.value.filter((m) => m.state !== 'post'))
const over = computed(() => matches.value.filter((m) => m.state === 'post'))

// «Все»: the first club as a card. Its page did not come: a row will do
const first = computed(() => (kind.value === 'all' ? found.value?.teams[0] : undefined))
const pages = usePages('team', () => (first.value ? [first.value.team.id] : []))
const firstPage = computed(() => (first.value ? pages.get(first.value.team.id) : undefined))
const others = computed(() => found.value?.teams.slice(1) ?? [])

// A filter with nothing under it, though the query found something else
const bare = computed(() => {
  const r = found.value
  if (!r) return null
  if (kind.value === 'teams' && r.teams.length === 0) return 'Команд'
  if (kind.value === 'players' && r.players.length + r.squad.length === 0) return 'Игроков'
  if (kind.value === 'matches' && r.matches.length === 0) return 'Матчей'
  return null
})

// Only the matches the gateway follows have a page to open
const { items } = useMatchList()
const withPage = computed(() => new Set(items.value.map((m) => m.id)))

const now = ref(new Date())
const timer = setInterval(() => (now.value = new Date()), 60_000)
onScopeDispose(() => clearInterval(timer))

const session = useSessionStore()
const follows = useFollowsStore()
const { toggle, expired } = useToggle()
watch([() => session.signedIn, online], () => void follows.load(), { immediate: true })

function follow(what: FollowKind, id: string) {
  if (session.signedIn) void toggle(what, id)
  else void router.push({ path: '/login', query: { redirect: route.fullPath } })
}

const { recents, add, remove, clear } = useRecents()
const settled = computed(
  () => !session.signedIn || follows.request === 'success' || follows.request === 'error',
)
</script>

<template>
  <div class="page">
    <OfflineBanner v-if="active && screen.banner === 'offline'" :updated-at="null" />
    <h1 class="h1">Поиск</h1>
    <SearchField v-model="query" />

    <BeforeTyping
      v-if="!active"
      :teams="follows.teams"
      :recents
      :settled
      @pick="query = $event"
      @forget="remove"
      @clear="clear"
      @follow="follow('team', $event)"
    />

    <template v-else-if="screen.view === 'content' && found">
      <FilterChips v-model="kind" :options="KINDS" label="Что искать" />

      <AppCard v-if="bare">
        <StateMessage
          icon="search"
          :title="`${bare} не нашли`"
          :text="`Но по запросу «${shown}» есть другое.`"
        >
          <AppButton variant="secondary" @click="kind = 'all'">Показать всё</AppButton>
        </StateMessage>
      </AppCard>

      <template v-else-if="kind === 'all'">
        <div v-if="first" class="found" :class="{ alone: found.squad.length === 0 }">
          <ResultSection title="Команда" :bare="firstPage !== null">
            <CardSkeleton v-if="firstPage === undefined" />
            <div v-else-if="firstPage" @click="add(first.team.name)">
              <TeamCard :id="first.team.id" :page="firstPage" :now :editing="false" />
            </div>
            <TeamRow
              v-else
              :found="first"
              :query="shown"
              :followed="follows.follows('team', first.team.id)"
              @open="add(first.team.name)"
              @follow="follow('team', first.team.id)"
            />
          </ResultSection>
          <ResultSection v-if="found.squad.length > 0" title="Игроки клуба">
            <PlayerRow
              v-for="p in found.squad.slice(0, 3)"
              :key="p.id"
              :player="p"
              :query="shown"
              :followed="follows.follows('player', p.id)"
              @open="add(p.name)"
              @follow="follow('player', p.id)"
            />
          </ResultSection>
        </div>

        <ResultSection v-if="found.leagues.length > 0" title="Лиги">
          <LeagueRow
            v-for="l in found.leagues"
            :key="l.id"
            :league="l"
            :query="shown"
            @open="add(l.name)"
          />
        </ResultSection>

        <ResultSection v-if="found.players.length > 0" title="Игроки">
          <PlayerRow
            v-for="p in found.players.slice(0, 5)"
            :key="p.id"
            :player="p"
            :query="shown"
            :followed="follows.follows('player', p.id)"
            @open="add(p.name)"
            @follow="follow('player', p.id)"
          />
        </ResultSection>

        <ResultSection v-if="others.length > 0" title="Другие команды">
          <TeamRow
            v-for="t in others.slice(0, 3)"
            :key="t.team.id"
            :found="t"
            :query="shown"
            :followed="follows.follows('team', t.team.id)"
            @open="add(t.team.name)"
            @follow="follow('team', t.team.id)"
          />
        </ResultSection>

        <ResultSection v-if="matches.length > 0" title="Матчи">
          <MatchRow
            v-for="m in fewMatches(matches)"
            :key="m.id"
            :match="m"
            :query="shown"
            :now
            :followed="withPage.has(m.id)"
          />
        </ResultSection>
      </template>

      <ResultSection v-else-if="kind === 'teams'" title="Команды">
        <TeamRow
          v-for="t in found.teams"
          :key="t.team.id"
          :found="t"
          :query="shown"
          :followed="follows.follows('team', t.team.id)"
          @open="add(t.team.name)"
          @follow="follow('team', t.team.id)"
        />
      </ResultSection>

      <template v-else-if="kind === 'players'">
        <ResultSection v-if="found.players.length > 0" title="Игроки">
          <PlayerRow
            v-for="p in found.players"
            :key="p.id"
            :player="p"
            :query="shown"
            :followed="follows.follows('player', p.id)"
            @open="add(p.name)"
            @follow="follow('player', p.id)"
          />
        </ResultSection>
        <ResultSection v-if="found.squad.length > 0" title="Игроки клуба">
          <PlayerRow
            v-for="p in found.squad"
            :key="p.id"
            :player="p"
            :query="shown"
            :followed="follows.follows('player', p.id)"
            @open="add(p.name)"
            @follow="follow('player', p.id)"
          />
        </ResultSection>
      </template>

      <template v-else>
        <ResultSection v-if="toCome.length > 0" title="Ближайшие">
          <MatchRow
            v-for="m in toCome"
            :key="m.id"
            :match="m"
            :query="shown"
            :now
            :followed="withPage.has(m.id)"
          />
        </ResultSection>
        <ResultSection v-if="over.length > 0" title="Сыгранные">
          <MatchRow
            v-for="m in over"
            :key="m.id"
            :match="m"
            :query="shown"
            :now
            :followed="withPage.has(m.id)"
          />
        </ResultSection>
      </template>
    </template>

    <AppCard v-else-if="screen.view === 'empty'">
      <StateMessage
        icon="search"
        :title="`«${shown}» не нашли`"
        text="Мы следим за пятью лигами, еврокубками и кубками этих стран."
      >
        <AppButton variant="secondary" to="/leagues">Открыть лиги</AppButton>
      </StateMessage>
    </AppCard>

    <AppCard v-else-if="screen.view === 'offline'">
      <StateMessage icon="offline" title="Нет подключения" text="Найдём, когда сеть вернётся." />
    </AppCard>

    <AppCard v-else-if="screen.view === 'error'">
      <ErrorState title="Поиск не сработал" :error @retry="retry" />
    </AppCard>

    <!-- 503: the name may be in a season the server has not read yet -->
    <AppCard v-else-if="reading">
      <StateMessage
        icon="clock"
        title="Сервер только проснулся"
        text="Он ещё читает сезоны лиг, это несколько минут. Поиск повторится сам."
      />
    </AppCard>

    <template v-else>
      <WakingNote />
      <div class="found" aria-busy="true" aria-label="Ищем">
        <CardSkeleton v-for="i in 2" :key="i" />
      </div>
    </template>

    <SessionExpiredDialog v-model:open="expired" />
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: 26px;
  padding: 18px var(--fs-screen-padding) 28px;
}

/* On the phone the nav bar has it */
.h1 {
  display: none;
}

.found {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 26px;
  align-items: start;
}

@media (min-width: 768px) {
  .page {
    gap: 36px;
    padding: var(--fs-space-32) var(--fs-page-padding) 48px;
  }

  .h1 {
    display: block;
    font-size: 48px;
    font-weight: 700;
    letter-spacing: -0.025em;
    line-height: 1.05;
  }
}

@media (min-width: 1000px) {
  .found:not(.alone) {
    grid-template-columns: minmax(0, 1.05fr) minmax(0, 1fr);
    gap: var(--fs-space-24);
  }
}
</style>
