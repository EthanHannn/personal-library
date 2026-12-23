<script setup lang="ts">
import AppSelect from '../ui/AppSelect.vue'
import { computed } from 'vue'
import type { TtsConfig, TtsVoice } from '../../api'
import type { Preferences } from '../../reader/themes'
import { ttsStyleIds } from '../../reader/themes'
import { formatRate, googleStyle, googleVoice, speechRates } from '../../reader/ttsPreferences'
import type { TtsStatus } from '../../composables/useGoogleTts'
import ReaderSwitch from './ReaderSwitch.vue'

const props = defineProps<{ supported: boolean; voices: readonly SpeechSynthesisVoice[]; googleConfig: TtsConfig; preferences: Preferences; status: TtsStatus; index: number; total: number; error: string; busy?: boolean }>()
const emit = defineEmits<{ update: [part: Partial<Preferences>]; toggle: []; stop: []; previous: []; next: [] }>()
const google = computed(() => props.googleConfig.enabled && props.preferences.ttsEngine === 'google' ? props.googleConfig : null)
const selected = computed(() => googleVoice(props.googleConfig, props.preferences.googleVoice))
const style = computed(() => googleStyle(props.googleConfig, selected.value, props.preferences.ttsStyle))
const canPlay = computed(() => !!google.value || (props.supported && props.voices.length > 0))
const groups: { name: string; tiers: TtsVoice['tier'][] }[] = [
  { name: 'Gemini 2.5 Flash · 推荐', tiers: ['gemini-flash'] },
  { name: 'Gemini 2.5 Pro · 精听', tiers: ['gemini-pro'] },
  { name: 'Chirp 3 HD · 清晰', tiers: ['chirp3-hd'] },
  { name: 'WaveNet / Standard · 省额度', tiers: ['wavenet', 'standard'] },
]
const groupedVoices = computed(() => groups.map(group => ({
  name: group.name, voices: google.value?.voices.filter(voice => group.tiers.includes(voice.tier)) ?? [],
})).filter(group => group.voices.length))
const openUsage = computed(() => {
  if (!google.value) return []
  const { usage, dailyCharLimit, monthlyCharLimit, totalBudgetMicroUsd } = google.value
  return [
    { label: '今日字数', used: usage.dailyChars, limit: dailyCharLimit, value: `${usage.dailyChars} / ${dailyCharLimit} 字` },
    { label: '本月字数', used: usage.monthlyChars, limit: monthlyCharLimit, value: `${usage.monthlyChars} / ${monthlyCharLimit} 字` },
    { label: '总预算', used: usage.totalMicroUsd, limit: totalBudgetMicroUsd, value: `${usd(usage.totalMicroUsd)} / ${usd(totalBudgetMicroUsd)}` },
  ]
})
const playLabel: Record<TtsStatus, string> = { idle: '开始朗读', loading: '正在加载…', 'awaiting-gesture': '点按继续播放', playing: '暂停', paused: '继续播放' }
const scale = [...speechRates].sort((a, b) => a - b)

function usd(micro: number) {
  return new Intl.NumberFormat('zh-CN', { style: 'currency', currency: 'USD', maximumFractionDigits: 6 }).format(micro / 1e6)
}

function selectStyle(id: string) {
  const ttsStyle = ttsStyleIds.find(item => item === id)
  if (ttsStyle) emit('update', { ttsStyle })
}
</script>

<template>
  <div class="tts-settings">
    <section v-if="googleConfig.enabled || supported" class="reader-setting-card">
      <template v-if="googleConfig.enabled">
        <h3>朗读引擎</h3>
        <div id="tts-engine" class="reader-segments" role="group" aria-label="朗读引擎">
          <button type="button" :aria-pressed="!!google" @click="emit('update', { ttsEngine: 'google' })">Google 情感语音</button>
          <button type="button" :aria-pressed="!google" :disabled="!supported" @click="emit('update', { ttsEngine: 'browser' })">浏览器语音</button>
        </div>
      </template>
      <template v-if="google">
        <label class="tts-label" for="tts-google-voice">音色</label>
        <AppSelect id="tts-google-voice" :model-value="google.voices.some(voice => voice.id === preferences.googleVoice) ? preferences.googleVoice : ''" @update:model-value="emit('update', { googleVoice: $event })">
          <option value="">默认音色（{{ google.voices.find(voice => voice.id === google?.defaultVoice)?.name }}）</option>
          <optgroup v-for="group in groupedVoices" :key="group.name" :label="group.name">
            <option v-for="voice in group.voices" :key="voice.id" :value="voice.id">{{ voice.name }}</option>
          </optgroup>
        </AppSelect>
        <template v-if="selected?.supportsStyle && google.styles?.length">
          <div class="tts-label">朗读风格</div>
          <div class="tts-pills" role="group" aria-label="朗读风格">
            <button v-for="preset in google.styles" :key="preset.id" type="button" :title="preset.description"
              :aria-pressed="style === preset.id" @click="selectStyle(preset.id)">{{ preset.name }}</button>
          </div>
        </template>
      </template>
      <template v-else-if="supported">
        <label class="tts-label" for="tts-voice">音色</label>
        <AppSelect id="tts-voice" :model-value="preferences.voice" @update:model-value="emit('update', { voice: $event })">
          <option value="">自动选择中文音色</option>
          <option v-for="voice in voices" :key="voice.voiceURI" :value="voice.voiceURI">{{ voice.name }} · {{ voice.lang }}</option>
        </AppSelect>
        <p v-if="!voices.length" class="reader-muted" role="status">此设备尚未提供可用音色，请检查系统语音设置。</p>
      </template>
      <p v-else role="status">此浏览器不支持语音朗读。</p>
    </section>

    <section v-if="googleConfig.enabled || supported" class="reader-setting-card">
      <label class="tts-label rate-label" for="tts-rate">语速 <output for="tts-rate">{{ formatRate(preferences.rate) }}</output></label>
      <div class="tts-pills rate-pills" role="group" aria-label="语速预设">
        <button v-for="rate in scale" :key="rate" type="button" :aria-pressed="preferences.rate === rate" @click="emit('update', { rate })">{{ formatRate(rate) }}</button>
      </div>
      <input id="tts-rate" type="range" min="0.6" max="2" step="0.05" :value="preferences.rate" @input="emit('update', { rate: Number(($event.target as HTMLInputElement).value) })">
      <ReaderSwitch label="跨章自动连播" :checked="preferences.autoNextChapter" @change="emit('update', { autoNextChapter: $event })" />
    </section>

    <div v-if="googleConfig.enabled || supported" class="tts-actions">
      <button type="button" class="reader-button" :disabled="index <= 0 || !canPlay || busy" @click="emit('previous')">{{ google ? '上一批' : '上一段' }}</button>
      <button type="button" class="reader-button primary" :disabled="(!total || !canPlay || busy) && status === 'idle'" @click="emit('toggle')">{{ error && status === 'idle' ? '重试' : playLabel[status] }}</button>
      <button type="button" class="reader-button" :disabled="index >= total - 1 || !canPlay || busy" @click="emit('next')">{{ google ? '下一批' : '下一段' }}</button>
      <button type="button" class="reader-button" :disabled="status === 'idle' && !error" @click="emit('stop')">停止</button>
    </div>
    <p v-else role="status">此浏览器不支持语音朗读，可以继续阅读正文。</p>
    <p v-if="total && (google || supported)" class="reader-muted tts-position">第 {{ Math.min(index + 1, total) }} / {{ total }} {{ google ? '批' : '段' }}</p>
    <p v-if="error" role="alert">{{ error }}</p>
    <button v-if="error && google && supported" type="button" class="reader-button" @click="emit('update', { ttsEngine: 'browser' })">切回浏览器语音</button>

    <details v-if="google" class="tts-usage reader-setting-card">
      <summary>额度与说明</summary>
      <div v-for="item in openUsage" :key="item.label" class="tts-meter">
        <label>{{ item.label }} <span>{{ item.value }}</span>
          <progress :max="Math.max(1, item.limit)" :value="Math.min(item.used, Math.max(1, item.limit))" />
        </label>
      </div>
      <p v-if="google.expiresAt" class="reader-muted">到期日 {{ google.expiresAt }}</p>
      <p v-if="google.expired" role="status">云端朗读已到期，仍可播放已缓存的片段。</p>
      <p class="reader-muted">本地预估占用，实际以 GCP 账单为准。</p>
      <p class="reader-muted">朗读正文会发往 Google 语音服务并缓存在书屋服务器。隐藏页面时暂停朗读。</p>
    </details>
  </div>
</template>

<style scoped>
.tts-settings { display: grid; gap: 12px; font-size: 13px; }
.tts-settings p { margin: 0; line-height: 1.6; }
.tts-label { display: block; margin: 10px 0 5px; font-weight: 600; }
.rate-label { display: flex; justify-content: space-between; margin-top: 0; }
.rate-label output { color: var(--reader-title); font-variant-numeric: tabular-nums; }
.tts-settings .app-select { width: 100%; min-width: 0; }
.tts-settings .app-select + p { margin-top: 8px; }
.tts-pills { display: flex; gap: 4px; flex-wrap: wrap; }
.tts-pills button { flex: 1 0 auto; min-height: 32px; padding: 3px 6px; border: 1px solid var(--reader-border); border-radius: 999px; background: var(--reader-paper); color: inherit; font: 12px var(--sans); }
.tts-pills button[aria-pressed=true] { border-color: var(--reader-accent); background: var(--reader-soft); color: var(--reader-title); font-weight: 650; }
#tts-rate { width: 100%; margin: 10px 0 2px; accent-color: var(--reader-accent); }
.tts-actions { display: grid; grid-template-columns: 1fr minmax(100px, 1.6fr) 1fr 1fr; gap: 5px; }
.tts-actions button { padding-inline: 4px; white-space: nowrap; font-size: 12px; }
.tts-position { text-align: center; }
.tts-usage summary { cursor: pointer; padding: 4px 0; font-weight: 650; }
.tts-meter { margin-top: 10px; }
.tts-meter label { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 4px; font-size: 12px; }
.tts-meter progress { width: 100%; height: 8px; accent-color: var(--reader-accent); }
.tts-usage p { margin-top: 10px; }
</style>
