<script setup lang="ts">
import { computed } from 'vue'
import { useToast } from '@/shared/toast/useToast'
import AppCard from '@/shared/ui/AppCard.vue'
import AppSwitch from '@/shared/ui/AppSwitch.vue'
import { usePush } from '../usePush'

// «Устройства» of the Notifications board: whether this browser gets the
// notifications as pushes
const push = usePush()
const toast = useToast()

const state = computed(() => {
  if (push.can === 'install') return 'Нужен значок на экране «Домой»'
  if (push.can === 'blocked') return 'Уведомления запрещены'
  if (push.can === 'none') return 'Пуши не поддерживаются'
  // The first time a browser may take half a minute to get its address
  if (push.busy && push.on) return 'Включаем…'
  return push.on ? 'Пуши включены' : 'Пуши выключены'
})
const hint = computed(() => {
  if (push.can === 'install') {
    return 'Нажми «Поделиться», затем «На экран „Домой“». Открой FlowScore оттуда и включи пуши здесь.'
  }
  if (push.can === 'blocked') return 'Разреши их для FlowScore в настройках браузера.'
  if (push.can === 'none') return 'Открой FlowScore в Chrome, Edge, Firefox или Safari.'
  return 'Голы, скачки Flow, начало и конец матчей избранных команд, даже когда сайт закрыт.'
})

const on = computed({
  get: () => push.on,
  set: (want) => void (want ? push.turnOn() : push.turnOff()).catch(failed),
})

function failed() {
  toast.show({
    icon: 'bell',
    tone: 'accent',
    title: 'Не получилось',
    text: 'Попробуй ещё раз чуть позже.',
  })
}
</script>

<template>
  <AppCard as="section" class="devices" aria-labelledby="devices">
    <h2 id="devices" class="title">Устройства</h2>
    <component :is="push.can === 'ready' ? 'label' : 'div'" class="row">
      <span class="device">
        <span class="name">Этот браузер</span>
        <span class="state">{{ state }}</span>
      </span>
      <AppSwitch v-if="push.can === 'ready'" v-model="on" :disabled="push.busy" />
    </component>
    <p class="hint">{{ hint }}</p>
  </AppCard>
</template>

<style scoped>
.devices {
  padding: var(--fs-space-8) var(--fs-space-24) var(--fs-space-24);
}

.title {
  padding: var(--fs-space-16) 0 var(--fs-space-8);
  font-size: 20px;
  font-weight: 700;
  letter-spacing: -0.02em;
  line-height: 1.2;
}

.row {
  display: flex;
  gap: var(--fs-space-16);
  align-items: center;
  justify-content: space-between;
  min-height: 60px;
}

label.row {
  cursor: pointer;
}

.device {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.name {
  font-size: var(--fs-text-subheadline);
  font-weight: 600;
}

.state {
  color: var(--fs-muted);
  font-size: var(--fs-text-caption);
}

.hint {
  color: var(--fs-muted);
  font-size: var(--fs-text-footnote);
}
</style>
