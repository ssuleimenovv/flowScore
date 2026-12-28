<script setup lang="ts">
// "Избранное": the teams and players the user follows, each a way to its
// page. The look is the section of the Profile boards.
import { computed, onUnmounted, watch } from 'vue'
import { useNavTitle } from '@/app/layout/navigation'
import FollowList from '@/features/follows/ui/FollowList.vue'
import { useToggle } from '@/features/follows/useToggle'
import { resolveScreenState } from '@/shared/state/screenState'
import { useNetwork } from '@/shared/state/useNetwork'
import AppButton from '@/shared/ui/AppButton.vue'
import AppCard from '@/shared/ui/AppCard.vue'
import AppSkeleton from '@/shared/ui/AppSkeleton.vue'
import ErrorState from '@/shared/ui/ErrorState.vue'
import OfflineBanner from '@/shared/ui/OfflineBanner.vue'
import SessionExpiredDialog from '@/shared/ui/SessionExpiredDialog.vue'
import StateMessage from '@/shared/ui/StateMessage.vue'
import WakingNote from '@/shared/ui/WakingNote.vue'
import { useFollowsStore } from '@/stores/follows'
import { useSessionStore } from '@/stores/session'

const session = useSessionStore()
const store = useFollowsStore()
const { toggle, expired } = useToggle()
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

const { setTitle } = useNavTitle()
setTitle({ title: 'Избранное' })
onUnmounted(() => setTitle(null))
</script>

<template>
  <div class="page">
    <OfflineBanner v-if="screen.banner === 'offline'" :updated-at="null" />
    <h1 class="h1">Избранное</h1>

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

    <div v-else-if="screen.view === 'content'" class="card fs-in">
      <FollowList
        v-if="store.teams.length > 0"
        kind="team"
        title="Команды"
        :ids="store.teams"
        @remove="toggle('team', $event)"
      />
      <FollowList
        v-if="store.players.length > 0"
        kind="player"
        title="Игроки"
        :ids="store.players"
        @remove="toggle('player', $event)"
      />
    </div>

    <AppCard v-else-if="screen.view === 'empty'">
      <StateMessage
        icon="star"
        title="Избранное пустое"
        text="Подпишись на команду или игрока, и они появятся здесь."
      >
        <AppButton variant="secondary" to="/leagues">Выбрать команды</AppButton>
      </StateMessage>
    </AppCard>

    <div
      v-else-if="screen.view === 'loading'"
      class="loading"
      aria-busy="true"
      aria-label="Загрузка избранного"
    >
      <WakingNote />
      <AppCard class="skeleton">
        <AppSkeleton width="80px" />
        <AppSkeleton width="60%" :height="40" />
        <AppSkeleton width="40%" :height="40" />
      </AppCard>
    </div>

    <AppCard v-else-if="screen.view === 'offline'">
      <StateMessage
        icon="offline"
        title="Нет подключения"
        text="Покажем избранное, когда сеть вернётся."
      />
    </AppCard>

    <AppCard v-else>
      <ErrorState
        title="Не удалось загрузить избранное"
        :error="store.error"
        @retry="store.load()"
      />
    </AppCard>

    <SessionExpiredDialog v-model:open="expired" />
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: var(--fs-space-24);
  padding: 18px var(--fs-screen-padding) var(--fs-space-24);
}

/* On the phone the nav bar has the title */
.h1 {
  display: none;
}

.card {
  display: flex;
  flex-direction: column;
  gap: var(--fs-space-24);
}

.loading {
  display: flex;
  flex-direction: column;
  gap: var(--fs-space-16);
}

.skeleton {
  display: flex;
  flex-direction: column;
  gap: var(--fs-space-12);
  padding: 20px;
}

/* Desktop, as on Profile: a 760 px column, the lists on one card */
@media (min-width: 768px) {
  .page {
    box-sizing: content-box;
    max-width: 760px;
    margin: 0 auto;
    padding: var(--fs-space-32) var(--fs-page-padding) var(--fs-space-40);
  }

  .h1 {
    display: block;
    font-size: 48px;
    font-weight: 700;
    letter-spacing: -0.025em;
    line-height: 1.05;
  }

  .card {
    padding: 28px;
    border: 1px solid var(--fs-line);
    border-radius: var(--fs-radius-lg);
    background: var(--fs-surface);
  }
}
</style>
