import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { effectScope, ref } from 'vue'
import type { Video } from '@/shared/api/types'
import TeamVideosCard from '../ui/TeamVideosCard.vue'
import { useVideos } from '../useTeam'
import { videoLength, videoMeta } from '../videos'

const now = new Date('2026-12-29T12:00:00Z')

const video = (id: string): Video => ({
  id,
  title: `Video ${id}`,
  channel: 'Man City',
  publishedAt: '2026-12-27T10:00:00Z',
  seconds: 642,
  image: `https://i.ytimg.com/vi/${id}/maxresdefault.jpg`,
})

describe('videoLength', () => {
  it.each([
    [185, '3:05'],
    [642, '10:42'],
    [3810, '1:03:30'],
  ])('writes %i seconds as %s', (seconds, text) => {
    expect(videoLength(seconds)).toBe(text)
  })
})

it('says whose video it is and how old', () => {
  expect(videoMeta(video('a'), now)).toBe('Man City · YouTube · 2 дня назад')
})

describe('TeamVideosCard', () => {
  // jsdom does not scroll
  Element.prototype.scrollIntoView = vi.fn<Element['scrollIntoView']>()

  const card = (videos: Video[], loading = false) =>
    mount(TeamVideosCard, { props: { videos, loading, now } })

  it('loads the player only after a press, one at a time', async () => {
    const wrapper = card([video('a'), video('b')])
    expect(wrapper.find('iframe').exists()).toBe(false)
    expect(wrapper.get('.main').text()).toContain('Video a')

    await wrapper.findAll('button')[1]!.trigger('click')
    expect(wrapper.get('iframe').attributes('src')).toContain('youtube-nocookie.com/embed/b?')
    expect(wrapper.get('.main').text()).toContain('Video b')

    await wrapper.get('button').trigger('click')
    expect(wrapper.findAll('iframe')).toHaveLength(1)
    expect(wrapper.get('iframe').attributes('src')).toContain('/embed/a?')
  })

  it('is not there for a club without videos', () => {
    expect(card([]).find('section').exists()).toBe(false)
    expect(card([], true).find('.skeleton').exists()).toBe(true)
  })
})

describe('useVideos', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('has no videos when they do not come, and asks again for another team', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn<typeof fetch>(async (url) =>
        String(url).includes('/382/')
          ? new Response('{}', { status: 502 })
          : new Response(JSON.stringify({ teamId: '359', items: [video('a')] })),
      ),
    )
    const id = ref('382')
    const scope = effectScope()
    const { videos, loading } = scope.run(() => useVideos(id))!
    expect(loading.value).toBe(true)
    await flushPromises()
    expect(loading.value).toBe(false)
    expect(videos.value).toEqual([])

    id.value = '359'
    await flushPromises()
    expect(videos.value.map((v) => v.id)).toEqual(['a'])
    scope.stop()
  })
})
