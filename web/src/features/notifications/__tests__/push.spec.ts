import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useSessionStore } from '@/stores/session'
import PushSwitch from '../ui/PushSwitch.vue'
import { keyBytes } from '../usePush'

const ENDPOINT = 'https://fcm.googleapis.com/fcm/send/abc'

// A browser that can have pushes, and the server beside it
function browser({ answer = 'granted', subscribed = false, putFails = false } = {}) {
  const state = { subscribed, calls: [] as string[], bodies: [] as unknown[] }
  const sub = {
    endpoint: ENDPOINT,
    toJSON: () => ({ endpoint: ENDPOINT, keys: { p256dh: 'p', auth: 'a' } }),
    unsubscribe: async () => {
      state.subscribed = false
      return true
    },
  }
  const worker = {
    pushManager: {
      getSubscription: async () => (state.subscribed ? sub : null),
      subscribe: async () => {
        state.subscribed = true
        return sub
      },
    },
  }
  Object.defineProperty(navigator, 'serviceWorker', {
    configurable: true,
    value: {
      getRegistration: async () => worker,
      register: async () => worker,
      ready: Promise.resolve(worker),
    },
  })
  vi.stubGlobal('PushManager', class {})
  const notification = {
    permission: 'default',
    requestPermission: async () => (notification.permission = answer),
  }
  vi.stubGlobal('Notification', notification)
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    const path = String(url).split('/api/v1')[1]!
    state.calls.push(`${init.method ?? 'GET'} ${path}`)
    if (path === '/push/key') return new Response(JSON.stringify({ key: 'BA-_' }))
    if (init.method === 'PUT') {
      state.bodies.push(JSON.parse(String(init.body)))
      if (putFails) return new Response('{}', { status: 500 })
    }
    return new Response(null, { status: 204 })
  })
  return state
}

async function open() {
  const wrapper = mount(PushSwitch)
  await flushPromises()
  const box = () => wrapper.find<HTMLInputElement>('[role="switch"]')
  return { wrapper, box }
}

describe('push notifications', () => {
  beforeEach(() => {
    const user = { id: 'u1', email: 'ayan@mail.com', name: 'Аян' }
    localStorage.setItem('fs-session', JSON.stringify({ token: 't', refreshToken: 'r', user }))
    setActivePinia(createPinia())
  })
  afterEach(() => {
    localStorage.clear()
    vi.unstubAllGlobals()
    vi.useRealTimers()
    Reflect.deleteProperty(navigator, 'serviceWorker')
  })

  it('turns on with the settings of the page, and off again', async () => {
    const state = browser()
    const { box, wrapper } = await open()
    await box().setValue(true)
    await flushPromises()
    expect(state.calls).toEqual(['GET /push/key', 'PUT /me/push'])
    expect(state.bodies[0]).toEqual({
      endpoint: ENDPOINT,
      keys: { p256dh: 'p', auth: 'a' },
      settings: { jumps: true, goals: true, matches: true, threshold: 15 },
    })
    expect(wrapper.text()).toContain('Пуши включены')

    await box().setValue(false)
    await flushPromises()
    expect(state.subscribed).toBe(false)
    expect(state.calls[2]).toBe(`DELETE /me/push?endpoint=${encodeURIComponent(ENDPOINT)}`)
  })

  it('goes back when the server says no', async () => {
    const state = browser({ putFails: true })
    const { box } = await open()
    await box().setValue(true)
    await flushPromises()
    expect(box().element.checked).toBe(false)
    expect(state.subscribed).toBe(false)
  })

  it('tells how to undo a "no" given to the browser', async () => {
    const state = browser({ answer: 'denied' })
    const { box, wrapper } = await open()
    await box().setValue(true)
    await flushPromises()
    expect(box().exists()).toBe(false)
    expect(wrapper.text()).toContain('настройках браузера')
    expect(state.calls).toEqual([])
  })

  it('sends the settings once they have settled', async () => {
    const state = browser({ subscribed: true })
    await open()
    expect(state.bodies).toHaveLength(1) // the visit itself
    vi.useFakeTimers()
    const { useKept } = await import('../useKept')
    for (const threshold of [16, 17, 18]) {
      useKept().settings.threshold = threshold
      await vi.advanceTimersByTimeAsync(100)
    }
    await vi.advanceTimersByTimeAsync(1000)
    expect(state.bodies).toHaveLength(2)
    expect(state.bodies[1]).toMatchObject({ settings: { threshold: 18 } })
  })

  it('stops when the user signs out', async () => {
    const state = browser({ subscribed: true })
    await open()
    useSessionStore().signOut()
    await flushPromises()
    expect(state.subscribed).toBe(false)
  })

  it('tells an iPhone to put the site on the Home Screen first', async () => {
    vi.spyOn(navigator, 'userAgent', 'get').mockReturnValue('Mozilla/5.0 (iPhone; CPU iPhone OS)')
    const { box, wrapper } = await open()
    expect(box().exists()).toBe(false)
    expect(wrapper.text()).toContain('На экран „Домой“')
    vi.restoreAllMocks()
  })

  it('reads the key as the browsers want it', () => {
    expect([...keyBytes('BA-_')]).toEqual([4, 15, 191])
  })
})
