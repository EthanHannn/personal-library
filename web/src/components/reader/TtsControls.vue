<script setup lang="ts">
import { computed } from 'vue'
import type { TtsConfig } from '../../api'
import type { TtsStatus } from '../../composables/useGoogleTts'
import type { Preferences } from '../../reader/themes'
const props = defineProps<{
  supported: boolean
  status: TtsStatus
  voices: SpeechSynthesisVoice[]
  googleConfig: TtsConfig
  preferences: Preferences
  index: number
  total: number
  error: string
}>()
const emit = defineEmits<{ toggle: []; stop: []; previous: []; next: []; update: [value: Partial<Preferences>] }>()
const google = computed(() => props.googleConfig.enabled && props.preferences.ttsEngine === 'google' ? props.googleConfig : null)
const canPlay = computed(() => !!google.value || (props.supported && props.voices.length > 0))
const playLabel: Record<TtsStatus, string> = {
  idle: '开始朗读', loading: '正在加载…', 'awaiting-gesture': '点按继续播放', playing: '暂停', paused: '继续朗读',
}

function setEngine(event: Event) {
  const engine = (event.target as HTMLSelectElement).value
  emit('update', { ttsEngine: engine === 'google' ? 'google' : 'browser' })
}
</script>

<template>
  <label v-if="googleConfig.enabled" class="tts-label" for="tts-engine">朗读引擎
    <select id="tts-engine" :value="preferences.ttsEngine" @change="setEngine">
      <option value="google">云端高清（Google）</option>
      <option value="browser">浏览器语音</option>
    </select>
  </label>
  <template v-if="google">
    <label class="tts-label" for="tts-google-voice">音色
      <select id="tts-google-voice" :value="google.voices.some(voice => voice.id === preferences.googleVoice) ? preferences.googleVoice : ''" @change="emit('update', { googleVoice: ($event.target as HTMLSelectElement).value })">
        <option value="">默认音色（{{ google.voices.find(voice => voice.id === google?.defaultVoice)?.name }}）</option>
        <option v-for="voice in google.voices" :key="voice.id" :value="voice.id">{{ voice.name }}</option>
      </select>
    </label>
    <p class="reader-muted">朗读正文会发往 Google 语音服务并缓存在书屋服务器。</p>
    <p class="reader-muted">今日已用 {{ google.usage.dailyChars }} / {{ google.dailyCharLimit }} 字 · 本月 {{ google.usage.monthlyChars }} / {{ google.monthlyCharLimit }} 字</p>
    <p v-if="google.expired" role="status">云端朗读已到期，仍可播放已缓存的片段。</p>
  </template>
  <p v-else-if="!supported" role="status">此浏览器不支持语音朗读，可以继续阅读正文。</p>
  <template v-else>
    <p v-if="voices.length === 0" role="status">此设备尚未提供可用音色，请检查系统语音设置。</p>
    <label class="tts-label" for="tts-voice">音色<select id="tts-voice" :value="preferences.voice" @change="emit('update', { voice: ($event.target as HTMLSelectElement).value })"><option value="">自动选择中文音色</option><option v-for="voice in voices" :key="voice.voiceURI" :value="voice.voiceURI">{{ voice.name }} · {{ voice.lang }}</option></select></label>
  </template>
  <template v-if="google || supported">
    <label class="tts-label" for="tts-rate">语速 · {{ preferences.rate.toFixed(1) }}×<input id="tts-rate" type="range" min="0.6" max="2" step="0.1" :value="preferences.rate" @input="emit('update', { rate: Number(($event.target as HTMLInputElement).value) })"></label>
    <div class="reader-row tts-actions">
      <button class="reader-button" :disabled="index <= 0 || !canPlay" @click="emit('previous')">上一段</button>
      <button class="reader-button primary" :disabled="!total || !canPlay || status === 'loading'" @click="emit('toggle')">{{ playLabel[status] }}</button>
      <button class="reader-button" :disabled="index >= total - 1 || !canPlay" @click="emit('next')">下一段</button>
      <button class="reader-button" :disabled="status === 'idle'" @click="emit('stop')">停止</button>
    </div>
    <p class="reader-muted">第 {{ Math.min(index + 1, total) }} / {{ total }} 段 · 隐藏页面时暂停朗读。</p>
    <p v-if="error" role="alert">{{ error }}</p>
    <button v-if="error && google && supported" class="reader-button" @click="emit('update', { ttsEngine: 'browser' })">切回浏览器语音</button>
  </template>
</template>

<style scoped>
.tts-label { display: grid; gap: 10px; margin-bottom: 24px; }.tts-label select { width: 100%; min-width: 0; }.tts-actions { flex-wrap: wrap; }.tts-label input { accent-color: var(--reader-accent); }
</style>
