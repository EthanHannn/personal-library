import { expect, it, vi } from 'vitest'
import { APIError, requestJSON } from './api'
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
