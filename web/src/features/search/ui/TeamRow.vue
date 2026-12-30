<script setup lang="ts">
import TeamBadge from '@/features/match/ui/TeamBadge.vue'
import { teamPath } from '@/features/team/team'
import type { SearchTeam } from '@/shared/api/types'
import { teamLogo } from '@/shared/media/logos'
import FollowStar from './FollowStar.vue'
import MarkedText from './MarkedText.vue'
import ResultRow from './ResultRow.vue'

const { found, query, followed } = defineProps<{
  found: SearchTeam
  query: string
  followed: boolean
}>()
defineEmits<{ open: []; follow: [] }>()
</script>

<template>
  <ResultRow :to="teamPath(found.team.id)" @open="$emit('open')">
    <template #lead>
      <TeamBadge :code="found.team.code" :logo="teamLogo(found.team.id, 40)" size="list" />
    </template>
    <MarkedText :text="found.team.name" :query />
    <template v-if="found.league" #sub>
      {{ found.league.name }}, {{ found.league.rank }}-е место
    </template>
    <template #action>
      <FollowStar :on="followed" :name="found.team.name" @click="$emit('follow')" />
    </template>
  </ResultRow>
</template>
