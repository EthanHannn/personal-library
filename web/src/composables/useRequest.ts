import { onScopeDispose, shallowRef, toValue, watch } from 'vue'
import type { MaybeRefOrGetter } from 'vue'
import { APIError, getJSON } from '../api'

// The watcher owns cancellation. Even if an old response has already resolved,
// an aborted request cannot replace a newer route's data or loading state.
export function useRequest<T>(url: MaybeRefOrGetter<string>, options?: { refreshOnFocus?: boolean }) {
  const data = shallowRef<T | null>(null)
  const error = shallowRef<APIError | null>(null)
  const pending = shallowRef(true)
  const attempt = shallowRef(0)
  let active: AbortController | null = null
  let silentController: AbortController | null = null

  function cancelSilent() {
    silentController?.abort()
    silentController = null
  }

  async function silentReload() {
    if (pending.value || data.value === null) return
    const path = toValue(url)
    silentController?.abort()
    const controller = new AbortController()
    silentController = controller
    try {
      const result = await getJSON<T>(path, controller.signal)
      if (!controller.signal.aborted && toValue(url) === path) {
        data.value = result
        error.value = null
      }
    } catch {
      // Preserve existing content on transient foreground refresh errors; 401/403 emits library:auth-lost.
    } finally {
      if (silentController === controller) {
        silentController = null
      }
    }
  }

  function authLost() {
    active?.abort()
    silentController?.abort()
    data.value = null
    pending.value = false
    error.value = new APIError('登录已过期，请重新登录后继续。', 401)
  }
  const onVisibility = () => {
    if (!document.hidden) void silentReload()
  }
  const onForegroundRefresh = () => {
    void silentReload()
  }
  window.addEventListener('library:auth-lost', authLost)
  if (options?.refreshOnFocus) {
    document.addEventListener('visibilitychange', onVisibility)
    window.addEventListener('library:foreground-refresh', onForegroundRefresh)
  }
  onScopeDispose(() => {
    active?.abort()
    silentController?.abort()
    window.removeEventListener('library:auth-lost', authLost)
    if (options?.refreshOnFocus) {
      document.removeEventListener('visibilitychange', onVisibility)
      window.removeEventListener('library:foreground-refresh', onForegroundRefresh)
    }
  })

  watch([() => toValue(url), attempt], async ([path], _previous, onCleanup) => {
    silentController?.abort()
    silentController = null
    const controller = new AbortController()
    active = controller
    onCleanup(() => {
      controller.abort()
      silentController?.abort()
    })
    data.value = null
    error.value = null
    pending.value = true
    try {
      const result = await getJSON<T>(path, controller.signal)
      if (!controller.signal.aborted) data.value = result
    } catch (cause) {
      if (!controller.signal.aborted) {
        error.value = cause instanceof APIError ? cause : new APIError('连接中断，请检查网络后重试。', 0)
      }
    } finally {
      if (!controller.signal.aborted) pending.value = false
    }
  }, { immediate: true })

  return { data, error, pending, reload: () => { attempt.value++ }, silentReload, cancelSilent }
}
