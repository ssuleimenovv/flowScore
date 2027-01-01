import { defineStore } from 'pinia'
import { shallowRef, watch } from 'vue'
import { apiGet } from '@/shared/api/http'
import type { FollowedMatch, FollowedMatchList } from '@/shared/api/types'
import { useFollowsStore } from '@/stores/follows'
import { useSessionStore } from '@/stores/session'

// A match is over once: the past need not be asked for more often
const FRESH = 10 * 60_000

// The finished matches of the followed clubs, two weeks back. The bell and
// the page share them, so moving between pages asks for nothing again.
export const useHistory = defineStore('history', () => {
  const session = useSessionStore()
  const follows = useFollowsStore()
  const matches = shallowRef<FollowedMatch[]>([])
  let askedFor = '' // whose matches, and of which clubs
  let askedAt = 0

  async function load() {
    const key = session.user ? [session.user.id, ...follows.teams].join() : ''
    if (key === askedFor && Date.now() - askedAt < FRESH) return
    askedFor = key
    askedAt = Date.now()
    if (!session.user || follows.teams.length === 0) {
      matches.value = []
      return
    }
    try {
      const got = await session.withToken((t) =>
        apiGet<FollowedMatchList>('/me/matches', undefined, t),
      )
      if (askedFor === key) matches.value = got.items
    } catch {
      // The feed does without the past for now; the next page to need it asks
      if (askedFor === key) askedAt = 0
    }
  }

  watch([() => session.user?.id, () => follows.teams], () => void load())

  return { matches, load }
})
