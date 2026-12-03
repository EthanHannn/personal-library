import { flushPromises, mount } from '@vue/test-utils'
import { computed, defineComponent, shallowRef } from 'vue'
import { beforeEach, expect, it, vi } from 'vitest'
import { useReaderTts } from './useReaderTts'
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
  const more = deferred<number | null>()
  const list = shallowRef(paragraphs(content(1, '第一块')))
  let tts!: ReturnType<typeof useReaderTts>
  const wrapper = mount(defineComponent({ setup() { tts = useReaderTts(list, shallowRef({ ...defaultPreferences }), () => {}, () => more.promise); return () => null } }))
  tts.start(); (engine.speak.mock.calls[0][0] as Utterance).onend?.()
  tts.toggle(); expect(tts.status.value).toBe('paused')
  list.value = [...list.value, ...paragraphs(content(1, '第二块'))]
  more.resolve(1); await more.promise; await Promise.resolve()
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
  continueBlock?: () => Promise<number | null>
  play?: () => Promise<void>
} = {}) {
  const list = shallowRef(options.list ?? paragraphs(content()))
  const preferences = shallowRef<Preferences>({ ...defaultPreferences, ttsEngine: 'google' })
  const follow = vi.fn()
  const synthesize = vi.fn(options.synthesize ?? (async () => mp3()))
  const instances: AudioStub[] = []
  class AudioStub {
    src = ''
    playbackRate = 1
    defaultPlaybackRate = 1
    preservesPitch = false
    onended: (() => void) | null = null
    onerror: (() => void) | null = null
    play = vi.fn(options.play ?? (async () => {}))
    pause = vi.fn()
    load = vi.fn()
    removeAttribute = vi.fn()
    constructor() { instances.push(this) }
  }
  const create = vi.spyOn(URL, 'createObjectURL').mockImplementation(() => `blob:tts-${create.mock.calls.length}`)
  const revoke = vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {})
  vi.stubGlobal('Audio', AudioStub)
  vi.stubGlobal('speechSynthesis', undefined)
  vi.spyOn(document, 'hidden', 'get').mockReturnValue(false)
  vi.stubGlobal('fetch', vi.fn(async (path: string, init: RequestInit) => {
    if (path === '/api/v1/tts/config') return response(cloudTtsConfig)
    if (path === '/api/v1/tts/synthesize') return synthesize(init)
    throw new Error(`Unexpected path ${path}`)
  }))
  let tts!: ReturnType<typeof useReaderTts>
  const wrapper = mount(defineComponent({
    setup() { tts = useReaderTts(list, preferences, follow, options.continueBlock); return () => null },
  }))
  await flushPromises()
  expect(tts.googleConfig.value.enabled).toBe(true)
  return { list, preferences, follow, synthesize, instances, create, revoke, wrapper, tts }
}

it('plays Google audio with one element, reuses in-flight prefetch and updates speed without synthesis', async () => {
  const next = deferred<Response>()
  const list = paragraphs(content(1, '甲'.repeat(180) + '乙'))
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
      { text: '甲'.repeat(180), voice: cloudTtsConfig.defaultVoice },
      { text: '乙', voice: cloudTtsConfig.defaultVoice },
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
  const next = deferred<number | null>()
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
    next.resolve(0)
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
  const f = await mountCloud({ list: paragraphs(content(1, '甲\n乙\n丙')), synthesize })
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
