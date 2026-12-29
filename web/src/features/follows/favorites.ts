import { opponentOf, scoreFor } from '@/features/player/player'
import { POSITION_WORD, upcoming } from '@/features/team/team'
import type { PlayerInfo, PlayerMatch, TeamPage } from '@/shared/api/types'

// "Избранное" from the StubScreensExtended board: what its cards say, and
// in which order they stand

type Known = (id: string) => TeamPage | null | undefined

// The teams: the one playing now first, then by how soon the next match is,
// the ones without a match last. Until every page has come the order is the
// user's own, so the cards do not jump about as they load.
export function orderTeams(ids: string[], page: Known): string[] {
  if (ids.some((id) => page(id) === undefined)) return ids
  const at = new Map(ids.map((id) => [id, nextAt(page(id) ?? null)]))
  return [...ids].sort((a, b) => {
    const [x, y] = [at.get(a)!, at.get(b)!]
    return x === y ? 0 : x - y // Infinity − Infinity is not a number
  })
}

function nextAt(page: TeamPage | null): number {
  const next = page && upcoming(page.matches, 1)[0]
  if (!next) return Infinity
  return next.state === 'in' ? -Infinity : Date.parse(next.kickoffAt)
}

// «сезон 2026/27»: a new season begins in July
export function seasonNote(now: Date): string {
  const from = now.getMonth() >= 6 ? now.getFullYear() : now.getFullYear() - 1
  return `сезон ${from}/${String((from + 1) % 100).padStart(2, '0')}`
}

// «Chelsea, нападающий» under the player's name
export function clubLine(p: PlayerInfo): string {
  return [p.team?.name, POSITION_WORD[p.position]?.toLowerCase()].filter(Boolean).join(', ')
}

// The number the player is known by; without one, the first letter of the surname
export function numberOf(p: PlayerInfo): string {
  return p.number || (p.name.split(' ').pop()?.[0] ?? '')
}

const plural = new Intl.PluralRules('ru')

function count(n: number, one: string, few: string, many: string): string {
  const rule = plural.select(n)
  return `${n} ${rule === 'one' ? one : rule === 'few' ? few : many}`
}

// The last match: «3 гола и ассист» in bold, then «в последнем матче, Coventry
// City 3:1». With neither a goal nor an assist, the minutes played.
export function lastMatch(matches: PlayerMatch[]): { did: string; where: string } | null {
  const m = matches[0]
  if (!m) return null
  const parts: string[] = []
  if (m.goals > 0) parts.push(m.goals === 1 ? 'гол' : count(m.goals, 'гол', 'гола', 'голов'))
  if (m.assists > 0) {
    parts.push(m.assists === 1 ? 'ассист' : count(m.assists, 'ассист', 'ассиста', 'ассистов'))
  }
  if (parts.length === 0) parts.push(count(m.minutes, 'минута', 'минуты', 'минут'))
  const did = parts.join(' и ')
  return {
    did: did[0]!.toUpperCase() + did.slice(1),
    where: `в последнем матче, ${opponentOf(m).name} ${scoreFor(m)}`,
  }
}
