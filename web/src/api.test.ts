import { expect, it, vi } from 'vitest'
import { APIError, requestAudio, requestJSON } from './api'
import { response } from './test/fixtures'

it.each([
  { name: '401', status: 401, reply: () => response({ error: { code: 'unauthorized', message: '请先登录' } }, 401) },
  { name: '403 forbidden', status: 403, reply: () => response({ error: { code: 'forbidden', message: '访问被拒绝' } }, 403) },
  { name: '403 in HTML', status: 403, reply: () => new Response('<h1>Forbidden</h1>', { status: 403, headers: { 'Content-Type': 'text/html' } }) },
])('dispatches auth loss for $name', async ({ status, reply }) => {
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(reply()))
  const dispatch = vi.spyOn(window, 'dispatchEvent')

  await expect(requestJSON('/api/v1/me')).rejects.toMatchObject({ status })
  expect(dispatch.mock.calls.map(([event]) => event.type)).toContain('library:auth-lost')
})

it('preserves the invalid_origin error without dispatching auth loss', async () => {
  const error = { code: 'invalid_origin', message: '请求来源不受信任' }
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(response({ error }, 403)))
  const dispatch = vi.spyOn(window, 'dispatchEvent')

  const request = requestJSON('/api/v1/me', { method: 'POST' })
  await expect(request).rejects.toBeInstanceOf(APIError)
  await expect(request).rejects.toMatchObject({ ...error, status: 403 })
  expect(dispatch.mock.calls.map(([event]) => event.type)).not.toContain('library:auth-lost')
})

it('returns MP3 audio and its cache status with the standard request options', async () => {
  const fetch = vi.fn().mockResolvedValue(new Response('ID3', {
    headers: { 'Content-Type': 'audio/mpeg', 'X-TTS-Cache': 'hit' },
  }))
  vi.stubGlobal('fetch', fetch)
  const { blob, cache } = await requestAudio('/api/v1/tts/synthesize', { method: 'POST', cache: 'reload' })
  expect(fetch).toHaveBeenCalledWith('/api/v1/tts/synthesize', {
    method: 'POST', credentials: 'same-origin', cache: 'no-store', redirect: 'error',
  })
  expect(blob.type).toBe('audio/mpeg')
  expect(await blob.text()).toBe('ID3')
  expect(cache).toBe('hit')
})

it.each(['text/html', 'application/json', 'audio/mpeg-other'])('rejects %s as a successful audio response', async type => {
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('body', { headers: { 'Content-Type': type } })))
  await expect(requestAudio('/tts')).rejects.toMatchObject({ status: 200, code: 'invalid_audio' })
})

it.each([
  [401, 'unauthenticated', true],
  [403, 'forbidden', true],
  [403, 'invalid_origin', false],
  [502, 'tts_upstream', false],
])('routes audio error %d %s through the shared authentication handling', async (status, code, authLost) => {
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(response({ error: { code, message: '失败' } }, status)))
  const dispatch = vi.spyOn(window, 'dispatchEvent')
  await expect(requestAudio('/tts')).rejects.toMatchObject({ status, code, message: '失败' })
  expect(dispatch.mock.calls.some(([event]) => event.type === 'library:auth-lost')).toBe(authLost)
})
