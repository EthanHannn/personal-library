import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import { expect, it, vi } from 'vitest'
import { response } from '../../test/fixtures'
import OnlineSearch from './OnlineSearch.vue'

const source = { id: 'searchable', enabled: true, config: { name: '测试书源', search: {} } }
const job = { id: 'search-job', kind: 'search', status: 'completed', input: { query: '测试小说' }, result: {
  searchCandidates: [{ title: '测试小说', author: '作者', sourceId: source.id, sourceName: source.config.name, sourceVersion: 1, url: 'https://example.test/book/1' }],
  searchSources: [{ id: source.id, name: source.config.name, count: 1 }],
}, nextAt: 0 }

async function render(path = '/search') {
  const router = createRouter({ history: createMemoryHistory(), routes: [
    { path: '/search', component: OnlineSearch }, { path: '/manage', component: { template: '<p>管理</p>' } },
  ] })
  await router.push(path); await router.isReady()
  const wrapper = mount(OnlineSearch, { global: { plugins: [router] } })
  await flushPromises()
  return { wrapper, router }
}

it('opens directly in search mode, shows results on this page and restores them from the URL', async () => {
  const fetch = vi.fn(async (path: string, options?: RequestInit) => {
    if (path === '/api/v1/manage/sources') return response({ sources: [source] })
    if (options?.method === 'POST') {
      expect(JSON.parse(options.body as string)).toEqual({ kind: 'search', input: { query: '测试小说', author: '', sourceIds: ['searchable'] } })
      return response(job, 202)
    }
    expect(path).toBe('/api/v1/manage/jobs/search-job')
    return response(job)
  })
  vi.stubGlobal('fetch', fetch)
  const { wrapper, router } = await render()
  try {
    expect(wrapper.find('input[type="url"]').exists()).toBe(false)
    await wrapper.get('input[placeholder]').setValue('测试小说')
    await wrapper.get('form').trigger('submit')
    await vi.waitFor(() => expect(wrapper.text()).toContain('选择此来源'))
    expect(router.currentRoute.value.fullPath).toBe('/search?job=search-job')
    expect(fetch.mock.calls.filter(([, options]) => options?.method === 'POST')).toHaveLength(1)
  } finally { wrapper.unmount() }
  const reopened = await render('/search?job=search-job')
  try {
    await vi.waitFor(() => expect(reopened.wrapper.text()).toContain('测试小说'))
    await reopened.wrapper.get('a[href="/search"]').trigger('click')
    await vi.waitFor(() => expect(reopened.wrapper.find('input[placeholder]').exists()).toBe(true))
    expect(reopened.wrapper.find('.search-results').exists()).toBe(false)
    expect(fetch.mock.calls.filter(([, options]) => options?.method === 'POST')).toHaveLength(1)
  } finally { reopened.wrapper.unmount() }
})

it('clears results and prevents collection when the session is lost', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => response(job)))
  const { wrapper } = await render('/search?job=search-job')
  try {
    await vi.waitFor(() => expect(wrapper.text()).toContain('选择此来源'))
    window.dispatchEvent(new Event('library:auth-lost'))
    await flushPromises()
    expect(wrapper.text()).toContain('重新登录')
    expect(wrapper.text()).not.toContain('测试小说')
    expect(wrapper.text()).not.toContain('选择此来源')
  } finally { wrapper.unmount() }
})
