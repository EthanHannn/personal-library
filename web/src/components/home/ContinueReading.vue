<script setup lang="ts">
import { computed } from 'vue'
import type { CollectionEntry } from '../../api'
import AppIcon from '../ui/AppIcon.vue'

const props = defineProps<{ entry: CollectionEntry }>()
const completion = computed(() => {
  const { progress, book } = props.entry
  if (!progress || book.chapterCount <= 0) return null
  const read = progress.chapterIdx - 1 + progress.percent
  return Math.round(Math.min(100, Math.max(0, read / book.chapterCount * 100)))
})
</script>

<template>
  <nav class="reading" aria-label="最近阅读">
    <RouterLink class="resume" :to="entry.book.hasContent ? `/read/${entry.book.id}` : `/book/${entry.book.id}`">
      <span class="resume-action"><AppIcon name="shelf" />{{ entry.book.hasContent ? '继续阅读' : '最近阅读' }}</span>
      <strong>{{ entry.book.title }}</strong>
      <span v-if="!entry.book.hasContent" class="position">正文暂缺</span>
      <span v-else-if="entry.progress" class="position tabular">第 {{ entry.progress.chapterIdx.toLocaleString() }} 章 · {{ completion === null ? '章内 ' + Math.round(entry.progress.percent * 100) : '已读 ' + completion }}%</span>
    </RouterLink>
    <RouterLink class="history" to="/bookshelf?view=reading">阅读记录<AppIcon name="chevron-right" /></RouterLink>
  </nav>
</template>

<style scoped>
.reading { display: flex; align-items: center; gap: 16px; border-bottom: 1px solid var(--line); padding: 0 0 22px; margin-bottom: 24px; max-width: 1056px; }
.reading a { text-decoration: none; min-height: 44px; }
.resume { display: flex; align-items: center; gap: 20px; min-width: 0; }
.resume-action,.history { display: inline-flex; align-items: center; gap: 6px; flex-shrink: 0; font-size: 14px; }
.resume-action { color: var(--accent); font-weight: 600; }
.resume strong { color: var(--ink); font: 650 22px/1.45 var(--serif); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.position,.history { color: var(--muted); font-size: 13px; white-space: nowrap; }
.history { margin-inline-start: auto; gap: 2px; }
.history .app-icon { width: 16px; }
.resume:hover strong,.history:hover { color: var(--accent); }
@media (max-width: 650px) {
  .reading { align-items: flex-start; position: relative; gap: 0; padding-bottom: 16px; margin-bottom: 16px; }
  .resume { display: grid; grid-template-columns: minmax(0,1fr); gap: 3px; }
  .resume-action { min-height: 28px; margin-right: 88px; }
  .resume strong { font-size: 20px; }
  .history { position: absolute; right: 0; top: -8px; }
}
</style>
