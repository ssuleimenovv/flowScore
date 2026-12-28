import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useSessionStore } from '../session'
import { ApiError } from '@/shared/api/http'

const session = {
  token: 't1',
  refreshToken: 'r1',
  user: { id: 'u1', email: 'ayan@mail.com', name: 'Аян' },
}
const expired = { type: 'about:blank', title: 'Session expired', status: 401 }
function respond(status: number, body: unknown) {
  const fetch = vi.fn<typeof globalThis.fetch>(
    async () =>
      new Response(JSON.stringify(body), {
        status,
        headers: {
          'Content-Type': status < 400 ? 'application/json' : 'application/problem+json',
        },
      }),
  )
  vi.stubGlobal('fetch', fetch)
  return fetch
}

describe('session', () => {
  beforeEach(() => {
    localStorage.clear()
    setActivePinia(createPinia())
  })
  afterEach(() => vi.unstubAllGlobals())

  it('signs in and keeps the session for the next visit', async () => {
    respond(200, session)
    const store = useSessionStore()
    await store.signIn('ayan@mail.com', 'flowscore1')

    expect(store.signedIn).toBe(true)
    expect(store.user?.name).toBe('Аян')
    // A new visit: a fresh store reads it back
    setActivePinia(createPinia())
    expect(useSessionStore().token).toBe('t1')
  })

  it('stays signed out on a wrong password', async () => {
    respond(401, { type: 'about:blank', title: 'Wrong email or password', status: 401 })
    const store = useSessionStore()

    await expect(store.signIn('ayan@mail.com', 'nope')).rejects.toMatchObject({ status: 401 })
    expect(store.signedIn).toBe(false)
  })

  it('renews the kept token on a new visit', async () => {
    localStorage.setItem('fs-session', JSON.stringify(session))
    const fetch = respond(200, { ...session, token: 't2' })
    const store = useSessionStore()
    await store.check()

    expect(fetch.mock.calls[0]![0]).toMatch(/\/auth\/refresh$/)
    expect(fetch.mock.calls[0]![1]!.body).toBe('{"refreshToken":"r1"}')
    expect(store.token).toBe('t2')
  })

  it('signs out when the refresh token is turned away', async () => {
    localStorage.setItem('fs-session', JSON.stringify(session))
    respond(401, expired)
    const store = useSessionStore()
    await store.check()

    expect(store.signedIn).toBe(false)
    expect(localStorage.getItem('fs-session')).toBeNull()
  })

  it('asks to sign in again when the kept session has no refresh token', () => {
    localStorage.setItem('fs-session', JSON.stringify({ token: 't1', user: session.user }))
    expect(useSessionStore().signedIn).toBe(false)
  })

  it('renews once for several requests and sends each again', async () => {
    localStorage.setItem('fs-session', JSON.stringify(session))
    const fetch = respond(200, { ...session, token: 't2' })
    const store = useSessionStore()
    const send = vi.fn<(token: string) => Promise<string>>(async (token) => {
      if (token === 't1') throw new ApiError(401, null)
      return token
    })

    await expect(Promise.all([store.withToken(send), store.withToken(send)])).resolves.toEqual([
      't2',
      't2',
    ])
    expect(fetch).toHaveBeenCalledTimes(1)
    expect(send).toHaveBeenCalledTimes(4)
  })

  it('leaves other errors to the caller', async () => {
    localStorage.setItem('fs-session', JSON.stringify(session))
    const fetch = respond(200, session)
    const store = useSessionStore()
    const send = async () => {
      throw new ApiError(404, null)
    }

    await expect(store.withToken(send)).rejects.toMatchObject({ status: 404 })
    expect(fetch).not.toHaveBeenCalled()
  })

  it('signs out here at once and tells the server', async () => {
    localStorage.setItem('fs-session', JSON.stringify(session))
    const fetch = vi.fn<typeof globalThis.fetch>(async () => new Response(null, { status: 204 }))
    vi.stubGlobal('fetch', fetch)
    const store = useSessionStore()
    store.signOut()

    expect(store.signedIn).toBe(false)
    expect(localStorage.getItem('fs-session')).toBeNull()
    expect(fetch.mock.calls[0]![0]).toMatch(/\/auth\/logout$/)
    expect(fetch.mock.calls[0]![1]!.body).toBe('{"refreshToken":"r1"}')
  })

  it('stays signed out when a renewal answers late', async () => {
    localStorage.setItem('fs-session', JSON.stringify(session))
    respond(200, { ...session, token: 't2' })
    const store = useSessionStore()
    const checking = store.check()
    store.signOut()
    await checking

    expect(store.signedIn).toBe(false)
  })

  it('stays signed in when the server cannot be reached', async () => {
    localStorage.setItem('fs-session', JSON.stringify(session))
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => {
        throw new TypeError('Failed to fetch')
      }),
    )
    const store = useSessionStore()
    await store.check()

    expect(store.signedIn).toBe(true)
  })
  it('signs up without a session and signs in with the code', async () => {
    respond(202, { email: 'ayan@mail.com' })
    const store = useSessionStore()
    await expect(store.signUp('Аян', 'ayan@mail.com', 'flowscore1')).resolves.toBe('ayan@mail.com')
    expect(store.signedIn).toBe(false)

    respond(200, session)
    await store.verify('ayan@mail.com', '482193')
    expect(store.user?.name).toBe('Аян')
  })
})
