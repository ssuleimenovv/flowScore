import { onScopeDispose } from 'vue'

// "/" goes to the search from anywhere, as the header's hint says. On a
// Russian layout the same key types a dot, so the key itself counts too.
export function useSlashKey(run: () => void) {
  const onKey = (e: KeyboardEvent) => {
    const slash = e.key === '/' || (e.code === 'Slash' && !e.shiftKey)
    if (!slash || e.ctrlKey || e.metaKey || e.altKey || e.defaultPrevented) return
    if (isTyping(e.target) || document.querySelector('dialog[open]')) return
    e.preventDefault()
    run()
  }
  window.addEventListener('keydown', onKey)
  onScopeDispose(() => window.removeEventListener('keydown', onKey))
}

function isTyping(target: EventTarget | null): boolean {
  return (
    target instanceof HTMLElement && target.matches('input, textarea, select, [contenteditable]')
  )
}
