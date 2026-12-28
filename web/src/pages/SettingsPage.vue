<script setup lang="ts">
import { RouterLink, useRouter } from 'vue-router'
import AppIcon from '@/shared/ui/AppIcon.vue'
import { useSessionStore } from '@/stores/session'

// The start of the Profile board: who is signed in, and the way out. The
// rest of the board comes with the profile itself
const session = useSessionStore()
const router = useRouter()

function leave() {
  session.signOut()
  void router.replace('/')
}
</script>

<template>
  <section class="settings">
    <h1 class="title">Настройки</h1>
    <div v-if="session.user" class="card">
      <span class="name">{{ session.user.name }}</span>
      <span class="email">{{ session.user.email }}</span>
    </div>

    <RouterLink to="/favorites" class="row fs-link">
      Избранное
      <AppIcon class="chevron" name="back" :size="18" />
    </RouterLink>
    <button type="button" class="leave fs-press" @click="leave">
      <AppIcon class="icon" name="logout" :size="18" />
      Выйти
    </button>
  </section>
</template>

<style scoped>
.settings {
  display: flex;
  flex-direction: column;
  gap: var(--fs-space-16);
  padding: var(--fs-space-24) var(--fs-screen-padding);
}

.card {
  display: grid;
  gap: var(--fs-space-4);
  padding: var(--fs-space-16);
  border-radius: var(--fs-radius-md);
  background: var(--fs-surface);
}

.name {
  font-weight: 600;
}

.email {
  overflow-wrap: anywhere;
  color: var(--fs-muted);
  font-size: var(--fs-text-subheadline);
}

/* The phone's tab bar has no "Избранное": this row is the way to it */
.row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  min-height: var(--fs-touch);
  padding: 0 var(--fs-space-16);
  border-radius: var(--fs-radius-md);
  background: var(--fs-surface);
  color: var(--fs-text);
  text-decoration: none;
}

.chevron {
  color: var(--fs-faint);
  transform: scaleX(-1);
}

/* On the phone "Выйти" is a row of its own, as iOS settings have it */
.leave {
  display: flex;
  gap: var(--fs-space-8);
  align-items: center;
  justify-content: center;
  min-height: var(--fs-touch);
  padding: 0 18px;
  border: 0;
  border-radius: var(--fs-radius-md);
  background: var(--fs-surface);
  color: var(--fs-home);
  font: inherit;
  cursor: pointer;
}

.icon {
  display: none;
}

/* On the desktop board it is an outlined button with an icon */
@media (min-width: 768px) {
  .settings {
    padding: var(--fs-space-24) var(--fs-page-padding) var(--fs-space-40);
  }

  .leave {
    align-self: flex-start;
    border: 1px solid var(--fs-home);
    background: transparent;
    font-size: var(--fs-text-subheadline);
    font-weight: 600;
  }

  .icon {
    display: block;
  }
}
</style>
