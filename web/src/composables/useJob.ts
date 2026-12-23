import { onScopeDispose, shallowRef, watch } from 'vue'
import { APIError, getJSON } from '../api'
import type { Job } from '../manage'

export function useJob(id: () => string) {
  const data = shallowRef<Job | null>(null)
  const error = shallowRef<APIError | null>(null)
  const pending = shallowRef(false)
  let active: AbortController | null = null
  let timer: ReturnType<typeof setTimeout> | undefined
  let failures = 0
  let blocked = false

  function stop() {
    active?.abort()
    active = null
    clearTimeout(timer)
  }
  function lost() {
    blocked = true
    stop()
    data.value = null
    pending.value = false
    error.value = new APIError('登录已过期，请重新登录。', 401)
  }
  function running() {
    return data.value?.status === 'queued' || data.value?.status === 'running'
  }

  // 自动恢复仅限状态查询，创建、重试和确认任务均由用户显式操作。
  async function poll() {
    if (blocked) return
    stop()
    const key = id()
    const controller = new AbortController()
    active = controller
    const current = () => active === controller && key === id()
    pending.value = !data.value && !error.value
    try {
      const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(15000)])
      const job = await getJSON<Job>(`/api/v1/manage/jobs/${encodeURIComponent(key)}`, signal)
      if (!current()) return
      data.value = job
      error.value = null
      failures = 0
      if (running() && !document.hidden) timer = setTimeout(poll, job.kind === 'search' ? 1000 : 3000)
    } catch (cause) {
      if (!current()) return
      const status = cause instanceof APIError ? cause.status : 0
      if (status === 401 || status === 403) return lost()
      if (status === 0 || status === 408 || status >= 500) {
        const delay = [2000, 4000, 8000][failures++]
        if (delay && !document.hidden) timer = setTimeout(poll, delay)
        error.value = new APIError(delay ? '进度暂时无法更新，将自动重试。' : '进度暂时无法更新，请重试。', status)
      } else {
        failures = 0
        data.value = null
        error.value = cause as APIError
      }
    } finally {
      if (active === controller) {
        active = null
        pending.value = false
      }
    }
  }
  function reload() {
    failures = 0
    return poll()
  }
  function resume() {
    if (document.hidden) clearTimeout(timer)
    else if (!blocked && !active && (running() || failures)) void reload()
  }

  const listeners = new AbortController()
  window.addEventListener('library:auth-lost', lost, { signal: listeners.signal })
  window.addEventListener('online', resume, { signal: listeners.signal })
  document.addEventListener('visibilitychange', resume, { signal: listeners.signal })
  watch(id, () => {
    if (blocked) return
    data.value = null
    error.value = null
    void reload()
  }, { immediate: true })
  onScopeDispose(() => {
    blocked = true
    stop()
    listeners.abort()
  })
  return { data, error, pending, reload }
}
