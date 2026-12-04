import { watch } from 'vue'
import type { ShallowRef } from 'vue'
import { requestAudio } from '../api'
import type { SpeechBatch } from '../reader/ttsBatch'
import type { Preferences } from '../reader/themes'

export type TtsStatus = 'idle' | 'loading' | 'awaiting-gesture' | 'playing' | 'paused'

export interface CloudBatch extends SpeechBatch {
  voice: string
  style?: string
}

interface Clip {
  key: string
  blob: Blob
}

interface AudioSlot {
  element: HTMLAudioElement
  version: number
  clip?: Clip
  url?: string
}

interface AudioRequest {
  key: string
  controller: AbortController
  result: Promise<{ clip: Clip } | { error: unknown } | null>
}

function needsGesture(error: unknown) {
  return !!error && typeof error === 'object' && 'name' in error && error.name === 'NotAllowedError'
}

export function useGoogleTts(options: {
  status: ShallowRef<TtsStatus>
  preferences: ShallowRef<Preferences>
  ahead: (key: string) => CloudBatch[]
  onPlaying: (batch: CloudBatch) => void
  onEnded: (batch: CloudBatch) => void
  onError: (error: unknown) => void
}) {
  const { status, preferences, ahead, onPlaying, onEnded, onError } = options
  let active: AudioSlot | undefined
  let standby: AudioSlot | undefined
  let target: CloudBatch | undefined
  let pending: AudioRequest | undefined
  let prefetchRequest: AudioRequest | undefined
  const ready = new Map<string, Clip>()
  let session = 0
  let playAttempt = 0
  let suspended: { clip: Clip; time: number } | undefined

  function createSlot(): AudioSlot {
    const element = new Audio()
    element.preload = 'auto'
    return { element, version: 0 }
  }

  function applyRate(element: HTMLAudioElement) {
    element.defaultPlaybackRate = preferences.value.rate
    element.playbackRate = preferences.value.rate
    element.preservesPitch = true
  }

  function detach(slot?: AudioSlot) {
    if (!slot) return
    slot.version++
    const { element, url } = slot
    element.onended = null
    element.onerror = null
    element.onloadedmetadata = null
    element.pause()
    if (!url) return
    slot.clip = undefined
    slot.url = undefined
    element.removeAttribute('src')
    element.load()
    URL.revokeObjectURL(url)
  }

  function load(slot: AudioSlot, clip: Clip) {
    if (slot.clip === clip) return
    detach(slot)
    slot.url = URL.createObjectURL(clip.blob)
    slot.clip = clip
    slot.element.src = slot.url
    applyRate(slot.element)
    slot.element.load()
    applyRate(slot.element)
  }

  function request(batch: CloudBatch): AudioRequest {
    const controller = new AbortController()
    const body = {
      text: batch.text, voice: batch.voice, ...(batch.style ? { style: batch.style } : {}),
    }
    const result = requestAudio('/api/v1/tts/synthesize', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
      signal: controller.signal,
    }).then(
      ({ blob }) => controller.signal.aborted ? null : { clip: { key: batch.key, blob } },
      error => controller.signal.aborted ? null : { error },
    )
    return { key: batch.key, controller, result }
  }

  function cancelPrefetch() {
    prefetchRequest?.controller.abort()
    prefetchRequest = undefined
    ready.clear()
    detach(standby)
  }

  function prefetch() {
    const connection = (navigator as Navigator & { connection?: { saveData?: boolean } }).connection
    if (status.value !== 'playing' || !target || document.hidden || connection?.saveData) return
    const next = ahead(target.key)
    const first = ready.get(next[0]?.key)
    if (first) {
      try {
        load(standby ??= createSlot(), first)
      } catch {
        // 预装失败时保留音频数据，轮到该批时仍可用活动元素播放。
        detach(standby)
      }
    }
    const missing = next.find(batch => !ready.has(batch.key))
    if (prefetchRequest || !missing) return
    const fetch = request(missing)
    prefetchRequest = fetch
    void fetch.result.then(result => {
      if (prefetchRequest !== fetch) return
      prefetchRequest = undefined
      if (!result || !('clip' in result)) return
      ready.set(fetch.key, result.clip)
      prefetch()
    })
  }

  async function play(batch: CloudBatch, slot: AudioSlot, fallback?: AudioSlot, time = 0) {
    const token = session
    const attempt = ++playAttempt
    const version = slot.version
    const { element, clip } = slot
    const matches = () => token === session && attempt === playAttempt && active === slot &&
      target?.key === batch.key && version === slot.version
    element.onended = () => {
      if (matches() && status.value === 'playing' && element.ended !== false) onEnded(batch)
    }
    element.onerror = () => {
      if (matches() && status.value === 'playing' && element.error) onError(element.error)
    }
    status.value = 'loading'
    try {
      applyRate(element)
      if (time > 0) {
        try {
          element.currentTime = time
        } catch {
          element.onloadedmetadata = () => {
            if (matches()) element.currentTime = time
          }
        }
      }
      await element.play()
      if (!matches()) return
      if (fallback) detach(fallback)
      status.value = 'playing'
      onPlaying(batch)
      prefetch()
    } catch (error) {
      if (!matches()) return
      if (needsGesture(error)) {
        if (fallback && clip) {
          detach(slot)
          active = fallback
          standby = slot
          try {
            load(fallback, clip)
            void play(batch, fallback)
          } catch (cause) {
            onError(cause)
          }
        } else {
          status.value = 'awaiting-gesture'
        }
      } else {
        onError(error)
      }
    }
  }

  function activate(batch: CloudBatch, clip: Clip) {
    try {
      if (standby?.clip === clip && active) {
        const previous = active
        active = standby
        standby = previous
        void play(batch, active, previous)
      } else {
        load(active ??= createSlot(), clip)
        void play(batch, active)
      }
    } catch (error) {
      onError(error)
    }
  }

  function start(batch: CloudBatch) {
    session++
    playAttempt++
    pending?.controller.abort()
    pending = undefined
    suspended = undefined
    target = batch
    const clip = ready.get(batch.key)
    ready.delete(batch.key)
    const prefetched = prefetchRequest?.key === batch.key ? prefetchRequest : undefined
    if (prefetched) prefetchRequest = undefined
    if (clip) {
      activate(batch, clip)
      return
    }
    status.value = 'loading'
    const fetch = prefetched ?? request(batch)
    pending = fetch
    void fetch.result.then(result => {
      if (pending !== fetch) return
      pending = undefined
      if (!result) return
      if ('clip' in result) activate(batch, result.clip)
      else onError(result.error)
    })
  }

  function pause(releaseSource = false) {
    playAttempt++
    const { element, clip } = active ?? {}
    if (element) {
      element.onended = null
      element.onerror = null
      element.onloadedmetadata = null
      element.pause()
      if (releaseSource && clip?.key === target?.key && clip) {
        suspended = { clip, time: element.currentTime }
      }
    }
    pending?.controller.abort()
    pending = undefined
    cancelPrefetch()
    if (releaseSource) detach(active)
    status.value = 'paused'
  }

  function resume() {
    if (!target) return
    if (suspended && active) {
      const { clip, time } = suspended
      suspended = undefined
      try {
        load(active, clip)
        void play(target, active, undefined, time)
      } catch (error) {
        onError(error)
      }
    } else if (active?.clip?.key === target.key) {
      // 必须在点按事件的调用栈内调用 play。
      void play(target, active)
    } else {
      start(target)
    }
  }

  function clear() {
    session++
    playAttempt++
    pending?.controller.abort()
    pending = undefined
    target = undefined
    suspended = undefined
    cancelPrefetch()
    detach(active)
  }

  watch(() => preferences.value.rate, () => {
    if (active) applyRate(active.element)
    if (standby) applyRate(standby.element)
  }, { flush: 'sync' })
  return { start, pause, resume, clear, prefetch }
}
