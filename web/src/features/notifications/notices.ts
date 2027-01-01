import { tintStyle } from '@/features/league/accents'
import { playerPath } from '@/features/player/player'
import { teamAccent } from '@/features/team/clubColor'
import { teamPath } from '@/features/team/team'
import type {
  FollowedMatch,
  MatchEvent,
  MatchSummary,
  PlayerPage,
  Score,
  Side,
  Team,
  TeamPage,
} from '@/shared/api/types'

// "Уведомления" are put together here, from what the API already gives about
// the clubs and players the user follows. Nothing is kept on the server yet,
// so a goal or a jump lives as long as the gateway follows its match, and
// afterwards the result and the player's goals stay.

export type NoticeKind = 'jump' | 'goal' | 'red' | 'start' | 'end' | 'player'

export interface Notice {
  id: string
  kind: NoticeKind
  team: Team // whose crest it wears
  title: string
  line: string
  at: number // ms
  exact: boolean // false when only the day is known
  score: string | null
  jump: { from: number; to: number } | null
  tint: Record<string, string>
  to: string
}

export interface Settings {
  jumps: boolean
  goals: boolean
  matches: boolean
  players: boolean
  threshold: number
}

export const DEFAULTS: Settings = {
  jumps: true,
  goals: true,
  matches: true,
  players: true,
  threshold: 15,
}
export const THRESHOLD = { min: 5, max: 30 }

export type Filter = 'all' | 'jumps' | 'goals' | 'matches'
export const FILTERS: { value: Filter; label: string }[] = [
  { value: 'all', label: 'Все' },
  { value: 'jumps', label: 'Скачки Flow' },
  { value: 'goals', label: 'Голы' },
  { value: 'matches', label: 'Матчи' },
]

const MINUTE = 60_000
const DAY = 24 * 60 * MINUTE
const FULL = 115 // from kick-off to the final whistle
const KEPT = 14 * DAY

const WINDOW = 10 // a jump is counted over this many minutes
const QUIET = 20 // and the next one is not told sooner

export interface Jump {
  minute: number
  from: number
  to: number
}

// Where a team's Flow rose by the threshold in ten minutes. One rise is one
// jump, told at the minute it got there: Flow swings, and a list of every
// swing would tell nothing.
export function jumpsOf(points: MatchSummary['points'], side: Side, threshold: number): Jump[] {
  const flow = new Map(points.map((p) => [p.minute, p[side]]))
  const jumps: Jump[] = []
  let quietUntil = 0
  for (const p of points) {
    const from = flow.get(p.minute - WINDOW)
    if (from === undefined || p.minute < quietUntil || p[side] - from < threshold) continue
    jumps.push({ minute: p.minute, from, to: p[side] })
    quietUntil = p.minute + QUIET
  }
  return jumps
}

// When a match minute was by the clock on the wall. The API tells the minute
// only: the half under way is counted back from the match's own clock, the
// first half from kick-off
export function timeOf(m: Pick<MatchSummary, 'kickoffAt' | 'clock'>, minute: number): number {
  const second = m.clock.period !== 'first_half'
  if (second && minute <= 45) return Date.parse(m.kickoffAt) + minute * MINUTE
  const behind = m.clock.elapsedSeconds * 1000 - minute * MINUTE
  return Date.parse(m.clock.observedAt) - Math.max(0, behind)
}

const text = (s: Score) => `${s.home}:${s.away}`
const scoreLine = (m: { home: Team; away: Team }, s: Score) =>
  `${m.home.name} ${text(s)} ${m.away.name}`

function minuteText(e: MatchEvent): string {
  return e.addedTime ? `${e.minute}+${e.addedTime}′` : `${e.minute}′`
}

export interface Sources {
  teams: string[]
  matches: MatchSummary[]
  history: FollowedMatch[] // the finished ones, with their events
  events: ReadonlyMap<string, MatchEvent[]>
  teamPages: (id: string) => TeamPage | null | undefined
  players: (PlayerPage | null | undefined)[]
}

const STARTED = new Set<MatchSummary['status']>(['live', 'halftime', 'finished'])

// The matches of the followed clubs that the gateway holds right now
export function ownMatches(matches: MatchSummary[], teams: string[]): MatchSummary[] {
  return matches.filter(
    (m) =>
      m.source === 'espn' &&
      STARTED.has(m.status) &&
      (teams.includes(m.home.id) || teams.includes(m.away.id)),
  )
}

export function noticesOf(src: Sources, settings: Settings, now: number): Notice[] {
  const out: Notice[] = []
  // A match just over is in both lists: the one under way wins
  const here = new Set(src.matches.map((m) => m.id))
  const before = src.history.filter((m) => !here.has(m.id))
  const eventsBefore = new Map(before.map((m) => [m.id, m.events]))
  const held = ownMatches([...src.matches, ...before], src.teams)

  for (const m of held) {
    const mine: Side = src.teams.includes(m.home.id) ? 'home' : 'away'
    const base = { exact: true, score: null, jump: null, tint: {}, to: `/matches/${m.id}` }

    if (settings.matches) {
      out.push({
        ...base,
        id: `${m.id}:start`,
        kind: 'start',
        team: m[mine],
        title: 'Матч начался',
        line: `${m.home.name} — ${m.away.name} · ${m.competition.name}`,
        at: Date.parse(m.kickoffAt),
      })
      if (m.status === 'finished') {
        out.push({
          ...base,
          id: `${m.id}:end`,
          kind: 'end',
          team: m[mine],
          title: 'Матч окончен',
          line: scoreLine(m, m.score),
          score: text(m.score),
          at: Date.parse(m.clock.observedAt),
        })
      }
    }

    if (settings.jumps) {
      for (const side of ['home', 'away'] as const) {
        const team = m[side]
        if (!src.teams.includes(team.id)) continue
        const page = src.teamPages(team.id)
        for (const j of jumpsOf(m.points, side, settings.threshold)) {
          out.push({
            ...base,
            id: `${m.id}:${side}:jump:${j.minute}`,
            kind: 'jump',
            team,
            title: `Скачок Flow: ${team.name}`,
            line: `За ${WINDOW} минут · ${m.home.name} — ${m.away.name} · ${j.minute}′`,
            jump: { from: Math.round(j.from), to: Math.round(j.to) },
            tint: tintStyle(teamAccent(page?.colors ?? [], page?.league?.id ?? null)),
            at: timeOf(m, j.minute),
          })
        }
      }
    }

    if (settings.goals) {
      for (const e of src.events.get(m.id) ?? eventsBefore.get(m.id) ?? []) {
        if (!e.side || (e.type !== 'goal' && e.type !== 'red_card')) continue
        const team = m[e.side]
        const goal = e.type === 'goal'
        const who = e.player?.name
        const line =
          goal && e.scoreAfter ? scoreLine(m, e.scoreAfter) : `${m.home.name} — ${m.away.name}`
        out.push({
          ...base,
          id: `${m.id}:${e.id}`,
          kind: goal ? 'goal' : 'red',
          team,
          title: `${goal ? 'Гол' : 'Красная карточка'} ${team.name}`,
          line: [who, line, minuteText(e)].filter(Boolean).join(' · '),
          score: goal && e.scoreAfter ? text(e.scoreAfter) : null,
          at: timeOf(m, e.minute + (e.addedTime ?? 0)),
        })
      }
    }
  }

  // The days before: the results, and the followed players' goals
  const seen = new Set(held.map((m) => m.id))
  const past = (kickoffAt: string) => {
    const at = Date.parse(kickoffAt) + FULL * MINUTE
    return at <= now && now - at < KEPT ? at : null
  }

  if (settings.matches) {
    for (const id of src.teams) {
      for (const m of src.teamPages(id)?.matches ?? []) {
        const at = past(m.kickoffAt)
        if (m.state !== 'post' || !m.score || at === null || seen.has(m.id)) continue
        seen.add(m.id) // two followed clubs met: it is told once
        out.push({
          id: `${m.id}:end`,
          kind: 'end',
          team: m.home.id === id ? m.home : m.away,
          title: 'Матч окончен',
          line: scoreLine(m, m.score),
          at,
          exact: false,
          score: text(m.score),
          jump: null,
          tint: {},
          to: teamPath(id),
        })
      }
    }
  }

  if (settings.players) {
    for (const page of src.players) {
      for (const m of page?.matches ?? []) {
        const at = past(m.kickoffAt)
        if (!page || m.goals === 0 || !m.score || at === null) continue
        out.push({
          id: `${m.id}:player:${page.player.id}`,
          kind: 'player',
          team: m[m.side],
          title: `${page.player.name} забил ${goalsWord(m.goals)}`,
          line: scoreLine(m, m.score),
          at: at + 1, // above the result of the same match
          exact: false,
          score: text(m.score),
          jump: null,
          tint: {},
          to: playerPath(page.player.id),
        })
      }
    }
  }

  return out.sort((a, b) => b.at - a.at)
}

function goalsWord(n: number): string {
  if (n === 1) return 'гол'
  return n < 5 ? `${n} гола` : `${n} голов`
}

const IN_FILTER: Record<Exclude<Filter, 'all'>, NoticeKind[]> = {
  jumps: ['jump'],
  goals: ['goal', 'player'],
  matches: ['start', 'end', 'red'],
}

export function filtered(list: Notice[], filter: Filter): Notice[] {
  return filter === 'all' ? list : list.filter((n) => IN_FILTER[filter].includes(n.kind))
}

function startOfDay(ms: number): number {
  return new Date(ms).setHours(0, 0, 0, 0)
}

// «Сегодня», «Вчера», «27 декабря», each with its notices
export function byDay(list: Notice[], now: number): { day: string; items: Notice[] }[] {
  const days: { key: number; day: string; items: Notice[] }[] = []
  for (const n of list) {
    const key = startOfDay(n.at)
    const last = days[days.length - 1]
    if (last?.key === key) last.items.push(n)
    else days.push({ key, day: dayName(key, now), items: [n] })
  }
  return days
}

function dayName(key: number, now: number): string {
  const ago = Math.round((startOfDay(now) - key) / DAY)
  if (ago === 0) return 'Сегодня'
  if (ago === 1) return 'Вчера'
  return new Intl.DateTimeFormat('ru', { day: 'numeric', month: 'long' }).format(key)
}

// «6 мин» within the hour, then «20:52»; nothing when only the day is known
export function timeText(n: Notice, now: number): string {
  if (!n.exact) return ''
  const minutes = Math.floor((now - n.at) / MINUTE)
  if (minutes < 1) return 'сейчас'
  if (minutes < 60) return `${minutes} мин`
  return new Intl.DateTimeFormat('ru', { hour: '2-digit', minute: '2-digit' }).format(n.at)
}
