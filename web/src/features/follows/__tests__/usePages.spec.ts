import { effectScope, nextTick, ref } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { usePages } from '../usePages'

let scope = effectScope()

function server(answer: (path: string) => Response) {
  const fetch = vi.fn<typeof globalThis.fetch>(async (url) => answer(String(url)))
  vi.stubGlobal('fetch', fetch)
  return fetch
}

const page = (state = 'pre') => new Response(JSON.stringify({ team: {}, matches: [{ state }] }))

function follow(...first: string[]) {
  const ids = ref(first)
  const pages = scope.run(() => usePages('team', () => ids.value))!
  return { ids, pages }
}

describe('usePages', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    scope = effectScope()
  })
  afterEach(() => {
    scope.stop()
    vi.unstubAllGlobals()
    vi.useRealTimers()
  })

  it('asks for each page once, and for a new one when it is followed', async () => {
    const fetch = server(() => page())
    const { ids, pages } = follow('382')
    await vi.advanceTimersByTimeAsync(0)
    expect(pages.get('382')).toBeTruthy()

    ids.value = ['359', '382']
    await vi.advanceTimersByTimeAsync(0)
    expect(pages.get('359')).toBeTruthy()
    expect(fetch).toHaveBeenCalledTimes(2)
  })

  it('has null for a page that did not come', async () => {
    server(() => new Response('{}', { status: 404 }))
    const { pages } = follow('1')
    await vi.advanceTimersByTimeAsync(0)
    expect(pages.get('1')).toBeNull()
  })

  it('asks again while the season is being read', async () => {
    let ready = false
    server(() => (ready ? page() : new Response('{}', { status: 503 })))
    const { pages } = follow('382')
    await vi.advanceTimersByTimeAsync(1000)
    expect(pages.has('382')).toBe(false)

    ready = true
    await vi.advanceTimersByTimeAsync(30_000)
    expect(pages.get('382')).toBeTruthy()
  })

  it('asks more often while a match is under way', async () => {
    const fetch = server((path) => page(path.endsWith('/live') ? 'in' : 'pre'))
    follow('live', 'quiet')
    await vi.advanceTimersByTimeAsync(31_000)
    const asked = fetch.mock.calls.map(([url]) => String(url).split('/').pop())
    expect(asked).toEqual(['live', 'quiet', 'live'])
  })

  it('stops asking for what is no longer followed', async () => {
    const fetch = server(() => page('in'))
    const { ids } = follow('382')
    await vi.advanceTimersByTimeAsync(0)
    ids.value = []
    await nextTick()
    await vi.advanceTimersByTimeAsync(60_000)
    expect(fetch).toHaveBeenCalledTimes(1)
  })
})
