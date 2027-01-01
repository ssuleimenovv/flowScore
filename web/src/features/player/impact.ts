import type { PlayerFlow, PlayerMatch } from '@/shared/api/types'
import { opponentOf, signed } from './player'

// "Влияние на Flow" from the Player board: how far the team's Flow was from
// its average of the season while the player was on the pitch

const LAST = 10
const SIDE = 70 // px a bar has on either side of the line
const PER_POINT = 3 // px, as on the board, unless the largest does not fit

// Above this share of the minutes the team's average is mostly the player's own
const ALWAYS_ON = 0.8

export interface ImpactBar {
  id: string
  code: string // the opponent's
  up: number // px
  down: number
  label: string // «+22, Newcastle United»
}

export interface Impact {
  bars: ImpactBar[] // oldest first
  text: string
  season: { value: string; text: string } | null
}

// null without a match whose Flow is known
export function impactOf(matches: PlayerMatch[], season: PlayerFlow | null): Impact | null {
  const known = matches
    .flatMap((m) => (m.flowChange === null ? [] : [{ m, change: m.flowChange }]))
    .slice(0, LAST)
    .reverse()
  if (known.length === 0) return null

  const largest = Math.max(...known.map((k) => Math.abs(k.change)))
  const scale = Math.min(PER_POINT, SIDE / Math.max(largest, 1))
  const best = known.reduce((a, b) => (b.change > a.change ? b : a))
  const above = known.filter((k) => k.change > 0).length
  let text = `Матчей, где Flow команды с ним был выше её среднего за сезон: ${above} из ${known.length}.`
  if (above > 0) {
    text += ` Сильнее всего: ${signed(best.change)} против ${opponentOf(best.m).name}.`
  }
  return {
    bars: known.map(({ m, change }) => ({
      id: m.id,
      code: opponentOf(m).code,
      up: Math.round(Math.max(0, change) * scale),
      down: Math.round(Math.max(0, -change) * scale),
      label: `${signed(change)}, ${opponentOf(m).name}`,
    })),
    text,
    season: season && seasonOf(season),
  }
}

function seasonOf(s: PlayerFlow): { value: string; text: string } {
  const share = s.teamMinutes > 0 ? Math.min(1, s.minutes / s.teamMinutes) : 0
  let text = `В среднем за сезон. На поле ${Math.round(share * 100)}% минут клуба`
  text +=
    share >= ALWAYS_ON
      ? ': среднее команды почти целиком из его же минут, поэтому разница и должна быть около нуля.'
      : '.'
  return { value: signed(s.change, 1), text }
}
