<script setup lang="ts">
import { computed } from 'vue'
import type { BookState, VoteType } from '../../api'
import BookCover from './BookCover.vue'
import ShelfButton from '../library/ShelfButton.vue'
import ReadingPosition from '../library/ReadingPosition.vue'

const props = defineProps<{ state: BookState }>()
defineEmits<{ change: [inShelf: boolean] }>()

const tiers: { type: VoteType; label: string; color: string }[] = [
  { type: 'XIANCAO', label: '仙草', color: '#1f6e5c' },
  { type: 'LIANGCAO', label: '粮草', color: '#4c9581' },
  { type: 'GANCAO', label: '干草', color: '#a89f91' },
  { type: 'KUCAO', label: '枯草', color: '#d08b46' },
  { type: 'DUCAO', label: '毒草', color: '#b8402c' },
]

const sourceDist = computed(() => {
  const total = props.state.vote.source.popularity
  if (!total) return []
  return tiers.map(tier => ({
    ...tier,
    count: props.state.vote.source.counts[tier.type],
    percent: (props.state.vote.source.counts[tier.type] / total) * 100,
  }))
})
</script>

<template>
  <header class="book-overview">
    <div class="book-identity">
      <div class="detail-cover"><BookCover :title="state.book.title" :src="state.book.coverUrl" eager /></div>
      <div class="book-information">
        <h1>{{ state.book.title }}</h1>
        <p class="detail-author"><RouterLink v-if="state.book.author" :to="`/author/${encodeURIComponent(state.book.author)}`">{{ state.book.author }}</RouterLink><span v-else>作者未详</span></p>
        <p class="detail-categories"><RouterLink v-if="state.book.tag1" :to="`/category/${encodeURIComponent(state.book.tag1)}`">{{ state.book.tag1 }}</RouterLink><RouterLink v-if="state.book.tag2" :to="`/category/${encodeURIComponent(state.book.tag2)}`">{{ state.book.tag2 }}</RouterLink></p>
        <p class="detail-meta tabular"><span>{{ state.book.wordCount ? `${(state.book.wordCount / 10000).toLocaleString('zh-CN', { maximumFractionDigits: 1 })} 万字` : '字数未详' }}</span><span>{{ state.book.hasContent ? `${state.book.chapterCount.toLocaleString()} 章` : '暂无正文' }}</span></p>
        <div class="detail-rating-row">
          <p class="detail-rating tabular"><strong>{{ state.book.score.toFixed(1) }}</strong> <span>来源评分</span></p>
          <span v-if="state.vote.source.popularity" class="badge badge-warm tabular">{{ state.vote.source.popularity.toLocaleString() }} 人评</span>
        </div>
        <div v-if="sourceDist.length" class="reputation-strip" :aria-label="`历史口碑分布，共 ${state.vote.source.popularity} 票`">
          <div class="reputation-bar" aria-hidden="true">
            <span v-for="item in sourceDist" :key="item.type" :style="{ width: `${item.percent}%`, backgroundColor: item.color }" :title="`${item.label} ${item.count} 票 (${Math.round(item.percent)}%)`" />
          </div>
          <p class="reputation-legend tabular">
            <span v-for="item in sourceDist" :key="item.type" class="legend-item">
              <i :style="{ backgroundColor: item.color }" aria-hidden="true" />{{ item.label }} {{ Math.round(item.percent) }}%
            </span>
          </p>
        </div>
      </div>
    </div>
    <div class="book-actions">
      <RouterLink v-if="state.book.hasContent" class="button read-action" :to="`/read/${state.book.id}`">{{ state.progress ? '继续阅读' : '开始阅读' }}</RouterLink>
      <RouterLink v-else class="button read-action" :to="{ path: '/search', query: { q: state.book.title, ...(state.book.author ? { author: state.book.author } : {}), bookId: String(state.book.id) } }">在线找正文</RouterLink>
      <ShelfButton :book-id="state.book.id" :in-shelf="state.inShelf" @change="$emit('change', $event)" />
    </div>
    <ReadingPosition v-if="state.progress" :progress="state.progress" :chapter-count="state.book.chapterCount" />
    <p v-if="state.partialContent" class="partial-notice">正文尚未收录完整，当前可读 {{ state.book.chapterCount.toLocaleString() }} 章。</p>
  </header>
</template>

<style scoped>
.book-overview {
  padding: 24px;
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: var(--radius);
  box-shadow: var(--shadow-card);
}
.book-identity { display: flex; align-items: flex-start; gap: 26px; }
.detail-cover { width: 132px; flex: 0 0 auto; box-shadow: 0 10px 24px rgba(28, 25, 23, .14); border-radius: 6px; }
.book-information { min-width: 0; flex: 1; }
.book-information h1 { margin: 0 0 8px; font: 700 clamp(22px, 3vw, 28px)/1.35 var(--serif); color: var(--ink); }
.detail-author { margin: 0 0 10px; font-size: 14px; }
.detail-author a { text-decoration: none; font-weight: 500; }
.detail-author a:hover { text-decoration: underline; }
.detail-categories { display: flex; flex-wrap: wrap; gap: 6px; margin: 0 0 10px; }
.detail-categories a {
  color: var(--muted); border: 1px solid var(--line); background: var(--subtle);
  border-radius: 6px; padding: 3px 9px; font-size: 12px; text-decoration: none;
  transition: border-color .15s, color .15s, background-color .15s;
}
.detail-categories a:hover { border-color: var(--accent); color: var(--accent); background: var(--accent-soft); }
.detail-meta { display: flex; flex-wrap: wrap; gap: 12px; color: var(--muted); margin: 0; font-size: 13px; line-height: 1.7; }
.detail-rating-row { display: flex; align-items: center; flex-wrap: wrap; gap: 10px; margin-top: 12px; }
.detail-rating { margin: 0; font-size: 12px; color: var(--muted); }
.detail-rating strong { color: var(--warm); font-size: 22px; font-weight: 700; margin-right: 4px; }
.reputation-strip { margin-top: 10px; max-width: 380px; }
.reputation-bar { display: flex; height: 7px; border-radius: 999px; overflow: hidden; background: var(--subtle); gap: 1px; }
.reputation-bar span { display: block; height: 100%; }
.reputation-legend { display: flex; flex-wrap: wrap; gap: 4px 10px; margin: 6px 0 0; font-size: 11px; color: var(--muted); }
.legend-item { display: inline-flex; align-items: center; gap: 4px; }
.legend-item i { display: inline-block; width: 7px; height: 7px; border-radius: 999px; }
.book-actions { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-top: 22px; }
.book-actions :deep(.shelf-button) { width: 100%; }
.partial-notice {
  margin: 14px 0 0; padding: 10px 14px; border-radius: var(--radius-sm);
  background: var(--warn-soft); border: 1px solid rgba(166, 99, 27, .22); color: var(--warn-ink);
  line-height: 1.7; font-size: 13px;
}
@media (max-width: 600px) {
  .book-overview { padding: 18px 16px; }
  .book-identity { gap: 16px; }
  .detail-cover { width: 92px; }
  .book-information h1 { font-size: 22px; }
  .book-actions { margin-top: 18px; }
}
@media (max-width: 360px) {
  .book-identity { gap: 14px; }
  .detail-cover { width: 78px; }
  .book-information h1 { font-size: 20px; }
}
</style>
