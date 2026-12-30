import { computed, onScopeDispose, ref, shallowRef, watch, type Ref } from 'vue'
import { ApiError, apiGet } from '@/shared/api/http'
import type { SearchResults } from '@/shared/api/types'
import type { RequestStatus } from '@/shared/state/screenState'
import { cleaned, MIN_LETTERS } from './search'

// Long enough to skip the letters of a word typed fast, short enough not to
// be felt
const PAUSE = 180

// The gateway reads the seasons for some minutes after it starts, and says
// 503 to a name it has not met yet: it may be in a league still to come
const READING = 30_000

interface Answer {
  query: string
  results: SearchResults
}

// The last answer outlives the page: back from a club, the results stand
// there at once and are asked for again behind them
let last: Answer | null = null

export function useSearch(query: Ref<string>) {
  const asked = computed(() => cleaned(query.value))
  const active = computed(() => asked.value.length >= MIN_LETTERS)

  const answer = shallowRef<Answer | null>(last?.query === asked.value ? last : null)
  const status = ref<RequestStatus>('idle')
  const error = shallowRef<unknown>(null)
  const reading = ref(false)

  let ctrl: AbortController | null = null
  let timer: ReturnType<typeof setTimeout> | undefined

  function stop() {
    clearTimeout(timer)
    ctrl?.abort()
    ctrl = null
  }

  // The answer before stays on screen until the next one is here, so the page
  // does not blink on every letter
  async function ask() {
    stop()
    if (!active.value) return
    const q = asked.value
    const mine = (ctrl = new AbortController())
    status.value = 'pending'
    try {
      const results = await apiGet<SearchResults>(`/search?q=${encodeURIComponent(q)}`, mine.signal)
      if (mine.signal.aborted) return
      last = answer.value = { query: q, results }
      error.value = null
      reading.value = false
      status.value = 'success'
    } catch (err) {
      if (mine.signal.aborted) return
      // Results of another query would pass for this one's
      if (answer.value?.query !== q) answer.value = null
      reading.value = err instanceof ApiError && err.status === 503
      error.value = err
      status.value = reading.value ? 'pending' : 'error'
      if (reading.value) timer = setTimeout(() => void ask(), READING)
    }
  }

  watch(asked, () => {
    stop()
    reading.value = false
    if (!active.value) {
      answer.value = null
      status.value = 'idle'
      return
    }
    status.value = 'pending'
    timer = setTimeout(() => void ask(), PAUSE)
  })
  void ask()

  const again = () => void ask()
  window.addEventListener('online', again)
  onScopeDispose(() => {
    stop()
    window.removeEventListener('online', again)
  })

  return { active, answer, status, error, reading, retry: again }
}
