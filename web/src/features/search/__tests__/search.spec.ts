import { describe, expect, it } from 'vitest'
import type { SearchMatch } from '@/shared/api/types'
import { fewMatches, kindOf, marked, matchLine, withRecent } from '../search'

const hits = (text: string, query: string) =>
  marked(text, query)
    .filter((p) => p.hit)
    .map((p) => p.text)

const match = (id: string, state: SearchMatch['state']): SearchMatch => ({
  id,
  leagueId: 'eng.1',
  league: 'Премьер-лига',
  kickoffAt: '2026-12-30T20:15:00Z',
  state,
  home: { id: '373', code: 'IPS', name: 'Ipswich Town' },
  away: { id: '363', code: 'CHE', name: 'Chelsea' },
  score: state === 'pre' ? null : { home: 1, away: 3 },
})

describe('marked', () => {
  it('marks what was typed and keeps the whole text', () => {
    expect(marked('Ipswich Town — Chelsea', 'chel')).toEqual([
      { text: 'Ipswich Town — ', hit: false },
      { text: 'Chel', hit: true },
      { text: 'sea', hit: false },
    ])
  })

  it('looks past the accents', () => {
    expect(hits('João Pedro', 'joao')).toEqual(['João'])
    expect(hits('Martin Ødegaard', 'odeg')).toEqual(['Ødeg'])
  })

  it('marks only the beginnings of words', () => {
    expect(hits('Manchester City', 'chester')).toEqual([])
  })

  it('marks each word of the query', () => {
    expect(hits('Manchester City', 'man ci')).toEqual(['Man', 'Ci'])
  })

  it('marks nothing for a query in Russian', () => {
    expect(marked('Chelsea', 'челси')).toEqual([{ text: 'Chelsea', hit: false }])
  })
})

describe('fewMatches', () => {
  const ids = (list: SearchMatch[]) => fewMatches(list).map((m) => m.id)
  const pre = ['a', 'b', 'c'].map((id) => match(id, 'pre'))
  const post = ['x', 'y', 'z'].map((id) => match(id, 'post'))

  it('takes the next two and the last one played', () => {
    expect(ids([...pre, ...post])).toEqual(['a', 'b', 'x'])
  })

  it('fills up with what there is', () => {
    expect(ids(pre)).toEqual(['a', 'b', 'c'])
    expect(ids(post)).toEqual(['x', 'y', 'z'])
    expect(ids([pre[0]!, ...post])).toEqual(['a', 'x', 'y'])
  })
})

describe('matchLine', () => {
  const now = new Date('2026-12-28T12:00:00Z')

  it('tells the time of a match to come and only the day of one over', () => {
    expect(matchLine(match('a', 'pre'), now, 'Asia/Almaty')).toBe('Премьер-лига · 31 дек, 01:15')
    expect(matchLine(match('a', 'post'), now, 'Asia/Almaty')).toBe('Премьер-лига · 31 дек')
    expect(matchLine(match('a', 'in'), now)).toBe('Премьер-лига · Идёт сейчас')
  })
})

describe('withRecent', () => {
  it('puts the name first, once, and keeps six', () => {
    expect(withRecent(['Chelsea', 'Haaland'], 'Haaland')).toEqual(['Haaland', 'Chelsea'])
    expect(withRecent(['1', '2', '3', '4', '5', '6'], '7')).toEqual(['7', '1', '2', '3', '4', '5'])
  })
})

describe('kindOf', () => {
  it('takes anything unknown in the address for «Все»', () => {
    expect(kindOf('players')).toBe('players')
    expect(kindOf('refs')).toBe('all')
    expect(kindOf(undefined)).toBe('all')
  })
})
