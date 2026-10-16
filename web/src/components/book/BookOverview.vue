<script setup lang="ts">
import type { BookState } from '../../api'
import BookCover from './BookCover.vue'
import ShelfButton from '../library/ShelfButton.vue'
import ReadingPosition from '../library/ReadingPosition.vue'

defineProps<{ state: BookState }>()
defineEmits<{ change: [inShelf: boolean] }>()
</script>

<template>
  <header class="book-overview">
    <div class="book-identity">
      <div class="detail-cover"><BookCover :title="state.book.title" :src="state.book.coverUrl" eager /></div>
      <div class="book-information">
        <h1>{{ state.book.title }}</h1>
        <p class="detail-author"><RouterLink v-if="state.book.author" :to="`/author/${encodeURIComponent(state.book.author)}`">{{ state.book.author }}</RouterLink><span v-else>作者未详</span></p>
        <p class="detail-categories"><RouterLink v-if="state.book.tag1" :to="`/category/${encodeURIComponent(state.book.tag1)}`">{{ state.book.tag1 }}</RouterLink><RouterLink v-if="state.book.tag2" :to="`/category/${encodeURIComponent(state.book.tag2)}`">{{ state.book.tag2 }}</RouterLink></p>
        <p class="detail-meta"><span>{{ state.book.wordCount ? `${(state.book.wordCount / 10000).toLocaleString('zh-CN', { maximumFractionDigits: 1 })} 万字` : '字数未详' }}</span><span>{{ state.book.hasContent ? `${state.book.chapterCount.toLocaleString()} 章` : '暂无正文' }}</span></p>
        <p class="detail-rating"><strong>{{ state.book.score.toFixed(1) }}</strong> <span>来源评分</span></p>
      </div>
    </div>
    <div class="book-actions">
      <RouterLink v-if="state.book.hasContent" class="button read-action" :to="`/read/${state.book.id}`">{{ state.progress ? '继续阅读' : '开始阅读' }}</RouterLink>
      <RouterLink v-else class="button read-action" to="/search">在线找正文</RouterLink>
      <ShelfButton :book-id="state.book.id" :in-shelf="state.inShelf" @change="$emit('change', $event)" />
    </div>
    <ReadingPosition v-if="state.progress" :progress="state.progress" :chapter-count="state.book.chapterCount" />
    <p v-if="state.partialContent" class="partial-notice">正文尚未收录完整，当前可读 {{ state.book.chapterCount.toLocaleString() }} 章。</p>
  </header>
</template>

<style scoped>
.book-identity { display: flex; align-items: flex-start; gap: 28px; }
.detail-cover { width: 128px; flex: 0 0 auto; box-shadow: 0 8px 20px #263e3514; }
.book-information { min-width: 0; }.book-information h1 { margin: 0 0 10px; font-size: 30px; line-height: 1.4; }
.detail-author { margin: 0 0 12px; font-size: 14px; }.detail-author a { text-decoration: none; }
.detail-categories { display: flex; flex-wrap: wrap; gap: 8px; margin: 0 0 12px; }
.detail-categories a { color: var(--muted); border: 1px solid var(--line); border-radius: 4px; padding: 3px 7px; font-size: 12px; text-decoration: none; }
.detail-meta { display: flex; flex-wrap: wrap; gap: 12px; color: var(--muted); margin: 0; font-size: 13px; line-height: 1.7; }
.detail-rating { margin: 10px 0 0; font-size: 12px; color: var(--muted); }.detail-rating strong { color: var(--ochre); font-size: 20px; margin-right: 6px; }
.book-actions { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-top: 24px; }
.book-actions :deep(.shelf-button) { width: 100%; background: var(--paper); border-color: var(--green); }
.partial-notice { color: var(--ochre); line-height: 1.8; font-size: 13px; margin: 14px 0 0; }
@media (max-width: 600px) { .book-identity { gap: 18px; }.detail-cover { width: 94px; }.book-information h1 { font-size: 23px; }.detail-author { margin-bottom: 10px; }.detail-categories { margin-bottom: 8px; }.book-actions { margin-top: 20px; } }
@media (max-width: 360px) { .book-identity { gap: 14px; }.detail-cover { width: 80px; }.book-information h1 { font-size: 21px; } }
</style>
