<script setup lang="ts">
import type { ContentBlock } from '../../api'
import AppIcon from '../ui/AppIcon.vue'

defineProps<{ book: ContentBlock['book'] | null; bookId: number; chapter: number; previous: number | null; next: number | null; loading: boolean; blocked: boolean; inShelf: boolean; message: string; speaking: boolean }>()
const emit = defineEmits<{ navigate: [chapter: number]; panel: [name: 'directory' | 'settings' | 'tts']; retry: [] }>()
</script>

<template>
  <header class="reader-toolbar">
    <div class="reader-title-row">
      <RouterLink class="reader-back" :to="`/book/${bookId}`" aria-label="返回书目详情"><AppIcon name="arrow-left" /></RouterLink>
      <div class="reader-book"><strong>{{ book?.title ?? '正在打开书页…' }}</strong><span class="reader-muted">{{ book?.author }}<template v-if="inShelf"> · 已在书架</template></span></div>
      <span class="reader-count">{{ chapter }} / {{ book?.chapterCount ?? '—' }}</span>
    </div>
    <div class="reader-sync" role="status">{{ loading ? '正在打开章节…' : message }}<button v-if="message.includes('重试')" class="reader-retry" @click="emit('retry')">重试同步</button></div>
  </header>
  <nav class="reader-navigation" aria-label="阅读操作">
    <button class="reader-control" :disabled="previous === null || blocked" @click="previous !== null && emit('navigate', previous)"><AppIcon name="chevron-left" /><span>上一章</span></button>
    <button class="reader-control" :disabled="blocked || !book" @click="emit('panel', 'directory')"><AppIcon name="list" /><span>目录</span></button>
    <button class="reader-control" @click="emit('panel', 'settings')"><AppIcon name="settings" /><span>设置</span></button>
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
.reader-count { white-space: nowrap; font-size: 12px; color: var(--reader-muted); font-variant-numeric: tabular-nums; }
.reader-sync { color: var(--reader-muted); font-size: 11px; line-height: 18px; min-height: 18px; margin-top: 4px; text-align: right; }
.reader-retry { margin-left: 10px; min-height: 44px; border: 0; background: none; color: var(--reader-accent); text-decoration: underline; }
.reader-navigation { order: 10; display: grid; grid-template-columns: repeat(5, minmax(0, 120px)); justify-content: center; gap: 8px; padding: 6px max(8px, env(safe-area-inset-right)) max(6px, env(safe-area-inset-bottom)) max(8px, env(safe-area-inset-left)); border-top: 1px solid var(--reader-border); background: var(--reader-paper); flex-shrink: 0; }
.reader-control { display: flex; gap: 7px; align-items: center; justify-content: center; min-height: 48px; padding: 6px; border: 0; border-radius: var(--radius-sm); background: transparent; color: var(--reader-text); font-size: 13px; }
.reader-control:hover:not(:disabled) { background: var(--reader-soft); }
.reader-control:disabled { opacity: .4; cursor: default; }
@media (max-width: 600px) {
  .reader-toolbar { padding-inline: 8px 16px; }
  .reader-title-row { gap: 6px; }
  .reader-navigation { gap: 0; }
  .reader-control { flex-direction: column; min-height: 54px; gap: 3px; font-size: 11px; }
  .reader-control .app-icon { width: 21px; height: 21px; }
}
</style>
