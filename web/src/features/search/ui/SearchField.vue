<script setup lang="ts">
import { onMounted, useTemplateRef } from 'vue'
import AppIcon from '@/shared/ui/AppIcon.vue'
import { useSlashKey } from '@/shared/ui/useSlashKey'
import { MAX_LETTERS } from '../search'

// The search's own big field (StubScreensExtended)
const query = defineModel<string>({ required: true })
const input = useTemplateRef<HTMLInputElement>('input')

const focus = () => input.value?.focus()
useSlashKey(focus)

// Ready to type at once, but not over results the user has come back to
onMounted(() => {
  if (query.value === '') focus()
})

function clear() {
  query.value = ''
  focus()
}
</script>

<template>
  <!-- The results come as one types: Enter only puts the phone's keyboard away -->
  <form class="field" role="search" @submit.prevent="input?.blur()">
    <AppIcon name="search" class="glass" :size="26" />
    <input
      ref="input"
      v-model="query"
      class="input"
      type="search"
      placeholder="Команда, лига, игрок"
      aria-label="Команда, лига, игрок"
      autocomplete="off"
      autocapitalize="off"
      autocorrect="off"
      spellcheck="false"
      enterkeyhint="search"
      :maxlength="MAX_LETTERS"
    />
    <button
      v-if="query"
      type="button"
      class="clear fs-press"
      aria-label="Очистить поле"
      @click="clear"
    >
      <AppIcon name="close" :size="20" />
    </button>
  </form>
</template>

<style scoped>
.field {
  display: flex;
  gap: 10px;
  align-items: center;
  height: 50px;
  padding: 0 var(--fs-space-4) 0 14px;
  border: 1px solid var(--fs-faint);
  border-radius: 14px;
  background: var(--fs-surface);
  transition: border-color var(--fs-duration-color);
}

.field:focus-within {
  border-color: var(--fs-muted);
}

.glass {
  flex-shrink: 0;
  width: 20px;
  height: 20px;
}

/* The caret and the field's border show the focus. At 16px or more iOS does
   not zoom the page in */
.input {
  flex: 1;
  min-width: 0;
  height: 100%;
  padding: 0;
  border: 0;
  outline: 0;
  background: none;
  color: var(--fs-text);
  font-size: max(16px, var(--fs-text-body));
  font-weight: 500;
  caret-color: var(--fs-home);
  appearance: none;
}

.input::placeholder {
  color: var(--fs-muted);
  font-weight: 400;
  opacity: 1;
}

/* The browser's own cross: the field has one */
.input::-webkit-search-cancel-button {
  display: none;
}

.clear {
  display: grid;
  flex-shrink: 0;
  place-items: center;
  width: var(--fs-touch);
  height: var(--fs-touch);
  padding: 0;
  border: 0;
  background: none;
  color: var(--fs-muted);
  cursor: pointer;
}

@media (min-width: 768px) {
  .field {
    gap: 14px;
    height: 64px;
    padding: 0 10px 0 22px;
    border-radius: 18px;
  }

  .glass {
    width: 26px;
    height: 26px;
  }

  .input {
    font-size: 22px;
    font-weight: 600;
  }
}
</style>
