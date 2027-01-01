<script setup lang="ts">
import type { Impact } from '../impact'

// "Влияние на Flow" from Player and MobilePlayer. Under the board's bars,
// the season: how much of it the number is from, or it reads as a verdict.
const { impact } = defineProps<{ impact: Impact | null }>()
</script>

<template>
  <section class="card fs-in">
    <div class="head">
      <h2 class="title">Влияние на Flow</h2>
      <span class="hint">изменение Flow команды, пока он на поле</span>
    </div>
    <p v-if="!impact" class="text">
      Для матчей этого игрока Flow пока не посчитан: источник даёт по ним только голы.
    </p>
    <template v-else>
      <ul class="bars">
        <li v-for="b in impact.bars" :key="b.id" class="match" :title="b.label">
          <span class="half up"><span class="bar" :style="{ height: `${b.up}px` }" /></span>
          <span class="axis" />
          <span class="half down"><span class="bar" :style="{ height: `${b.down}px` }" /></span>
          <span class="code" aria-hidden="true">{{ b.code }}</span>
          <span class="fs-sr-only">{{ b.label }}</span>
        </li>
      </ul>
      <p class="text">{{ impact.text }}</p>
      <div v-if="impact.season" class="season">
        <span class="value">{{ impact.season.value }}</span>
        <span class="note">{{ impact.season.text }}</span>
      </div>
    </template>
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
  display: none;
  color: var(--fs-muted);
  font-size: var(--fs-text-footnote);
  text-align: right;
}

.bars {
  display: flex;
  gap: var(--fs-space-4);
  margin: 0;
  padding: 0;
  list-style: none;
}

.match {
  display: flex;
  flex: 1 1 0;
  flex-direction: column;
  min-width: 0;
}

.half {
  display: flex;
  height: 70px;
}

.up {
  align-items: flex-end;
}

.bar {
  width: 100%;
  animation: grow var(--fs-duration-bar) var(--fs-ease) both;
}

.up .bar {
  border-radius: 4px 4px 0 0;
  background: var(--fs-tint);
  transform-origin: bottom;
}

/* Not the board's blue: the bars up are in the club's colour, often blue too */
.down .bar {
  border-radius: 0 0 4px 4px;
  background: var(--fs-faint);
  transform-origin: top;
}

@keyframes grow {
  from {
    transform: scaleY(0);
  }
}

.axis {
  height: 1px;
  background: var(--fs-line);
}

.code {
  margin-top: 14px;
  color: var(--fs-muted);
  font-family: var(--fs-font-mono);
  font-size: 8px;
  text-align: center;
}

.text {
  color: var(--fs-muted);
  font-size: var(--fs-text-subheadline);
  line-height: 1.5;
}

.season {
  display: flex;
  gap: 14px;
  align-items: center;
  padding-top: 14px;
  border-top: 1px solid var(--fs-line);
}

.value {
  color: var(--fs-tint);
  font-family: var(--fs-font-display);
  font-size: 32px;
  font-weight: 800;
  line-height: 1;
}

.note {
  color: var(--fs-muted);
  font-size: var(--fs-text-footnote);
  line-height: 1.45;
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

  .hint {
    display: inline;
  }

  .bars {
    gap: var(--fs-space-8);
  }

  .code {
    margin-top: var(--fs-space-16);
    font-size: 11px;
  }

  .value {
    font-size: 36px;
  }
}
</style>
