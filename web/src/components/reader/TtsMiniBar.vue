<script setup lang="ts">
import { computed } from 'vue'
import AppIcon from '../ui/AppIcon.vue'
import { formatRate } from '../../reader/ttsPreferences'
import type { TtsStatus } from '../../composables/useGoogleTts'

const props = defineProps<{
  status: TtsStatus
  voice: string
  range: { start: number; end: number } | null
  rate: number
  error: string
  google: boolean
  chromeHidden: boolean
  canPrevious: boolean
  canNext: boolean
}>()
const emit = defineEmits<{ toggle: []; previous: []; next: []; rate: []; settings: [event: MouseEvent]; stop: []; retry: [] }>()
const playback = computed(() => ({
  playing: { label: '暂停', icon: 'pause' },
  paused: { label: '继续', icon: 'play' },
  loading: { label: '暂停加载', icon: 'pause' },
  'awaiting-gesture': { label: '点按继续', icon: 'play' },
  idle: { label: '播放', icon: 'play' },
} as const)[props.status])
const labels: Record<TtsStatus, string> = { idle: '', loading: '正在加载', 'awaiting-gesture': '等待点按', playing: '朗读中', paused: '已暂停' }
const rangeLabel = computed(() => {
  const range = props.range
  if (!range) return ''
  return range.start === range.end ? `第 ${range.start + 1} 段` : `第 ${range.start + 1}–${range.end + 1} 段`
})
</script>

<template>
  <aside class="tts-mini" :class="{ 'chrome-hidden': chromeHidden }" data-reader-cover="bottom" aria-label="朗读播放条">
    <template v-if="error && status === 'idle'">
      <span class="mini-error" role="alert">{{ error }}</span>
      <div class="mini-buttons error-buttons">
        <button type="button" class="mini-button mini-primary" @click="emit('retry')">重试</button>
        <button type="button" class="mini-button" @click="emit('settings', $event)">打开朗读设置</button>
        <button type="button" class="mini-button" aria-label="关闭朗读错误" title="关闭" @click="emit('stop')"><AppIcon name="close" /></button>
      </div>
    </template>
    <template v-else>
      <div class="mini-meta">
        <span class="mini-state" :class="{ playing: status === 'playing' }">{{ labels[status] }}</span>
        <strong :title="voice">{{ voice }}</strong>
        <span v-if="rangeLabel" class="mini-range">{{ rangeLabel }}</span>
      </div>
      <div class="mini-buttons">
        <button type="button" class="mini-button" :aria-label="google ? '上一批' : '上一段'" :title="google ? '上一批' : '上一段'" :disabled="!canPrevious" @click="emit('previous')"><AppIcon name="chevron-left" /></button>
        <button type="button" class="mini-button mini-primary" :aria-label="playback.label" :title="playback.label" @click="emit('toggle')"><AppIcon :name="playback.icon" /></button>
        <button type="button" class="mini-button" :aria-label="google ? '下一批' : '下一段'" :title="google ? '下一批' : '下一段'" :disabled="!canNext" @click="emit('next')"><AppIcon name="chevron-right" /></button>
        <button type="button" class="mini-button mini-rate" :aria-label="`语速 ${formatRate(rate)}，切换倍速`" @click="emit('rate')">{{ formatRate(rate) }}</button>
        <button type="button" class="mini-button" aria-label="朗读设置" title="朗读设置" @click="emit('settings', $event)"><AppIcon name="settings" /></button>
        <button type="button" class="mini-button" aria-label="停止" title="停止" @click="emit('stop')"><AppIcon name="stop" /></button>
      </div>
    </template>
  </aside>
</template>

<style scoped>
.tts-mini {
  position: fixed;
  z-index: 11;
  inset-inline-start: 50%;
  bottom: calc(var(--reader-bottom-extent) + 8px);
  transform: translateX(-50%);
  display: flex;
  align-items: center;
  gap: 8px;
  width: max-content;
  max-width: calc(100vw - 20px);
  padding: 5px 7px 5px 12px;
  border: 1px solid var(--reader-border);
  border-radius: 22px;
  background: color-mix(in srgb, var(--reader-paper) 93%, transparent);
  backdrop-filter: blur(12px);
  box-shadow: 0 5px 20px #10182026;
  color: var(--reader-text);
  font: 12px var(--sans);
  transition: bottom 200ms ease;
}
.tts-mini.chrome-hidden { bottom: calc(env(safe-area-inset-bottom) + 10px); }
.mini-meta, .mini-buttons { display: flex; align-items: center; gap: 2px; }
.mini-meta { min-width: 0; gap: 7px; }
.mini-meta strong { max-width: 125px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.mini-state, .mini-range { color: var(--reader-muted); white-space: nowrap; }
.mini-state.playing { color: var(--reader-title); }
.mini-state::before { display: inline-block; content: ''; width: 6px; height: 6px; margin-inline-end: 4px; border-radius: 50%; background: currentColor; vertical-align: 1px; }
.mini-button { display: grid; place-items: center; min-width: 34px; min-height: 36px; padding: 0 5px; border: 0; border-radius: 999px; background: transparent; color: inherit; font: inherit; white-space: nowrap; }
.mini-button:hover:not(:disabled), .mini-primary { color: var(--reader-title); background: var(--reader-soft); }
.mini-primary { min-width: 39px; }
.mini-button:disabled { opacity: .45; }
.mini-button .app-icon { width: 17px; height: 17px; }
.mini-rate { font-variant-numeric: tabular-nums; }
.mini-error { overflow-wrap: anywhere; }
@media (max-width: 540px) {
  .tts-mini { flex-direction: column; gap: 2px; padding: 6px 7px 4px; }
  .mini-buttons { gap: 3px; }
  .mini-button { min-width: 39px; }
  .mini-primary { min-width: 45px; }
  .mini-error { padding-inline: 7px; }
}
@media (prefers-reduced-motion: reduce) { .tts-mini { transition: none; } }
</style>
