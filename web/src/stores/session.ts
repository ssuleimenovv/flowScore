import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { ApiError, apiPost } from '@/shared/api/http'
import type { Pending, Session, User } from '@/shared/api/types'

const KEY = 'fs-session'

// Who is signed in, kept between visits. The access token counts for 15
// minutes; the refresh token gets a new one for as long as the user keeps
// coming back at least once in 60 days.
export const useSessionStore = defineStore('session', () => {
  const saved = read()
  const token = ref<string | null>(saved?.token ?? null)
  const refreshToken = ref<string | null>(saved?.refreshToken ?? null)
  const user = ref<User | null>(saved?.user ?? null)
  const signedIn = computed(() => token.value !== null)

  function keep(s: Session) {
    token.value = s.token
    refreshToken.value = s.refreshToken
    user.value = s.user
    write(s)
  }

  function forget() {
    token.value = null
    refreshToken.value = null
    user.value = null
    write(null)
  }

  async function signIn(email: string, password: string) {
    keep(await apiPost<Session>('/auth/login', { email, password }))
  }

  // Signing up sends a code to the email; the session comes with verify().
  // The answer is the email the code went to
  async function signUp(name: string, email: string, password: string): Promise<string> {
    return (await apiPost<Pending>('/auth/register', { name, email, password })).email
  }

  async function verify(email: string, code: string) {
    keep(await apiPost<Session>('/auth/verify', { email, code }))
  }

  async function resend(email: string) {
    await apiPost<Pending>('/auth/resend', { email })
  }

  // A forgotten password: a code goes to the email, if it is signed up. The
  // answer is the email, the same for any
  async function forgot(email: string): Promise<string> {
    return (await apiPost<Pending>('/auth/forgot', { email })).email
  }

  // The code from that email sets the new password and signs in
  async function reset(email: string, code: string, password: string) {
    keep(await apiPost<Session>('/auth/reset', { email, code, password }))
  }

  // Signs out at once, without waiting for the server: offline the button
  // works too, and the token is gone from the device either way
  function signOut() {
    const refresh = refreshToken.value
    forget()
    if (refresh) apiPost('/auth/logout', { refreshToken: refresh }).catch(() => {})
  }

  // Several requests may meet a 401 at once: they all wait for one renewal
  let renewing: Promise<void> | null = null
  function renew(): Promise<void> {
    renewing ??= trade().finally(() => {
      renewing = null
    })
    return renewing
  }

  // The refresh token for a new access token. Only a 401 signs out; offline,
  // the user stays as they were. An answer that comes after the user signed
  // out is dropped, or it would sign them back in
  async function trade() {
    const refresh = refreshToken.value
    if (!refresh) throw new ApiError(401, null)
    try {
      const s = await apiPost<Session>('/auth/refresh', { refreshToken: refresh })
      if (refreshToken.value === refresh) keep(s)
    } catch (err) {
      if (is401(err) && refreshToken.value === refresh) forget()
      throw err
    }
  }

  // Runs a request that needs the user signed in. When the access token has
  // expired it gets a new one and tries once more, and no one notices
  async function withToken<T>(send: (token: string) => Promise<T>): Promise<T> {
    if (!token.value) throw new ApiError(401, null)
    try {
      return await send(token.value)
    } catch (err) {
      if (!is401(err)) throw err
    }
    await renew()
    if (!token.value) throw new ApiError(401, null)
    return send(token.value)
  }

  // On a new visit the kept token has most likely expired
  async function check() {
    if (refreshToken.value) await renew().catch(() => {})
  }

  return {
    token,
    user,
    signedIn,
    signIn,
    signUp,
    verify,
    resend,
    forgot,
    reset,
    signOut,
    withToken,
    check,
  }
})

function is401(err: unknown): boolean {
  return err instanceof ApiError && err.status === 401
}

// localStorage can throw (private mode, blocked storage): then the session
// lasts this visit only. One kept before refresh tokens came has none and
// cannot be renewed: that user signs in once more
function read(): Session | null {
  try {
    const raw = localStorage.getItem(KEY)
    const s = raw ? (JSON.parse(raw) as Partial<Session>) : null
    return s?.token && s.refreshToken && s.user ? (s as Session) : null
  } catch {
    return null
  }
}

function write(s: Session | null) {
  try {
    if (s) localStorage.setItem(KEY, JSON.stringify(s))
    else localStorage.removeItem(KEY)
  } catch {
    // kept in memory only
  }
}
