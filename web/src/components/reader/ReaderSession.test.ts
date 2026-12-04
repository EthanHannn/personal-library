import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { defineComponent, h } from 'vue'
import { createMemoryHistory, createRouter, RouterView } from 'vue-router'
import { expect, it, vi } from 'vitest'
import ReaderSession from './ReaderSession.vue'
import { cloudTtsConfig, content, deferred, position, reading, response } from '../../test/fixtures'
import { updateLocal } from '../../reader/localProgress'

it.each(['success', 'stop', 'pause', 'back', 'manual', 'hidden', 'auth', 'disabled', 'error', 'partial'] as const)(
  'guards an automatic chapter handoff when the next chapter is %s',
  async scenario => {
    class Utterance { onend?: () => void; constructor(public text: string) {} }
    const speak = vi.fn<(utterance: Utterance) => void>()
    vi.stubGlobal('SpeechSynthesisUtterance', Utterance)
    vi.stubGlobal('speechSynthesis', {
      speak, cancel: vi.fn(), resume: vi.fn(), pause: vi.fn(),
      getVoices: () => [{ voiceURI: 'zh-test', name: '普通话', lang: 'zh-CN' }],
      addEventListener: vi.fn(), removeEventListener: vi.fn(),
    })
    const hidden = vi.spyOn(document, 'hidden', 'get').mockReturnValue(false)
    const index = ['success', 'stop', 'pause', 'back', 'manual', 'hidden', 'auth', 'disabled', 'error', 'partial'].indexOf(scenario)
    const bookId = 421 + index
    if (scenario === 'disabled') localStorage.setItem('library.reader.preferences.v1', JSON.stringify({ autoNextChapter: false }))
    const requestedSecond = vi.fn()
    const second = deferred<Response>()
    function chapterState(chapter: number, partial = false) {
      const original = reading(chapter)
      const book = { ...original.book, id: bookId }
      return { ...original, book, content: { ...content(chapter, `第${chapter}章正文`), book, blockStart: partial ? 10 : 0 },
        next: chapter === 1 ? original.next : null }
    }
    vi.stubGlobal('fetch', vi.fn(async (path: string, options?: RequestInit) => {
      if (path.endsWith('/tts/config')) return response({ enabled: false })
      if (options?.method === 'PUT') return response({ progress: { ...JSON.parse(String(options.body)), revision: 1, updatedAt: 124 } })
      if (path.includes('chapter=2')) {
        requestedSecond()
        return second.promise
      }
      return response(chapterState(path.includes('chapter=3') ? 3 : 1))
    }))
    const router = createRouter({ history: createMemoryHistory(), routes: [
      { path: '/read/:id', component: ReaderSession, props: route => ({ bookId: Number(route.params.id) }) },
      { path: '/book/:id', component: { render: () => null } },
    ] })
    await router.push(`/read/${bookId}?c=1`)
    const wrapper = mount(defineComponent({ setup: () => () => h(RouterView) }), { global: { plugins: [router] } })
    try {
      await vi.waitFor(() => expect(wrapper.get('h1').text()).toBe('第 1 章'))
      await wrapper.findAll('button').find(button => button.text() === '朗读')!.trigger('click')
      const play = wrapper.get('dialog button.primary')
      await vi.waitFor(() => expect(play.attributes('disabled')).toBeUndefined())
      await play.trigger('click')
      await wrapper.get('button[aria-label="关闭"]').trigger('click')
      expect(speak.mock.lastCall?.[0].text).toBe('第1章正文')
      speak.mock.lastCall?.[0].onend?.()
      if (scenario === 'disabled') {
        await flushPromises()
        expect(router.currentRoute.value.query.c).toBe('1')
        expect(speak).toHaveBeenCalledOnce()
        return
      }
      await vi.waitFor(() => expect(router.currentRoute.value.query.c).toBe('2'))
      await vi.waitFor(() => expect(requestedSecond).toHaveBeenCalled())
      expect(speak).toHaveBeenCalledOnce()
      if (scenario === 'stop') await wrapper.get('.tts-mini button[aria-label="停止"]').trigger('click')
      if (scenario === 'pause') await wrapper.get('.tts-mini button[aria-label="暂停加载"]').trigger('click')
      if (scenario === 'back') {
        router.back()
        await vi.waitFor(() => expect(router.currentRoute.value.query.c).toBe('1'))
      }
      if (scenario === 'manual') {
        await router.push(`/read/${bookId}?c=3`)
        await vi.waitFor(() => expect(wrapper.get('h1').text()).toBe('第 3 章'))
      }
      if (scenario === 'hidden') {
        hidden.mockReturnValue(true)
        document.dispatchEvent(new Event('visibilitychange'))
      }
      if (scenario === 'auth') window.dispatchEvent(new Event('library:auth-lost'))
      second.resolve(scenario === 'error'
        ? response({ error: { message: '章节读取失败' } }, 503)
        : response(chapterState(2, scenario === 'partial')))
      if (scenario === 'success') {
        await vi.waitFor(() => expect(speak.mock.calls.map(([utterance]) => utterance.text)).toEqual(['第1章正文', '第2章正文']))
        await flushPromises()
        expect(speak).toHaveBeenCalledTimes(2)
      } else {
        if (scenario === 'error') await vi.waitFor(() => expect(wrapper.text()).toContain('章节读取失败'))
        if (['pause', 'stop', 'hidden', 'partial'].includes(scenario)) {
          await vi.waitFor(() => expect(wrapper.get('h1').text()).toBe('第 2 章'))
        }
        await flushPromises()
        expect(speak).toHaveBeenCalledOnce()
      }
      expect(wrapper.text()).not.toMatch(/进度已恢复|进度已同步|等待同步/)
    } finally {
      wrapper.unmount()
      await updateLocal(bookId, () => {})
    }
  },
)

async function expectQuietRestore(wrapper: VueWrapper) {
  expect(wrapper.find('.reader-toolbar [role="status"]').exists()).toBe(false)
  expect(wrapper.text()).not.toMatch(/进度已恢复|进度已同步|等待同步|尚未同步/)
  await wrapper.findAll('button').find(button => button.text() === '设置')!.trigger('click')
  const details = wrapper.get('details.progress-details')
  expect((details.element as HTMLDetailsElement).open).toBe(false)
  expect(details.find('p').exists()).toBe(false)
  ;(details.element as HTMLDetailsElement).open = true
  await details.trigger('toggle')
  await vi.waitFor(() => expect(details.text()).toContain('进度已恢复'))
  await wrapper.get('button[aria-label="关闭"]').trigger('click')
  expect(wrapper.text()).not.toContain('进度已恢复')
}

it('updates the deep link to the chosen conflict position so a refresh keeps the chosen chapter', async () => {
  localStorage.setItem('zx_reading_302', JSON.stringify({ chapterIdx: 1, percent: 0.8, pending: true }))
  const remote = { ...position(2), revision: 9, updatedAt: 123 }
  vi.stubGlobal('fetch', vi.fn(async (path: string, options?: RequestInit) => {
    if (options?.method === 'PUT') return response({ progress: { ...JSON.parse(String(options.body)), revision: 10, updatedAt: 124 } })
    const chapter = path.includes('chapter=2') ? 2 : 1
    return response({ ...reading(chapter), progress: remote })
  }))
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/read/:id', component: ReaderSession, props: route => ({ bookId: Number(route.params.id) }) }] })
  await router.push('/read/302?c=1'); await router.isReady()
  const wrapper = mount(defineComponent({ setup: () => () => h(RouterView) }), { global: { plugins: [router] } })
  await vi.waitFor(() => expect(wrapper.text()).toContain('发现另一处阅读位置'))
  const remoteButton = wrapper.findAll('button').find(button => button.text().startsWith('服务端：'))!
  await remoteButton.trigger('click')
  await vi.waitFor(() => expect(router.currentRoute.value.query.c).toBe('2'))
  await vi.waitFor(() => expect(wrapper.get('h1').text()).toBe('第 2 章'))
  expect(wrapper.find('.conflict-actions').exists()).toBe(false)
  await expectQuietRestore(wrapper)
  wrapper.unmount()
  // Leaving deliberately flushes local progress. Let that durable operation
  // finish before the test environment removes its network mock.
  await vi.waitFor(async () => {
    const record = await updateLocal(302, () => {})
    expect(record.draft).toBeNull(); expect(record.pending).toBeNull()
  })
})

it.each(['browser', 'google'] as const)('starts %s speech at the first paragraph after replacing a full window', async engine => {
  class Utterance { onend?: () => void; constructor(public text: string) {} }
  const speak = vi.fn<(utterance: Utterance) => void>()
  vi.stubGlobal('SpeechSynthesisUtterance', Utterance)
  vi.stubGlobal('speechSynthesis', {
    speak, cancel: vi.fn(), resume: vi.fn(),
    getVoices: () => [{ voiceURI: 'zh-test', lang: 'zh-CN' }],
    addEventListener: vi.fn(), removeEventListener: vi.fn(),
  })
  const audio = {
    src: '',
    onended: null as (() => void) | null,
    play: vi.fn(async () => {}),
    pause: vi.fn(),
    load: vi.fn(),
    removeAttribute: vi.fn(),
  }
  const synthesized: string[] = []
  if (engine === 'google') {
    vi.stubGlobal('speechSynthesis', undefined)
    vi.stubGlobal('Audio', class { constructor() { return audio } })
    let clips = 0
    vi.spyOn(URL, 'createObjectURL').mockImplementation(() => `blob:reader-tts-${++clips}`)
    vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {})
    localStorage.setItem('library.reader.preferences.v1', JSON.stringify({ ttsEngine: 'google' }))
  }

  const firstParagraph = '甲'.repeat(175)
  const secondParagraph = '乙'.repeat(175)
  // 用空白填满窗口，旧块仍只有两段可朗读正文。
  const oldText = firstParagraph + '\n' + ' '.repeat(768 * 1024) + '\n' + secondParagraph
  const newText = '新块开头\n第二段\n第三段\n第四段\n第五段'
  const chapterEnd = oldText.length + newText.length
  const first = { ...content(1, oldText), blockEnd: oldText.length, chapterEnd, nextCursor: 'next-block' }
  const next = { ...content(1, newText), blockToken: 'next-block', blockStart: oldText.length, blockEnd: chapterEnd, chapterEnd }
  vi.stubGlobal('fetch', vi.fn(async (path: string, options?: RequestInit) => {
    if (path === '/api/v1/tts/config') return response(engine === 'google' ? cloudTtsConfig : { enabled: false })
    if (path === '/api/v1/tts/synthesize') {
      synthesized.push(JSON.parse(String(options?.body)).text)
      return new Response('ID3', { headers: { 'Content-Type': 'audio/mpeg' } })
    }
    if (options?.method === 'PUT') return response({ progress: { ...JSON.parse(String(options.body)), revision: 1, updatedAt: 124 } })
    if (path.includes('/content?cursor=next-block')) return response(next)
    return response({ ...reading(1), content: first, next: null })
  }))
  const router = createRouter({ history: createMemoryHistory(), routes: [
    { path: '/read/:id', component: ReaderSession, props: route => ({ bookId: Number(route.params.id) }) },
    { path: '/book/:id', component: { render: () => null } },
  ] })
  const bookId = engine === 'google' ? 308 : 307
  await router.push(`/read/${bookId}`); await router.isReady()
  const wrapper = mount(defineComponent({ setup: () => () => h(RouterView) }), { global: { plugins: [router] } })
  try {
    await vi.waitFor(() => expect(wrapper.get('h1').text()).toBe('第 1 章'))
    await wrapper.findAll('button').find(button => button.text() === '朗读')!.trigger('click')
    await wrapper.findAll('button').find(button => button.text() === (engine === 'google' ? '下一批' : '下一段'))!.trigger('click')
    if (engine === 'google') {
      await vi.waitFor(() => expect(audio.play).toHaveBeenCalledTimes(1))
      expect(synthesized).toEqual([secondParagraph])
      audio.onended?.()
      await vi.waitFor(() => expect(audio.play).toHaveBeenCalledTimes(2))
      expect(synthesized.slice(0, 2)).toEqual([secondParagraph, newText])
    } else {
      expect(speak.mock.lastCall?.[0].text).toBe(secondParagraph)
      speak.mock.lastCall?.[0].onend?.()
      await vi.waitFor(() => expect(speak.mock.lastCall?.[0].text).toBe('新块开头'))
    }
    expect(wrapper.text()).toContain(engine === 'google' ? '第 1 / 1 批' : '第 1 / 5 段')
  } finally {
    wrapper.unmount()
    await vi.waitFor(async () => {
      const record = await updateLocal(bookId, () => {})
      expect(record.draft).toBeNull(); expect(record.pending).toBeNull()
    })
  }
})

it('turns the reader into a Word document for work mode and leaves with Escape', async () => {
  const originalTitle = document.title
  vi.stubGlobal('fetch', vi.fn(async (_path: string, options?: RequestInit) => {
    if (options?.method === 'PUT') return response({ progress: { ...JSON.parse(String(options.body)), revision: 1, updatedAt: 124 } })
    return response({ ...reading(1), progress: null })
  }))
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/read/:id', component: ReaderSession, props: route => ({ bookId: Number(route.params.id) }) }] })
  await router.push('/read/304'); await router.isReady()
  const wrapper = mount(defineComponent({ setup: () => () => h(RouterView) }), { global: { plugins: [router] } })
  await vi.waitFor(() => expect(wrapper.get('h1').text()).toBe('第 1 章'))
  await wrapper.findAll('button').find(button => button.text() === '设置')!.trigger('click')
  await wrapper.get('input[aria-label="搬砖模式"]').setValue(true)
  await vi.waitFor(() => expect(wrapper.find('.work-chrome').exists()).toBe(true))
  expect(wrapper.get('.wm-filename').text()).toContain('工作总结.docx')
  expect(wrapper.get('.work-doc-title').text()).toContain('工作总结')
  expect(wrapper.get('.work-status').text()).toContain('字数：')
  expect(document.title).toContain('工作总结.docx - Word')
  await wrapper.get('button[aria-label="关闭"]').trigger('click')
  window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
  await vi.waitFor(() => expect(wrapper.find('.work-chrome').exists()).toBe(false))
  expect(wrapper.find('.reader-toolbar').exists()).toBe(true)
  expect(document.title).toBe(originalTitle)
  wrapper.unmount()
  await vi.waitFor(async () => {
    const record = await updateLocal(304, () => {})
    expect(record.draft).toBeNull(); expect(record.pending).toBeNull()
  })
})

it('retries a pending local position after a network failure without replacing it with the server opening', async () => {
  localStorage.setItem('zx_reading_303', JSON.stringify({ chapterIdx: 2, percent: 0.5, pending: true }))
  let attempts = 0
  vi.stubGlobal('fetch', vi.fn(async (path: string, options?: RequestInit) => {
    if (options?.method === 'PUT') return response({ progress: { ...JSON.parse(String(options.body)), revision: 1, updatedAt: 124 } })
    if (path.includes('chapter=2') && ++attempts === 1) return response({ error: { message: '测试网络中断' } }, 503)
    return response({ ...reading(path.includes('chapter=2') ? 2 : 1), progress: null })
  }))
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/read/:id', component: ReaderSession, props: route => ({ bookId: Number(route.params.id) }) }] })
  await router.push('/read/303'); await router.isReady()
  const wrapper = mount(defineComponent({ setup: () => () => h(RouterView) }), { global: { plugins: [router] } })
  await vi.waitFor(() => expect(wrapper.text()).toContain('测试网络中断'))
  await wrapper.findAll('button').find(button => button.text() === '重试恢复')!.trigger('click')
  await vi.waitFor(() => expect(wrapper.get('h1').text()).toBe('第 2 章'))
  await expectQuietRestore(wrapper)
  expect(attempts).toBe(2)
  wrapper.unmount()
  await vi.waitFor(async () => {
    const record = await updateLocal(303, () => {})
    expect(record.draft).toBeNull(); expect(record.pending).toBeNull()
  })
})

it('supports chapter-end navigation, immersive chrome toggling, and shelf toggling', async () => {
  const fetch = vi.fn(async (path: string, options?: RequestInit) => {
    if (path.endsWith('/shelf')) return response({ bookId: 305, inShelf: options?.method === 'PUT' })
    if (options?.method === 'PUT') return response({ progress: { ...JSON.parse(String(options.body)), revision: 1, updatedAt: 124 } })
    const chapter = path.includes('chapter=2') ? 2 : 1
    return response({ ...reading(chapter), progress: null })
  })
  vi.stubGlobal('fetch', fetch)
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/read/:id', component: ReaderSession, props: route => ({ bookId: Number(route.params.id) }) }] })
  await router.push('/read/305'); await router.isReady()
  const wrapper = mount(defineComponent({ setup: () => () => h(RouterView) }), { global: { plugins: [router] } })
  const prefetched = '/api/v1/books/305/reader?chapter=2'
  const shelf = () => wrapper.get('button.reader-shelf-toggle')
  try {
    await vi.waitFor(() => expect(wrapper.get('h1').text()).toBe('第 1 章'))
    expect(shelf().attributes('aria-pressed')).toBe('false')
    await vi.waitFor(() => expect(fetch).toHaveBeenCalledWith(prefetched, expect.anything()))
    await flushPromises()
    await shelf().trigger('click')
    await vi.waitFor(() => expect(shelf().text()).toContain('已在书架'))

    await wrapper.get('.reader-paper').trigger('click')
    expect(wrapper.get('.reader-toolbar').attributes('inert')).toBeDefined()
    await wrapper.get('.reader-paper').trigger('click')
    expect(wrapper.get('.reader-toolbar').attributes('inert')).toBeUndefined()

    await wrapper.get('.reader-end-nav button.primary').trigger('click')
    await vi.waitFor(() => expect(wrapper.get('h1').text()).toBe('第 2 章'))
    expect(fetch.mock.calls.filter(([path]) => path === prefetched)).toHaveLength(1)
    expect(shelf().text()).toContain('已在书架')

    await shelf().trigger('click')
    await vi.waitFor(() => expect(shelf().attributes('aria-pressed')).toBe('false'))
    await router.push('/read/305?c=1')
    await vi.waitFor(() => expect(wrapper.get('h1').text()).toBe('第 1 章'))
    await router.push('/read/305?c=2')
    await vi.waitFor(() => expect(wrapper.get('h1').text()).toBe('第 2 章'))
    expect(fetch.mock.calls.filter(([path]) => path === prefetched)).toHaveLength(1)
    expect(shelf().attributes('aria-pressed')).toBe('false')
  } finally {
    wrapper.unmount()
  }
  await vi.waitFor(async () => {
    const record = await updateLocal(305, () => {})
    expect(record.draft).toBeNull()
    expect(record.pending).toBeNull()
  })
})

it('cancels cloud speech before awaiting the chapter-start reload', async () => {
  const headState = reading(2)
  const tailContent = {
    ...content(2, '后半段正文。\n最后一段。'),
    blockToken: 'block-2-tail',
    blockStart: 500,
    blockEnd: 1000,
    chapterStart: 0,
    chapterEnd: 1000,
  }
  const tailState = {
    ...headState,
    content: tailContent,
    progress: {
      chapterIdx: 2,
      percent: 0.6,
      contentVersion: 'v'.repeat(64),
      anchor: { block: 'block-2-tail', paragraph: 0, character: 0 },
      revision: 3,
      updatedAt: 1000,
    },
  }
  localStorage.setItem('library.reader.preferences.v1', JSON.stringify({ ttsEngine: 'google' }))
  vi.stubGlobal('speechSynthesis', undefined)
  const clip = deferred<Response>()
  const reload = deferred<Response>()
  const reloadStarted = vi.fn()
  const createURL = vi.spyOn(URL, 'createObjectURL')
  let speechSignal: AbortSignal | null | undefined
  vi.stubGlobal('fetch', vi.fn(async (path: string, options?: RequestInit) => {
    if (path === '/api/v1/tts/config') return response(cloudTtsConfig)
    if (path === '/api/v1/tts/synthesize') {
      speechSignal = options?.signal
      return clip.promise
    }
    if (options?.method === 'PUT') return response({ progress: { ...JSON.parse(String(options.body)), revision: 4, updatedAt: 1001 } })
    if (path.includes('chapter=2')) {
      reloadStarted(speechSignal?.aborted)
      return reload.promise
    }
    return response(tailState)
  }))
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/read/:id', component: ReaderSession, props: route => ({ bookId: Number(route.params.id) }) }] })
  await router.push('/read/306'); await router.isReady()
  const wrapper = mount(defineComponent({ setup: () => () => h(RouterView) }), { global: { plugins: [router] } })
  try {
    await vi.waitFor(() => expect(wrapper.find('.reader-block-start').exists()).toBe(true))
    expect(wrapper.text()).toContain('后半段正文。')
    await wrapper.findAll('button').find(button => button.text() === '朗读')!.trigger('click')
    const play = wrapper.get('dialog button.primary')
    expect(play.text()).toBe('开始朗读')
    await play.trigger('click')
    expect(play.text()).toBe('正在加载…')
    expect(speechSignal?.aborted).toBe(false)
    await wrapper.get('button[aria-label="关闭"]').trigger('click')
    await wrapper.get('.reader-block-start button').trigger('click')
    expect(reloadStarted).toHaveBeenCalledExactlyOnceWith(true)
    expect(speechSignal?.aborted).toBe(true)
    clip.resolve(new Response('ID3', { headers: { 'Content-Type': 'audio/mpeg' } }))
    await flushPromises()
    expect(createURL).not.toHaveBeenCalled()
    reload.resolve(response(headState))
    await vi.waitFor(() => expect(wrapper.find('.reader-block-start').exists()).toBe(false))
    expect(wrapper.text()).toContain('这是正文😀。')
  } finally {
    wrapper.unmount()
    await vi.waitFor(async () => {
      const record = await updateLocal(306, () => {})
      expect(record.draft).toBeNull(); expect(record.pending).toBeNull()
    })
  }
})
