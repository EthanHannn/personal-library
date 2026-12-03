import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import { expect, it, vi } from 'vitest'
import { deferred, response } from '../../test/fixtures'
import ImportForm from './ImportForm.vue'
import CollectForm from './CollectForm.vue'
import JobDetail from './JobDetail.vue'
import BookCover from '../book/BookCover.vue'
import type { Job, ManagedBook } from '../../manage'

const job: Job = { id: 'sample-job', kind: 'import', status: 'review', input: {}, result: { title: '测试书', author: '作者', file: { path: 'sample.txt', encoding: 'utf-8', size: 123 }, chapterCount: 2, words: 12, chapters: [{ idx: 1, title: '第一章' }], warnings: ['部分正文'] }, message: '', attempts: 1, nextAt: 0, createdAt: 1, updatedAt: 1 }

it('creates a preview without publishing and preserves metadata while filling missing text', async () => {
  const fetch = vi.fn(async () => response(job, 202)); vi.stubGlobal('fetch', fetch)
  const wrapper = mount(ImportForm, { props: { bookId: 42, initialTitle: '测试书', initialAuthor: '作者', metadata: { title: '测试书', author: '作者', tag1: '玄幻', tag2: '东方', intro: '已有简介' } } })
  try {
    await wrapper.get('select').setValue('path')
    await wrapper.get('input[placeholder]').setValue('新书/test.txt')
    await wrapper.get('form').trigger('submit')
    await vi.waitFor(() => expect(wrapper.emitted('created')).toHaveLength(1))
    const body = JSON.parse((fetch.mock.calls[0] as unknown as [string, RequestInit])[1].body as string)
    expect(body).toMatchObject({ kind: 'import', input: { bookId: 42, title: '测试书', tag1: '玄幻', intro: '已有简介', path: '新书/test.txt' } })
    expect(fetch).toHaveBeenCalledTimes(1)
  } finally { wrapper.unmount() }
})

it('uploads the chosen TXT and cover for preview without confirming publication', async () => {
  const fetch = vi.fn(async () => response({ ...job, status: 'queued' }, 202)); vi.stubGlobal('fetch', fetch)
  const wrapper = mount(ImportForm, { props: { initialTitle: '上传书', initialAuthor: '作者' } })
  try {
    const inputs = wrapper.findAll('input[type="file"]')
    const txt = new File(['第一章\n正文'], '小说.txt', { type: 'text/plain' })
    const cover = new File(['test-image'], '封面.png', { type: 'image/png' })
    Object.defineProperty(inputs[0]!.element, 'files', { value: [txt], configurable: true })
    Object.defineProperty(inputs[1]!.element, 'files', { value: [cover], configurable: true })
    await inputs[0]!.trigger('change'); await inputs[1]!.trigger('change')
    await wrapper.get('form').trigger('submit'); await flushPromises()
    expect(wrapper.emitted('created')).toHaveLength(1)
    expect(fetch).toHaveBeenCalledTimes(1)
    const [path, options] = fetch.mock.calls[0] as unknown as [string, RequestInit]
    expect(path).toBe('/api/v1/manage/uploads')
    const data = options.body as FormData
    expect(JSON.parse(data.get('metadata') as string)).toMatchObject({ title: '上传书', author: '作者', encoding: 'utf-8' })
    expect((data.get('txt') as File).name).toBe('小说.txt')
    expect((data.get('cover') as File).name).toBe('封面.png')
    expect(options.headers).toBeUndefined()
  } finally { wrapper.unmount() }
})

it.each(['upload', 'path'] as const)('sends only accepted metadata fields when filling missing text in %s mode', async mode => {
  const book: ManagedBook = { id: 42, title: '测试书', author: '作者', tag1: '玄幻', tag2: '东方', intro: '已有简介', status: 'APPROVED', hasContent: false, hasCover: true, updatedAt: 123 }
  const fetch = vi.fn(async (_path: string, _options: RequestInit) => response(job, 202))
  vi.stubGlobal('fetch', fetch)
  const wrapper = mount(ImportForm, { props: { bookId: book.id, metadata: book } })
  try {
    const path = '新书/test.txt'
    await wrapper.get('select').setValue(mode)
    if (mode === 'upload') {
      const input = wrapper.get('input[type="file"]')
      Object.defineProperty(input.element, 'files', { value: [new File(['正文'], 'test.txt')] })
      await input.trigger('change')
    } else {
      await wrapper.get('input[placeholder]').setValue(path)
    }
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(wrapper.emitted('created')).toHaveLength(1)
    expect(fetch).toHaveBeenCalledOnce()
    const [url, { body }] = fetch.mock.calls[0]!
    const expected = { bookId: 42, title: '测试书', author: '作者', tag1: '玄幻', tag2: '东方', intro: '已有简介', encoding: 'utf-8' }
    if (mode === 'upload') {
      expect(url).toBe('/api/v1/manage/uploads')
      expect(JSON.parse((body as FormData).get('metadata') as string)).toEqual(expected)
    } else {
      expect(url).toBe('/api/v1/manage/jobs')
      expect(JSON.parse(body as string)).toEqual({ kind: 'import', input: { ...expected, path } })
    }
  } finally { wrapper.unmount() }
})

it('keeps an oversized TXT local and makes no upload request', async () => {
  const fetch = vi.fn(); vi.stubGlobal('fetch', fetch)
  const wrapper = mount(ImportForm, { props: { initialTitle: '书' } })
  try {
    const input = wrapper.get('input[type="file"]')
    const txt = new File(['a'], 'large.txt')
    Object.defineProperty(txt, 'size', { value: 513 * 1024 * 1024 })
    Object.defineProperty(input.element, 'files', { value: [txt] })
    await input.trigger('change'); await wrapper.get('form').trigger('submit')
    expect(wrapper.get('[role="alert"]').text()).toContain('512 MiB')
    expect(fetch).not.toHaveBeenCalled()
  } finally { wrapper.unmount() }
})

it('does not offer paid crawling and preserves a failed collection request for explicit retry', async () => {
  let calls = 0; vi.stubGlobal('fetch', vi.fn(async (path: string) => path === '/api/v1/manage/sources' ? response({ sources: [{ id: 'qidian', version: 1, enabled: true, config: { name: '起点', group: '男频', baseUrl: 'https://www.qidian.com/' } }], templates: [] }) : ++calls === 1 ? response({ error: { message: '暂时不可用' } }, 503) : response({ ...job, kind: 'collect', status: 'queued' }, 202)))
  const wrapper = mount(CollectForm)
  try {
    await flushPromises()
    expect(wrapper.text()).toContain('付费章节不采集')
    await wrapper.get('input[type="url"]').setValue('https://www.qidian.com/book/123/')
    await wrapper.get('form').trigger('submit'); await flushPromises()
    expect(wrapper.text()).toContain('暂时不可用')
    expect(wrapper.emitted('created')).toBeUndefined()
    await wrapper.findAll('button').find(b => b.text() === '重试')!.trigger('click')
    await vi.waitFor(() => expect(wrapper.emitted('created')).toHaveLength(1))
  } finally { wrapper.unmount() }
})

it('requires confirmation of a preview and clears it on authentication loss', async () => {
  const pending = deferred<Response>()
  vi.stubGlobal('fetch', vi.fn(async (_path: string, options?: RequestInit) => options?.method === 'POST' ? pending.promise : response(job)))
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:pathMatch(.*)*', component: { template: '<p />' } }] }); await router.push('/manage'); await router.isReady()
  const wrapper = mount(JobDetail, { props: { id: job.id }, global: { plugins: [router] } })
  try {
    await vi.waitFor(() => expect(wrapper.text()).toContain('确认入库'))
    expect(wrapper.text()).toContain('部分正文')
    await wrapper.findAll('button').find(b => b.text() === '确认入库')!.trigger('click')
    expect(wrapper.findAll('button').find(b => b.text() === '确认入库')!.attributes('disabled')).toBeDefined()
    pending.resolve(response({ error: { message: '登录失效' } }, 401))
    await vi.waitFor(() => expect(wrapper.text()).toContain('重新登录'))
    expect(wrapper.text()).not.toContain('测试书')
    expect(wrapper.text()).not.toContain('确认入库')
  } finally { wrapper.unmount() }
})

it('uses local real covers and falls back when the asset is unavailable', async () => {
  const wrapper = mount(BookCover, { props: { title: '书名', src: '/api/v1/books/42/cover' } })
  try {
    expect(wrapper.get('img').attributes('src')).toBe('/api/v1/books/42/cover')
    await wrapper.get('img').trigger('error')
    expect(wrapper.find('img').exists()).toBe(false)
    expect(wrapper.text()).toContain('书名')
    await wrapper.setProps({ src: '/api/v1/books/43/cover' })
    expect(wrapper.find('img').exists()).toBe(true)
  } finally { wrapper.unmount() }
})

it('auto-detects GB18030 vs UTF-8 encoding when selecting a TXT file', async () => {
  vi.stubGlobal('fetch', vi.fn())
  const wrapper = mount(ImportForm)
  try {
    const input = wrapper.get('input[type="file"]')
    const gbkBytes = new Uint8Array([0xb5, 0xda, 0xd2, 0xbb, 0xd5, 0xc2]) // "第一章" in GB18030/GBK (invalid UTF-8)
    const gbkFile = new File([gbkBytes], '老书.txt', { type: 'text/plain' })
    Object.defineProperty(gbkFile, 'slice', { value: () => ({ arrayBuffer: async () => gbkBytes.buffer }) })
    Object.defineProperty(input.element, 'files', { value: [gbkFile], configurable: true })
    await input.trigger('change')
    await flushPromises()
    expect(wrapper.text()).toContain('GB18030')
    expect((wrapper.findAll('select')[1]!.element as HTMLSelectElement).value).toBe('gb18030')
  } finally { wrapper.unmount() }
})
