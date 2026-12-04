import type { TtsConfig, TtsVoice } from '../api'
import type { Preferences } from './themes'

export const speechRates = [1, 1.25, 1.5, 1.75, 2, 0.8] as const

export function formatRate(rate: number) {
  return `${rate}×`
}

export function googleVoice(config: TtsConfig, preference: string): TtsVoice | undefined {
  if (!config.enabled) return
  return config.voices.find(voice => voice.id === preference) ?? config.voices.find(voice => voice.id === config.defaultVoice)
}

export function googleStyle(config: TtsConfig, voice: TtsVoice | undefined, preference: Preferences['ttsStyle']) {
  if (!config.enabled || voice?.supportsStyle !== true || !config.styles?.length) return
  return config.styles.find(style => style.id === preference)?.id ?? config.defaultStyle
}
