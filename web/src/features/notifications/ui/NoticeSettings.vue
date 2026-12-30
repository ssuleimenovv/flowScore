<script setup lang="ts">
import { computed } from 'vue'
import AppCard from '@/shared/ui/AppCard.vue'
import { THRESHOLD, type Settings } from '../notices'

// What the feed tells, and how big a jump has to be (StubScreensExtended)
const settings = defineModel<Settings>({ required: true })

const ROWS = [
  { key: 'jumps', label: 'Скачки Flow' },
  { key: 'goals', label: 'Голы и красные карточки' },
  { key: 'matches', label: 'Начало и конец матча' },
  { key: 'players', label: 'Голы избранных игроков' },
] as const

const filled = computed(
  () => `${((settings.value.threshold - THRESHOLD.min) / (THRESHOLD.max - THRESHOLD.min)) * 100}%`,
)

function points(n: number): string {
  const word = new Intl.PluralRules('ru').select(n)
  return `${n} ${word === 'one' ? 'пункт' : word === 'few' ? 'пункта' : 'пунктов'}`
}
</script>

<template>
  <AppCard as="aside" class="settings" aria-labelledby="notice-settings">
    <h2 id="notice-settings" class="title">Что показывать</h2>
    <label v-for="r in ROWS" :key="r.key" class="row">
      {{ r.label }}
      <input v-model="settings[r.key]" class="switch" type="checkbox" role="switch" />
    </label>
    <div class="threshold" :class="{ off: !settings.jumps }">
      <div class="head">
        <label for="notice-threshold">Порог скачка</label>
        <b class="value">{{ points(settings.threshold) }}</b>
      </div>
      <input
        id="notice-threshold"
        v-model.number="settings.threshold"
        class="range"
        type="range"
        :min="THRESHOLD.min"
        :max="THRESHOLD.max"
        :disabled="!settings.jumps"
        :style="{ '--filled': filled }"
        :aria-valuetext="points(settings.threshold)"
      />
      <p class="hint">Покажем, когда Flow команды вырастет на столько за 10 минут.</p>
    </div>
  </AppCard>
</template>

<style scoped>
.settings {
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
  min-height: 52px;
  font-size: var(--fs-text-subheadline);
  cursor: pointer;
}

.row + .row,
.threshold {
  border-top: 1px solid var(--fs-line);
}

/* The iOS switch: 51 by 31, the knob 27 */
.switch {
  position: relative;
  flex-shrink: 0;
  width: 51px;
  height: 31px;
  border-radius: var(--fs-radius-full);
  background: var(--fs-fill);
  appearance: none;
  cursor: pointer;
  transition: background-color var(--fs-duration-toggle) var(--fs-ease-switch);
}

.switch::after {
  position: absolute;
  top: 2px;
  left: 2px;
  width: 27px;
  height: 27px;
  border-radius: 50%;
  background: #fff;
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.25);
  content: '';
  transition: transform var(--fs-duration-toggle) var(--fs-ease-switch);
}

.switch:checked {
  background: var(--fs-accent);
}

.switch:checked::after {
  transform: translateX(20px);
}

.threshold {
  padding-top: 18px;
  transition: opacity var(--fs-duration-color);
}

.threshold.off {
  opacity: 0.45;
}

.head {
  display: flex;
  justify-content: space-between;
  font-size: var(--fs-text-subheadline);
}

.value {
  font-family: var(--fs-font-mono);
  font-variant-numeric: tabular-nums;
  font-weight: 600;
}

/* A thin rail in a target tall enough for a finger */
.range {
  display: block;
  width: 100%;
  height: var(--fs-touch);
  margin: 0;
  border-radius: var(--fs-radius-sm);
  background: linear-gradient(90deg, var(--fs-accent) var(--filled), var(--fs-track) var(--filled))
    center / 100% 6px no-repeat;
  appearance: none;
  cursor: pointer;
  touch-action: pan-y;
}

.range::-webkit-slider-thumb {
  width: 26px;
  height: 26px;
  border: 0;
  border-radius: 50%;
  background: #fff;
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.35);
  appearance: none;
}

.range::-moz-range-thumb {
  width: 26px;
  height: 26px;
  border: 0;
  border-radius: 50%;
  background: #fff;
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.35);
}

.hint {
  color: var(--fs-muted);
  font-size: var(--fs-text-footnote);
}
</style>
