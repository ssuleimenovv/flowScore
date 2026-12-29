// @vitest-environment node
import { describe, expect, it } from 'vitest'
import type { MatchSummary } from '@/shared/api/types'
import { ALL, filtered, filters, FOLLOWED, picks } from '../picker'

const chances = { home: 50, draw: 30, away: 20 }

function match(id: string, over: Partial<MatchSummary> = {}): MatchSummary {
  return {
    id,
    source: 'espn',
    status: 'scheduled',
    kickoffAt: '2026-12-30T20:00:00Z',
    competition: { id: 'eng.1', name: 'Премьер-лига' },
    home: { id: `${id}-home`, code: 'HOM', name: `${id} home` },
    away: { id: `${id}-away`, code: 'AWA', name: `${id} away` },
    score: { home: 0, away: 0 },
    clock: { elapsedSeconds: 0, period: 'first_half', observedAt: '2026-12-30T20:00:00Z' },
    stats: [],
    seq: 1,
    flow: { home: 0, away: 0 },
    delta10: { home: 0, away: 0 },
    factors: [],
    points: [],
    prediction: { current: chances, preMatch: chances, model: 'Poisson v1' },
    explanation: null,
    ...over,
  }
}

const ids = (list: MatchSummary[]) => list.map((m) => m.id)

describe('picks', () => {
  const early = match('early', { status: 'live', kickoffAt: '2026-12-30T18:00:00Z' })
  const late = match('late', { status: 'halftime', kickoffAt: '2026-12-30T18:30:00Z' })

  it('leads with the match that began first, whatever the order of the list', () => {
    for (const list of [
      [early, late],
      [late, early],
    ]) {
      const p = picks(list, [])
      expect(p.lead?.id).toBe('early')
      expect(ids(p.live)).toEqual(['late'])
    }
  })

  it('leads with the match of a followed team', () => {
    expect(picks([early, late], ['late-away']).lead?.id).toBe('late')
  })

  it('lists what is next by kick-off, without the finished and the ones with no chances', () => {
    const p = picks(
      [
        match('b', { kickoffAt: '2027-01-02T20:00:00Z' }),
        match('a'),
        match('over', { status: 'finished' }),
        match('unknown', { prediction: null }),
      ],
      [],
    )
    expect(p.lead).toBeNull()
    expect(ids(p.upcoming)).toEqual(['a', 'b'])
  })

  it('never takes a replay for a real match', () => {
    const p = picks([match('replay', { source: 'replay', status: 'live' })], ['replay-home'])
    expect(p.lead).toBeNull()
    expect(ids(p.demo)).toEqual(['replay'])
  })
})

describe('filters', () => {
  const list = [
    match('cup', { competition: { id: 'eng.fa', name: 'Кубок Англии' } }),
    match('league'),
    match('league2'),
  ]

  it('names each competition once, the leagues first', () => {
    expect(filters(list, []).map((f) => f.label)).toEqual(['Все', 'Премьер-лига', 'Кубок Англии'])
  })

  it('has «Избранные» only when a followed team plays', () => {
    expect(filters(list, ['nobody']).some((f) => f.value === FOLLOWED)).toBe(false)
    expect(filters(list, ['cup-home'])[1]).toEqual({ value: FOLLOWED, label: 'Избранные' })
  })

  it('shows the matches of the pick', () => {
    expect(ids(filtered(list, ALL, []))).toEqual(['cup', 'league', 'league2'])
    expect(ids(filtered(list, FOLLOWED, ['league-away']))).toEqual(['league'])
    expect(ids(filtered(list, 'eng.fa', []))).toEqual(['cup'])
  })
})
