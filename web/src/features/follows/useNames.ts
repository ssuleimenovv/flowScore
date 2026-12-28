import { onScopeDispose, reactive, watch } from 'vue'
import { ApiError, apiGet } from '@/shared/api/http'
import type { PlayerPage, TeamPage } from '@/shared/api/types'
import type { FollowKind } from '@/stores/follows'

// The gateway reads the seasons for a couple of minutes after it starts and
// answers 503 for a team meanwhile: it is asked again this often
const PREPARING_EVERY = 30_000

// The names of what the user follows: the list itself has only IDs. A name is
// asked for once; undefined while it is on its way, null when it did not come
export function useNames(kind: FollowKind, ids: () => string[]) {
  const names = reactive(new Map<string, string | null>())
  const asked = new Set<string>()
  const timers = new Set<ReturnType<typeof setTimeout>>()
  const ctrl = new AbortController()

  async function ask(id: string) {
    try {
      names.set(id, await nameOf(kind, id, ctrl.signal))
    } catch (err) {
      if (ctrl.signal.aborted) return
      if (err instanceof ApiError && err.status === 503) {
        const timer = setTimeout(() => {
          timers.delete(timer)
          void ask(id)
        }, PREPARING_EVERY)
        timers.add(timer)
        return
      }
      names.set(id, null)
    }
  }

  watch(
    ids,
    (list) => {
      for (const id of list) {
        if (asked.has(id)) continue
        asked.add(id)
        void ask(id)
      }
    },
    { immediate: true },
  )
  onScopeDispose(() => {
    ctrl.abort()
    timers.forEach(clearTimeout)
  })

  return names
}

async function nameOf(kind: FollowKind, id: string, signal: AbortSignal): Promise<string> {
  const path = `/${kind}s/${encodeURIComponent(id)}`
  if (kind === 'team') return (await apiGet<TeamPage>(path, signal)).team.name
  return (await apiGet<PlayerPage>(path, signal)).player.name
}
