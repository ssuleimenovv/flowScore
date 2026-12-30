import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import SearchPage from '@/pages/SearchPage.vue'
import type { SearchResults } from '@/shared/api/types'

const chelsea = { team: { id: '363', code: 'CHE', name: 'Chelsea' }, colors: [], league: null }
const nothing: SearchResults = { teams: [], leagues: [], players: [], squad: [], matches: [] }
const palmer = {
  id: '296395',
  name: 'Cole Palmer',
  number: '10',
  position: 'midfielder' as const,
  club: chelsea,
  photo: null,
}
const match = (id: string) => ({
  id,
  leagueId: 'eng.1',
  league: 'Премьер-лига',
  kickoffAt: '2026-12-30T20:15:00Z',
  state: 'pre' as const,
  home: chelsea.team,
  away: { id: '361', code: 'NEW', name: 'Newcastle United' },
  score: null,
})

// answers: what the server finds for a query, or the status it refuses with
function server(answers: Record<string, SearchResults | number>) {
  const asked: string[] = []
  vi.stubGlobal('fetch', async (url: string) => {
    const path = decodeURIComponent(String(url).split('/api/v1')[1]!)
    if (path === '/matches') return new Response(JSON.stringify({ items: [{ id: 'm1' }] }))
    if (path === '/teams/363') {
      return new Response(JSON.stringify({ ...chelsea, matches: [] }))
    }
    if (path.startsWith('/search?q=')) {
      const q = path.slice('/search?q='.length)
      asked.push(q)
      const a = answers[q] ?? nothing
      if (typeof a === 'number') return new Response('{}', { status: a })
      return new Response(JSON.stringify(a))
    }
    return new Response('{}', { status: 404 })
  })
  return asked
}

async function open(path = '/search') {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:all(.*)*', component: { template: '<div />' } }],
  })
  await router.push(path)
  const pinia = createPinia()
  setActivePinia(pinia)
  const wrapper = mount(SearchPage, {
    global: { plugins: [router, pinia], stubs: { SessionExpiredDialog: true } },
  })
  await flushPromises()
  return { wrapper, router }
}

async function wait(ms: number) {
  await vi.advanceTimersByTimeAsync(ms)
  await flushPromises()
}

describe('SearchPage', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    localStorage.clear()
  })
  afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
    localStorage.clear()
  })

  it('asks once the typing pauses, from the second letter, and keeps the address', async () => {
    const asked = server({ chel: { ...nothing, teams: [chelsea], squad: [palmer] } })
    const { wrapper, router } = await open()
    const input = wrapper.get('input')
    for (const q of ['c', 'ch', 'che', 'chel']) {
      await input.setValue(q)
      await wait(50)
    }
    expect(asked).toEqual([])
    await wait(300)
    expect(asked).toEqual(['chel'])
    expect(router.currentRoute.value.query.q).toBe('chel')
    expect(wrapper.find('a[href="/teams/363"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/players/296395"]').exists()).toBe(true)
  })

  it('opens only the matches that have a page', async () => {
    server({ newc: { ...nothing, matches: [match('m1'), match('m2')] } })
    const { wrapper } = await open('/search?q=newc')
    expect(wrapper.find('a[href="/matches/m1"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/matches/m2"]').exists()).toBe(false)
    expect(wrapper.text().match(/Newcastle United/g)).toHaveLength(2)
  })

  it('says so when nothing is found', async () => {
    server({})
    const { wrapper } = await open('/search?q=Кайрат')
    expect(wrapper.text()).toContain('«Кайрат» не нашли')
  })

  it('asks again by itself while the server reads the seasons', async () => {
    const answers: Record<string, SearchResults | number> = { palmer: 503 }
    const asked = server(answers)
    const { wrapper } = await open('/search?q=palmer')
    expect(wrapper.text()).toContain('Сервер только проснулся')
    answers.palmer = { ...nothing, players: [palmer] }
    await wait(30_000)
    expect(asked).toEqual(['palmer', 'palmer'])
    expect(wrapper.text()).toContain('Полузащитник')
  })

  it('offers to try again after an error', async () => {
    const answers: Record<string, SearchResults | number> = { inter: 500 }
    server(answers)
    const { wrapper } = await open('/search?q=inter')
    expect(wrapper.text()).toContain('Поиск не сработал')
    answers.inter = { ...nothing, teams: [chelsea] }
    await wrapper
      .findAll('button')
      .find((b) => b.text() === 'Повторить')!
      .trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('Команда')
  })

  it('remembers what was opened, and searches for it again', async () => {
    server({ palm: { ...nothing, players: [palmer] } })
    const { wrapper } = await open('/search?q=palm')
    await wrapper.get('a[href="/players/296395"]').trigger('click')
    const again = await open('/search')
    const recent = again.wrapper.findAll('button').find((b) => b.text() === 'Cole Palmer')!
    await recent.trigger('click')
    expect(again.wrapper.get('input').element.value).toBe('Cole Palmer')
    await again.wrapper.get('input').setValue('')
    await again.wrapper.get('[aria-label="Убрать из недавних: Cole Palmer"]').trigger('click')
    expect(again.wrapper.text()).not.toContain('Недавние')
  })

  it('sends a guest who presses a star to sign in, and back', async () => {
    server({ palm: { ...nothing, players: [palmer] } })
    const { wrapper, router } = await open('/search?q=palm')
    await wrapper.get('[aria-label="В избранном: Cole Palmer"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/login')
    expect(router.currentRoute.value.query.redirect).toBe('/search?q=palm')
  })
})
