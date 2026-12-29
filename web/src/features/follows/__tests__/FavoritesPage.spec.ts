import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import FavoritesPage from '@/pages/FavoritesPage.vue'
import { useToast } from '@/shared/toast/useToast'

const session = {
  token: 't1',
  refreshToken: 'r1',
  user: { id: 'u1', email: 'ayan@mail.com', name: 'Аян' },
}
const { toasts, dismiss } = useToast()

function server(follows: { teams: string[]; players: string[] }) {
  const sent: string[] = []
  vi.stubGlobal('fetch', async (url: string, init?: RequestInit) => {
    const path = String(url).split('/api/v1')[1]!
    if (init?.method) {
      sent.push(`${init.method} ${path}`)
      return new Response(null, { status: 204 })
    }
    if (path === '/me/follows') return new Response(JSON.stringify(follows))
    if (path === '/leagues/eng.1/standings') {
      const team = { id: '359', code: 'ARS', name: 'Arsenal' }
      return new Response(JSON.stringify({ leagueId: 'eng.1', items: [{ rank: 1, team }] }))
    }
    if (path === '/teams/363') {
      const team = { id: '363', code: 'CHE', name: 'Chelsea' }
      return new Response(JSON.stringify({ team, colors: [], league: null, matches: [] }))
    }
    return new Response('{}', { status: 404 })
  })
  return sent
}

async function open() {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:all(.*)*', component: { template: '<div />' } }],
  })
  const pinia = createPinia()
  setActivePinia(pinia)
  const wrapper = mount(FavoritesPage, {
    global: { plugins: [router, pinia], stubs: { SessionExpiredDialog: true } },
  })
  await flushPromises()
  return wrapper
}

type Wrapper = Awaited<ReturnType<typeof open>>
const press = (w: Wrapper, text: string) =>
  w
    .findAll('button')
    .find((b) => b.text() === text)!
    .trigger('click')

describe('FavoritesPage', () => {
  beforeEach(() => localStorage.setItem('fs-session', JSON.stringify(session)))
  afterEach(() => {
    for (const t of toasts.value) dismiss(t.id)
    localStorage.clear()
    vi.unstubAllGlobals()
  })

  it('removes a club in the edit mode, and puts it back', async () => {
    const sent = server({ teams: ['363'], players: [] })
    const wrapper = await open()
    expect(wrapper.find('a[href="/teams/363"]').exists()).toBe(true)
    expect(wrapper.find('[aria-label="Убрать из избранного: Chelsea"]').exists()).toBe(false)

    await press(wrapper, 'Изменить')
    await wrapper.get('[aria-label="Убрать из избранного: Chelsea"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('Кого ты смотришь?')
    expect(toasts.value[0]?.title).toBe('Chelsea: убрано')

    toasts.value[0]!.action!.run()
    await flushPromises()
    expect(wrapper.find('a[href="/teams/363"]').exists()).toBe(true)
    expect(sent).toEqual(['DELETE /me/follows/teams/363', 'PUT /me/follows/teams/363'])
  })

  it('can remove a club whose page did not come', async () => {
    const sent = server({ teams: ['1'], players: [] })
    const wrapper = await open()
    await press(wrapper, 'Изменить')
    await wrapper.get('[aria-label^="Убрать из избранного"]').trigger('click')
    await flushPromises()
    expect(sent).toEqual(['DELETE /me/follows/teams/1'])
  })

  it('offers the leaders of the leagues to someone who follows no one', async () => {
    const sent = server({ teams: [], players: [] })
    const wrapper = await open()
    expect(wrapper.text()).toContain('Премьер-лига, 1-е место')
    await wrapper.get('[aria-label="Добавить в избранное: Arsenal"]').trigger('click')
    await flushPromises()
    expect(sent).toEqual(['PUT /me/follows/teams/359'])
  })
})
