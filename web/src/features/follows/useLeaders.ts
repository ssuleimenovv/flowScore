import { onScopeDispose, shallowRef } from 'vue'
import { apiGet } from '@/shared/api/http'
import type { StandingList, Team } from '@/shared/api/types'

export interface Leader {
  team: Team
  league: string
}

const LEAGUES = [
  ['eng.1', 'Премьер-лига'],
  ['esp.1', 'Ла Лига'],
  ['ger.1', 'Бундеслига'],
  ['ita.1', 'Серия A'],
  ['fra.1', 'Лига 1'],
] as const

// The leaders of the top five leagues, for someone who follows no one yet.
// null while they are on their way; a league whose table did not come is left out
export function useLeaders() {
  const leaders = shallowRef<Leader[] | null>(null)
  const ctrl = new AbortController()
  onScopeDispose(() => ctrl.abort())

  void Promise.allSettled(
    LEAGUES.map(([id]) => apiGet<StandingList>(`/leagues/${id}/standings`, ctrl.signal)),
  ).then((tables) => {
    if (ctrl.signal.aborted) return
    leaders.value = tables.flatMap((t, i) => {
      const first = t.status === 'fulfilled' ? t.value.items[0] : undefined
      return first ? [{ team: first.team, league: LEAGUES[i]![1] }] : []
    })
  })

  return leaders
}
