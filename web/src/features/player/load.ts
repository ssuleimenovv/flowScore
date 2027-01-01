import { dayMonth } from '@/features/team/team'
import type { PlayerMatch } from '@/shared/api/types'
import { opponentOf } from './player'

// "Нагрузка" from the Player board: the minutes of the last ten days against
// four full matches, which is about as often as anyone plays. 330 minutes
// are 0.92, as on the board. The matches are the ones of the competitions
// we follow: a national team's are not among them.

const DAY = 86_400_000
const WINDOW_DAYS = 10
const LIMIT = 4 * 90

export interface Load {
  value: string // «0.92»
  level: string
  line: string // «330′ за 10 дней · 2 дня отдыха»
  steps: boolean[] // the four of the scale, lit up to the value
  matches: { id: string; opponent: string; date: string; minutes: number; width: string }[]
}

function daysWord(n: number): string {
  const tens = n % 100
  const ones = n % 10
  if (tens >= 11 && tens <= 14) return 'дней'
  if (ones === 1) return 'день'
  return ones >= 2 && ones <= 4 ? 'дня' : 'дней'
}

function levelOf(load: number): string {
  if (load === 0) return 'Без нагрузки'
  if (load < 0.5) return 'Лёгкая нагрузка'
  if (load < 0.75) return 'Средняя нагрузка'
  return 'Высокая нагрузка'
}

// matches are newest first, as the API gives them; null before any
export function loadOf(matches: PlayerMatch[], now: Date, timeZone?: string): Load | null {
  const last = matches[0]
  if (!last) return null
  const ago = (m: PlayerMatch) => (now.getTime() - Date.parse(m.kickoffAt)) / DAY
  const minutes = matches
    .filter((m) => ago(m) <= WINDOW_DAYS)
    .reduce((sum, m) => sum + m.minutes, 0)
  const load = minutes / LIMIT
  const rest = Math.floor(ago(last))
  return {
    value: load.toFixed(2),
    level: levelOf(load),
    line: `${minutes}′ за ${WINDOW_DAYS} дней · ${rest < 1 ? 'меньше суток' : `${rest} ${daysWord(rest)}`} отдыха`,
    steps: [0, 0.25, 0.5, 0.75].map((from) => load > from),
    matches: matches.slice(0, 4).map((m) => ({
      id: m.id,
      opponent: opponentOf(m).name,
      date: dayMonth(new Date(m.kickoffAt), timeZone),
      minutes: m.minutes,
      width: `${Math.min(100, Math.round((m.minutes / 90) * 100))}%`,
    })),
  }
}
