<script setup lang="ts">
import type { Load } from '../load'

// "Нагрузка" from Player and MobilePlayer. The board's line of the Player
// Load Agent is left out: there is no such agent, and no risk to quote.
const { load } = defineProps<{ load: Load }>()
</script>

<template>
  <section class="card fs-in">
    <div class="head">
      <h2 class="title">Нагрузка</h2>
      <span class="hint">1.0 — четыре полных матча за 10 дней</span>
    </div>
    <div class="now">
      <span class="value">{{ load.value }}</span>
      <div class="words">
        <span class="level">{{ load.level }}</span>
        <span class="line">{{ load.line }}</span>
      </div>
    </div>
    <div class="scale" aria-hidden="true">
      <span v-for="(on, i) in load.steps" :key="i" class="step" :class="{ on }" />
    </div>
    <div class="marks" aria-hidden="true">
      <span>0 отдых</span><span>0.5</span><span>1.0 предел</span>
    </div>
    <ul class="list">
      <li v-for="m in load.matches" :key="m.id" class="match">
        <div class="who">
          <span class="opponent">{{ m.opponent }}</span>
          <span class="date">{{ m.date }}</span>
        </div>
        <span class="track"><span class="fill" :style="{ width: m.width }" /></span>
        <span class="minutes">{{ m.minutes }}′</span>
      </li>
    </ul>
  </section>
</template>

<style scoped>
/* Phone, as on MobilePlayer */
.card {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding: 18px var(--fs-space-16);
  border: 1px solid var(--fs-line);
  border-radius: var(--fs-radius-lg);
  background: var(--fs-surface);
}

.head {
  display: flex;
  gap: var(--fs-space-12);
  align-items: center;
  justify-content: space-between;
}

.title {
  font-size: 20px;
  font-weight: 700;
  letter-spacing: -0.01em;
  line-height: 1.2;
}

.hint {
  color: var(--fs-muted);
  font-size: var(--fs-text-caption);
  text-align: right;
}

.now {
  display: flex;
  gap: var(--fs-space-12);
  align-items: flex-end;
}

.value {
  color: var(--fs-tint);
  font-family: var(--fs-font-display);
  font-size: 64px;
  font-weight: 800;
  line-height: 0.8;
}

.words,
.who {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.words {
  gap: 2px;
}

.level {
  font-size: var(--fs-text-subheadline);
  font-weight: 600;
}

.line,
.date {
  color: var(--fs-muted);
  font-size: var(--fs-text-footnote);
}

.scale {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 3px;
  height: 8px;
}

.step {
  background: var(--fs-track);
}

.step:first-child {
  border-radius: 4px 0 0 4px;
}

.step:last-child {
  border-radius: 0 4px 4px 0;
}

/* Grey up to half of the limit, the club's colour over it */
.step.on {
  background: var(--fs-faint);
}

.step.on:nth-child(n + 3) {
  background: var(--fs-tint);
}

.step.on:nth-child(3) {
  opacity: 0.6;
}

.marks {
  display: flex;
  justify-content: space-between;
  color: var(--fs-muted);
  font-family: var(--fs-font-mono);
  font-size: var(--fs-text-caption);
  font-variant-numeric: tabular-nums;
}

.list {
  margin: 0;
  padding: 0;
  list-style: none;
}

.match {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 80px 40px;
  gap: var(--fs-space-12);
  align-items: center;
  padding: 9px 0;
  border-top: 1px solid var(--fs-line);
}

.opponent {
  overflow: hidden;
  font-size: var(--fs-text-subheadline);
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.track {
  height: 6px;
  overflow: hidden;
  border-radius: var(--fs-radius-full);
  background: var(--fs-track);
}

.fill {
  display: block;
  height: 100%;
  border-radius: var(--fs-radius-full);
  background: var(--fs-text);
  transform-origin: left;
  animation: grow var(--fs-duration-bar-h) var(--fs-ease) both;
}

@keyframes grow {
  from {
    transform: scaleX(0);
  }
}

.minutes {
  font-family: var(--fs-font-mono);
  font-size: var(--fs-text-footnote);
  font-variant-numeric: tabular-nums;
  text-align: right;
}

/* Desktop, as on Player */
@media (min-width: 768px) {
  .card {
    gap: var(--fs-space-16);
    padding: var(--fs-space-24) 28px;
  }

  .title {
    font-size: 24px;
    letter-spacing: -0.02em;
  }

  .line,
  .date {
    font-size: var(--fs-text-caption);
  }

  .match {
    grid-template-columns: minmax(0, 1fr) 110px 40px;
  }
}
</style>
