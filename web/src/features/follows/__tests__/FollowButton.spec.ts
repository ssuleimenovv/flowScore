import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import FollowButton from '../ui/FollowButton.vue'

const session = {
  token: 't1',
  refreshToken: 'r1',
  user: { id: 'u1', email: 'ayan@mail.com', name: 'Аян' },
}

async function button() {
  const page = { template: '<div />' }
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/teams/:teamId', component: page },
      { path: '/login', component: page },
    ],
  })
  await router.push('/teams/382?tab=squad')
  const pinia = createPinia()
  setActivePinia(pinia)
  const wrapper = mount(FollowButton, {
    props: { kind: 'team', id: '382' },
    global: { plugins: [router, pinia], stubs: { SessionExpiredDialog: true } },
  })
  await flushPromises()
  return { wrapper, router }
}

describe('FollowButton', () => {
  beforeEach(() => localStorage.clear())
  afterEach(() => vi.unstubAllGlobals())

  it('takes a guest to Вход and back to this page', async () => {
    const { wrapper, router } = await button()
    expect(wrapper.text()).toBe('Подписаться')
    await wrapper.get('button').trigger('click')
    await flushPromises()

    expect(router.currentRoute.value.path).toBe('/login')
    expect(router.currentRoute.value.query.redirect).toBe('/teams/382?tab=squad')
  })

  it('shows what is followed and stops following', async () => {
    localStorage.setItem('fs-session', JSON.stringify(session))
    const fetch = vi
      .fn<typeof globalThis.fetch>()
      .mockResolvedValueOnce(new Response('{"teams":["382"],"players":[]}'))
      .mockResolvedValueOnce(new Response(null, { status: 204 }))
    vi.stubGlobal('fetch', fetch)
    const { wrapper } = await button()
    expect(wrapper.text()).toBe('Вы подписаны')

    await wrapper.get('button').trigger('click')
    expect(wrapper.text()).toBe('Подписаться')
    expect(fetch.mock.calls[1]![1]!.method).toBe('DELETE')
  })
})
