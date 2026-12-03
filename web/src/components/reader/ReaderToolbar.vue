<script setup lang="ts">
import type { ContentBlock } from '../../api'
import AppIcon from '../ui/AppIcon.vue'

defineProps<{ book: ContentBlock['book'] | null; bookId: number; chapter: number; previous: number | null; next: number | null; blocked: boolean; inShelf: boolean; speaking: boolean; shelfPending?: boolean }>()
const emit = defineEmits<{ navigate: [chapter: number]; panel: [name: 'directory' | 'settings' | 'tts']; 'toggle-work': []; 'toggle-shelf': [] }>()
</script>

<template>
  <header class="reader-toolbar">
    <div class="reader-title-row">
      <RouterLink class="reader-back" :to="`/book/${bookId}`" aria-label="返回书目详情"><AppIcon name="arrow-left" /></RouterLink>
      <div class="reader-book"><strong>{{ book?.title ?? '正在打开书页…' }}</strong><span class="reader-muted">{{ book?.author }}<button v-if="book" type="button" class="reader-shelf-toggle" :disabled="blocked || shelfPending" :aria-pressed="inShelf" @click="emit('toggle-shelf')">{{ inShelf ? ' · 已在书架' : ' · + 书架' }}</button></span></div>
      <span class="reader-count">{{ chapter }} / {{ book?.chapterCount ?? '—' }}</span>
    </div>
  </header>
  <nav class="reader-navigation" aria-label="阅读操作">
    <button class="reader-control" :disabled="previous === null || blocked" @click="previous !== null && emit('navigate', previous)"><AppIcon name="chevron-left" /><span>上一章</span></button>
    <button class="reader-control" :disabled="blocked || !book" @click="emit('panel', 'directory')"><AppIcon name="list" /><span>目录</span></button>
    <button class="reader-control" @click="emit('panel', 'settings')"><AppIcon name="settings" /><span>设置</span></button>
    <button class="reader-control reader-control-work" :disabled="blocked || !book" @click="emit('toggle-work')"><AppIcon name="briefcase" /><span>搬砖</span></button>
    <button class="reader-control" :disabled="blocked || !book" @click="emit('panel', 'tts')"><AppIcon name="headphones" /><span>{{ speaking ? '朗读中' : '朗读' }}</span></button>
    <button class="reader-control" :disabled="next === null || blocked" @click="next !== null && emit('navigate', next)"><AppIcon name="chevron-right" /><span>下一章</span></button>
  </nav>
</template>

<style scoped>
.reader-toolbar { padding: max(10px, env(safe-area-inset-top)) max(16px, calc((100vw - 1040px) / 2)) 8px; background: var(--reader-paper); border-bottom: 1px solid var(--reader-border); flex-shrink: 0; }
.reader-title-row { display: flex; align-items: center; gap: 12px; }
.reader-back { display: grid; place-items: center; width: 44px; min-height: 44px; flex-shrink: 0; border-radius: var(--radius-sm); }
.reader-back:hover { background: var(--reader-soft); }
.reader-book { display: grid; gap: 4px; min-width: 0; flex: 1; }
.reader-book strong { font-family: var(--serif); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.reader-book span { font-size: 12px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.reader-shelf-toggle { border: 0; background: transparent; padding: 0; color: var(--reader-accent); font: inherit; cursor: pointer; }
.reader-shelf-toggle:disabled { opacity: .5; cursor: default; }
.reader-count { white-space: nowrap; font-size: 12px; color: var(--reader-muted); font-variant-numeric: tabular-nums; }
.reader-navigation { order: 10; display: grid; grid-template-columns: repeat(6, minmax(0, 110px)); justify-content: center; gap: 6px; padding: 6px max(8px, env(safe-area-inset-right)) max(6px, env(safe-area-inset-bottom)) max(8px, env(safe-area-inset-left)); border-top: 1px solid var(--reader-border); background: var(--reader-paper); flex-shrink: 0; }
.reader-control { display: flex; gap: 7px; align-items: center; justify-content: center; min-height: 48px; padding: 6px; border: 0; border-radius: var(--radius-sm); background: transparent; color: var(--reader-text); font-size: 13px; transition: background-color .15s; }
.reader-control:hover:not(:disabled) { background: var(--reader-soft); }
.reader-control:disabled { opacity: .4; cursor: default; }
@media (max-width: 600px) {
  .reader-toolbar { padding-inline: 8px 16px; }
  .reader-title-row { gap: 6px; }
  .reader-navigation { grid-template-columns: repeat(5, minmax(0, 1fr)); gap: 0; }
  .reader-control { flex-direction: column; min-height: 54px; gap: 3px; font-size: 11px; }
  .reader-control-work { display: none; }
  .reader-control .app-icon { width: 21px; height: 21px; }
}
</style>
