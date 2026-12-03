import { computed, onDeactivated, onMounted, onScopeDispose, shallowRef, watch } from 'vue'
import type { ShallowRef } from 'vue'
import { APIError, requestJSON } from '../api'
import type { TtsConfig } from '../api'
import type { Paragraph } from '../reader/text'
import type { Preferences } from '../reader/themes'
import { useGoogleTts } from './useGoogleTts'
import type { TtsStatus } from './useGoogleTts'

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

export function useReaderTts(paragraphs: ShallowRef<Paragraph[]>, preferences: ShallowRef<Preferences>, follow: (index: number) => void, continueBlock?: () => Promise<number | null>) {
  const supported = shallowRef(typeof speechSynthesis !== 'undefined' && typeof SpeechSynthesisUtterance !== 'undefined')
  const voices = shallowRef<SpeechSynthesisVoice[]>([])
  const googleConfig = shallowRef<TtsConfig>({ enabled: false })
  const usingGoogle = computed(() => preferences.value.ttsEngine === 'google' && googleConfig.value.enabled)
  const status = shallowRef<TtsStatus>('idle')
  const currentIndex = shallowRef(0)
  const error = shallowRef('')
  let generation = 0
  let utterance: SpeechSynthesisUtterance | null = null
  let paragraphChunks: string[] = []
  let chunkIndex = 0
  let queuedNext: { index: number; chunk: number } | null = null
  let awaitingBlock = false
  let configRequest: AbortController | undefined

  const cloud = useGoogleTts({
    status, preferences, onPlaying: follow,
    nextSegment: ({ index, chunk }) => {
      const next = nextLoaded(index, chunk)
      if (!next) return null
      const chunks = next.index === index ? paragraphChunks : googleChunks(paragraphs.value[next.index].text)
      return segment(next.index, next.chunk, chunks)
    },
    onEnded: ({ index, chunk }) => advance(index, chunk, generation),
    onError: cause => {
      stop()
      const code = cause instanceof APIError ? cause.code : ''
      if (code === 'tts_quota_exceeded') error.value = '云端朗读额度已用完或已到期'
      else if (code === 'tts_busy' || code === 'busy') error.value = '云端朗读繁忙，请稍后重试'
      else if (code === 'tts_upstream_timeout') error.value = '云端朗读响应超时，请稍后重试'
      else error.value = '云端朗读未能继续，请检查网络或稍后重试'
    },
  })

  function googleChunks(text: string) {
    return speechChunks(text).filter(chunk => chunk.trim())
  }

  function segment(index: number, chunk: number, chunks = paragraphChunks) {
    const config = googleConfig.value
    if (!config.enabled || !chunks[chunk]) return null
    const selected = preferences.value.googleVoice
    const voice = config.voices.some(item => item.id === selected) ? selected : config.defaultVoice
    return { index, chunk, text: chunks[chunk], voice }
  }

  function nextLoaded(index: number, chunk: number) {
    if (chunk + 1 < paragraphChunks.length) return { index, chunk: chunk + 1 }
    return index + 1 < paragraphs.value.length ? { index: index + 1, chunk: 0 } : null
  }

  function stop() {
    generation++; utterance = null; queuedNext = null; awaitingBlock = false
    cloud.clear()
    if (supported.value) { speechSynthesis.cancel(); speechSynthesis.resume() }
    status.value = 'idle'
  }

  function advance(index: number, chunk: number, token: number) {
    if (token !== generation) return
    const next = nextLoaded(index, chunk)
    if (next) {
      if (status.value === 'paused') queuedNext = next
      else speak(next.index, next.chunk, token)
      return
    }
    utterance = null
    cloud.clear()
    if (!continueBlock) { status.value = 'idle'; return }
    awaitingBlock = true
    void continueBlock().then(nextIndex => {
      if (token !== generation) return
      awaitingBlock = false
      if (nextIndex !== null && status.value === 'paused') queuedNext = { index: nextIndex, chunk: 0 }
      else if (nextIndex !== null) speak(nextIndex, 0, token)
      else status.value = 'idle'
    }).catch(() => {
      if (token !== generation) return
      stop()
      error.value = '下一段暂时无法读取，请重试'
    })
  }

  function speak(index: number, chunk: number, token: number) {
    if (token !== generation) return
    if (!paragraphs.value[index]) { stop(); return }
    if (chunk === 0) {
      const text = paragraphs.value[index].text
      paragraphChunks = usingGoogle.value ? googleChunks(text) : speechChunks(text)
    }
    chunkIndex = chunk
    currentIndex.value = index
    if (usingGoogle.value) {
      const target = segment(index, chunk)
      if (target) cloud.start(target)
      else advance(index, chunk, token)
      return
    }
    const next = new SpeechSynthesisUtterance(paragraphChunks[chunk])
    utterance = next
    const voice = voices.value.find(v => v.voiceURI === preferences.value.voice) ?? voices.value.find(v => /^zh[-_]/i.test(v.lang)) ?? voices.value[0]
    if (voice) next.voice = voice
    next.lang = voice?.lang ?? 'zh-CN'; next.rate = preferences.value.rate
    status.value = 'playing'
    next.onstart = () => { if (token === generation) follow(index) }
    next.onend = () => advance(index, chunk, token)
    next.onerror = event => {
      if (token !== generation) return
      stop()
      if (!['canceled', 'interrupted'].includes(event.error)) error.value = '朗读未能继续，请检查设备音色后重试'
    }
    speechSynthesis.speak(next)
  }

  function start(index = currentIndex.value) {
    stop(); error.value = ''
    if ((!usingGoogle.value && !supported.value) || !paragraphs.value.length) return
    if (!usingGoogle.value && !voices.value.length) { error.value = '此设备尚未提供可用音色'; return }
    speak(Math.max(0, Math.min(index, paragraphs.value.length - 1)), 0, generation)
  }

  function resumeQueued() {
    const next = queuedNext
    queuedNext = null
    if (next) speak(next.index, next.chunk, generation)
  }

  function toggle(startIndex?: number) {
    if (usingGoogle.value) {
      if (status.value === 'playing') cloud.pause()
      else if (status.value === 'awaiting-gesture') cloud.resume()
      else if (status.value === 'paused') {
        if (queuedNext || awaitingBlock) {
          status.value = 'playing'
          resumeQueued()
        } else cloud.resume()
      } else if (status.value === 'idle') start(startIndex)
      return
    }
    if (!supported.value) return
    if (status.value === 'playing') { speechSynthesis.pause(); status.value = 'paused' }
    else if (status.value === 'paused') {
      if (!utterance) {
        status.value = 'playing'; speechSynthesis.resume()
        resumeQueued()
      } else if (speechSynthesis.paused) { speechSynthesis.resume(); status.value = 'playing' }
      else { const index = currentIndex.value; const chunk = chunkIndex; stop(); speak(index, chunk, generation) }
    } else start(startIndex)
  }

  async function refreshGoogleConfig() {
    configRequest?.abort()
    const request = new AbortController()
    configRequest = request
    try {
      const config = await requestJSON<TtsConfig>('/api/v1/tts/config', { signal: request.signal })
      if (!request.signal.aborted) googleConfig.value = config?.enabled === true ? config : { enabled: false }
    } catch {
      if (!request.signal.aborted) googleConfig.value = { enabled: false }
    }
  }

  function refresh() { if (supported.value) voices.value = speechSynthesis.getVoices() }
  function background() {
    if (!document.hidden) return
    if (usingGoogle.value) {
      if (status.value === 'playing' || status.value === 'loading') cloud.pause()
    } else if (supported.value && status.value === 'playing') {
      speechSynthesis.pause()
      status.value = 'paused'
    }
  }
  watch([usingGoogle, () => preferences.value.googleVoice], () => {
    stop()
    error.value = ''
  }, { flush: 'sync' })
  onMounted(() => {
    refresh()
    void refreshGoogleConfig()
    if (supported.value) speechSynthesis.addEventListener('voiceschanged', refresh)
    document.addEventListener('visibilitychange', background)
    window.addEventListener('library:auth-lost', stop)
  })
  onDeactivated(stop)
  onScopeDispose(() => {
    configRequest?.abort()
    stop()
    if (supported.value) speechSynthesis.removeEventListener('voiceschanged', refresh)
    document.removeEventListener('visibilitychange', background)
    window.removeEventListener('library:auth-lost', stop)
  })
  return { supported, voices, googleConfig, status, currentIndex, error, start, stop, toggle, refreshGoogleConfig }
}
