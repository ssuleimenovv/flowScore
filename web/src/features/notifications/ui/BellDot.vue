<script setup lang="ts">
import { storeToRefs } from 'pinia'
import { computed } from 'vue'
import { useMatchList } from '@/features/home/useMatchList'
import { useFollowsStore } from '@/stores/follows'
import { noticesOf, ownMatches } from '../notices'
import { useHistory } from '../useHistory'
import { useKept } from '../useKept'
import { useMatchEvents } from '../useMatchEvents'

// The dot on the bell: something of the followed clubs came after the last
// visit to "Уведомления". The goals of the followed players are left to the
// page, as they would take a request for each player on every screen.
const EVERY = 60_000

const follows = useFollowsStore()
const { settings, seen } = storeToRefs(useKept())
const history = useHistory()
void history.load()

const { items } = useMatchList(EVERY)
const events = useMatchEvents(() => ownMatches(items.value, follows.teams))

const unread = computed(() =>
  noticesOf(
    {
      teams: follows.teams,
      matches: items.value,
      history: history.matches,
      events,
      teamPages: () => undefined,
      players: [],
    },
    settings.value,
    Date.now(),
  ).some((n) => n.at > seen.value),
)
</script>

<template>
  <span v-if="unread" class="dot"><span class="fs-sr-only">, есть новые</span></span>
</template>

<style scoped>
.dot {
  position: absolute;
  top: 9px;
  right: 9px;
  width: 9px;
  height: 9px;
  border: 2px solid var(--fs-bg);
  border-radius: var(--fs-radius-full);
  background: var(--fs-live);
  box-sizing: content-box;
  animation: pop var(--fs-duration-enter) var(--fs-ease) both;
}

@keyframes pop {
  from {
    opacity: 0;
    transform: scale(0.4);
  }
}
</style>
