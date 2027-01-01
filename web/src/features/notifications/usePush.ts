import { defineStore } from 'pinia'
import { computed, ref, watch } from 'vue'
import { apiGet, apiSend } from '@/shared/api/http'
import type { PushKey, PushSubscriptionInput } from '@/shared/api/types'
import { useSessionStore } from '@/stores/session'
import { useKept } from './useKept'

// What this browser can do about push notifications:
// install: an iPhone gives them only to a site on its Home Screen
// blocked: the user has said no, and only the browser's settings undo that
export type PushAbility = 'ready' | 'blocked' | 'install' | 'none'

// A slider on the move changes the settings many times a second
const SETTLED = 600

function ability(): PushAbility {
  if ('serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window) {
    return Notification.permission === 'denied' ? 'blocked' : 'ready'
  }
  // An iPad says it is a Mac, but a Mac has no touch screen
  const ios =
    /iPhone|iPad|iPod/.test(navigator.userAgent) ||
    (navigator.userAgent.includes('Macintosh') && navigator.maxTouchPoints > 1)
  const installed = window.matchMedia?.('(display-mode: standalone)').matches
  return ios && !installed ? 'install' : 'none'
}

async function current(): Promise<PushSubscription | null> {
  const worker = await navigator.serviceWorker.getRegistration()
  return (await worker?.pushManager.getSubscription()) ?? null
}

// The key comes as base64url, and not every browser takes it as a string
export function keyBytes(key: string): Uint8Array<ArrayBuffer> {
  const raw = atob(key.replace(/-/g, '+').replace(/_/g, '/'))
  return Uint8Array.from(raw, (c) => c.charCodeAt(0))
}

// Push notifications in this browser. The browser itself keeps whether they
// are on; the server is told where to send them and which ones.
export const usePush = defineStore('push', () => {
  const session = useSessionStore()
  const kept = useKept()
  const can = ref(ability())
  const on = ref(false)
  const busy = ref(false)
  const shown = computed(() => on.value && can.value === 'ready')

  async function tell(sub: PushSubscription) {
    const { endpoint, keys } = sub.toJSON()
    const { jumps, goals, matches, threshold } = kept.settings
    const body: PushSubscriptionInput = {
      endpoint: endpoint!,
      keys: { p256dh: keys!.p256dh!, auth: keys!.auth! },
      settings: { jumps, goals, matches, threshold },
    }
    await session.withToken((t) => apiSend('PUT', '/me/push', t, body))
  }

  // Throws when it did not work out; a "no" from the user is no error
  async function turnOn() {
    if (busy.value || can.value !== 'ready') return
    busy.value = true
    on.value = true // the switch answers at once, and goes back if it fails
    let sub: PushSubscription | null = null
    try {
      // First of all, as Safari asks only right after a tap
      const answer = await Notification.requestPermission()
      can.value = ability()
      if (answer !== 'granted') {
        on.value = false
        return
      }
      const { key } = await apiGet<PushKey>('/push/key')
      await navigator.serviceWorker.register('/sw.js')
      const worker = await navigator.serviceWorker.ready
      // One left over may have been made with another key
      await (await worker.pushManager.getSubscription())?.unsubscribe()
      sub = await worker.pushManager.subscribe({
        userVisibleOnly: true,
        applicationServerKey: keyBytes(key),
      })
      await tell(sub)
    } catch (err) {
      on.value = false
      await sub?.unsubscribe().catch(() => {})
      throw err
    } finally {
      busy.value = false
    }
  }

  async function turnOff() {
    if (busy.value) return
    busy.value = true
    on.value = false
    try {
      const sub = await current()
      if (!sub) return
      await sub.unsubscribe()
      // Should this fail, the server forgets the browser at the next push,
      // when the push service says it is gone
      const path = `/me/push?endpoint=${encodeURIComponent(sub.endpoint)}`
      await session.withToken((t) => apiSend('DELETE', path, t)).catch(() => {})
    } catch (err) {
      on.value = true
      throw err
    } finally {
      busy.value = false
    }
  }

  // On a visit the server hears of the browser again: its address changes now
  // and then. Once the user is signed out, this browser is no longer theirs
  async function sync() {
    if (can.value !== 'ready') return
    const owner = session.user?.id
    try {
      const sub = await current()
      if (session.user?.id !== owner || busy.value) return
      on.value = sub !== null && owner !== undefined
      if (!sub) return
      if (owner === undefined) await sub.unsubscribe()
      else await tell(sub)
    } catch {
      // The next visit tries again
    }
  }
  watch(() => session.user?.id, sync, { immediate: true })

  let timer: ReturnType<typeof setTimeout> | undefined
  watch(
    () => kept.settings,
    () => {
      clearTimeout(timer)
      if (on.value) timer = setTimeout(() => void sync(), SETTLED)
    },
    { deep: true },
  )

  return { can, on: shown, busy, turnOn, turnOff }
})
