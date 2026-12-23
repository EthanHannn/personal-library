<script setup lang="ts">
import type { ContentBlock } from '../../api'
import AppIcon from '../ui/AppIcon.vue'

defineProps<{ book: ContentBlock['book'] | null; bookId: number; chapter: number; previous: number | null; next: number | null; blocked: boolean; inShelf: boolean; speaking: boolean; hidden: boolean; shelfPending?: boolean }>()
const emit = defineEmits<{ navigate: [chapter: number]; panel: [name: 'directory' | 'settings' | 'tts', event: MouseEvent]; 'toggle-work': []; 'toggle-shelf': [] }>()
</script>

<template>
  <header class="reader-toolbar reader-overlay" :class="{ 'chrome-hidden': hidden }" :inert="hidden" data-reader-cover="top">
    <div class="reader-title-row">
      <RouterLink class="reader-back" :to="`/book/${bookId}`" aria-label="返回书目详情"><AppIcon name="arrow-left" /></RouterLink>
      <div class="reader-book">
        <strong>{{ book?.title ?? '正在打开书页…' }}</strong>
        <span>第 {{ chapter }} / {{ book?.chapterCount ?? '—' }} 章</span>
      </div>
      <button v-if="book" type="button" class="reader-shelf-toggle" :disabled="blocked || shelfPending" :aria-pressed="inShelf" @click="emit('toggle-shelf')">
        <AppIcon :name="inShelf ? 'check' : 'shelf'" />{{ inShelf ? '已在书架' : '书架' }}
      </button>
      <button type="button" class="reader-back reader-control-work" aria-label="搬砖" title="搬砖" :disabled="blocked || !book" @click="emit('toggle-work')"><AppIcon name="briefcase" /></button>
    </div>
  </header>
  <nav class="reader-navigation reader-overlay" :class="{ 'chrome-hidden': hidden }" :inert="hidden" data-reader-cover="bottom" aria-label="阅读操作">
    <button type="button" class="reader-control" :disabled="previous === null || blocked" @click="previous !== null && emit('navigate', previous)"><AppIcon name="chevron-left" /><span>上一章</span></button>
    <button type="button" class="reader-control" :disabled="blocked || !book" @click="emit('panel', 'directory', $event)"><AppIcon name="list" /><span>目录</span></button>
    <button type="button" class="reader-control" :class="{ speaking }" :disabled="blocked || !book" @click="emit('panel', 'tts', $event)"><AppIcon name="headphones" /><span>{{ speaking ? '朗读中' : '朗读' }}</span></button>
    <button type="button" class="reader-control" @click="emit('panel', 'settings', $event)"><AppIcon name="settings" /><span>设置</span></button>
    <button type="button" class="reader-control" :disabled="next === null || blocked" @click="next !== null && emit('navigate', next)"><AppIcon name="chevron-right" /><span>下一章</span></button>
  </nav>
</template>

<style scoped>
.reader-overlay {
  position: fixed;
  z-index: 10;
  inset-inline: 0;
  background: color-mix(in srgb, var(--reader-paper) 88%, transparent);
  backdrop-filter: blur(12px);
  transition: opacity 200ms ease, transform 200ms ease;
}
.reader-overlay.chrome-hidden { opacity: 0; pointer-events: none; }
.reader-toolbar { top: 0; height: var(--reader-top-extent); padding-top: env(safe-area-inset-top); border-bottom: 1px solid var(--reader-border); }
.reader-toolbar.chrome-hidden { transform: translateY(-100%); }
.reader-title-row {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 100%;
  max-width: 1040px;
  margin-inline: auto;
  padding-inline: max(12px, env(safe-area-inset-left)) max(12px, env(safe-area-inset-right));
}
.reader-back { display: grid; place-items: center; width: 44px; min-height: 44px; flex-shrink: 0; border: 0; border-radius: 10px; color: var(--reader-title); background: transparent; }
.reader-back:hover:not(:disabled) { background: var(--reader-soft); }
.reader-book { display: grid; gap: 3px; min-width: 0; flex: 1; }
.reader-book strong { font: 650 16px var(--serif); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.reader-book span { color: var(--reader-muted); font-size: 11px; font-variant-numeric: tabular-nums; }
.reader-shelf-toggle { display: inline-flex; align-items: center; gap: 5px; padding: 6px 11px; min-height: var(--control-height); border-radius: var(--control-radius); border: 1px solid var(--reader-border); background: var(--reader-paper); color: var(--reader-title); white-space: nowrap; font: 13px var(--sans); }
.reader-shelf-toggle[aria-pressed=true] { background: var(--reader-soft); }
.reader-shelf-toggle .app-icon { width: 16px; height: 16px; }
.reader-navigation {
  bottom: 0;
  height: var(--reader-bottom-extent);
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 104px));
  justify-content: center;
  gap: 4px;
  padding: 5px max(8px, env(safe-area-inset-right)) max(5px, env(safe-area-inset-bottom)) max(8px, env(safe-area-inset-left));
  border-top: 1px solid var(--reader-border);
}
.reader-navigation.chrome-hidden { transform: translateY(100%); }
.reader-control { display: flex; gap: 6px; align-items: center; justify-content: center; padding: 4px; border: 0; border-radius: var(--control-radius); background: transparent; color: var(--reader-text); font: 13px var(--sans); }
.reader-control.speaking { background: var(--reader-soft); color: var(--reader-title); font-weight: 650; }
.reader-control:hover:not(:disabled) { background: var(--reader-soft); }
button:disabled { opacity: .45; cursor: default; }
@media (max-width: 600px) {
  .reader-title-row { gap: 5px; }
  .reader-navigation { grid-template-columns: repeat(5, minmax(0, 1fr)); }
  .reader-control { flex-direction: column; gap: 2px; font-size: 11px; }
  .reader-control-work { display: none; }
}
@media (prefers-reduced-motion: reduce) { .reader-overlay { transition: none; } }
</style>
