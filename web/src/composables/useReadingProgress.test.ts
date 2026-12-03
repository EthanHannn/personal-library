import { effectScope } from 'vue'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { useReadingProgress } from './useReadingProgress'
import { claim, prepareMutation, saveDraft, updateLocal } from '../reader/localProgress'
import { deferred, position, response } from '../test/fixtures'
import type { Mutation } from '../api'

const scopes: ReturnType<typeof effectScope>[] = []
function setup(book: number) { const scope = effectScope(); scopes.push(scope); return scope.run(() => useReadingProgress(book))! }
afterEach(() => { for (const scope of scopes) scope.stop(); scopes.length = 0 })

describe('reading progress recovery', () => {
  it('does not save a zero position before restoration and keeps an offline mutation for retry', async () => {
    const fetch = vi.fn().mockRejectedValue(new TypeError('offline')); vi.stubGlobal('fetch', fetch)
    const p = setup(201)
    await p.start({ ...position(3, 0.8), revision: 4, updatedAt: 1 })
    p.capture(position(1, 0)); await p.flush()
    expect(fetch).not.toHaveBeenCalled()
    p.restored(position(3, 0.8)); p.capture(position(3, 0.9)); await p.flush()
    const request = JSON.parse(fetch.mock.calls[0][1].body) as Mutation
    expect(request.chapterIdx).toBe(3); expect(request.baseRevision).toBe(4)
    expect(p.message.value).toContain('本机位置已保留')
    fetch.mockResolvedValue(response({ progress: { ...position(3, 0.9), revision: 5, updatedAt: 2 } }))
    await p.flush()
    expect(JSON.parse(fetch.mock.calls[1][1].body)).toEqual(request)
    expect(p.local.value?.pending).toBeNull()
  })

  it('resolves a lost acknowledgement using the original mutation before comparing revisions', async () => {
    await claim(202, 'previous'); await saveDraft(202, 'previous', position(2))
    const pending = (await prepareMutation(202, 'previous')).pending!
    const fetch = vi.fn().mockResolvedValue(response({ progress: { ...position(2), revision: 1, updatedAt: 10 } })); vi.stubGlobal('fetch', fetch)
    const p = setup(202)
    const restored = await p.start({ ...position(2), revision: 1, updatedAt: 10 })
    expect(JSON.parse(fetch.mock.calls[0][1].body)).toEqual(pending)
    expect(p.conflict.value).toBeNull()
    expect(restored?.chapterIdx).toBe(2)
    expect(p.local.value?.pending).toBeNull()
  })

  it('shows both positions on conflict and rebases only after the user chooses local', async () => {
    const remote = { ...position(1, 0.1), revision: 9, updatedAt: 123 }
    const fetch = vi.fn().mockResolvedValue(response({ error: { code: 'progress_conflict', message: '选择位置' }, progress: remote }, 409)); vi.stubGlobal('fetch', fetch)
    const p = setup(203); await p.start(null); p.restored(position(3)); await p.flush()
    expect(p.conflict.value?.remote).toEqual(remote)
    expect(p.conflict.value?.local.chapterIdx).toBe(3)
    const previous = JSON.parse(fetch.mock.calls[0][1].body)
    await p.flush(); expect(fetch).toHaveBeenCalledTimes(1)
    await p.choose('local')
    fetch.mockResolvedValue(response({ progress: { ...position(3), revision: 10, updatedAt: 124 } }))
    await p.flush()
    const chosen = JSON.parse(fetch.mock.calls[1][1].body)
    expect(chosen.baseRevision).toBe(9); expect(chosen.chapterIdx).toBe(3)
    expect(chosen.mutationId).not.toBe(previous.mutationId)
  })

  it('retains pending data after 401 and never sends again until a new session is initialized', async () => {
    const fetch = vi.fn().mockResolvedValue(response({ error: { message: '请重新登录' } }, 401)); vi.stubGlobal('fetch', fetch)
    const p = setup(204); await p.start(null); p.restored(position(2)); await p.flush()
    expect(p.expired.value).toBe(true); expect(p.local.value?.pending?.chapterIdx).toBe(2)
    await p.flush(); expect(fetch).toHaveBeenCalledTimes(1)
  })

  it('keeps scrolling changes made while a request is in flight', async () => {
    const pending = deferred<Response>(); const fetch = vi.fn().mockReturnValue(pending.promise); vi.stubGlobal('fetch', fetch)
    const p = setup(205); await p.start(null); p.restored(position(1))
    const save = p.flush()
    await vi.waitFor(() => expect(fetch).toHaveBeenCalledOnce())
    p.capture(position(2)); await p.persist()
    pending.resolve(response({ progress: { ...position(1), revision: 1, updatedAt: 1 } })); await save
    expect(p.local.value?.draft?.chapterIdx).toBe(2)
  })

  it('requires a choice for legacy pending data when server progress exists', async () => {
    localStorage.setItem('zx_reading_206', JSON.stringify({ chapterIdx: 2, percent: 0.9, pending: true }))
    const p = setup(206)
    await p.start({ ...position(1), revision: 0, updatedAt: 1 })
    expect(p.conflict.value?.local.chapterIdx).toBe(2)
    expect(p.ready.value).toBe(false)
  })

  it('reports unavailable local storage without claiming that an unsaved position is safe', async () => {
    const fetch = vi.fn(); vi.stubGlobal('fetch', fetch)
    vi.spyOn(IDBDatabase.prototype, 'transaction').mockImplementation(() => { throw new DOMException('Storage blocked', 'SecurityError') })
    const p = setup(207)
    await p.start({ ...position(2), revision: 7, updatedAt: 1 })
    p.restored(position(2)); p.capture(position(3)); await p.flush()
    expect(p.writable.value).toBe(false)
    expect(p.message.value).toContain('无法在本机暂存')
    expect(fetch).not.toHaveBeenCalled()
  })

  it('silently aligns when opening an explicit chapter matching newer server progress despite a stale draft', async () => {
    await claim(208, 'old-tab')
    await saveDraft(208, 'old-tab', position(1, 0.2))
    await updateLocal(208, r => { r.revision = 2 })
    const remote = { ...position(4, 0.6), revision: 7, updatedAt: Date.now() }
    const p = setup(208)
    const restored = await p.start(remote, { explicitChapter: 4 })
    expect(p.conflict.value).toBeNull()
    expect(restored?.chapterIdx).toBe(4)
    expect(p.local.value?.draft).toBeNull()
    expect(p.local.value?.revision).toBe(7)
  })

  it('silently aligns without conflict when stale local draft already matches remote position', async () => {
    await claim(209, 'old-tab')
    await saveDraft(209, 'old-tab', position(3, 0.5))
    await updateLocal(209, r => { r.revision = 1 })
    const remote = { ...position(3, 0.5), revision: 5, updatedAt: Date.now() }
    const p = setup(209)
    const restored = await p.start(remote)
    expect(p.conflict.value).toBeNull()
    expect(restored?.chapterIdx).toBe(3)
    expect(p.local.value?.draft).toBeNull()
    expect(p.local.value?.revision).toBe(5)
  })

  it('silently adopts a newer server revision during revalidate when position already matches', async () => {
    const remote1 = { ...position(2, 0.5), revision: 3, updatedAt: 100 }
    const remote2 = { ...position(2, 0.5), revision: 6, updatedAt: 200 }
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(response({ progress: remote2 })))
    const p = setup(210)
    await p.start(remote1)
    p.restored(remote1)
    await p.revalidate()
    expect(p.conflict.value).toBeNull()
    expect(p.local.value?.revision).toBe(6)
    expect(p.ready.value).toBe(true)
  })

  it.each([
    { chapter: 8, percent: 0.2, newer: false, revision: 2 },
    { chapter: 8, percent: 0.2, newer: true, revision: 7 },
    { chapter: 4, percent: 0.9, newer: false, revision: 2 },
    { chapter: 1, percent: 0.2, newer: true, revision: 7 },
    { chapter: 4, percent: 0.6, newer: true, revision: 7 },
  ])('keeps the draft at chapter $chapter and $percent when opening the server chapter (newer=$newer, revision=$revision)', async ({ chapter, percent, newer, revision }) => {
    const draft = position(chapter, percent)
    const serverTime = Date.now()
    await claim(211, 'old-tab')
    await saveDraft(211, 'old-tab', draft)
    await updateLocal(211, r => { r.revision = revision; r.draftUpdatedAt = serverTime + (newer ? 1000 : -1000) })
    const remote = { ...position(4, 0.6), revision: 7, updatedAt: serverTime }
    const p = setup(211)
    await p.start(remote, { explicitChapter: 4 })
    expect(p.conflict.value).toMatchObject({ local: draft, remote })
    expect(p.local.value?.draft).toEqual(draft)
    expect(p.ready.value).toBe(false)
  })

  it('ignores a revision 1 revalidation response that arrives after a revision 2 save', async () => {
    const remote = { ...position(4), revision: 1, updatedAt: 100 }
    const saved = { ...position(8), revision: 2, updatedAt: 200 }
    const old = deferred<Response>()
    const fetch = vi.fn(async (_path: string, options?: RequestInit) => options?.method === 'PUT'
      ? response({ progress: saved }) : old.promise)
    vi.stubGlobal('fetch', fetch)
    const p = setup(212)
    await p.start(remote)
    p.restored(remote)
    const check = p.revalidate()
    expect(fetch).toHaveBeenCalledOnce()
    p.capture(saved)
    await p.flush()
    expect(p.local.value?.revision).toBe(2)
    old.resolve(response({ progress: remote }))
    await check
    expect(p.server.value).toEqual(saved)
    expect(p.conflict.value).toBeNull()
  })

  it('waits for an in-flight save before interpreting a newer revalidation response', async () => {
    const remote = { ...position(4), revision: 1, updatedAt: 100 }
    const saved = { ...position(8), revision: 2, updatedAt: 200 }
    const put = deferred<Response>()
    const get = deferred<Response>()
    const fetch = vi.fn(async (_path: string, options?: RequestInit) => options?.method === 'PUT' ? put.promise : get.promise)
    vi.stubGlobal('fetch', fetch)
    const p = setup(213)
    await p.start(remote)
    p.restored(remote)
    p.capture(saved)
    const save = p.flush()
    await vi.waitFor(() => expect(fetch).toHaveBeenCalledOnce())
    p.capture(position(9))
    const check = p.revalidate()
    get.resolve(response({ progress: saved }))
    await new Promise(resolve => setTimeout(resolve, 0))
    expect(p.conflict.value).toBeNull()
    put.resolve(response({ progress: saved }))
    await Promise.all([save, check])
    expect(p.server.value).toEqual(saved)
    expect(p.conflict.value).toBeNull()
  })

  it('stops replaying a rejected offline position across timer ticks and resumes at a new position', async () => {
    await claim(214, 'old-tab')
    const badPosition = position(3)
    await saveDraft(214, 'old-tab', badPosition)
    const pending = (await prepareMutation(214, 'old-tab')).pending!
    const fetch = vi.fn<(path: string, options: RequestInit) => Promise<Response>>()
      .mockResolvedValueOnce(response({ error: { code: 'invalid_cursor', message: '正文位置已失效' } }, 422))
    vi.stubGlobal('fetch', fetch)
    vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] })
    try {
      const p = setup(214)
      await p.start(null)
      expect(JSON.parse(fetch.mock.calls[0]![1].body as string)).toEqual(pending)
      expect(p.local.value?.pending).toEqual(pending)
      expect(p.message.value).toContain('正文位置已失效')
      scopes.at(-1)!.stop()

      const reopened = setup(214)
      expect(await reopened.start(null)).toEqual(badPosition)
      reopened.restored(badPosition)
      for (let i = 0; i < 3; i++) {
        await vi.advanceTimersByTimeAsync(7000)
        await reopened.flush()
      }
      expect(fetch).toHaveBeenCalledOnce()
      expect(reopened.message.value).toContain('正文位置已失效')
      expect(reopened.writable.value).toBe(true)

      const next = position(4, 0)
      fetch.mockResolvedValueOnce(response({ progress: { ...next, revision: 1, updatedAt: 100 } }))
      reopened.capture(next)
      await reopened.flush()
      expect(fetch).toHaveBeenCalledTimes(2)
      const replacement = JSON.parse(fetch.mock.calls[1]![1].body as string) as Mutation
      expect(replacement).toMatchObject(next)
      expect(replacement.mutationId).not.toBe(pending.mutationId)
      expect(reopened.local.value?.pending).toBeNull()
      expect(reopened.message.value).toBe('进度已同步')
    } finally {
      scopes.at(-1)?.stop()
      vi.useRealTimers()
    }
  })

  it('keeps the time unknown when a legacy pending request conflicts during replay', async () => {
    await claim(215, 'old-tab')
    await saveDraft(215, 'old-tab', position(5))
    await prepareMutation(215, 'old-tab')
    await updateLocal(215, r => { delete r.draftUpdatedAt })
    const remote = { ...position(2), revision: 3, updatedAt: Date.now() - 300000 }
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(response({ error: { code: 'progress_conflict', message: '选择位置' }, progress: remote }, 409)))
    const p = setup(215)
    await p.start(remote)
    expect(p.conflict.value).toMatchObject({ local: position(5), remote, localUpdatedAt: null })
  })
})
