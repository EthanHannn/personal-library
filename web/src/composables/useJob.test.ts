import { effectScope, nextTick, ref } from 'vue'
import { afterEach, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { useJob } from './useJob'

afterEach(() => { vi.useRealTimers(); vi.unstubAllGlobals() })

function result(status: string) {
  return Response.json({ id: 'one', status, kind: 'import' })
}

it('短时中断保留进度，只重试读取，完成后停止轮询', async () => {
  vi.useFakeTimers()
  const fetch = vi.fn().mockResolvedValueOnce(result('running'))
    .mockRejectedValueOnce(new TypeError()).mockResolvedValueOnce(result('completed'))
  vi.stubGlobal('fetch', fetch)
  const scope = effectScope()
  try {
    const job = scope.run(() => useJob(() => 'one'))!
    await flushPromises()
    await vi.advanceTimersByTimeAsync(3000)
    expect(job.data.value?.status).toBe('running')
    expect(job.error.value?.message).toContain('自动重试')
    window.dispatchEvent(new Event('online'))
    await flushPromises()
    expect(job.data.value?.status).toBe('completed')
    expect(job.error.value).toBeNull()
    await vi.advanceTimersByTimeAsync(30000)
    expect(fetch).toHaveBeenCalledTimes(3)
    for (const [, init] of fetch.mock.calls) expect(init.method ?? 'GET').toBe('GET')
  } finally { scope.stop() }
})

it('旧任务、失效会话和卸载后都不再刷新', async () => {
  const id = ref('one')
  let resolve!: (res: Response) => void
  const stalled = new Promise<Response>(done => { resolve = done })
  const fetch = vi.fn().mockReturnValueOnce(stalled).mockResolvedValueOnce(result('running'))
  vi.stubGlobal('fetch', fetch)
  const scope = effectScope()
  try {
    const job = scope.run(() => useJob(() => id.value))!
    id.value = 'two'
    await nextTick()
    resolve(result('completed'))
    await flushPromises()
    expect(job.data.value?.status).toBe('running')
    window.dispatchEvent(new Event('library:auth-lost'))
    window.dispatchEvent(new Event('online'))
    expect(job.data.value).toBeNull()
    expect(job.error.value?.status).toBe(401)
  } finally { scope.stop() }
  window.dispatchEvent(new Event('online'))
  expect(fetch).toHaveBeenCalledTimes(2)
})

it('连续错误只自动重试三次', async () => {
  vi.useFakeTimers()
  const fetch = vi.fn().mockRejectedValue(new TypeError())
  vi.stubGlobal('fetch', fetch)
  const scope = effectScope()
  try {
    const job = scope.run(() => useJob(() => 'one'))!
    await vi.advanceTimersByTimeAsync(60000)
    expect(fetch).toHaveBeenCalledTimes(4)
    expect(job.error.value?.message).not.toContain('自动')
  } finally { scope.stop() }
})
