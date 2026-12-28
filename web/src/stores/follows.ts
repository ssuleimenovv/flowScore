import { defineStore } from 'pinia'
import { ref, shallowRef, watch } from 'vue'
import { apiGet, apiSend } from '@/shared/api/http'
import type { Follows } from '@/shared/api/types'
import type { RequestStatus } from '@/shared/state/screenState'
import { useSessionStore } from './session'

export type FollowKind = 'team' | 'player'

// The teams and players the signed-in user follows, asked for once: every
// "Подписаться" button and "Избранное" read it from here.
export const useFollowsStore = defineStore('follows', () => {
  const session = useSessionStore()
  const teams = ref<string[]>([])
  const players = ref<string[]>([])
  const request = ref<RequestStatus>('idle')
  const error = shallowRef<unknown>(null)
  const saving = new Set<string>()

  // Someone else's follows are not this user's: signed out or in as another,
  // the list starts over
  watch(
    () => session.user?.id,
    () => {
      teams.value = []
      players.value = []
      request.value = 'idle'
    },
    { flush: 'sync' },
  )

  const listOf = (kind: FollowKind) => (kind === 'team' ? teams : players)
  const follows = (kind: FollowKind, id: string) => listOf(kind).value.includes(id)

  function put(kind: FollowKind, id: string, on: boolean) {
    const list = listOf(kind)
    const rest = list.value.filter((x) => x !== id)
    list.value = on ? [id, ...rest] : rest
  }

  // Asks for the list, unless it is here or on its way. After an error the
  // next one to need it asks again
  async function load() {
    const owner = session.user?.id
    if (!owner || request.value === 'pending' || request.value === 'success') return
    request.value = 'pending'
    try {
      const got = await session.withToken((t) => apiGet<Follows>('/me/follows', undefined, t))
      if (session.user?.id !== owner) return
      teams.value = got.teams
      players.value = got.players
      request.value = 'success'
    } catch (err) {
      if (session.user?.id !== owner) return
      error.value = err
      request.value = 'error'
    }
  }

  // Follows or stops following. The button answers at once, and goes back if
  // the server says no; the caller tells the user. A second press while the
  // first is on its way does nothing
  async function toggle(kind: FollowKind, id: string) {
    const key = `${kind}:${id}`
    if (saving.has(key)) return
    const owner = session.user?.id
    const on = !follows(kind, id)
    saving.add(key)
    put(kind, id, on)
    try {
      const path = `/me/follows/${kind}s/${encodeURIComponent(id)}`
      await session.withToken((t) => apiSend(on ? 'PUT' : 'DELETE', path, t))
    } catch (err) {
      if (session.user?.id === owner) put(kind, id, !on)
      throw err
    } finally {
      saving.delete(key)
    }
  }

  return { teams, players, request, error, follows, load, toggle }
})
