import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useFollowsStore } from '../follows'
import { useSessionStore } from '../session'

const session = {
  token: 't1',
  refreshToken: 'r1',
  user: { id: 'u1', email: 'ayan@mail.com', name: 'Аян' },
}

const json = (status: number, body: unknown) => new Response(JSON.stringify(body), { status })
const done = () => new Response(null, { status: 204 })

function server(...answers: Response[]) {
  const fetch = vi.fn<typeof globalThis.fetch>()
  for (const a of answers) fetch.mockResolvedValueOnce(a)
  vi.stubGlobal('fetch', fetch)
  return fetch
}

describe('follows', () => {
  beforeEach(() => {
    localStorage.clear()
    localStorage.setItem('fs-session', JSON.stringify(session))
    setActivePinia(createPinia())
  })
  afterEach(() => vi.unstubAllGlobals())

  it('asks for the list once, with the token', async () => {
    const fetch = server(json(200, { teams: ['382'], players: ['253989'] }))
    const store = useFollowsStore()
    await Promise.all([store.load(), store.load()])
    await store.load()

    expect(fetch).toHaveBeenCalledTimes(1)
    const headers = fetch.mock.calls[0]![1]!.headers as Record<string, string>
    expect(headers.Authorization).toBe('Bearer t1')
    expect(store.follows('team', '382')).toBe(true)
    // The same ID as a player is someone else
    expect(store.follows('player', '382')).toBe(false)
  })

  it('does not ask for a guest', async () => {
    localStorage.clear()
    const fetch = server()
    await useFollowsStore().load()
    expect(fetch).not.toHaveBeenCalled()
  })

  it('follows at once and stops following', async () => {
    const fetch = server(done(), done())
    const store = useFollowsStore()

    const saved = store.toggle('team', '382')
    expect(store.follows('team', '382')).toBe(true)
    await store.toggle('team', '382') // the first is still on its way: nothing
    await saved
    expect(fetch).toHaveBeenCalledTimes(1)
    expect(fetch.mock.calls[0]![0]).toMatch(/\/me\/follows\/teams\/382$/)
    expect(fetch.mock.calls[0]![1]!.method).toBe('PUT')

    await store.toggle('team', '382')
    expect(fetch.mock.calls[1]![1]!.method).toBe('DELETE')
    expect(store.follows('team', '382')).toBe(false)
  })

  it('goes back when the server says no', async () => {
    server(json(500, {}))
    const store = useFollowsStore()
    await expect(store.toggle('player', '253989')).rejects.toMatchObject({ status: 500 })
    expect(store.follows('player', '253989')).toBe(false)
  })

  it('forgets the list with the user', async () => {
    server(json(200, { teams: ['382'], players: [] }), done())
    const store = useFollowsStore()
    await store.load()
    useSessionStore().signOut()

    expect(store.teams).toEqual([])
    expect(store.request).toBe('idle')
  })
})
