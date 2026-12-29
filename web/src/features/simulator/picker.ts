import { competitions, matchDay } from '@/features/home/home'
import type { MatchSummary } from '@/shared/api/types'

// The simulator's first screen (StubScreensExtended): which match to play
// "what if" with

export interface Picks {
  lead: MatchSummary | null // the big card: a match under way
  live: MatchSummary[] // the other ones under way
  upcoming: MatchSummary[]
  demo: MatchSummary[] // the replays running now, apart from the real ones
}

const involves = (m: MatchSummary, teams: string[]) =>
  m.source === 'espn' && (teams.includes(m.home.id) || teams.includes(m.away.id))

// A match without chances is left out: there is nothing to simulate. The big
// card takes a match of a followed team, else the one that began first, so it
// stays the same from poll to poll.
export function picks(items: MatchSummary[], followed: string[]): Picks {
  const day = matchDay(
    items.filter((m) => m.prediction),
    null,
  )
  const lead = day.live.find((m) => involves(m, followed)) ?? day.live[0] ?? null
  return {
    lead,
    live: day.live.filter((m) => m !== lead),
    upcoming: day.days.flatMap((d) => d.matches),
    demo: day.demo.live,
  }
}

export const ALL = 'all'
export const FOLLOWED = 'followed'

export interface Filter {
  value: string // ALL, FOLLOWED or a competition's id
  label: string
}

// «Все», «Избранные» when a followed team plays, then the competitions
export function filters(upcoming: MatchSummary[], followed: string[]): Filter[] {
  const list: Filter[] = [{ value: ALL, label: 'Все' }]
  if (upcoming.some((m) => involves(m, followed)))
    list.push({ value: FOLLOWED, label: 'Избранные' })
  return [...list, ...competitions(upcoming).map((c) => ({ value: c.id, label: c.name }))]
}

export function filtered(
  upcoming: MatchSummary[],
  filter: string,
  followed: string[],
): MatchSummary[] {
  if (filter === ALL) return upcoming
  if (filter === FOLLOWED) return upcoming.filter((m) => involves(m, followed))
  return upcoming.filter((m) => m.competition.id === filter)
}
