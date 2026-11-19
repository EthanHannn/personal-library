<script setup lang="ts">
import { themes } from '../../reader/themes'
import type { Preferences } from '../../reader/themes'
const props = defineProps<{ preferences: Preferences; warning: string }>()
const emit = defineEmits<{ update: [value: Preferences] }>()
function update(part: Partial<Preferences>) { emit('update', { ...props.preferences, ...part }) }
</script>

<template>
  <fieldset class="work-field">
    <legend>搬砖模式</legend>
    <label class="work-toggle">
      <span class="work-mark" aria-hidden="true"><svg viewBox="0 0 32 32"><rect width="32" height="32" rx="5" fill="#185abd"/><path d="M7 9h4l2.4 8.6L16 9h3.6l2.6 8.6L24.6 9H29l-4.4 14h-3.9l-2.5-8-2.5 8h-3.9z" fill="#fff"/></svg></span>
      <span class="work-copy"><strong>Word 文档外观</strong><small>阅读页伪装成 Word 文档，按 Esc 或右上角 × 退出。开启后忽略阅读底色。</small></span>
      <input type="checkbox" aria-label="搬砖模式" :checked="preferences.workMode" @change="update({ workMode: ($event.target as HTMLInputElement).checked })">
    </label>
  </fieldset>
  <fieldset class="theme-field"><legend>阅读底色</legend><div class="theme-grid"><button v-for="theme in themes" :key="theme.id" class="theme-swatch" :style="{ backgroundColor: theme.paper, color: theme.text, borderColor: theme.accent }" :aria-pressed="preferences.theme === theme.id" @click="update({ theme: theme.id })"><span>{{ theme.name }}</span><span aria-hidden="true">{{ preferences.theme === theme.id ? '✓' : '书' }}</span></button></div></fieldset>
  <label class="setting-label" for="reader-font">字号 <output>{{ preferences.fontSize }}</output></label><input id="reader-font" type="range" min="14" max="30" step="1" :value="preferences.fontSize" @input="update({ fontSize: Number(($event.target as HTMLInputElement).value) })">
  <label class="setting-check"><input type="checkbox" :checked="preferences.colorize" @change="update({ colorize: ($event.target as HTMLInputElement).checked })">彩色正文</label>
  <p class="reader-muted">为对白、注释、数字和英文区分颜色。</p><p v-if="warning" role="status">{{ warning }}</p>
</template>

<style scoped>
.work-field { border: 0; padding: 0; margin: 0 0 26px; }.work-field legend { margin-bottom: 12px; }
.work-toggle { display: flex; align-items: center; gap: 12px; padding: 12px 14px; border: 1px solid var(--reader-border); border-radius: 10px; background: var(--reader-soft); cursor: pointer; }
.work-mark { flex: 0 0 auto; width: 30px; height: 30px; display: grid; place-items: center; }.work-mark svg { width: 30px; height: 30px; border-radius: 6px; box-shadow: 0 1px 3px #0002; }
.work-copy { display: grid; gap: 3px; flex: 1; min-width: 0; }.work-copy strong { font-size: 14px; }.work-copy small { color: var(--reader-muted); font-size: 12px; line-height: 1.55; }
.work-toggle input { flex: 0 0 auto; width: 20px; height: 20px; accent-color: var(--reader-accent); }
.theme-field { border: 0; padding: 0; margin: 0 0 28px; }.theme-field legend { margin-bottom: 12px; }.theme-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 10px; }
.theme-swatch { display: flex; justify-content: space-between; min-height: 64px; align-items: center; padding: 12px; border: 1px solid; border-radius: 8px; font-family: var(--serif); }.theme-swatch[aria-pressed=true] { outline: 2px solid var(--reader-accent); outline-offset: 2px; }
.setting-label { display: flex; justify-content: space-between; }.setting-check { display: flex; align-items: center; gap: 12px; margin-top: 24px; }input[type=range] { width: 100%; margin-top: 12px; accent-color: var(--reader-accent); }
</style>
