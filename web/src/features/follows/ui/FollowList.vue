<script setup lang="ts">
import { RouterLink } from 'vue-router'
import AppIcon from '@/shared/ui/AppIcon.vue'
import AppSkeleton from '@/shared/ui/AppSkeleton.vue'
import type { FollowKind } from '@/stores/follows'
import { useNames } from '../useNames'

// The teams or the players the user follows, from the Profile boards: chips
// with a cross on the desktop, on the phone an iOS list with a red minus.
const { kind, title, ids } = defineProps<{ kind: FollowKind; title: string; ids: string[] }>()
defineEmits<{ remove: [id: string] }>()

const names = useNames(kind, () => ids)

// A name that did not come still has its row, or it could not be removed
const label = (id: string) =>
  names.get(id) ?? (kind === 'team' ? 'Команда без названия' : 'Игрок без имени')
</script>

<template>
  <section class="group">
    <h2 class="title">{{ title }}</h2>
    <ul class="list">
      <li v-for="id in ids" :key="id" class="item">
        <button
          type="button"
          class="remove fs-press"
          :aria-label="`Убрать из избранного: ${label(id)}`"
          @click="$emit('remove', id)"
        >
          <span class="minus" />
          <AppIcon class="cross" name="close" :size="16" />
        </button>
        <RouterLink :to="`/${kind}s/${encodeURIComponent(id)}`" class="link fs-link">
          <AppSkeleton v-if="names.get(id) === undefined" width="120px" />
          <span v-else class="name">{{ label(id) }}</span>
          <AppIcon class="chevron" name="back" :size="18" />
        </RouterLink>
      </li>
    </ul>
  </section>
</template>

<style scoped>
/* Phone, as on MobileProfile: a caption over a grouped list */
.group {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.title {
  padding: 0 var(--fs-space-16);
  color: var(--fs-muted);
  font-size: var(--fs-text-footnote);
  font-weight: 400;
  letter-spacing: 0.02em;
  text-transform: uppercase;
}

.list {
  margin: 0;
  padding: 0;
  overflow: hidden;
  border-radius: var(--fs-radius-md);
  background: var(--fs-surface);
  list-style: none;
}

.item {
  display: flex;
  gap: var(--fs-space-4);
  align-items: center;
  padding-left: var(--fs-space-8);
}

.remove {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: var(--fs-touch);
  height: var(--fs-touch);
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--fs-muted);
  cursor: pointer;
}

.minus {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border-radius: var(--fs-radius-full);
  background: var(--fs-accent);
}

.minus::before {
  width: 10px;
  height: 2px;
  border-radius: 1px;
  background: var(--fs-on-accent);
  content: '';
}

.cross {
  display: none;
}

.link {
  display: flex;
  flex-grow: 1;
  gap: var(--fs-space-12);
  align-items: center;
  justify-content: space-between;
  min-width: 0;
  min-height: 56px;
  padding-right: var(--fs-space-16);
  color: var(--fs-text);
  text-decoration: none;
}

.item + .item .link {
  border-top: var(--fs-hairline) solid var(--fs-separator);
}

.name {
  overflow: hidden;
  font-size: var(--fs-text-body);
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* The board's chevron is the back one looking right */
.chevron {
  flex-shrink: 0;
  color: var(--fs-faint);
  transform: scaleX(-1);
}

/* Desktop, as on Profile: chips, the cross after the name */
@media (min-width: 768px) {
  .group {
    gap: var(--fs-space-16);
  }

  .title {
    padding: 0;
    font-weight: 600;
    letter-spacing: 0;
    text-transform: none;
  }

  .list {
    display: flex;
    flex-wrap: wrap;
    gap: var(--fs-space-8);
    border-radius: 0;
    background: none;
  }

  .item {
    flex-direction: row-reverse;
    height: 40px;
    max-width: 100%;
    padding: 0 var(--fs-space-4) 0 14px;
    border-radius: var(--fs-radius-md);
    background: var(--fs-surface-2);
  }

  .remove {
    width: 32px;
    height: 32px;
    border-radius: var(--fs-radius-sm);
  }

  .minus,
  .chevron {
    display: none;
  }

  .cross {
    display: block;
  }

  .link {
    min-height: 0;
    padding: 0;
  }

  .item + .item .link {
    border-top: 0;
  }

  .name {
    font-size: var(--fs-text-subheadline);
    font-weight: 600;
  }

  /* On the chip's own grey the placeholder would not show */
  .link :deep(.skeleton) {
    background: var(--fs-line);
  }
}
</style>
