import { ref } from 'vue'
import { ApiError } from '@/shared/api/http'
import { useToast } from '@/shared/toast/useToast'
import { useFollowsStore, type FollowKind } from '@/stores/follows'

// Follows or stops following, and tells the user when it did not work: a
// toast, or "Сессия истекла" for whoever has to sign in again. The caller
// draws that dialog while expired is true
export function useToggle() {
  const store = useFollowsStore()
  const { show } = useToast()
  const expired = ref(false)

  async function toggle(kind: FollowKind, id: string) {
    try {
      await store.toggle(kind, id)
    } catch (err) {
      const status = err instanceof ApiError ? err.status : null
      if (status === 401) {
        expired.value = true
        return
      }
      show({
        icon: status === 0 ? 'offline' : 'warning',
        tone: 'accent',
        title: 'Подписка не изменилась',
        text: status === 0 ? 'Нет связи с сервером.' : 'Сервер ответил ошибкой, попробуй ещё раз.',
      })
    }
  }

  return { toggle, expired }
}
