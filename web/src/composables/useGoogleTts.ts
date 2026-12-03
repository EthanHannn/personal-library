import { watch } from 'vue'
import type { ShallowRef } from 'vue'
import { requestAudio } from '../api'
import type { Preferences } from '../reader/themes'

export type TtsStatus = 'idle' | 'loading' | 'awaiting-gesture' | 'playing' | 'paused'

interface Segment {
  index: number
  chunk: number
  text: string
  voice: string
}

interface AudioRequest {
  segment: Segment
  controller: AbortController
  result: Promise<Blob | null>
  error?: unknown
}

function sameSegment(a: Segment, b: Segment) {
  return a.index === b.index && a.chunk === b.chunk && a.text === b.text && a.voice === b.voice
}

export function useGoogleTts(options: {
  status: ShallowRef<TtsStatus>
  preferences: ShallowRef<Preferences>
  nextSegment: (current: Segment) => Segment | null
  onPlaying: (index: number) => void
  onEnded: (segment: Segment) => void
  onError: (error: unknown) => void
}) {
  const { status, preferences, nextSegment, onPlaying, onEnded, onError } = options
  let audio: HTMLAudioElement | undefined
  let source = ''
  let sourceSegment: Segment | undefined
  let segment: Segment | undefined
  let pending: AudioRequest | undefined
  let prefetched: AudioRequest | undefined
  let attempt = 0

  function applyRate() {
    if (!audio) return
    try {
      audio.defaultPlaybackRate = preferences.value.rate
      audio.playbackRate = preferences.value.rate
      audio.preservesPitch = true
    } catch {
      audio.defaultPlaybackRate = 1
      audio.playbackRate = 1
    }
  }

  function fetchSegment(target: Segment): AudioRequest {
    const controller = new AbortController()
    const request: AudioRequest = {
      segment: target,
      controller,
      result: requestAudio('/api/v1/tts/synthesize', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ text: target.text, voice: target.voice }),
        signal: controller.signal,
      }).then(({ blob }) => controller.signal.aborted ? null : blob).catch(error => {
        request.error = error
        return null
      }),
    }
    return request
  }

  function cancelPrefetch() {
    prefetched?.controller.abort()
    prefetched = undefined
  }

  function prefetch(target: Segment) {
    const connection = (navigator as Navigator & { connection?: { saveData?: boolean } }).connection
    if (status.value !== 'playing' || document.hidden || connection?.saveData || prefetched) return
    const next = nextSegment(target)
    if (next) prefetched = fetchSegment(next)
  }

  async function play(target: Segment, element: HTMLAudioElement) {
    const ownAttempt = ++attempt
    status.value = 'loading'
    try {
      applyRate()
      await element.play()
      if (ownAttempt !== attempt) return
      status.value = 'playing'
      onPlaying(target.index)
      prefetch(target)
    } catch (error) {
      if (ownAttempt !== attempt) return
      if (error && typeof error === 'object' && 'name' in error && error.name === 'NotAllowedError') status.value = 'awaiting-gesture'
      else onError(error)
    }
  }

  function start(target: Segment) {
    attempt++
    pending?.controller.abort()
    const next = prefetched && sameSegment(prefetched.segment, target) ? prefetched : undefined
    if (!next) cancelPrefetch()
    prefetched = undefined
    segment = target
    status.value = 'loading'
    const request = next ?? fetchSegment(target)
    pending = request
    void request.result.then(blob => {
      if (pending !== request) return
      pending = undefined
      if (!blob) { onError(request.error); return }
      try {
        const element = audio ??= new Audio()
        const previous = source
        source = URL.createObjectURL(blob)
        element.src = source
        sourceSegment = target
        if (previous) URL.revokeObjectURL(previous)
        element.onended = () => { if (segment === target) onEnded(target) }
        element.onerror = () => { if (segment === target) onError(element.error) }
        void play(target, element)
      } catch (error) {
        onError(error)
      }
    })
  }

  function pause() {
    attempt++
    cancelPrefetch()
    pending?.controller.abort()
    pending = undefined
    audio?.pause()
    status.value = 'paused'
  }

  function resume() {
    if (!segment) return
    if (audio && sourceSegment === segment) void play(segment, audio)
    else start(segment)
  }

  function clear() {
    attempt++
    cancelPrefetch()
    pending?.controller.abort()
    pending = undefined
    segment = undefined
    sourceSegment = undefined
    if (audio && source) {
      audio.onended = null
      audio.onerror = null
      audio.pause()
      audio.removeAttribute('src')
      URL.revokeObjectURL(source)
      source = ''
      audio.load()
    }
  }

  watch(() => preferences.value.rate, applyRate, { flush: 'sync' })
  return { start, pause, resume, clear }
}
