import type { Video } from '@/shared/api/types'
import { ago } from '@/features/match/prematch'

// "10:42", "1:03:30"
export function videoLength(seconds: number): string {
  const two = (n: number) => String(n).padStart(2, '0')
  const h = Math.floor(seconds / 3600)
  const m = Math.floor(seconds / 60) % 60
  const s = seconds % 60
  return h > 0 ? `${h}:${two(m)}:${two(s)}` : `${m}:${two(s)}`
}

// "Man City · YouTube · 2 дня назад"
export function videoMeta(v: Video, now: Date): string {
  return `${v.channel} · YouTube · ${ago(new Date(v.publishedAt), now)}`
}

// YouTube's own player, on the domain that sets no cookies before a video plays
export function playerUrl(v: Video): string {
  return `https://www.youtube-nocookie.com/embed/${encodeURIComponent(v.id)}?autoplay=1&playsinline=1`
}
