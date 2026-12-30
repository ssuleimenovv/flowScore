<script setup lang="ts">
// "Избранное" (StubScreensExtended): the clubs and the players the user
// follows, each a card with its numbers and the way to its page. «Изменить»
// turns on the edit mode, where what is removed can be put back.
import { computed, onScopeDispose, onBeforeUnmount, ref, watch, watchEffect } from 'vue'
import { RouterLink } from 'vue-router'
import { useNavAction, useNavTitle } from '@/app/layout/navigation'
import { orderTeams, seasonNote } from '@/features/follows/favorites'
import CardSkeleton from '@/features/follows/ui/CardSkeleton.vue'
import LeagueLeaders from '@/features/follows/ui/LeagueLeaders.vue'
import PlayerCard from '@/features/follows/ui/PlayerCard.vue'
import TeamCard from '@/features/follows/ui/TeamCard.vue'
import { usePages } from '@/features/follows/usePages'
import { useToggle } from '@/features/follows/useToggle'
import { resolveScreenState } from '@/shared/state/screenState'
import { useNetwork } from '@/shared/state/useNetwork'
import { useToast } from '@/shared/toast/useToast'
import AppButton from '@/shared/ui/AppButton.vue'
import AppCard from '@/shared/ui/AppCard.vue'
import AppIcon from '@/shared/ui/AppIcon.vue'
import AppSkeleton from '@/shared/ui/AppSkeleton.vue'
import OfflineBanner from '@/shared/ui/OfflineBanner.vue'
import SessionExpiredDialog from '@/shared/ui/SessionExpiredDialog.vue'
import StateMessage from '@/shared/ui/StateMessage.vue'
import WakingNote from '@/shared/ui/WakingNote.vue'
import { useFollowsStore, type FollowKind } from '@/stores/follows'
import { useSessionStore } from '@/stores/session'

const session = useSessionStore()
const store = useFollowsStore()
const { toggle, expired } = useToggle()
const { show } = useToast()
const { online } = useNetwork()

const screen = computed(() =>
  resolveScreenState({
    status: store.request,
    hasData: store.request === 'success',
    isEmpty: store.teams.length + store.players.length === 0,
    online: online.value,
  }),
)

// Asked at once, and again when the network is back
watch(online, () => void store.load(), { immediate: true })

const teamPages = usePages('team', () => store.teams)
const playerPages = usePages('player', () => store.players)
const teams = computed(() => orderTeams(store.teams, (id) => teamPages.get(id)))

// "Сегодня, 21:00" follows the clock
const now = ref(new Date())
const timer = setInterval(() => (now.value = new Date()), 60_000)
onScopeDispose(() => clearInterval(timer))

// There is something to edit only while there are cards
const wanted = ref(false)
const hasCards = computed(() => session.signedIn && screen.value.view === 'content')
const editing = computed(() => wanted.value && hasCards.value)
const editLabel = computed(() => (editing.value ? 'Готово' : 'Изменить'))
watch(hasCards, () => (wanted.value = false))
function edit() {
  wanted.value = !wanted.value
}

async function remove(kind: FollowKind, id: string) {
  const name = kind === 'team' ? teamPages.get(id)?.team.name : playerPages.get(id)?.player.name
  await toggle(kind, id)
  if (store.follows(kind, id)) return // the server said no, and the user was told
  show({
    icon: 'check',
    tone: 'ok',
    title: name ? `${name}: убрано` : 'Убрано',
    action: {
      label: 'Вернуть',
      run: () => {
        if (!store.follows(kind, id)) void toggle(kind, id)
      },
    },
  })
}

// On the phone the nav bar has the title and the button
const { setTitle } = useNavTitle()
const { setAction } = useNavAction()
setTitle({ title: 'Избранное' })
watchEffect(() => setAction(hasCards.value ? { label: editLabel.value, run: edit } : null))
onBeforeUnmount(() => {
  setTitle(null)
  setAction(null)
})
</script>

<template>
  <div class="page">
    <OfflineBanner v-if="screen.banner === 'offline'" :updated-at="null" />
    <div class="top">
      <h1 class="h1">Избранное</h1>
      <AppButton v-if="hasCards" variant="secondary" @click="edit">{{ editLabel }}</AppButton>
    </div>

    <!-- The session ran out while the page was open -->
    <AppCard v-if="!session.signedIn">
      <StateMessage
        icon="lock"
        title="Сессия истекла"
        text="Войди снова, и избранное вернётся на место."
      >
        <AppButton :to="{ path: '/login', query: { redirect: '/favorites' } }">Войти</AppButton>
      </StateMessage>
    </AppCard>

    <template v-else-if="screen.view === 'content'">
      <section v-if="teams.length > 0" class="section fs-in">
        <div class="heading">
          <h2 class="h2">Команды</h2>
          <span v-if="teams.length > 1" class="note">сначала те, кто играет</span>
        </div>
        <TransitionGroup tag="ul" name="card" class="grid">
          <li v-for="id in teams" :key="id">
            <CardSkeleton v-if="teamPages.get(id) === undefined" />
            <TeamCard
              v-else
              :id
              :page="teamPages.get(id) ?? null"
              :now
              :editing
              @remove="remove('team', id)"
            />
          </li>
        </TransitionGroup>
      </section>

      <section v-if="store.players.length > 0" class="section fs-in" :style="{ '--fs-i': 1 }">
        <div class="heading">
          <h2 class="h2">Игроки</h2>
          <span class="note">{{ seasonNote(now) }}</span>
        </div>
        <TransitionGroup tag="ul" name="card" class="grid">
          <li v-for="id in store.players" :key="id">
            <CardSkeleton v-if="playerPages.get(id) === undefined" />
            <PlayerCard
              v-else
              :id
              :page="playerPages.get(id) ?? null"
              :editing
              @remove="remove('player', id)"
            />
          </li>
        </TransitionGroup>
      </section>

      <RouterLink v-if="!editing" to="/search" class="add fs-press">
        <AppIcon name="plus" :size="20" />
        Добавить команду или игрока
      </RouterLink>
    </template>

    <template v-else-if="screen.view === 'empty'">
      <AppCard>
        <StateMessage
          icon="star"
          title="Кого ты смотришь?"
          text="Добавь команду или игрока звёздочкой. Их матчи и цифры соберутся здесь."
        >
          <AppButton to="/search">Найти команду</AppButton>
        </StateMessage>
      </AppCard>
      <LeagueLeaders @follow="toggle('team', $event)" />
    </template>

    <div
      v-else-if="screen.view === 'loading'"
      class="section"
      aria-busy="true"
      aria-label="Загрузка избранного"
    >
      <WakingNote />
      <AppSkeleton width="120px" :height="24" />
      <div class="grid">
        <CardSkeleton v-for="i in 3" :key="i" />
      </div>
    </div>

    <AppCard v-else-if="screen.view === 'offline'">
      <StateMessage
        icon="offline"
        title="Нет подключения"
        text="Покажем избранное, когда сеть вернётся."
      />
    </AppCard>

    <AppCard v-else>
      <StateMessage
        icon="retry"
        title="Не удалось загрузить избранное"
        text="Подписки на месте, не ответил сервер."
      >
        <AppButton variant="secondary" @click="store.load()">Повторить</AppButton>
      </StateMessage>
    </AppCard>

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

/* On the phone the nav bar has them */
.top {
  display: none;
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
  padding: 0;
  list-style: none;
}

/* A removed card fades where it stood, then the others close the gap */
.card-move,
.card-enter-active,
.card-leave-active {
  transition:
    opacity var(--fs-duration-color) var(--fs-ease),
    transform var(--fs-duration-lift) var(--fs-ease);
}

.card-enter-from,
.card-leave-to {
  opacity: 0;
  transform: scale(0.96);
}

.add {
  display: flex;
  gap: 10px;
  align-items: center;
  justify-content: center;
  min-height: 52px;
  border: 1px dashed var(--fs-faint);
  border-radius: var(--fs-radius-lg);
  color: var(--fs-muted);
  font-size: var(--fs-text-subheadline);
  font-weight: 600;
  text-decoration: none;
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
  }

  .h1 {
    font-size: 48px;
    font-weight: 700;
    letter-spacing: -0.025em;
    line-height: 1.05;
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
