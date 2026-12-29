import { onScopeDispose, shallowReactive, watch } from 'vue'
import { ApiError, apiGet } from '@/shared/api/http'
import type { PlayerPage, TeamPage } from '@/shared/api/types'
import type { FollowKind } from '@/stores/follows'

interface Pages {
  team: TeamPage
  player: PlayerPage
}

// A match under way is asked for this often, and so is a page the gateway is
// not ready to give: it reads the seasons for a couple of minutes after it
// starts and answers 503 meanwhile
const SOON = 30_000
const QUIET = 5 * 60_000

// The pages of what the user follows: the list itself has only IDs, and a
// card needs the form, the Flow and the next match. undefined while a page is
// on its way, null when it did not come. They stay fresh while the tab is
// visible.
export function usePages<K extends FollowKind>(kind: K, ids: () => string[]) {
  const pages = shallowReactive(new Map<string, Pages[K] | null>())
  const asking = new Set<string>()
  const timers = new Map<string, ReturnType<typeof setTimeout>>()
  const ctrl = new AbortController()

  async function ask(id: string) {
    if (asking.has(id)) return
    asking.add(id)
    clearTimeout(timers.get(id))
    let soon = false
    try {
      const page = await apiGet<Pages[K]>(`/${kind}s/${encodeURIComponent(id)}`, ctrl.signal)
      pages.set(id, page)
      soon = isLive(page)
    } catch (err) {
      if (ctrl.signal.aborted) return
      soon = err instanceof ApiError && err.status === 503
      // A page on screen stays; one still being read keeps its placeholder
      if (!soon && !pages.get(id)) pages.set(id, null)
    } finally {
      asking.delete(id)
    }
    // A hidden tab is not asked at all, and catches up once visible again
    if (document.visibilityState !== 'visible' || !ids().includes(id)) return
    timers.set(
      id,
      setTimeout(() => void ask(id), soon ? SOON : QUIET),
    )
  }

  watch(
    ids,
    (list) => {
      for (const [id, timer] of timers) {
        if (list.includes(id)) continue
        clearTimeout(timer)
        timers.delete(id)
      }
      for (const id of list) if (!timers.has(id)) void ask(id)
    },
    { immediate: true },
  )

  // Back to the tab, or back online: everything is asked again at once
  const again = () => {
    if (document.visibilityState === 'visible') ids().forEach((id) => void ask(id))
  }
  document.addEventListener('visibilitychange', again)
  window.addEventListener('online', again)
  onScopeDispose(() => {
    ctrl.abort()
    timers.forEach(clearTimeout)
    document.removeEventListener('visibilitychange', again)
    window.removeEventListener('online', again)
  })

  return pages
}

// Only a team's matches have a state; a player's are all played
function isLive(page: TeamPage | PlayerPage): boolean {
  return page.matches.some((m) => 'state' in m && m.state === 'in')
}
