<script setup lang="ts">
import type { CollectionEntry } from '../../api'
import BookCover from '../book/BookCover.vue'

defineProps<{ entries: CollectionEntry[] }>()

function completion(entry: CollectionEntry): number {
  if (!entry.progress || entry.book.chapterCount <= 0) return 0
  return Math.min(100, Math.max(0, (entry.progress.chapterIdx - 1 + entry.progress.percent) / entry.book.chapterCount * 100))
}

function formatTime(stamp?: number): string {
  if (!stamp) return ''
  const diff = Math.max(0, Date.now() - stamp)
  const minutes = Math.floor(diff / 60000)
  if (minutes < 2) return '刚刚阅读'
  if (minutes < 60) return `${minutes} 分钟前`
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return `${hours} 小时前`
  const days = Math.floor(hours / 24)
  if (days < 14) return `${days} 天前`
  return new Date(stamp).toLocaleDateString('zh-CN')
}
</script>

<template>
  <section class="continue-section" aria-labelledby="continue-title">
    <div class="section-heading">
      <div>
        <h2 id="continue-title">接着上次读</h2>
        <p class="muted">保留上次离开的章节与进度，点击即刻续读。</p>
      </div>
      <RouterLink :to="{ path: '/bookshelf', query: { view: 'reading' } }">全部阅读记录 →</RouterLink>
    </div>
    <ul v-if="entries.length" class="continue-list">
      <li v-for="entry in entries" :key="entry.book.id">
        <RouterLink class="continue-card" :to="entry.book.hasContent ? `/read/${entry.book.id}` : `/book/${entry.book.id}`">
          <div class="continue-cover"><BookCover :title="entry.book.title" :src="entry.book.coverUrl" /></div>
          <div class="continue-copy">
            <div class="continue-top">
              <h3>{{ entry.book.title }}</h3>
              <span v-if="entry.progress?.updatedAt" class="continue-time">{{ formatTime(entry.progress.updatedAt) }}</span>
            </div>
            <p class="continue-author">{{ entry.book.author || '作者未详' }}<template v-if="entry.book.tag1"> · {{ entry.book.tag1 }}</template></p>
            <p class="continue-position tabular">第 {{ entry.progress?.chapterIdx.toLocaleString() }} 章 · 章内 {{ Math.round((entry.progress?.percent ?? 0) * 100) }}%<template v-if="entry.book.chapterCount > 0"> · 全书约 {{ Math.round(completion(entry)) }}%</template></p>
            <div v-if="entry.book.chapterCount > 0" class="continue-track" aria-hidden="true">
              <span :style="{ width: `${completion(entry)}%` }" />
            </div>
            <span class="continue-cta">{{ entry.book.hasContent ? '继续阅读 →' : '正文暂缺 · 查看书目 →' }}</span>
          </div>
        </RouterLink>
      </li>
    </ul>
    <div v-else class="continue-empty">
      <p>还没有阅读记录。打开任意一本书，书房会自动记住你的章节和段落位置。</p>
      <RouterLink to="/library">去书库找书 →</RouterLink>
    </div>
  </section>
</template>

<style scoped>
.continue-section { margin-top: var(--space-section); }
.continue-list { list-style: none; padding: 0; margin: 0; display: grid; grid-template-columns: repeat(auto-fit, minmax(300px, 1fr)); gap: 16px; }
.continue-card {
  display: flex; height: 100%; gap: 16px; padding: 18px 20px;
  border: 1px solid var(--line); background: var(--surface); border-radius: var(--radius);
  box-shadow: var(--shadow-card); text-decoration: none; color: inherit;
  transition: border-color .18s, transform .18s, box-shadow .18s;
}
.continue-card:hover { border-color: var(--accent-border-strong); transform: translateY(-2px); box-shadow: var(--shadow-hover); }
.continue-cover { width: 58px; flex-shrink: 0; }
.continue-copy { min-width: 0; flex: 1; display: flex; flex-direction: column; }
.continue-top { display: flex; align-items: baseline; justify-content: space-between; gap: 8px; }
.continue-copy h3 { margin: 0; font: 650 17px/1.45 var(--serif); color: var(--ink); overflow-wrap: anywhere; }
.continue-time { flex-shrink: 0; font-size: 11px; color: var(--muted); }
.continue-author { margin: 4px 0 0; font-size: 12px; color: var(--muted); line-height: 1.5; }
.continue-position { margin: 8px 0 0; font-size: 12px; color: var(--warm); font-weight: 500; }
.continue-track { height: 5px; border-radius: 999px; background: var(--subtle); margin-top: 7px; overflow: hidden; }
.continue-track span { display: block; height: 100%; background: var(--accent); border-radius: inherit; }
.continue-cta { margin-top: auto; padding-top: 10px; font-size: 13px; font-weight: 600; color: var(--accent); }
.continue-empty {
  border: 1px dashed var(--line); padding: 22px 24px; border-radius: var(--radius);
  background: var(--surface); font-size: 14px; color: var(--muted); line-height: 1.7;
}
.continue-empty p { margin: 0 0 8px; }
@media (max-width: 600px) {
  .continue-list { grid-template-columns: minmax(0, 1fr); gap: 12px; }
  .continue-card { padding: 16px; gap: 14px; }
  .continue-cover { width: 52px; }
}
</style>
