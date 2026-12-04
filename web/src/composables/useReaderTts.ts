import { computed, onDeactivated, onMounted, onScopeDispose, shallowRef, watch } from 'vue'
import type { ShallowRef } from 'vue'
import { APIError, requestJSON } from '../api'
import type { TtsConfig } from '../api'
import type { Paragraph } from '../reader/text'
import type { Preferences } from '../reader/themes'
import { appendSpeechBatches, buildSpeechBatches } from '../reader/ttsBatch'
import type { SpeechBatch } from '../reader/ttsBatch'
import { googleStyle, googleVoice } from '../reader/ttsPreferences'
import { useGoogleTts } from './useGoogleTts'
import type { CloudBatch, TtsStatus } from './useGoogleTts'

export type ContinueBlockResult =
  | { kind: 'loaded'; nextIndex: number }
  | { kind: 'chapter-end' }
  | { kind: 'blocked' }
  | { kind: 'error' }

export function speechChunks(text: string): string[] {
  const chars = Array.from(text)
  const chunks: string[] = []
  let current = ''
  let size = 0
  for (const ch of chars) {
    current += ch; size++
    if (size >= 180 || (size >= 80 && /[。！？!?；;]/.test(ch))) { chunks.push(current); current = ''; size = 0 }
  }
  if (current) chunks.push(current)
  return chunks
}

export function useReaderTts(
  paragraphs: Readonly<ShallowRef<Paragraph[]>>,
  preferences: ShallowRef<Preferences>,
  follow: (index: number) => void,
  continueBlock?: (isCurrent: () => boolean) => Promise<ContinueBlockResult>,
  onChapterEnd?: () => void,
) {
  const supported = shallowRef(typeof speechSynthesis !== 'undefined' && typeof SpeechSynthesisUtterance !== 'undefined')
  const voices = shallowRef<SpeechSynthesisVoice[]>([])
  const googleConfig = shallowRef<TtsConfig>({ enabled: false })
  const usingGoogle = computed(() => preferences.value.ttsEngine === 'google' && googleConfig.value.enabled)
  const selectedVoice = computed(() => googleVoice(googleConfig.value, preferences.value.googleVoice))
  const voiceID = computed(() => selectedVoice.value?.id ?? '')
  const style = computed(() => googleStyle(googleConfig.value, selectedVoice.value, preferences.value.ttsStyle))
  const browserVoice = computed(() => voices.value.find(voice => voice.voiceURI === preferences.value.voice)
    ?? voices.value.find(voice => /^zh[-_]/i.test(voice.lang)) ?? voices.value[0])
  const voiceName = computed(() => usingGoogle.value
    ? selectedVoice.value?.name.split(/ · |（/)[0] ?? 'Google 语音'
    : browserVoice.value?.name ?? '浏览器语音')
  const status = shallowRef<TtsStatus>('idle')
  const currentIndex = shallowRef(0)
  const batchIndex = shallowRef(0)
  const activeRange = shallowRef<{ start: number; end: number } | null>(null)
  const batches = shallowRef<SpeechBatch[]>([])
  const stepIndex = computed(() => usingGoogle.value ? batchIndex.value : currentIndex.value)
  const stepCount = computed(() => usingGoogle.value ? batches.value.length : paragraphs.value.length)
  const error = shallowRef('')
  let generation = 0
  let utterance: SpeechSynthesisUtterance | null = null
  let paragraphChunks: string[] = []
  let chunkIndex = 0
  let queuedNext: { index: number; chunk: number } | null = null
  let awaitingBlock = false
  let configRequest: AbortController | undefined

  function cloudBatch(batch: SpeechBatch): CloudBatch {
    return { ...batch, voice: voiceID.value, style: style.value }
  }

  const cloud = useGoogleTts({
    status, preferences,
    ahead: key => batches.value[batchIndex.value]?.key === key
      ? batches.value.slice(batchIndex.value + 1, batchIndex.value + 3).map(cloudBatch) : [],
    onPlaying: batch => follow(batch.startIndex),
    onEnded: () => {
      if (batchIndex.value + 1 < batches.value.length) playBatch(batchIndex.value + 1)
      else void advanceBlock(generation)
    },
    onError: cause => {
      stop()
      const code = cause instanceof APIError ? cause.code : ''
      if (code === 'tts_quota_exceeded') error.value = '云端朗读额度已用完或已到期'
      else if (code === 'tts_busy' || code === 'busy') error.value = '云端朗读繁忙，请稍后重试'
      else if (code === 'tts_upstream_timeout') error.value = '云端朗读响应超时，请稍后重试'
      else error.value = '云端朗读未能继续，请检查网络或稍后重试'
    },
  })

  function stop() {
    generation++
    utterance = null
    queuedNext = null
    awaitingBlock = false
    cloud.clear()
    if (supported.value) { speechSynthesis.cancel(); speechSynthesis.resume() }
    activeRange.value = null
    status.value = 'idle'
    error.value = ''
  }

  function rebuild(from = 0) {
    batches.value = usingGoogle.value ? buildSpeechBatches(paragraphs.value, from) : []
    batchIndex.value = 0
  }

  function playBatch(index: number) {
    const batch = batches.value[index]
    if (!batch) return
    batchIndex.value = index
    currentIndex.value = batch.startIndex
    activeRange.value = { start: batch.startIndex, end: batch.endIndex }
    cloud.start(cloudBatch(batch))
  }

  function playFrom(index: number) {
    if (usingGoogle.value) {
      const next = batches.value.findIndex(batch => batch.startIndex === index)
      if (next >= 0) playBatch(next)
      else {
        rebuild(index)
        if (batches.value.length) playBatch(0)
        else stop()
      }
    } else {
      speak(index, 0, generation)
    }
  }

  async function advanceBlock(token: number) {
    utterance = null
    cloud.clear()
    if (!continueBlock) { stop(); return }
    awaitingBlock = true
    let result: ContinueBlockResult
    try {
      result = await continueBlock(() => token === generation)
    } catch {
      result = { kind: 'error' }
    }
    if (token !== generation) return
    awaitingBlock = false
    if (result.kind === 'loaded') {
      if (status.value === 'paused') queuedNext = { index: result.nextIndex, chunk: 0 }
      else playFrom(result.nextIndex)
      return
    }
    const completed = status.value === 'playing' && result.kind === 'chapter-end'
    stop()
    if (result.kind === 'error') error.value = '下一段暂时无法读取，请重试'
    if (completed) onChapterEnd?.()
  }

  function speak(index: number, chunk: number, token: number) {
    const paragraph = paragraphs.value[index]
    if (!paragraph) { stop(); return }
    if (chunk === 0) paragraphChunks = speechChunks(paragraph.text)
    chunkIndex = chunk
    currentIndex.value = index
    activeRange.value = { start: index, end: index }
    const next = new SpeechSynthesisUtterance(paragraphChunks[chunk])
    utterance = next
    const voice = browserVoice.value
    if (voice) next.voice = voice
    next.lang = voice?.lang ?? 'zh-CN'
    next.rate = preferences.value.rate
    status.value = 'playing'
    next.onstart = () => { if (token === generation && utterance === next) follow(index) }
    next.onend = () => {
      if (token !== generation || utterance !== next) return
      const following = chunk + 1 < paragraphChunks.length ? { index, chunk: chunk + 1 }
        : index + 1 < paragraphs.value.length ? { index: index + 1, chunk: 0 } : null
      if (!following) { void advanceBlock(token); return }
      if (status.value === 'paused') {
        utterance = null
        queuedNext = following
      } else {
        speak(following.index, following.chunk, token)
      }
    }
    next.onerror = event => {
      if (token !== generation || utterance !== next) return
      stop()
      if (!['canceled', 'interrupted'].includes(event.error)) error.value = '朗读未能继续，请检查设备音色后重试'
    }
    speechSynthesis.speak(next)
  }

  function canStart() {
    if (!paragraphs.value.length || (!usingGoogle.value && !supported.value) || document.hidden) return false
    if (!usingGoogle.value && !voices.value.length) {
      error.value = '此设备尚未提供可用音色'
      return false
    }
    return true
  }

  function start(index = currentIndex.value) {
    stop()
    if (!canStart()) return
    const first = Math.max(0, Math.min(index, paragraphs.value.length - 1))
    playFrom(first)
  }

  function step(delta: number) {
    const index = stepIndex.value + delta
    if (index < 0 || index >= stepCount.value || !canStart()) return
    stop()
    if (usingGoogle.value) playBatch(index)
    else speak(index, 0, generation)
  }

  function retry() {
    if (!error.value || !canStart()) return
    stop()
    if (usingGoogle.value) playBatch(batchIndex.value)
    else speak(currentIndex.value, 0, generation)
  }

  function pause(hidden = false) {
    if (status.value === 'idle') return
    if (usingGoogle.value) cloud.pause(hidden)
    else {
      speechSynthesis.pause()
      status.value = 'paused'
    }
  }

  function toggle(startIndex?: number) {
    if (document.hidden) return
    if (status.value === 'playing' || status.value === 'loading') {
      pause()
    } else if (status.value === 'paused' && (queuedNext !== null || awaitingBlock)) {
      status.value = 'playing'
      const next = queuedNext
      queuedNext = null
      if (next && usingGoogle.value) playFrom(next.index)
      else if (next) { speechSynthesis.resume(); speak(next.index, next.chunk, generation) }
    } else if (status.value === 'paused' || status.value === 'awaiting-gesture') {
      if (usingGoogle.value) cloud.resume()
      else if (speechSynthesis.paused) { speechSynthesis.resume(); status.value = 'playing' }
      else if (utterance) { const chunk = chunkIndex; stop(); speak(currentIndex.value, chunk, generation) }
    } else if (error.value) {
      retry()
    } else {
      start(startIndex)
    }
  }

  async function refreshGoogleConfig() {
    configRequest?.abort()
    const request = new AbortController()
    configRequest = request
    try {
      const config = await requestJSON<TtsConfig>('/api/v1/tts/config', { signal: request.signal })
      if (!request.signal.aborted) googleConfig.value = config?.enabled === true ? config : { enabled: false }
    } catch {
      // 暂时获取不到额度时，沿用上次成功读取的音色配置。
    } finally {
      if (configRequest === request) configRequest = undefined
    }
  }

  function refresh() { if (supported.value) voices.value = speechSynthesis.getVoices() }
  function background() { if (document.hidden) pause(true) }
  function loseAuth() { configRequest?.abort(); stop() }

  watch([usingGoogle, () => usingGoogle.value ? voiceID.value : '', () => usingGoogle.value ? style.value : undefined,
    () => usingGoogle.value ? '' : preferences.value.voice], ([google], [wasGoogle]) => {
    stop()
    if (google !== wasGoogle) rebuild()
  }, { flush: 'sync' })

  watch(paragraphs, (list, old) => {
    if (old?.length && list.length > old.length && list[0] === old[0] && list[old.length - 1] === old.at(-1)) {
      if (usingGoogle.value) {
        batches.value = appendSpeechBatches(batches.value, list, old.length)
        cloud.prefetch()
      }
      return
    }
    if (awaitingBlock || queuedNext !== null) {
      cloud.clear()
      activeRange.value = null
    } else {
      stop()
    }
    currentIndex.value = 0
    rebuild()
  }, { immediate: true, flush: 'sync' })

  onMounted(() => {
    refresh()
    void refreshGoogleConfig()
    if (supported.value) speechSynthesis.addEventListener('voiceschanged', refresh)
    document.addEventListener('visibilitychange', background)
    window.addEventListener('library:auth-lost', loseAuth)
  })
  onDeactivated(stop)
  onScopeDispose(() => {
    loseAuth()
    if (supported.value) speechSynthesis.removeEventListener('voiceschanged', refresh)
    document.removeEventListener('visibilitychange', background)
    window.removeEventListener('library:auth-lost', loseAuth)
  })
  return { supported, voices, voiceName, googleConfig, usingGoogle, status, currentIndex, activeRange,
    stepIndex, stepCount, error, start, stop, toggle, previous: () => step(-1), next: () => step(1), retry, refreshGoogleConfig }
}
