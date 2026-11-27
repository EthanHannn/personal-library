import { onScopeDispose, shallowRef, toValue, watch } from 'vue'
import type { MaybeRefOrGetter } from 'vue'
import { APIError, requestJSON } from '../api'
import type { VoteSummary, VoteType } from '../api'

export function useVoteAction(bookId: MaybeRefOrGetter<number>) {
  const pending = shallowRef(false)
  const desired = shallowRef<VoteType | 'CLEAR' | null>(null)
  const error = shallowRef<APIError | null>(null)
  let controller: AbortController | null = null
  let disposed = false

  function cancel() { controller?.abort(); pending.value = false }
  function authLost() {
    cancel()
    error.value = new APIError('登录已失效，请重新登录。', 401)
  }
  window.addEventListener('library:auth-lost', authLost)
  onScopeDispose(() => {
    disposed = true; cancel()
    window.removeEventListener('library:auth-lost', authLost)
  })
  watch(() => toValue(bookId), () => { cancel(); desired.value = null; error.value = null }, { flush: 'sync' })

  async function send(target: VoteType | 'CLEAR', method: 'PUT' | 'DELETE', payload: string): Promise<VoteSummary | null> {
    if (pending.value || disposed) return null
    const id = toValue(bookId)
    desired.value = target; pending.value = true; error.value = null
    const request = new AbortController()
    controller = request
    try {
      const result = await requestJSON<VoteSummary>(`/api/v1/books/${id}/vote`, {
        method, headers: { 'Content-Type': 'application/json' }, body: payload,
        signal: AbortSignal.any([request.signal, AbortSignal.timeout(10000)]),
      })
      return disposed || request.signal.aborted || id !== toValue(bookId) ? null : result
    } catch (cause) {
      if (!disposed && !request.signal.aborted) {
        error.value = cause instanceof APIError ? cause : new APIError('未能确认评价操作是否已保存，请重试。', 0)
      }
      return null
    } finally {
      if (!disposed && controller === request) pending.value = false
    }
  }

  function set(type: VoteType): Promise<VoteSummary | null> {
    return send(type, 'PUT', JSON.stringify({ type }))
  }

  function clear(): Promise<VoteSummary | null> {
    return send('CLEAR', 'DELETE', '{}')
  }

  return { pending, desired, error, set, clear }
}
