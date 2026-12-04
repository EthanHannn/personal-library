<script setup lang="ts">
import { themes } from '../../reader/themes'
import type { Preferences } from '../../reader/themes'
import ReaderSwitch from './ReaderSwitch.vue'

const props = defineProps<{ preferences: Preferences; warning: string }>()
const emit = defineEmits<{ update: [value: Preferences] }>()
const fonts = { serif: '书卷衬线', sans: '清爽无衬线' } as const
const spacing = { compact: '紧凑', normal: '适中', relaxed: '宽松' } as const
const widths = { narrow: '窄版', medium: '标准', wide: '宽版' } as const

function update(part: Partial<Preferences>) { emit('update', { ...props.preferences, ...part }) }
function resize(delta: number) { update({ fontSize: Math.max(14, Math.min(30, props.preferences.fontSize + delta)) }) }
</script>

<template>
  <section class="reader-settings" aria-label="阅读偏好">
    <div class="reader-setting-card">
      <h3>阅读主题</h3>
      <div class="theme-grid" role="group" aria-label="阅读主题">
        <button v-for="theme in themes" :key="theme.id" type="button" class="theme-swatch"
          :style="{ backgroundColor: theme.paper, color: theme.text, borderColor: theme.accent }"
          :aria-pressed="preferences.theme === theme.id" @click="update({ theme: theme.id })">
          <span aria-hidden="true" :style="{ backgroundColor: theme.accent }" />{{ theme.name }}
        </button>
      </div>
    </div>
    <div class="reader-setting-card">
      <h3>字体与排版</h3>
      <div class="setting-label"><label for="reader-font">字号</label><output for="reader-font">{{ preferences.fontSize }}</output></div>
      <div class="font-scale">
        <button type="button" class="reader-button" aria-label="缩小字号" :disabled="preferences.fontSize <= 14" @click="resize(-1)">A−</button>
        <input id="reader-font" type="range" min="14" max="30" step="1" :value="preferences.fontSize" @input="update({ fontSize: Number(($event.target as HTMLInputElement).value) })">
        <button type="button" class="reader-button" aria-label="增大字号" :disabled="preferences.fontSize >= 30" @click="resize(1)">A+</button>
      </div>
      <div class="setting-label">字体</div>
      <div class="reader-segments" role="group" aria-label="字体">
        <button v-for="(name, value) in fonts" :key="value" type="button" :aria-pressed="preferences.fontFamily === value" @click="update({ fontFamily: value })">{{ name }}</button>
      </div>
      <div class="setting-label">行距</div>
      <div class="reader-segments" role="group" aria-label="行距">
        <button v-for="(name, value) in spacing" :key="value" type="button" :aria-pressed="preferences.lineHeight === value" @click="update({ lineHeight: value })">{{ name }}</button>
      </div>
      <div class="page-width">
        <div class="setting-label">页宽</div>
        <div class="reader-segments" role="group" aria-label="页宽">
          <button v-for="(name, value) in widths" :key="value" type="button" :aria-pressed="preferences.pageWidth === value" @click="update({ pageWidth: value })">{{ name }}</button>
        </div>
      </div>
    </div>
    <div class="reader-setting-card">
      <h3>阅读辅助</h3>
      <ReaderSwitch label="彩色正文" :checked="preferences.colorize" @change="update({ colorize: $event })" />
      <ReaderSwitch label="搬砖模式" description="Word 文档外观 · 按 Esc 退出" :checked="preferences.workMode" @change="update({ workMode: $event })" />
    </div>
    <p v-if="warning" class="reader-muted" role="status">{{ warning }}</p>
    <slot />
  </section>
</template>

<style scoped>
.reader-settings { display: grid; gap: 12px; }
.theme-grid { display: grid; grid-template-columns: repeat(6, minmax(0, 1fr)); gap: 4px; }
.theme-swatch { display: grid; place-items: center; gap: 4px; min-height: 45px; min-width: 0; padding: 4px 0; border: 1px solid; border-radius: 7px; font: 12px var(--serif); }
.theme-swatch span { width: 11px; height: 6px; border-radius: 2px; }
.theme-swatch[aria-pressed=true] { outline: 2px solid var(--reader-accent); outline-offset: 1px; font-weight: 700; }
.setting-label { display: flex; justify-content: space-between; align-items: center; margin: 12px 0 5px; font-size: 13px; }
.setting-label output { padding: 2px 8px; border-radius: 999px; background: var(--reader-soft); color: var(--reader-title); font-variant-numeric: tabular-nums; }
.font-scale { display: flex; align-items: center; gap: 9px; }
.font-scale input { min-width: 0; flex: 1; accent-color: var(--reader-accent); }
.font-scale .reader-button { min-height: 34px; padding: 4px 8px; }
@media (max-width: 600px) { .page-width { display: none; } }
</style>
