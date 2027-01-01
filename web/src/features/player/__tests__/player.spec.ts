// @vitest-environment node
import { describe, expect, it } from 'vitest'
import type { PlayerMatch } from '@/shared/api/types'
import { impactOf } from '../impact'
import { loadOf } from '../load'
import { clubLeague, finishing, logRow, per90, photoCredit, seasonTiles, totals } from '../player'

const team = (code: string) => ({ id: code, code, name: code })

function match(over: Partial<PlayerMatch>): PlayerMatch {
  return {
    id: '1',
    leagueId: 'eng.1',
    league: 'Премьер-лига',
    kickoffAt: '2026-11-21T12:30:00Z',
    home: team('MNC'),
    away: team('FUL'),
    score: { home: 3, away: 1 },
    side: 'home',
    starter: true,
    minutes: 90,
    goals: 0,
    assists: 0,
    shots: 0,
    onTarget: 0,
    xg: 0,
    flow: null,
    flowChange: null,
    ...over,
  }
}

const season = [
  match({ goals: 2, assists: 1, shots: 5, onTarget: 3, xg: 1.2 }),
  match({
    id: '2',
    side: 'away',
    home: team('LIV'),
    away: team('MNC'),
    starter: false,
    minutes: 30,
    shots: 1,
    xg: 0.3,
  }),
]

describe('player', () => {
  it('sums the season and counts per 90 minutes', () => {
    const t = totals(season)
    expect(t).toMatchObject({
      matches: 2,
      starts: 1,
      minutes: 120,
      goals: 2,
      shots: 6,
      onTarget: 3,
    })
    expect(per90(t.goals, t.minutes)).toBe('1.50')
    expect(per90(1, 0)).toBe('—')
    expect(seasonTiles(t).map((x) => x.value)).toEqual(['2', '120', '2', '1', '1.5', '6'])
  })

  it('weighs the goals against the xG', () => {
    const f = finishing(totals(season))
    expect(f.diff).toBe('+0.5')
    expect(f.goalsWidth).toBe('100%')
    expect(f.xgWidth).toBe('75%')
    expect(finishing(totals([match({ shots: 4, xg: 2 })])).diff).toBe('−2.0')
  })

  it('leaves the matches without an xG out of the weighing', () => {
    // A cup match: two goals, and no places of the shots at ESPN
    const cup = match({ id: '3', goals: 2, shots: 2, onTarget: 2, xg: null })
    const t = totals([...season, cup])
    expect(t).toMatchObject({ goals: 4, xg: 1.5, xgGoals: 2, xgMinutes: 120, noXG: 1 })
    const f = finishing(t)
    expect(f.goals).toBe(2)
    expect(f.diff).toBe('+0.5')
    expect(f.note).toBe('Не считая 1 матча: в них источник не даёт мест ударов.')
    expect(logRow(cup).xg).toBe('—')
    expect(finishing(totals(season)).note).toBe('')

    const cupsOnly = totals([cup])
    expect(seasonTiles(cupsOnly)[4]!.value).toBe('—')
    expect(finishing(cupsOnly)).toMatchObject({
      note: '',
      text: 'Для этих матчей источник не даёт мест ударов.',
    })
  })

  it('finds the player’s league in his log, past the cups', () => {
    const cup = match({ id: '3', leagueId: 'ger.dfb_pokal' })
    const ucl = match({ id: '4', leagueId: 'uefa.champions' })
    expect(clubLeague([cup, ucl, match({ leagueId: 'ger.1' })])).toBe('ger.1')
    expect(clubLeague([cup])).toBeNull()
  })

  it('writes a match from the side of the player', () => {
    const row = logRow(season[1]!, 'UTC')
    expect(row).toMatchObject({
      opponent: 'LIV',
      venue: 'Г',
      score: '1:3',
      date: '21 нояб',
      flow: '—',
    })
    expect(logRow(match({ flowChange: 11.6 }))).toMatchObject({ flow: '+12', flowUp: true })
    expect(logRow(match({ flowChange: -3.2 }))).toMatchObject({ flow: '−3', flowUp: false })
  })
})

describe('loadOf', () => {
  const now = new Date('2026-09-22T20:00:00Z')
  // The matches of the Player board, newest first
  const board = [
    match({ id: '4', kickoffAt: '2026-09-20T14:00:00Z', minutes: 72, away: team('ARS') }),
    match({ id: '3', kickoffAt: '2026-09-18T14:00:00Z', minutes: 78 }),
    match({ id: '2', kickoffAt: '2026-09-16T19:00:00Z', minutes: 90 }),
    match({ id: '1', kickoffAt: '2026-09-13T14:00:00Z', minutes: 90 }),
  ]

  it('weighs the last ten days against four full matches', () => {
    const l = loadOf(board, now, 'UTC')!
    expect(l).toMatchObject({
      value: '0.92',
      level: 'Высокая нагрузка',
      line: '330′ за 10 дней · 2 дня отдыха',
      steps: [true, true, true, true],
    })
    expect(l.matches[0]).toEqual({
      id: '4',
      opponent: 'ARS',
      date: '20 сент',
      minutes: 72,
      width: '80%',
    })
  })

  it('leaves out what is older, and lists it still', () => {
    const l = loadOf(board, new Date('2026-10-11T20:00:00Z'), 'UTC')!
    expect(l).toMatchObject({
      value: '0.00',
      level: 'Без нагрузки',
      line: '0′ за 10 дней · 21 день отдыха',
      steps: [false, false, false, false],
    })
    expect(l.matches).toHaveLength(4)
    expect(loadOf([], now)).toBeNull()
  })

  it('says so on the day of a match', () => {
    const today = match({ kickoffAt: '2026-09-22T12:00:00Z', minutes: 95 })
    expect(loadOf([today], now)).toMatchObject({
      value: '0.26',
      line: '95′ за 10 дней · меньше суток отдыха',
      matches: [{ width: '100%' }],
    })
  })
})

describe('impactOf', () => {
  const matches = [
    match({ id: '3', flow: 80, flowChange: 22, away: team('NEW') }),
    match({ id: '2' }), // a cup match, its Flow not known
    match({ id: '1', flow: 55, flowChange: -3.4, away: team('CHE') }),
  ]

  it('draws the known matches, oldest first', () => {
    const i = impactOf(matches, { change: 3.84, minutes: 500, teamMinutes: 1000 })!
    expect(i.bars).toEqual([
      { id: '1', code: 'CHE', up: 0, down: 10, label: '−3, CHE' },
      { id: '3', code: 'NEW', up: 66, down: 0, label: '+22, NEW' },
    ])
    expect(i.text).toContain('1 из 2. Сильнее всего: +22 против NEW.')
    expect(i.season).toEqual({
      value: '+3.8',
      text: 'В среднем за сезон. На поле 50% минут клуба.',
    })
  })

  it('shrinks the bars to fit the largest', () => {
    const i = impactOf([match({ flowChange: -35 }), match({ flowChange: 7 })], null)!
    expect(i.bars.map((b) => [b.up, b.down])).toEqual([
      [14, 0],
      [0, 70],
    ])
    expect(i.season).toBeNull()
  })

  it('warns about someone who is always on the pitch', () => {
    const i = impactOf(matches, { change: -0.04, minutes: 850, teamMinutes: 1000 })!
    expect(i.season!.value).toBe('0.0')
    expect(i.season!.text).toContain('85% минут клуба: среднее команды почти целиком')
  })

  it('has nothing to show without a known Flow', () => {
    expect(impactOf([match({})], null)).toBeNull()
  })
})

describe('photoCredit', () => {
  const photo = {
    url: 'u',
    thumb: 't',
    author: 'Steffen Prößdorf',
    license: 'CC BY-SA 4.0',
    page: 'p',
  }

  it('names the author and the licence', () => {
    expect(photoCredit(photo)).toBe('Фото: Steffen Prößdorf, CC BY-SA 4.0')
  })

  it('names Commons when it does not know the author', () => {
    expect(photoCredit({ ...photo, author: '' })).toBe('Фото: Wikimedia Commons, CC BY-SA 4.0')
  })
})
