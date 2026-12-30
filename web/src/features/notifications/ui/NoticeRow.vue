<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import TeamBadge from '@/features/match/ui/TeamBadge.vue'
import { teamLogo } from '@/shared/media/logos'
import AppIcon, { type IconName } from '@/shared/ui/AppIcon.vue'
import { timeText, type Notice, type NoticeKind } from '../notices'

// One notice (StubScreensExtended): the club's crest with the event's sign in
// its corner, and for a jump where the Flow rose from and to
const { notice, unread, now } = defineProps<{ notice: Notice; unread: boolean; now: number }>()

const ICON: Record<NoticeKind, IconName> = {
  jump: 'pulse',
  goal: 'ball',
  player: 'ball',
  red: 'warning',
  start: 'play',
  end: 'check',
}
const hot = computed(() => ['jump', 'goal', 'red'].includes(notice.kind))
const time = computed(() => timeText(notice, now))
</script>

<template>
  <li class="notice fs-tinted" :class="{ unread }" :style="notice.tint">
    <RouterLink :to="notice.to" class="main fs-link">
      <span class="picture">
        <TeamBadge :code="notice.team.code" :logo="teamLogo(notice.team.id, 48)" size="md" />
        <span class="sign" :class="{ hot }"><AppIcon :name="ICON[notice.kind]" :size="13" /></span>
      </span>
      <span class="what">
        <span class="title">
          {{ notice.title }}<span v-if="unread" class="fs-sr-only">, новое</span>
        </span>
        <span class="line">{{ notice.line }}</span>
      </span>
      <span v-if="notice.jump" class="jump">
        <span class="from">{{ notice.jump.from }}</span>
        <AppIcon class="to-sign" name="back" :size="18" />
        <span class="fs-sr-only">вырос до</span>
        <span class="to">{{ notice.jump.to }}</span>
      </span>
      <span class="end">
        <span v-if="notice.score" class="score" :class="{ alone: !time }">{{ notice.score }}</span>
        <time v-if="time" :datetime="new Date(notice.at).toISOString()">{{ time }}</time>
      </span>
    </RouterLink>
  </li>
</template>

<style scoped>
.notice {
  position: relative;
}

.notice + .notice {
  border-top: 1px solid var(--fs-line);
}

.unread::before {
  position: absolute;
  top: 50%;
  left: 5px;
  width: 6px;
  height: 6px;
  margin-top: -3px;
  border-radius: 50%;
  background: var(--fs-home);
  content: '';
}

.main {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  column-gap: 14px;
  align-items: center;
  min-height: 72px;
  padding: var(--fs-space-12) var(--fs-space-16);
  color: var(--fs-text);
  text-decoration: none;
}

.picture {
  position: relative;
  grid-row: 1 / span 2;
  width: 48px;
  height: 48px;
}

.picture > :first-child {
  width: 48px;
  height: 48px;
}

.sign {
  position: absolute;
  right: -5px;
  bottom: -5px;
  display: grid;
  place-items: center;
  width: 24px;
  height: 24px;
  border: 2px solid var(--fs-surface);
  border-radius: 50%;
  background: var(--fs-surface-2);
}

.sign.hot {
  background: var(--fs-accent);
  color: var(--fs-on-accent);
}

.what {
  display: flex;
  grid-row: 1 / span 2;
  flex-direction: column;
  min-width: 0;
}

.title {
  font-size: 16px;
  font-weight: 600;
  line-height: 1.3;
}

.unread .title {
  font-weight: 700;
}

.line {
  color: var(--fs-muted);
  font-size: var(--fs-text-footnote);
  line-height: 1.4;
}

/* On the phone the numbers stand under the text */
.main:has(.jump) .what {
  grid-row: 1;
}

.jump {
  display: flex;
  grid-row: 2;
  grid-column: 2;
  gap: var(--fs-space-8);
  align-items: center;
  margin-top: var(--fs-space-12);
  color: var(--fs-tint);
  font-family: var(--fs-font-display);
  font-size: 36px;
  font-variant-numeric: tabular-nums;
  font-weight: 800;
  line-height: 0.8;
}

.from {
  color: var(--fs-faint);
  font-size: 26px;
}

.to-sign {
  transform: scaleX(-1);
}

.end {
  display: flex;
  flex-direction: column;
  grid-row: 1 / span 2;
  grid-column: 3;
  gap: var(--fs-space-8);
  align-items: flex-end;
}

time {
  color: var(--fs-muted);
  font-size: var(--fs-text-footnote);
  white-space: nowrap;
}

/* The line has the score too: on the phone it is told apart only where there
   is no time to show */
.score {
  display: none;
  font-family: var(--fs-font-mono);
  font-size: 17px;
  font-variant-numeric: tabular-nums;
  font-weight: 600;
  line-height: 1;
}

.score.alone {
  display: block;
}

@media (min-width: 768px) {
  .unread::before {
    left: 7px;
  }

  .main {
    padding: var(--fs-space-12) 20px;
  }

  .score {
    display: block;
    font-size: 22px;
  }

  .jump {
    grid-row: 1;
    grid-column: 3;
    justify-self: end;
    margin: 0;
  }

  .jump + .end {
    grid-row: 2;
    margin-top: var(--fs-space-8);
  }

  .main:has(.jump) .what {
    grid-row: 1 / span 2;
  }
}

@media (hover: hover) {
  .notice:hover {
    background: color-mix(in srgb, var(--fs-surface-2) 50%, transparent);
  }
}
</style>
