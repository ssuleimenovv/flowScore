import { readonly, ref } from 'vue'
import { withRecent } from './search'

const KEY = 'fs-recents'

// "Недавние": the names of what the user opened from the search. They stay on
// this device and are never sent anywhere.
function kept(): string[] {
  try {
    const list: unknown = JSON.parse(localStorage.getItem(KEY) ?? '[]')
    return Array.isArray(list) ? list.filter((x) => typeof x === 'string') : []
  } catch {
    return []
  }
}

export function useRecents() {
  const recents = ref(kept())

  function keep(list: string[]) {
    recents.value = list
    try {
      localStorage.setItem(KEY, JSON.stringify(list))
    } catch {
      // Storage is full or closed: the list lives until the page is left
    }
  }

  return {
    recents: readonly(recents),
    add: (name: string) => keep(withRecent(recents.value, name)),
    remove: (name: string) => keep(recents.value.filter((x) => x !== name)),
    clear: () => keep([]),
  }
}
