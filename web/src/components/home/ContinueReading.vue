<script setup lang="ts">
import type { CollectionEntry } from '../../api'
import BookCover from '../book/BookCover.vue'
import AppIcon from '../ui/AppIcon.vue'

defineProps<{ entries: CollectionEntry[] }>()

function completion(entry: CollectionEntry): number {
  if (!entry.progress || entry.book.chapterCount <= 0) return 0
  return Math.min(100, Math.max(0, (entry.progress.chapterIdx - 1 + entry.progress.percent) / entry.book.chapterCount * 100))
}

function formatTime(stamp?: number): string {
  if (!stamp) return ''
  const diff = Math.max(0, Date.now() - stamp)
  const minutes = Math.floor(diff / 60000)
  if (minutes < 2) return '刚刚'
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
      <h2 id="continue-title">阅读记录</h2>
      <RouterLink :to="{ path: '/bookshelf', query: { view: 'reading' } }"><span>全部</span><AppIcon name="chevron-right" /></RouterLink>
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
            <p class="continue-position tabular">第 {{ entry.progress?.chapterIdx.toLocaleString() }} 章<template v-if="entry.book.chapterCount > 0"> · 已读 {{ Math.round(completion(entry)) }}%</template><template v-else-if="entry.progress"> · 章内 {{ Math.round(entry.progress.percent * 100) }}%</template><template v-if="!entry.book.hasContent"> · 正文暂缺</template></p>
            <div v-if="entry.book.chapterCount > 0" class="continue-track" aria-hidden="true">
              <span :style="{ width: `${completion(entry)}%` }" />
            </div>
          </div>
        </RouterLink>
      </li>
    </ul>
    <div v-else class="continue-empty">
      <p>还没有阅读记录，打开任意作品即可自动记录进度。</p>
      <RouterLink class="inline-link" to="/library"><span>去书库找书</span><AppIcon name="chevron-right" /></RouterLink>
    </div>
  </section>
</template>

<style scoped>
.continue-section { margin-top: 24px; }
.continue-list { list-style: none; padding: 0; margin: 0; display: grid; grid-template-columns: repeat(auto-fit, minmax(300px, 1fr)); gap: 12px; }
.continue-card {
  display: flex; align-items: center; height: 100%; gap: 14px; padding: 14px 16px;
  border: 1px solid var(--line); background: var(--surface); border-radius: var(--radius);
  box-shadow: var(--shadow-card); text-decoration: none; color: inherit;
  transition: border-color .18s, transform .18s, box-shadow .18s;
}
.continue-card:hover { border-color: var(--accent-border-strong); transform: translateY(-2px); box-shadow: var(--shadow-hover); }
.continue-cover { width: 52px; flex-shrink: 0; }
.continue-copy { min-width: 0; flex: 1; display: flex; flex-direction: column; }
.continue-top { display: flex; align-items: baseline; justify-content: space-between; gap: 8px; }
.continue-copy h3 { margin: 0; font: 650 16px/1.4 var(--serif); color: var(--ink); overflow-wrap: anywhere; }
.continue-time { flex-shrink: 0; font-size: 11px; color: var(--muted); }
.continue-author { margin: 3px 0 0; font-size: 12px; color: var(--muted); line-height: 1.5; }
.continue-position { margin: 6px 0 0; font-size: 12px; color: var(--warm); font-weight: 500; }
.continue-track { height: 4px; border-radius: 999px; background: var(--subtle); margin-top: 6px; overflow: hidden; }
.continue-track span { display: block; height: 100%; background: var(--accent); border-radius: inherit; }
.continue-empty {
  border: 1px dashed var(--line); padding: 20px 22px; border-radius: var(--radius);
  background: var(--surface); font-size: 14px; color: var(--muted); line-height: 1.7;
}
.continue-empty p { margin: 0 0 8px; }
.inline-link { display: inline-flex; align-items: center; gap: 2px; font-size: 13px; font-weight: 500; text-decoration: none; }
.inline-link .app-icon { width: 15px; height: 15px; }
@media (max-width: 600px) {
  .continue-list { grid-template-columns: minmax(0, 1fr); gap: 10px; }
  .continue-card { padding: 12px 14px; gap: 12px; }
  .continue-cover { width: 48px; }
}
</style>
