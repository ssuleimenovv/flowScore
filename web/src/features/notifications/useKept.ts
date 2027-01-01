import { defineStore } from 'pinia'
import { ref, watch } from 'vue'
import { DEFAULTS, THRESHOLD, type Settings } from './notices'

const SETTINGS = 'fs-notify'
const SEEN = 'fs-notify-seen'
const DAY = 24 * 60 * 60_000

function read(key: string): unknown {
  try {
    return JSON.parse(localStorage.getItem(key) ?? 'null')
  } catch {
    return null
  }
}

function write(key: string, value: unknown) {
  try {
    localStorage.setItem(key, JSON.stringify(value))
  } catch {
    // Storage is full or closed: it lives until the page is left
  }
}

// Whatever is in the storage, the settings come out whole and in range
export function settingsFrom(kept: unknown): Settings {
  const got = (typeof kept === 'object' && kept !== null ? kept : {}) as Record<string, unknown>
  const flag = (key: 'jumps' | 'goals' | 'matches' | 'players') =>
    typeof got[key] === 'boolean' ? got[key] : DEFAULTS[key]
  const t = typeof got.threshold === 'number' ? got.threshold : DEFAULTS.threshold
  return {
    jumps: flag('jumps'),
    goals: flag('goals'),
    matches: flag('matches'),
    players: flag('players'),
    threshold: Math.min(THRESHOLD.max, Math.max(THRESHOLD.min, Math.round(t))),
  }
}

// What to show and up to when it was read, both kept on this device
export const useKept = defineStore('notify', () => {
  const settings = ref(settingsFrom(read(SETTINGS)))
  watch(settings, (s) => write(SETTINGS, s), { deep: true })

  // Someone here for the first time has the last day unread, not two weeks
  const kept = read(SEEN)
  const seen = ref(typeof kept === 'number' ? kept : Date.now() - DAY)
  function readAll() {
    seen.value = Date.now()
    write(SEEN, seen.value)
  }

  return { settings, seen, readAll }
})
