<script setup lang="ts">
import { computed } from 'vue'
import { tintStyle } from '@/features/league/accents'
import { playerPath } from '@/features/player/player'
import { teamAccent } from '@/features/team/clubColor'
import { POSITION_WORD } from '@/features/team/team'
import type { SearchPlayer } from '@/shared/api/types'
import PlayerImage from '@/shared/ui/PlayerImage.vue'
import FollowStar from './FollowStar.vue'
import MarkedText from './MarkedText.vue'
import ResultRow from './ResultRow.vue'

// A player: the photo, or the number in the club's colour
const { player, query, followed } = defineProps<{
  player: SearchPlayer
  query: string
  followed: boolean
}>()
defineEmits<{ open: []; follow: [] }>()

const accent = computed(() => teamAccent(player.club.colors, player.club.league?.id ?? null))
const position = computed(() => POSITION_WORD[player.position])
</script>

<template>
  <ResultRow :to="playerPath(player.id)" @open="$emit('open')">
    <template #lead>
      <span class="tile fs-tinted" :style="tintStyle(accent)" aria-hidden="true">
        <PlayerImage :photo="player.photo" small>{{ player.number || player.name[0] }}</PlayerImage>
      </span>
    </template>
    <MarkedText :text="player.name" :query />
    <template #sub>
      <template v-if="position">{{ position }}, </template>
      <MarkedText :text="player.club.team.name" :query />
    </template>
    <template #action>
      <FollowStar :on="followed" :name="player.name" @click="$emit('follow')" />
    </template>
  </ResultRow>
</template>

<style scoped>
.tile {
  position: relative;
  display: grid;
  flex-shrink: 0;
  place-items: center;
  width: 44px;
  height: 44px;
  overflow: hidden;
  border-radius: 12px;
  background: var(--fs-tint-wash);
  color: var(--fs-tint);
  font-family: var(--fs-font-display);
  font-size: 28px;
  font-variant-numeric: tabular-nums;
  font-weight: 800;
  line-height: 1;
}
</style>
