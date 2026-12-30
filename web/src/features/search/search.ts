import { dayMonth, kickoffLine } from '@/features/team/team'
import type { SearchMatch, SearchResults } from '@/shared/api/types'

// The server answers from the first letter, but one letter finds half of Europe
export const MIN_LETTERS = 2

// The longest query the server takes
export const MAX_LETTERS = 60

export function cleaned(query: string): string {
  return query.trim().replace(/\s+/g, ' ').slice(0, MAX_LETTERS)
}

export type Kind = 'all' | 'teams' | 'players' | 'matches'

export const KINDS: { value: Kind; label: string }[] = [
  { value: 'all', label: 'Все' },
  { value: 'teams', label: 'Команды' },
  { value: 'players', label: 'Игроки' },
  { value: 'matches', label: 'Матчи' },
]

export function kindOf(value: unknown): Kind {
  return KINDS.find((k) => k.value === value)?.value ?? 'all'
}

export function nothingFound(r: SearchResults): boolean {
  return r.teams.length + r.leagues.length + r.players.length + r.matches.length === 0
}

export interface Part {
  text: string
  hit: boolean
}

const LETTER = /[\p{L}\p{N}]/u

// One letter without its accent, so «joao» marks «João»
function plain(letter: string): string {
  const base = letter.normalize('NFD')[0]!.toLowerCase()
  return base === 'ø' ? 'o' : base
}

// The text cut where it matches the query, to colour what was typed: the
// beginnings of words only, as the server looks for them. A query in Russian
// finds the club all the same, there is just nothing to mark in «Chelsea».
export function marked(text: string, query: string): Part[] {
  const letters = [...text.normalize('NFC')]
  const flat = letters.map(plain)
  const words = cleaned(query)
    .split(' ')
    .map((w) => [...w.normalize('NFC')].map(plain))
    .filter((w) => w.length > 0)
  const hit = letters.map(() => false)

  flat.forEach((_, at) => {
    if (at > 0 && LETTER.test(flat[at - 1]!)) return // the middle of a word
    for (const w of words) {
      if (w.every((c, i) => flat[at + i] === c)) hit.fill(true, at, at + w.length)
    }
  })

  const parts: Part[] = []
  letters.forEach((letter, i) => {
    const last = parts[parts.length - 1]
    if (last && last.hit === hit[i]) last.text += letter
    else parts.push({ text: letter, hit: hit[i]! })
  })
  return parts
}

// «Все» has room for three matches: the next two and the last one played, or
// more of the one when there is too little of the other
export function fewMatches(matches: SearchMatch[], n = 3): SearchMatch[] {
  const toCome = matches.filter((m) => m.state !== 'post')
  const over = matches.filter((m) => m.state === 'post')
  const played = Math.min(over.length, Math.max(1, n - toCome.length))
  return [...toCome.slice(0, n - played), ...over.slice(0, played)]
}

// «Премьер-лига · 31 дек, 01:15»; a match over needs no time
export function matchLine(m: SearchMatch, now: Date, timeZone?: string): string {
  const when =
    m.state === 'in'
      ? 'Идёт сейчас'
      : m.state === 'post'
        ? dayMonth(new Date(m.kickoffAt), timeZone)
        : kickoffLine(m, now, timeZone)
  return `${m.league} · ${when}`
}

const RECENT = 6

// What was opened from the search, the last one first and each once
export function withRecent(list: string[], name: string): string[] {
  return [name, ...list.filter((x) => x !== name)].slice(0, RECENT)
}
