import { flushPromises, mount } from '@vue/test-utils'
import { computed, defineComponent, shallowRef } from 'vue'
import { beforeEach, expect, it, vi } from 'vitest'
import { useReaderTts } from './useReaderTts'
import type { ContinueBlockResult } from './useReaderTts'
import type { TtsConfig } from '../api'
import { paragraphs } from '../reader/text'
import { cloudTtsConfig, content, deferred, response } from '../test/fixtures'
import { defaultPreferences } from '../reader/themes'
import type { Preferences } from '../reader/themes'

beforeEach(() => {
  vi.stubGlobal('fetch', vi.fn(async () => response({ enabled: false })))
})

it('ignores stale speech callbacks, pauses/resumes, highlights paragraphs and releases the engine', () => {
  class Utterance { onstart?: () => void; onend?: () => void; onerror?: (event: { error: string }) => void; constructor(public text: string) {} }
  const engine = { cancel: vi.fn(), pause: vi.fn(), resume: vi.fn(), speak: vi.fn(), paused: true, getVoices: () => [{ voiceURI: 'zh-test', name: '中文', lang: 'zh-CN' }], addEventListener: vi.fn(), removeEventListener: vi.fn() }
  vi.stubGlobal('SpeechSynthesisUtterance', Utterance); vi.stubGlobal('speechSynthesis', engine)
  const follow = vi.fn()
  let tts!: ReturnType<typeof useReaderTts>
  const wrapper = mount(defineComponent({ setup() { tts = useReaderTts(computed(() => paragraphs(content())), shallowRef({ ...defaultPreferences }), follow); return () => null } }))
  tts.start(0)
  const first = engine.speak.mock.calls[0][0] as Utterance
  first.onstart?.(); expect(follow).toHaveBeenCalledWith(0)
  tts.toggle(); expect(tts.status.value).toBe('paused'); expect(engine.pause).toHaveBeenCalledOnce()
  tts.toggle(); expect(tts.status.value).toBe('playing')
  tts.start(1)
  const second = engine.speak.mock.calls[1][0] as Utterance
  first.onend?.(); expect(engine.speak).toHaveBeenCalledTimes(2)
  second.onstart?.(); expect(follow).toHaveBeenLastCalledWith(1)
  second.onerror?.({ error: 'audio-busy' })
  expect(tts.status.value).toBe('idle'); expect(tts.error.value).toContain('检查设备音色')
  window.dispatchEvent(new Event('library:auth-lost'))
  expect(tts.status.value).toBe('idle')
  second.onend?.(); expect(engine.speak).toHaveBeenCalledTimes(2)
  wrapper.unmount()
  expect(engine.removeEventListener).toHaveBeenCalledWith('voiceschanged', expect.any(Function))
})

it('reports missing device voices without starting a silent sequence', () => {
  const engine = { cancel: vi.fn(), resume: vi.fn(), speak: vi.fn(), getVoices: () => [], addEventListener: vi.fn(), removeEventListener: vi.fn() }
  vi.stubGlobal('SpeechSynthesisUtterance', class {}); vi.stubGlobal('speechSynthesis', engine)
  let tts!: ReturnType<typeof useReaderTts>
  const wrapper = mount(defineComponent({ setup() { tts = useReaderTts(computed(() => paragraphs(content())), shallowRef({ ...defaultPreferences }), () => {}); return () => null } }))
  tts.start(); expect(tts.error.value).toContain('可用音色'); expect(engine.speak).not.toHaveBeenCalled()
  wrapper.unmount()
})

it('continues at the next block and respects a pause while that block is loading', async () => {
  class Utterance { onend?: () => void; constructor(public text: string) {} }
  const engine = { cancel: vi.fn(), pause: vi.fn(), resume: vi.fn(), speak: vi.fn(), paused: true, getVoices: () => [{ voiceURI: 'zh', lang: 'zh-CN' }], addEventListener: vi.fn(), removeEventListener: vi.fn() }
  vi.stubGlobal('SpeechSynthesisUtterance', Utterance); vi.stubGlobal('speechSynthesis', engine)
  const more = deferred<ContinueBlockResult>()
  const list = shallowRef(paragraphs(content(1, '第一块')))
  let tts!: ReturnType<typeof useReaderTts>
  const wrapper = mount(defineComponent({ setup() { tts = useReaderTts(list, shallowRef({ ...defaultPreferences }), () => {}, () => more.promise); return () => null } }))
  tts.start(); (engine.speak.mock.calls[0][0] as Utterance).onend?.()
  tts.toggle(); expect(tts.status.value).toBe('paused')
  list.value = [...list.value, ...paragraphs(content(1, '第二块'))]
  more.resolve({ kind: 'loaded', nextIndex: 1 }); await more.promise; await Promise.resolve()
  expect(engine.speak).toHaveBeenCalledOnce()
  tts.toggle(); expect((engine.speak.mock.calls[1][0] as Utterance).text).toBe('第二块')
  wrapper.unmount()
})

function mp3() {
  return new Response('ID3', { headers: { 'Content-Type': 'audio/mpeg', 'X-TTS-Cache': 'miss' } })
}

async function mountCloud(options: {
  list?: ReturnType<typeof paragraphs>
  synthesize?: (options: RequestInit) => Promise<Response>
  continueBlock?: () => Promise<ContinueBlockResult>
  config?: TtsConfig
  onChapterEnd?: () => void
  play?: () => Promise<void>
} = {}) {
  const list = shallowRef(options.list ?? cloudParagraphs('甲', '乙', '丙', '丁'))
  const preferences = shallowRef<Preferences>({ ...defaultPreferences, ttsEngine: 'google' })
  const follow = vi.fn()
  const synthesize = vi.fn(options.synthesize ?? (async () => mp3()))
  const instances: AudioStub[] = []
  class AudioStub {
    currentTime = 0
    src = ''
    playbackRate = 1
    defaultPlaybackRate = 1
    preservesPitch = false
    onended: (() => void) | null = null
    onerror: (() => void) | null = null
    play = vi.fn(options.play ?? (async () => {}))
    pause = vi.fn()
    load = vi.fn()
    removeAttribute = vi.fn(() => { this.src = '' })
    constructor() { instances.push(this) }
  }
  const create = vi.spyOn(URL, 'createObjectURL').mockImplementation(() => `blob:tts-${create.mock.calls.length}`)
  const revoke = vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {})
  vi.stubGlobal('Audio', AudioStub)
  vi.stubGlobal('speechSynthesis', undefined)
  vi.spyOn(document, 'hidden', 'get').mockReturnValue(false)
  vi.stubGlobal('fetch', vi.fn(async (path: string, init: RequestInit) => {
    if (path === '/api/v1/tts/config') return response(options.config ?? cloudTtsConfig)
    if (path === '/api/v1/tts/synthesize') return synthesize(init)
    throw new Error(`Unexpected path ${path}`)
  }))
  let tts!: ReturnType<typeof useReaderTts>
  const wrapper = mount(defineComponent({
    setup() { tts = useReaderTts(list, preferences, follow, options.continueBlock, options.onChapterEnd); return () => null },
  }))
  await flushPromises()
  expect(tts.googleConfig.value.enabled).toBe(true)
  return { list, preferences, follow, synthesize, instances, create, revoke, wrapper, tts }
}

function cloudParagraphs(...labels: string[]) {
  return paragraphs(content(1, labels.map(label => label.repeat(210)).join('\n')))
}

it('reuses an in-flight prefetch and updates speed without additional synthesis', async () => {
  const next = deferred<Response>()
  const list = cloudParagraphs('甲', '乙')
  const synthesize = vi.fn().mockResolvedValueOnce(mp3()).mockReturnValueOnce(next.promise)
  const f = await mountCloud({ list, synthesize })
  try {
    f.tts.start(0)
    expect(f.tts.status.value).toBe('loading')
    expect(f.follow).not.toHaveBeenCalled()
    await flushPromises()
    expect(f.tts.status.value).toBe('playing')
    expect(f.follow).toHaveBeenCalledExactlyOnceWith(0)
    expect(f.instances).toHaveLength(1)
    expect(f.synthesize.mock.calls.map(([init]) => JSON.parse(init.body as string))).toEqual([
      { text: '甲'.repeat(210), voice: cloudTtsConfig.defaultVoice },
      { text: '乙'.repeat(210), voice: cloudTtsConfig.defaultVoice },
    ])
    const [audio] = f.instances
    f.preferences.value = { ...f.preferences.value, rate: 1.7 }
    expect(audio).toMatchObject({ playbackRate: 1.7, defaultPlaybackRate: 1.7, preservesPitch: true })
    expect(f.synthesize).toHaveBeenCalledTimes(2)
    audio.onended?.()
    expect(f.tts.status.value).toBe('loading')
    expect(f.synthesize.mock.calls[1][0].signal?.aborted).toBe(false)
    next.resolve(mp3())
    await flushPromises()
    expect(f.instances).toHaveLength(1)
    expect(audio.play).toHaveBeenCalledTimes(2)
    expect(audio.src).toBe('blob:tts-2')
    expect(f.revoke).toHaveBeenCalledExactlyOnceWith('blob:tts-1')
    expect(f.synthesize).toHaveBeenCalledTimes(2)
  } finally {
    f.wrapper.unmount()
  }
})

it('uses a direct gesture to resume an already fetched clip after NotAllowedError', async () => {
  const play = vi.fn<() => Promise<void>>()
    .mockRejectedValueOnce(new DOMException('Gesture required', 'NotAllowedError'))
    .mockResolvedValue(undefined)
  const f = await mountCloud({ list: paragraphs(content(1, '正文')), play })
  try {
    f.tts.start()
    await flushPromises()
    expect(f.tts.status.value).toBe('awaiting-gesture')
    expect(f.follow).not.toHaveBeenCalled()
    expect(f.revoke).not.toHaveBeenCalled()
    f.tts.toggle()
    expect(play).toHaveBeenCalledTimes(2)
    await flushPromises()
    expect(f.tts.status.value).toBe('playing')
    expect(f.follow).toHaveBeenCalledExactlyOnceWith(0)
    expect(f.synthesize).toHaveBeenCalledTimes(1)
    expect(f.create).toHaveBeenCalledTimes(1)
  } finally {
    f.wrapper.unmount()
  }
})

it.each(['stop', 'pause', 'voice', 'engine', 'hidden', 'unmount'])('aborts pending prefetch on %s and drops unused audio', async action => {
  const waiting = deferred<Response>()
  const synthesize = vi.fn().mockResolvedValueOnce(mp3()).mockReturnValueOnce(waiting.promise)
  const f = await mountCloud({ synthesize })
  f.tts.start()
  await flushPromises()
  const signal = f.synthesize.mock.calls[1][0].signal
  expect(signal?.aborted).toBe(false)
  if (action === 'stop') f.tts.stop()
  else if (action === 'pause') f.tts.toggle()
  else if (action === 'voice') f.preferences.value = { ...f.preferences.value, googleVoice: cloudTtsConfig.voices[1].id }
  else if (action === 'engine') f.preferences.value = { ...f.preferences.value, ttsEngine: 'browser' }
  else if (action === 'unmount') f.wrapper.unmount()
  else {
    vi.spyOn(document, 'hidden', 'get').mockReturnValue(true)
    document.dispatchEvent(new Event('visibilitychange'))
  }
  expect(signal?.aborted).toBe(true)
  waiting.resolve(mp3())
  await flushPromises()
  expect(f.create).toHaveBeenCalledTimes(1)
  if (action === 'pause' || action === 'hidden') expect(f.tts.status.value).toBe('paused')
  else expect(f.tts.status.value).toBe('idle')
  if (action !== 'unmount') f.wrapper.unmount()
  expect(f.revoke).toHaveBeenCalledExactlyOnceWith('blob:tts-1')
})

it('waits until the end of the loaded window and continues at index zero after replacement', async () => {
  const next = deferred<ContinueBlockResult>()
  const continueBlock = vi.fn(() => next.promise)
  const f = await mountCloud({ list: paragraphs(content(1, '块一')), continueBlock })
  try {
    f.tts.start()
    await flushPromises()
    expect(f.synthesize).toHaveBeenCalledTimes(1)
    expect(continueBlock).not.toHaveBeenCalled()
    f.instances[0].onended?.()
    expect(continueBlock).toHaveBeenCalledTimes(1)
    f.list.value = paragraphs(content(1, '块二'))
    next.resolve({ kind: 'loaded', nextIndex: 0 })
    await flushPromises()
    expect(f.follow.mock.calls).toEqual([[0], [0]])
    expect(f.instances).toHaveLength(1)
    expect(JSON.parse(f.synthesize.mock.calls[1][0].body as string).text).toBe('块二')
  } finally {
    f.wrapper.unmount()
  }
})

it('fetches only the current segment with data saving enabled', async () => {
  Object.defineProperty(navigator, 'connection', { value: { saveData: true }, configurable: true })
  const f = await mountCloud()
  try {
    f.tts.start()
    await flushPromises()
    expect(f.tts.status.value).toBe('playing')
    expect(f.synthesize).toHaveBeenCalledTimes(1)
    f.instances[0].onended?.()
    await flushPromises()
    expect(f.follow.mock.calls).toEqual([[0], [1]])
    expect(f.synthesize).toHaveBeenCalledTimes(2)
  } finally {
    f.wrapper.unmount()
    Reflect.deleteProperty(navigator, 'connection')
  }
})

it('discards a pending prefetch when jumping manually to a different paragraph', async () => {
  const next = deferred<Response>()
  const synthesize = vi.fn().mockResolvedValueOnce(mp3()).mockReturnValueOnce(next.promise).mockResolvedValueOnce(mp3())
  const f = await mountCloud({ list: cloudParagraphs('甲', '乙', '丙'), synthesize })
  try {
    f.tts.start(0)
    await flushPromises()
    const prefetch = f.synthesize.mock.calls[1][0].signal
    expect(prefetch?.aborted).toBe(false)
    f.tts.start(2)
    expect(prefetch?.aborted).toBe(true)
    next.resolve(mp3())
    await flushPromises()
    expect(f.follow.mock.calls).toEqual([[0], [2]])
    expect(f.create).toHaveBeenCalledTimes(2)
    expect(f.revoke).toHaveBeenCalledExactlyOnceWith('blob:tts-1')
  } finally {
    f.wrapper.unmount()
  }
})

it('preloads the next two batches serially and swaps the active element without replaying stale callbacks', async () => {
  const firstPrefetch = deferred<Response>()
  const secondPrefetch = deferred<Response>()
  const synthesize = vi.fn().mockResolvedValueOnce(mp3()).mockReturnValueOnce(firstPrefetch.promise)
    .mockReturnValueOnce(secondPrefetch.promise).mockResolvedValue(mp3())
  const f = await mountCloud({ synthesize })
  try {
    f.tts.start()
    await flushPromises()
    const firstAudio = f.instances[0]
    const staleEnd = firstAudio.onended
    expect(f.synthesize).toHaveBeenCalledTimes(2)
    expect(f.instances).toHaveLength(1)
    firstPrefetch.resolve(mp3())
    await flushPromises()
    expect(f.synthesize).toHaveBeenCalledTimes(3)
    const [, secondAudio] = f.instances
    expect(secondAudio.src).toBe('blob:tts-2')
    expect(secondAudio.load).toHaveBeenCalledOnce()
    expect(secondAudio.play).not.toHaveBeenCalled()
    f.preferences.value = { ...f.preferences.value, rate: 1.25 }
    for (const instance of f.instances) {
      expect(instance).toMatchObject({ playbackRate: 1.25, defaultPlaybackRate: 1.25, preservesPitch: true })
    }
    secondPrefetch.resolve(mp3())
    await flushPromises()
    expect(f.synthesize).toHaveBeenCalledTimes(3)
    firstAudio.onended?.()
    expect(secondAudio.play).toHaveBeenCalledOnce()
    await flushPromises()
    expect(f.follow.mock.calls).toEqual([[0], [1]])
    expect(firstAudio.src).toBe('blob:tts-3')
    staleEnd?.()
    expect(f.tts.activeRange.value).toEqual({ start: 1, end: 1 })
    secondAudio.onended?.()
    await flushPromises()
    expect(f.follow.mock.calls).toEqual([[0], [1], [2]])
  } finally {
    f.wrapper.unmount()
  }
  expect(f.revoke.mock.calls.flat().sort()).toEqual(f.create.mock.results.map(result => result.value).sort())
})

it('reuses a standby Blob on the unlocked element and keeps it for a direct gesture when both attempts need permission', async () => {
  const denied = new DOMException('Gesture required', 'NotAllowedError')
  const play = vi.fn<() => Promise<void>>().mockResolvedValueOnce(undefined)
    .mockRejectedValueOnce(denied).mockRejectedValueOnce(denied).mockResolvedValue(undefined)
  const f = await mountCloud({ list: cloudParagraphs('甲', '乙'), play })
  try {
    f.tts.start()
    await flushPromises()
    const [previous, standby] = f.instances
    previous.onended?.()
    await flushPromises()
    expect(f.tts.status.value).toBe('awaiting-gesture')
    expect(f.create.mock.calls[2][0]).toBe(f.create.mock.calls[1][0])
    expect(standby.src).toBe('')
    expect(standby.removeAttribute).toHaveBeenCalledWith('src')
    expect(f.synthesize).toHaveBeenCalledTimes(2)
    f.tts.toggle()
    expect(play).toHaveBeenCalledTimes(4)
    await flushPromises()
    expect(f.tts.status.value).toBe('playing')
    expect(f.follow.mock.calls).toEqual([[0], [1]])
    expect(f.synthesize).toHaveBeenCalledTimes(2)
  } finally {
    f.wrapper.unmount()
  }
})

it('retains current time on pause and after releasing hidden-page sources', async () => {
  const f = await mountCloud({ list: cloudParagraphs('甲') })
  try {
    f.tts.start()
    await flushPromises()
    const [audio] = f.instances
    audio.currentTime = 8.5
    f.tts.toggle()
    expect(f.tts.status.value).toBe('paused')
    expect(audio.currentTime).toBe(8.5)
    expect(f.revoke).not.toHaveBeenCalled()
    f.tts.toggle()
    await flushPromises()
    const hidden = vi.spyOn(document, 'hidden', 'get').mockReturnValue(true)
    document.dispatchEvent(new Event('visibilitychange'))
    expect(f.revoke).toHaveBeenCalledExactlyOnceWith('blob:tts-1')
    audio.currentTime = 0
    hidden.mockReturnValue(false)
    f.tts.toggle()
    expect(audio.currentTime).toBe(8.5)
    await flushPromises()
    expect(f.tts.status.value).toBe('playing')
    expect(f.synthesize).toHaveBeenCalledTimes(1)
  } finally {
    f.wrapper.unmount()
  }
})

it('adds style only for capable voices and cancels the playing batch when the effective style changes', async () => {
  const voice = { id: 'gemini-flash:Aoede', tier: 'gemini-flash', supportsStyle: true, lang: 'cmn-CN', name: 'Aoede', microUsdPerChar: 150 } as const
  const f = await mountCloud({
    list: cloudParagraphs('甲', '乙'),
    config: { ...cloudTtsConfig, voices: [voice, ...cloudTtsConfig.voices], defaultVoice: voice.id,
      defaultStyle: 'story', styles: [{ id: 'story', name: '有声书', description: '' }, { id: 'calm', name: '舒缓睡前', description: '' }] },
  })
  try {
    f.tts.start()
    await flushPromises()
    expect(JSON.parse(String(f.synthesize.mock.calls[0][0].body))).toMatchObject({ voice: voice.id, style: 'story' })
    f.preferences.value = { ...f.preferences.value, ttsStyle: 'calm' }
    expect(f.tts.status.value).toBe('idle')
    expect(f.revoke).toHaveBeenCalledTimes(2)
    f.tts.start()
    await flushPromises()
    expect(JSON.parse(String(f.synthesize.mock.calls[2][0].body))).toMatchObject({ style: 'calm' })
    f.preferences.value = { ...f.preferences.value, googleVoice: cloudTtsConfig.defaultVoice }
    f.tts.start()
    await flushPromises()
    expect(JSON.parse(String(f.synthesize.mock.calls[4][0].body))).not.toHaveProperty('style')
    f.preferences.value = { ...f.preferences.value, ttsStyle: 'story' }
    expect(f.tts.status.value).toBe('playing')
    window.dispatchEvent(new Event('library:auth-lost'))
    expect(f.tts.status.value).toBe('idle')
    expect(f.create).toHaveBeenCalledTimes(f.revoke.mock.calls.length)
  } finally {
    f.wrapper.unmount()
  }
})

it('synthesizes with the default voice when the preferred Gemini voice is unavailable', async () => {
  const f = await mountCloud({ list: paragraphs(content(1, '正文')) })
  try {
    f.preferences.value = { ...f.preferences.value, googleVoice: 'gemini-pro:Charon', ttsStyle: 'calm' }
    f.tts.start()
    await flushPromises()
    expect(f.synthesize).toHaveBeenCalledOnce()
    expect(JSON.parse(String(f.synthesize.mock.calls[0][0].body))).toEqual({
      text: '正文', voice: cloudTtsConfig.defaultVoice,
    })
  } finally {
    f.wrapper.unmount()
  }
})

it('steps by Cloud batch even when several pieces share the same paragraph index', async () => {
  const f = await mountCloud({ list: paragraphs(content(1, '甲'.repeat(260) + '乙'.repeat(260) + '\n丙')) })
  try {
    f.tts.start()
    await flushPromises()
    f.tts.next()
    await flushPromises()
    expect(f.tts.stepIndex.value).toBe(1)
    expect(f.tts.activeRange.value).toEqual({ start: 0, end: 0 })
    expect(f.tts.currentIndex.value).toBe(0)
    f.tts.next()
    await flushPromises()
    expect(f.tts.currentIndex.value).toBe(1)
    f.tts.previous()
    await flushPromises()
    expect(f.tts.stepIndex.value).toBe(1)
    expect(f.tts.currentIndex.value).toBe(0)
  } finally {
    f.wrapper.unmount()
  }
})

it.each(['chapter-end', 'blocked', 'error'] as const)('handles %s independently after natural playback ends', async kind => {
  const onChapterEnd = vi.fn()
  const f = await mountCloud({ list: cloudParagraphs('甲'), continueBlock: async () => ({ kind }), onChapterEnd })
  try {
    f.tts.start()
    await flushPromises()
    f.instances[0].onended?.()
    await flushPromises()
    expect(onChapterEnd).toHaveBeenCalledTimes(kind === 'chapter-end' ? 1 : 0)
    expect(!!f.tts.error.value).toBe(kind === 'error')
  } finally {
    f.wrapper.unmount()
  }
})

it.each([
  ['tts_quota_exceeded', 429, '额度'],
  ['tts_busy', 429, '繁忙'],
  ['tts_upstream', 502, '网络'],
] as const)('stops cloud playback on %s with a useful message', async (code, status, message) => {
  const f = await mountCloud({ synthesize: async () => response({ error: { code } }, status) })
  try {
    f.tts.start()
    await flushPromises()
    expect(f.tts.status.value).toBe('idle')
    expect(f.tts.error.value).toContain(message)
    expect(f.follow).not.toHaveBeenCalled()
    expect(f.synthesize).toHaveBeenCalledTimes(1)
  } finally {
    f.wrapper.unmount()
  }
})
