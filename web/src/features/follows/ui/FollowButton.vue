<script setup lang="ts">
import { computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppButton from '@/shared/ui/AppButton.vue'
import SessionExpiredDialog from '@/shared/ui/SessionExpiredDialog.vue'
import { useFollowsStore, type FollowKind } from '@/stores/follows'
import { useSessionStore } from '@/stores/session'
import { useToggle } from '../useToggle'

// "Подписаться" and "Вы подписаны" from the Team and Player boards. A guest
// is taken to Вход and comes back to this page.
const { kind, id } = defineProps<{ kind: FollowKind; id: string }>()

const session = useSessionStore()
const store = useFollowsStore()
const route = useRoute()
const router = useRouter()
const { toggle, expired } = useToggle()

const followed = computed(() => store.follows(kind, id))
// Until the list comes the button would only guess, so it keeps its place unseen
const known = computed(
  () => !session.signedIn || store.request === 'success' || store.request === 'error',
)
watch(
  () => session.signedIn,
  () => void store.load(),
  { immediate: true },
)

async function press() {
  if (!session.signedIn) {
    void router.push({ path: '/login', query: { redirect: route.fullPath } })
    return
  }
  await toggle(kind, id)
}
</script>

<template>
  <div class="follow" :class="{ unknown: !known }">
    <AppButton
      class="control"
      :class="{ followed }"
      :variant="followed ? 'secondary' : 'primary'"
      :icon="followed ? 'check' : 'plus'"
      @click="press"
    >
      {{ followed ? 'Вы подписаны' : 'Подписаться' }}
    </AppButton>
    <SessionExpiredDialog v-model:open="expired" />
  </div>
</template>

<style scoped>
.unknown {
  visibility: hidden;
}

/* Phone, as on MobileTeam: across the screen, and bigger until followed */
.follow .control {
  width: 100%;
}

.follow .control:not(.followed) {
  height: 50px;
  border-radius: 14px;
  font-size: var(--fs-text-body);
}

@media (min-width: 768px) {
  .follow .control:not(.followed) {
    height: var(--fs-touch);
    border-radius: var(--fs-radius-md);
    font-size: var(--fs-text-subheadline);
  }
}
</style>
