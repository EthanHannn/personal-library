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

it('prefills query/author from book backfill link and passes bookId to collect', async () => {
  const backfillJob = {
    ...job,
    id: 'backfill-search',
    result: {
      searchCandidates: [{ title: '缺正文书', author: '作者乙', sourceId: source.id, sourceName: source.config.name, sourceVersion: 1, url: 'https://example.test/book/9', libraryBookId: 88, libraryHasContent: false }],
      searchSources: [{ id: source.id, name: source.config.name, count: 1 }],
    },
  }
  const fetch = vi.fn(async (path: string, options?: RequestInit) => {
    if (path === '/api/v1/manage/sources') return response({ sources: [source] })
    if (options?.method === 'POST') {
      const body = JSON.parse(options.body as string)
      if (body.kind === 'search') return response(backfillJob, 202)
      expect(body).toMatchObject({ kind: 'collect', input: { bookId: 88, sourceId: source.id } })
      return response({ id: 'collect-88', kind: 'collect' }, 202)
    }
    return response(backfillJob)
  })
  vi.stubGlobal('fetch', fetch)
  const { wrapper, router } = await render('/search?q=%E7%BC%BA%E6%AD%A3%E6%96%87%E4%B9%A6&author=%E4%BD%9C%E8%80%85%E4%B9%99&bookId=88')
  try {
    expect(wrapper.text()).toContain('正在为书库作品 #88 补充缺失正文')
    const inputs = wrapper.findAll('input')
    expect((inputs[0]!.element as HTMLInputElement).value).toBe('缺正文书')
    expect((inputs[1]!.element as HTMLInputElement).value).toBe('作者乙')
    await wrapper.get('form').trigger('submit')
    await vi.waitFor(() => expect(wrapper.text()).toContain('书库缺正文 · 可补充'))
    expect(router.currentRoute.value.fullPath).toBe('/search?job=backfill-search&bookId=88')
    await wrapper.findAll('button').find(b => b.text() === '选择此来源')!.trigger('click')
    expect(wrapper.text()).toContain('将补充至书库作品 #88')
    await wrapper.get('form.selection').trigger('submit')
    await flushPromises()
    expect(router.currentRoute.value.fullPath).toBe('/search?job=collect-88')
  } finally { wrapper.unmount() }
})
