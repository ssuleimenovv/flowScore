<script setup lang="ts">
import { computed, nextTick, ref, useTemplateRef } from 'vue'
import type { Video } from '@/shared/api/types'
import AppSkeleton from '@/shared/ui/AppSkeleton.vue'
import { playerUrl, videoLength, videoMeta } from '../videos'

// "Видео" from the TeamVideoExtended board: the newest videos of the club's
// own channel. Desktop: one large and the rest in rows; a phone swipes them.
// Nothing plays by itself, and YouTube's player loads only after a press.
const { videos, loading, now } = defineProps<{
  videos: Video[]
  loading: boolean
  now: Date
}>()

const playingId = ref<string | null>(null)

// The large one on the desktop: a row is too small to watch in, so the
// video pressed takes the large place
const mainId = computed(() =>
  videos.some((v) => v.id === playingId.value) ? playingId.value : videos[0]?.id,
)

const list = useTemplateRef('list')

async function play(v: Video) {
  playingId.value = v.id
  await nextTick()
  // The button that had the focus is gone, and the video has moved or grown
  const frame = list.value?.querySelector('iframe')
  frame?.focus({ preventScroll: true })
  frame?.closest('li')?.scrollIntoView({ block: 'nearest', inline: 'start' })
}
</script>

<template>
  <section v-if="loading || videos.length > 0" class="card fs-in" :aria-busy="loading">
    <div class="head">
      <h2 class="title">Видео</h2>
      <span v-if="!loading" class="note">канал клуба</span>
    </div>
    <template v-if="loading">
      <AppSkeleton class="picture" width="100%" :height="170" />
      <AppSkeleton width="80%" :height="16" />
      <AppSkeleton width="50%" :height="12" />
    </template>
    <ul v-else ref="list" class="list">
      <li
        v-for="v in videos"
        :key="v.id"
        class="item"
        :class="{ main: v.id === mainId, playing: v.id === playingId }"
      >
        <component
          :is="v.id === playingId ? 'div' : 'button'"
          class="video"
          :type="v.id === playingId ? undefined : 'button'"
          @click="v.id !== playingId && play(v)"
        >
          <span class="picture">
            <!-- YouTube refuses to play for a page that does not say who it is -->
            <iframe
              v-if="v.id === playingId"
              class="fill"
              :src="playerUrl(v)"
              :title="v.title"
              allow="autoplay; encrypted-media; fullscreen; picture-in-picture"
              referrerpolicy="strict-origin-when-cross-origin"
            />
            <template v-else>
              <img class="fill" :src="v.image" alt="" loading="lazy" decoding="async" />
              <span class="play" aria-hidden="true" />
              <span class="length">{{ videoLength(v.seconds) }}</span>
            </template>
          </span>
          <span class="text">
            <span class="name">{{ v.title }}</span>
            <span class="meta">{{ videoMeta(v, now) }}</span>
          </span>
        </component>
      </li>
    </ul>
  </section>
</template>

<style scoped>
/* Phone: the videos swipe sideways, to the edges of the card */
.card {
  display: flex;
  flex-direction: column;
  gap: var(--fs-space-12);
  min-width: 0;
  padding: 14px var(--fs-space-16);
  border: 1px solid var(--fs-line);
  border-radius: var(--fs-radius-lg);
  background: var(--fs-surface);
}

.head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.title {
  font-size: 20px;
  font-weight: 700;
  letter-spacing: -0.01em;
  line-height: 1.2;
}

.note,
.meta {
  color: var(--fs-muted);
  font-size: var(--fs-text-caption);
}

/* The padding above and below leaves room for the focus ring */
.list {
  display: flex;
  gap: var(--fs-space-12);
  margin: calc(-1 * var(--fs-space-4)) calc(-1 * var(--fs-space-16));
  padding: var(--fs-space-4) var(--fs-space-16);
  overflow-x: auto;
  overscroll-behavior-x: contain;
  scroll-padding-inline: var(--fs-space-16);
  scroll-snap-type: x proximity;
  scrollbar-width: none;
  list-style: none;
}

.item {
  flex-shrink: 0;
  width: 240px;
  scroll-snap-align: start;
}

.item.playing {
  width: 100%;
}

.video {
  display: flex;
  flex-direction: column;
  gap: var(--fs-space-8);
  width: 100%;
  padding: 0;
  border: 0;
  border-radius: var(--fs-radius-md);
  background: none;
  color: inherit;
  text-align: start;
}

button.video {
  cursor: pointer;
}

.picture {
  position: relative;
  display: block;
  flex-shrink: 0;
  width: 100%;
  aspect-ratio: 16 / 9;
  overflow: hidden;
  border-radius: var(--fs-radius-md);
  background: var(--fs-surface-2);
}

.fill {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  border: 0;
  object-fit: cover;
}

/* On a picture of any colour, so the same in both themes */
.play {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  width: 56px;
  height: 56px;
  margin: auto;
  border-radius: var(--fs-radius-full);
  background: rgba(0, 0, 0, 0.55);
  backdrop-filter: blur(8px);
}

.play::before {
  margin-left: 4px;
  border-block: 11px solid transparent;
  border-left: 18px solid #fff;
  content: '';
}

.length {
  position: absolute;
  right: 8px;
  bottom: 8px;
  display: flex;
  align-items: center;
  height: 20px;
  padding: 0 6px;
  border-radius: 5px;
  background: rgba(0, 0, 0, 0.72);
  color: #fff;
  font-family: var(--fs-font-mono);
  font-size: 11px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.text {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.name {
  font-size: 0.8235rem; /* 14 */
  font-weight: 600;
  line-height: 1.3;
  overflow-wrap: anywhere;
}

.playing .name {
  font-size: var(--fs-text-subheadline);
}

@media (hover: hover) and (prefers-reduced-motion: no-preference) {
  img.fill {
    transition: transform var(--fs-duration-grow) var(--fs-ease);
  }

  .video:hover img.fill {
    transform: scale(1.04);
  }
}

/* Desktop: the large one on top, the others in rows under it */
@media (min-width: 768px) {
  .card {
    gap: 14px;
    padding: 20px var(--fs-space-24);
  }

  .list {
    flex-direction: column;
    gap: 0;
    margin: 0;
    padding: 0;
    overflow: visible;
  }

  .item,
  .item.playing {
    width: 100%;
  }

  .item:not(.main) {
    padding: 10px 0;
    border-top: 1px solid var(--fs-line);
  }

  /* Moved by CSS and not in the list: a moved iframe would load again.
     The margin keeps it clear of the sticky header */
  .main {
    order: -1;
    padding-bottom: 14px;
    scroll-margin-top: calc(72px + var(--fs-space-24));
  }

  .main .video {
    gap: 14px;
  }

  .main .name {
    font-size: 0.9412rem; /* 16 */
  }

  .item:not(.main) .video {
    display: grid;
    grid-template-columns: 120px minmax(0, 1fr);
    gap: var(--fs-space-12);
    align-items: center;
  }

  .item:not(.main) .picture {
    border-radius: var(--fs-radius-sm);
  }

  .item:not(.main) .play {
    width: 32px;
    height: 32px;
  }

  .item:not(.main) .play::before {
    margin-left: 2px;
    border-block-width: 6px;
    border-left-width: 10px;
  }
}
</style>
