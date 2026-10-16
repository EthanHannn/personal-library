import { flushPromises, mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import ChapterDrawer from './ChapterDrawer.vue'
import { deferred, response } from '../../test/fixtures'

function mockDirectory() {
  const fetch = vi.fn(async (path: string) => {
    const url = new URL(path, 'https://test.local')
    const after = Number(url.searchParams.get('after'))
    const search = url.searchParams.get('q')
    // Search cursors are chapter IDs, not multiples of the page size.
    const indices = search ? (after === 0 ? [7, 203] : [205, 900]) : Array.from({ length: Math.min(100, 12000 - after) }, (_, i) => after + i + 1)
    return response({ chapters: indices.map(idx => ({ idx, title: `章节 ${idx}` })), nextAfter: search ? (after === 0 ? 203 : null) : after + 100 < 12000 ? after + 100 : null })
  })
  vi.stubGlobal('fetch', fetch)
  return fetch
}
const render = () => mount(ChapterDrawer, { props: { bookId: 42, current: 5050, total: 12000 } })

it('opens at the current page, keeps long directories bounded, and validates a collapsed chapter jump', async () => {
  const fetch = mockDirectory()
  const wrapper = render()
  try {
    await flushPromises()
    expect(fetch.mock.calls[0]![0]).toContain('after=5000')
    expect(wrapper.findAll('[role=option]').length).toBeLessThanOrEqual(12)
    expect(wrapper.get('[aria-selected=true]').text()).toContain('5050')
    expect(wrapper.get('.page-indicator').text()).toBe('第 51 / 120 页')
    expect(wrapper.find('input[type=number]').exists()).toBe(false)
    await wrapper.findAll('button').find(button => button.text() === '跳章')!.trigger('click')
    await wrapper.get('input[type=number]').setValue(12001)
    await wrapper.get('.chapter-jump').trigger('submit')
    expect(wrapper.emitted('navigate')).toBeUndefined()
    expect(wrapper.get('[role=alert]').text()).toContain('1–12000')
    await wrapper.get('input[type=number]').setValue(9999)
    await wrapper.get('.chapter-jump').trigger('submit')
    expect(wrapper.emitted('navigate')?.[0]).toEqual([9999])
  } finally { wrapper.unmount() }
})

it('pages forward and back, retains search cursors, and returns to the current chapter', async () => {
  const fetch = mockDirectory()
  const wrapper = render()
  const click = async (label: string) => {
    await wrapper.findAll('button').find(button => button.text() === label)!.trigger('click')
    await flushPromises()
  }
  try {
    await flushPromises()
    await click('下一页')
    expect(wrapper.get('.page-indicator').text()).toBe('第 52 / 120 页')
    expect(fetch.mock.calls.at(-1)![0]).toContain('after=5100')
    await click('上一页')
    expect(wrapper.get('[aria-selected=true]').text()).toContain('5050')
    await wrapper.get('input[type=search]').setValue('番外')
    await wrapper.get('.directory-search').trigger('submit')
    await flushPromises()
    expect(fetch.mock.calls.at(-1)![0]).toContain('after=0&q=%E7%95%AA%E5%A4%96')
    expect(wrapper.get('.page-indicator').text()).toBe('第 1 页')
    expect(wrapper.findAll('button').find(button => button.text() === '上一页')!.attributes('disabled')).toBeDefined()
    await click('下一页')
    expect(fetch.mock.calls.at(-1)![0]).toContain('after=203')
    expect(wrapper.get('.page-indicator').text()).toBe('第 2 页')
    expect(wrapper.findAll('button').find(button => button.text() === '下一页')!.attributes('disabled')).toBeDefined()
    await click('上一页')
    expect(fetch.mock.calls.at(-1)![0]).toContain('after=0')
    await click('当前章')
    expect(wrapper.get('.page-indicator').text()).toBe('第 51 / 120 页')
    expect((wrapper.get('input[type=search]').element as HTMLInputElement).value).toBe('')
    expect(wrapper.get('[aria-selected=true]').text()).toContain('5050')
  } finally { wrapper.unmount() }
})

it('keeps keyboard focus inside the virtual window and activates the intended chapter', async () => {
  mockDirectory()
  const wrapper = render()
  try {
    await flushPromises()
    const list = wrapper.get('[role=listbox]')
    await list.trigger('keydown', { key: 'End' })
    const activeId = list.attributes('aria-activedescendant')
    expect(wrapper.get(`[id="${activeId}"]`).text()).toContain('5100')
    await list.trigger('keydown', { key: 'Enter' })
    expect(wrapper.emitted('navigate')?.at(-1)).toEqual([5100])
    await list.trigger('keydown', { key: 'Home' })
    await list.trigger('keydown', { key: 'ArrowDown' })
    await list.trigger('keydown', { key: ' ' })
    expect(wrapper.emitted('navigate')?.at(-1)).toEqual([5002])
  } finally { wrapper.unmount() }
})

it('ignores a late search result and clears chapter titles after session loss', async () => {
  const late = deferred<Response>()
  let signal: AbortSignal | null | undefined
  const fetch = vi.fn(async (path: string, options?: RequestInit) => {
    if (new URL(path, 'https://test.local').searchParams.get('q')) { signal = options?.signal; return late.promise }
    return response({ chapters: [{ idx: 5050, title: '当前章节' }], nextAfter: null })
  })
  vi.stubGlobal('fetch', fetch)
  const wrapper = render()
  try {
    await flushPromises()
    await wrapper.get('input[type=search]').setValue('迟到的搜索')
    await wrapper.get('.directory-search').trigger('submit')
    await flushPromises()
    expect(wrapper.findAll('[role=option]')).toHaveLength(0)
    window.dispatchEvent(new Event('library:auth-lost'))
    await flushPromises()
    expect(signal?.aborted).toBe(true)
    late.resolve(response({ chapters: [{ idx: 1, title: '旧的私人章节' }], nextAfter: null }))
    await flushPromises()
    expect(wrapper.text()).toContain('重新登录')
    expect(wrapper.text()).not.toContain('旧的私人章节')
    expect(wrapper.text()).not.toContain('当前章节')
    expect(wrapper.findAll('[role=option]')).toHaveLength(0)
  } finally { wrapper.unmount() }
})
