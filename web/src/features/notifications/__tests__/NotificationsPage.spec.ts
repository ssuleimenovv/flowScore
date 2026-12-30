import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import NotificationsPage from '@/pages/NotificationsPage.vue'

const chelsea = { id: '363', code: 'CHE', name: 'Chelsea' }
const spurs = { id: '367', code: 'TOT', name: 'Tottenham Hotspur' }
const HOUR = 3_600_000

function server(teams: string[]) {
  vi.stubGlobal('fetch', async (url: string) => {
    const path = String(url).split('/api/v1')[1]!
    if (path === '/me/follows') return new Response(JSON.stringify({ teams, players: [] }))
    if (path === '/matches') return new Response(JSON.stringify({ items: [] }))
    if (path === '/teams/363') {
      const match = {
        id: 'm0',
        kickoffAt: new Date(Date.now() - 5 * HOUR).toISOString(),
        state: 'post',
        home: chelsea,
        away: spurs,
        score: { home: 3, away: 1 },
      }
      return new Response(
        JSON.stringify({ team: chelsea, colors: [], league: null, matches: [match] }),
      )
    }
    return new Response('{}', { status: 404 })
  })
}

async function open(signedIn = true) {
  if (signedIn) {
    const user = { id: 'u1', email: 'ayan@mail.com', name: 'Аян' }
    localStorage.setItem('fs-session', JSON.stringify({ token: 't', refreshToken: 'r', user }))
  }
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:all(.*)*', component: { template: '<div />' } }],
  })
  const pinia = createPinia()
  setActivePinia(pinia)
  const wrapper = mount(NotificationsPage, { global: { plugins: [router, pinia] } })
  await flushPromises()
  return wrapper
}

describe('NotificationsPage', () => {
  afterEach(() => {
    localStorage.clear()
    vi.unstubAllGlobals()
  })

  it('shows the result as new, and as read on the next visit', async () => {
    server(['363'])
    const first = await open()
    expect(first.text()).toContain('Chelsea 3:1 Tottenham Hotspur')
    expect(first.findAll('.unread')).toHaveLength(1)
    first.unmount()
    const second = await open()
    expect(second.text()).toContain('Матч окончен')
    expect(second.findAll('.unread')).toHaveLength(0)
  })

  it('keeps what is switched off', async () => {
    server(['363'])
    const wrapper = await open()
    await wrapper.findAll('[role="switch"]')[2]!.setValue(false)
    expect(wrapper.text()).not.toContain('Матч окончен')
    expect(wrapper.text()).toContain('Здесь пока тихо')
    expect(JSON.parse(localStorage.getItem('fs-notify')!).matches).toBe(false)
  })

  it('leads someone who follows no one to the favourites', async () => {
    server([])
    const wrapper = await open()
    expect(wrapper.find('a[href="/favorites"]').exists()).toBe(true)
  })

  it('asks a guest to sign in', async () => {
    server([])
    const wrapper = await open(false)
    expect(wrapper.find('a[href="/login?redirect=/notifications"]').exists()).toBe(true)
  })
})
