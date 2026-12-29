import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import PlayerImage from '../PlayerImage.vue'

const photo = {
  url: 'https://upload.wikimedia.org/500px-a.jpg',
  thumb: 'https://upload.wikimedia.org/250px-a.jpg',
  author: 'Somebody',
  license: 'CC BY-SA 4.0',
  page: 'https://commons.wikimedia.org/wiki/File:A.jpg',
}
const slots = { default: 'silhouette', over: 'number' }

describe('PlayerImage', () => {
  it('stands the slot in for a player without a photo', () => {
    const w = mount(PlayerImage, { props: { photo: null }, slots })
    expect(w.find('img').exists()).toBe(false)
    expect(w.text()).toBe('silhouette')
  })

  it('takes the small picture for a list and the large one otherwise', () => {
    const large = mount(PlayerImage, { props: { photo }, slots })
    expect(large.get('img').attributes('src')).toBe(photo.url)
    expect(large.text()).toBe('number')
    const small = mount(PlayerImage, { props: { photo, small: true }, slots })
    expect(small.get('img').attributes('src')).toBe(photo.thumb)
  })

  it('goes back to the slot when the photo does not load', async () => {
    const w = mount(PlayerImage, { props: { photo }, slots })
    await w.get('img').trigger('error')
    expect(w.find('img').exists()).toBe(false)
    expect(w.text()).toBe('silhouette')
  })
})
