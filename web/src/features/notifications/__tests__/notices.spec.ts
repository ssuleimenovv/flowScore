import { describe, expect, it } from 'vitest'
import type {
  MatchEvent,
  MatchSummary,
  PlayerPage,
  TeamPage,
  FollowedMatch,
} from '@/shared/api/types'
import { byDay, DEFAULTS, filtered, jumpsOf, noticesOf, timeOf, timeText } from '../notices'
import { settingsFrom } from '../useKept'

const everton = { id: '368', code: 'EVE', name: 'Everton' }
const city = { id: '382', code: 'MNC', name: 'Manchester City' }
const NOW = Date.parse('2026-12-30T20:40:00Z')

const flat = (n: number, away = 40) =>
  Array.from({ length: n }, (_, i) => ({ minute: i + 1, home: 40, away }))

const live = {
  id: 'm1',
  source: 'espn',
  status: 'live',
  kickoffAt: '2026-12-30T20:00:00Z',
  competition: { id: 'eng.1', name: 'Премьер-лига' },
  home: everton,
  away: city,
  score: { home: 0, away: 1 },
  clock: { elapsedSeconds: 40 * 60, period: 'first_half', observedAt: '2026-12-30T20:40:00Z' },
  points: [...flat(30), { minute: 31, home: 40, away: 71 }, { minute: 32, home: 40, away: 72 }],
} as unknown as MatchSummary

const goal = {
  id: 'g1',
  type: 'goal',
  side: 'away',
  minute: 34,
  addedTime: null,
  player: { id: '1', name: 'Erling Haaland' },
  scoreAfter: { home: 0, away: 1 },
} as unknown as MatchEvent

const cityPage = {
  team: city,
  colors: ['99c5ea'],
  league: null,
  matches: [
    { id: 'm1', kickoffAt: live.kickoffAt, state: 'in', home: everton, away: city, score: null },
    {
      id: 'm0',
      kickoffAt: '2026-12-27T15:00:00Z',
      state: 'post',
      home: city,
      away: everton,
      score: { home: 2, away: 0 },
    },
    {
      id: 'old',
      kickoffAt: '2026-10-01T15:00:00Z',
      state: 'post',
      home: city,
      away: everton,
      score: { home: 1, away: 0 },
    },
  ],
} as unknown as TeamPage

const haaland = {
  player: { id: '253989', name: 'Erling Haaland' },
  matches: [
    { ...cityPage.matches[1], side: 'home', goals: 2 },
    { ...cityPage.matches[2], side: 'home', goals: 1 },
  ],
} as unknown as PlayerPage

// As the archive gives it: over, with its events
const before = {
  ...live,
  id: 'm0',
  status: 'finished',
  kickoffAt: '2026-12-27T15:00:00Z',
  clock: { elapsedSeconds: 94 * 60, period: 'second_half', observedAt: '2026-12-27T16:51:00Z' },
  events: [goal],
} as unknown as FollowedMatch

const all = (over = {}, teams = ['382'], history: FollowedMatch[] = []) =>
  noticesOf(
    {
      teams,
      matches: [live],
      history,
      events: new Map([['m1', [goal]]]),
      teamPages: (id) => (id === '382' ? cityPage : undefined),
      players: [haaland],
    },
    { ...DEFAULTS, ...over },
    NOW,
  )

describe('jumpsOf', () => {
  it('tells one rise once, at the minute it got there', () => {
    expect(jumpsOf(live.points, 'away', 15)).toEqual([{ minute: 31, from: 40, to: 71 }])
    expect(jumpsOf(live.points, 'home', 15)).toEqual([])
  })

  it('is silent under the threshold and in the first ten minutes', () => {
    expect(jumpsOf(live.points, 'away', 33)).toEqual([])
    expect(jumpsOf([...flat(5), { minute: 6, home: 90, away: 90 }], 'home', 15)).toEqual([])
  })
})

describe('timeOf', () => {
  it('counts back from the clock in the half under way', () => {
    expect(timeOf(live, 34)).toBe(Date.parse('2026-12-30T20:34:00Z'))
  })

  it('counts the first half from kick-off once the second is on', () => {
    const m = {
      ...live,
      clock: { elapsedSeconds: 3600, period: 'second_half', observedAt: '2026-12-30T21:17:00Z' },
    } as MatchSummary
    expect(timeOf(m, 34)).toBe(Date.parse('2026-12-30T20:34:00Z'))
    expect(timeOf(m, 50)).toBe(Date.parse('2026-12-30T21:07:00Z'))
  })
})

describe('noticesOf', () => {
  it('puts the newest first: the match under way, then the days before', () => {
    expect(all().map((n) => n.title)).toEqual([
      'Гол Manchester City',
      'Скачок Flow: Manchester City',
      'Матч начался',
      'Erling Haaland забил 2 гола',
      'Матч окончен',
    ])
  })

  it('tells who scored, the score and the minute', () => {
    expect(all()[0]!.line).toBe('Erling Haaland · Everton 0:1 Manchester City · 34′')
  })

  it('leaves out what is switched off', () => {
    const kinds = all({ jumps: false, goals: false, players: false }).map((n) => n.kind)
    expect(kinds).toEqual(['start', 'end'])
  })

  it('tells a match of two followed clubs once', () => {
    const ends = all({}, ['382', '368']).filter((n) => n.kind === 'end' || n.kind === 'start')
    expect(ends).toHaveLength(2)
  })

  it('tells the goals and the jumps of a finished match, and its result once', () => {
    const old = all({ players: false }, ['382'], [before]).filter((n) => n.id.startsWith('m0'))
    expect(old.map((n) => n.kind)).toEqual(['end', 'goal', 'jump', 'start'])
    expect(old[0]!.exact).toBe(true)
    expect(old[1]!.at).toBe(Date.parse('2026-12-27T15:34:00Z'))
  })

  it('takes a match just over from the list, not from the past as well', () => {
    const twice = { ...before, id: 'm1' }
    expect(all({}, ['382'], [twice])).toHaveLength(all().length)
  })

  it('has nothing of the matches of others', () => {
    expect(all({ players: false }, ['1'])).toEqual([])
  })
})

describe('the feed', () => {
  it('is cut by day and by the filter', () => {
    expect(byDay(all(), NOW).map((d) => d.items.length)).toEqual([3, 2])
    expect(filtered(all(), 'goals').map((n) => n.kind)).toEqual(['goal', 'player'])
  })

  it('tells the minutes since, and no time when only the day is known', () => {
    const [first, , , player] = all()
    expect(timeText(first!, NOW)).toBe('6 мин')
    expect(timeText(player!, NOW)).toBe('')
  })
})

describe('settingsFrom', () => {
  it('mends whatever was kept', () => {
    expect(settingsFrom(null)).toEqual(DEFAULTS)
    expect(settingsFrom({ jumps: false, threshold: 900, goals: 'yes' })).toEqual({
      ...DEFAULTS,
      jumps: false,
      threshold: 30,
    })
  })
})
