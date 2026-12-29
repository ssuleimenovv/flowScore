import { ref, watch } from 'vue'
import type { Accent } from '@/features/league/accents'
import { clubAccent } from '@/features/team/clubColor'
import { apiGet } from '@/shared/api/http'
import type { MatchSummary, TeamPage } from '@/shared/api/types'

export interface Colors {
  home: Accent | null
  away: Accent | null
}

// The colours of the two clubs of a match. A match has only the clubs' names,
// so they come from the clubs' pages, once for each match. null for a club
// without a colour of its own, or whose page did not come: the card keeps the
// red and the blue of the sides.
export function useClubColors(match: () => MatchSummary) {
  const colors = ref<Colors>({ home: null, away: null })

  watch(
    () => match().id,
    async (_id, _old, onCleanup) => {
      const ctrl = new AbortController()
      onCleanup(() => ctrl.abort())
      colors.value = { home: null, away: null }
      const { source, home, away } = match()
      if (source !== 'espn') return // a demo team's id means nothing here
      const ask = async (id: string) => {
        try {
          const page = await apiGet<TeamPage>(`/teams/${encodeURIComponent(id)}`, ctrl.signal)
          return clubAccent(page.colors)
        } catch {
          return null
        }
      }
      const [h, a] = await Promise.all([ask(home.id), ask(away.id)])
      if (!ctrl.signal.aborted) colors.value = { home: h, away: a }
    },
    { immediate: true },
  )

  return colors
}
