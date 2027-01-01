import { describe, expect, it } from 'vitest'
import type { PlayerInfo, PlayerMatch, TeamMatch, TeamPage } from '@/shared/api/types'
import { clubLine, lastMatch, numberOf, orderTeams, seasonNote } from '../favorites'

const team = (id: string, name = id) => ({ id, code: id, name })

function page(id: string, ...matches: [TeamMatch['state'], string][]): TeamPage {
  return {
    team: team(id),
    colors: [],
    league: null,
    matches: matches.map(([state, kickoffAt], i) => ({
      id: `${id}-${i}`,
      leagueId: 'eng.1',
      league: 'Премьер-лига',
      kickoffAt,
      state,
      clock: '',
      home: team(id),
      away: team('x'),
      score: null,
      flow: null,
      result: '',
    })),
  }
}

const player: PlayerInfo = {
  id: '1',
  name: 'João Pedro',
  number: '9',
  position: 'forward',
  age: 25,
  country: 'Brazil',
  team: team('363', 'Chelsea'),
  photo: null,
}

function played(goals: number, assists: number, minutes = 90): PlayerMatch {
  return {
    id: 'm',
    leagueId: 'eng.1',
    league: 'Премьер-лига',
    kickoffAt: '2026-12-27T15:00:00Z',
    home: team('388', 'Coventry City'),
    away: team('363', 'Chelsea'),
    score: { home: 1, away: 3 },
    side: 'away',
    starter: true,
    minutes,
    goals,
    assists,
    shots: 0,
    onTarget: 0,
    xg: null,
    flow: null,
    flowChange: null,
  }
}

describe('orderTeams', () => {
  const pages: Record<string, TeamPage | null> = {
    later: page('later', ['post', '2026-12-27T15:00:00Z'], ['pre', '2027-01-03T15:00:00Z']),
    soon: page('soon', ['pre', '2026-12-30T20:15:00Z']),
    live: page('live', ['in', '2026-12-29T20:15:00Z'], ['pre', '2027-01-03T15:00:00Z']),
    done: page('done', ['post', '2026-12-27T15:00:00Z']),
    failed: null,
  }

  it('puts the one playing now first, then the soonest, the ones without a match last', () => {
    expect(orderTeams(['done', 'failed', 'later', 'soon', 'live'], (id) => pages[id])).toEqual([
      'live',
      'soon',
      'later',
      'done',
      'failed',
    ])
  })

  it('keeps the order of the user until every page has come', () => {
    expect(orderTeams(['later', 'coming', 'live'], (id) => pages[id])).toEqual([
      'later',
      'coming',
      'live',
    ])
  })
})

describe('seasonNote', () => {
  it('turns to the new season in July', () => {
    expect(seasonNote(new Date(2027, 5, 30))).toBe('сезон 2026/27')
    expect(seasonNote(new Date(2027, 6, 1))).toBe('сезон 2027/28')
  })
})

describe('a player', () => {
  it('is named by the club and the position, and without a club by the position', () => {
    expect(clubLine(player)).toBe('Chelsea, нападающий')
    expect(clubLine({ ...player, team: null })).toBe('нападающий')
  })

  it('without a number goes by the first letter of the surname', () => {
    expect(numberOf(player)).toBe('9')
    expect(numberOf({ ...player, number: '' })).toBe('P')
  })

  it('is told by the goals and the assists of the last match, the club’s goals first', () => {
    expect(lastMatch([played(3, 0), played(0, 0)])).toEqual({
      did: '3 гола',
      where: 'в последнем матче, Coventry City 3:1',
    })
    expect(lastMatch([played(1, 1)])?.did).toBe('Гол и ассист')
    expect(lastMatch([played(5, 2)])?.did).toBe('5 голов и 2 ассиста')
  })

  it('is told by the minutes when there was neither', () => {
    expect(lastMatch([played(0, 0, 61)])?.did).toBe('61 минута')
    expect(lastMatch([])).toBeNull()
  })
})
