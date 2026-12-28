import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import FollowList from '../ui/FollowList.vue'

function server(answer: (path: string) => Response) {
  const fetch = vi.fn<typeof globalThis.fetch>(async (url) => answer(String(url)))
  vi.stubGlobal('fetch', fetch)
  return fetch
}

const list = (ids: string[]) =>
  mount(FollowList, {
    props: { kind: 'team', title: 'Команды', ids },
    global: { stubs: { RouterLink: RouterLinkStub } },
  })

describe('FollowList', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
    vi.useRealTimers()
  })

  it('names each team once and leads to its page', async () => {
    const fetch = server((path) =>
      path.endsWith('/382')
        ? new Response('{"team":{"name":"Manchester City"}}')
        : new Response('{"team":{"name":"Arsenal"}}'),
    )
    const wrapper = list(['382'])
    await flushPromises()
    expect(wrapper.text()).toContain('Manchester City')
    expect(wrapper.getComponent(RouterLinkStub).props('to')).toBe('/teams/382')

    await wrapper.setProps({ ids: ['359', '382'] })
    await flushPromises()
    expect(wrapper.text()).toContain('Arsenal')
    expect(fetch).toHaveBeenCalledTimes(2)
  })

  it('can remove a team whose name did not come', async () => {
    server(() => new Response('{}', { status: 404 }))
    const wrapper = list(['1'])
    await flushPromises()
    expect(wrapper.text()).toContain('Команда без названия')

    await wrapper.get('button').trigger('click')
    expect(wrapper.emitted('remove')).toEqual([['1']])
  })

  it('asks again while the season is being read', async () => {
    vi.useFakeTimers()
    let ready = false
    server(() =>
      ready
        ? new Response('{"team":{"name":"Manchester City"}}')
        : new Response('{}', { status: 503 }),
    )
    const wrapper = list(['382'])
    await vi.advanceTimersByTimeAsync(1000)
    expect(wrapper.find('.skeleton').exists()).toBe(true)

    ready = true
    await vi.advanceTimersByTimeAsync(30_000)
    expect(wrapper.text()).toContain('Manchester City')
  })
})
