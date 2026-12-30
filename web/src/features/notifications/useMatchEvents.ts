import { onScopeDispose, shallowReactive, watch } from 'vue'
import { matchApi } from '@/features/match/api'
import type { MatchEvent, MatchSummary } from '@/shared/api/types'

// A red card changes no score, so a match under way is asked for its events
// this often as well as after a goal
const EVERY = 30_000

// The events of the given matches; the list of matches itself has none
export function useMatchEvents(matches: () => MatchSummary[]) {
  const events = shallowReactive(new Map<string, MatchEvent[]>())
  const ctrl = new AbortController()

  async function ask(id: string) {
    try {
      events.set(id, (await matchApi.events(id, ctrl.signal)).items)
    } catch {
      // The ones on screen stay, and the next round asks again
    }
  }

  const asked = new Map<string, string>()
  watch(
    matches,
    (list) => {
      for (const m of list) {
        const state = `${m.status} ${m.score.home}:${m.score.away}`
        if (asked.get(m.id) === state) continue
        asked.set(m.id, state)
        void ask(m.id)
      }
    },
    { immediate: true },
  )

  const timer = setInterval(() => {
    if (document.visibilityState !== 'visible') return
    for (const m of matches()) if (m.status !== 'finished' || !events.has(m.id)) void ask(m.id)
  }, EVERY)

  onScopeDispose(() => {
    ctrl.abort()
    clearInterval(timer)
  })

  return events
}
