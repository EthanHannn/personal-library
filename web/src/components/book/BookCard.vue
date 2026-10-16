<script setup lang="ts">
import type { Book, CatalogBook } from '../../api'
import BookCover from './BookCover.vue'
withDefaults(defineProps<{ book: Book & Partial<Pick<CatalogBook, 'popularity' | 'xiancaoCount'>>; headingTag?: 'h2' | 'h3'; sortBy?: string }>(), { headingTag: 'h2', sortBy: 'score' })
</script>

<template>
  <article class="book-card">
    <RouterLink class="book-spine" :to="`/book/${book.id}`" tabindex="-1" aria-hidden="true"><BookCover :title="book.title" :src="book.coverUrl" /></RouterLink>
    <div class="book-info">
      <component :is="headingTag" class="book-title"><RouterLink :to="`/book/${book.id}`">{{ book.title }}</RouterLink></component>
      <p class="author"><RouterLink v-if="book.author" :to="`/author/${encodeURIComponent(book.author)}`">{{ book.author }}</RouterLink><span v-else>作者未详</span></p>
      <p class="category"><RouterLink v-if="book.tag1" :to="`/category/${encodeURIComponent(book.tag1)}`">{{ book.tag1 }}</RouterLink><span v-if="book.tag2"><template v-if="book.tag1"> · </template><RouterLink :to="`/category/${encodeURIComponent(book.tag2)}`">{{ book.tag2 }}</RouterLink></span><span v-if="book.wordCount"><template v-if="book.tag1 || book.tag2"> · </template>{{ (book.wordCount / 10000).toLocaleString('zh-CN', { maximumFractionDigits: 1 }) }} 万字</span></p>
      <slot>
        <p class="book-meta"><span class="score">{{ book.score.toFixed(1) }} 分</span><span>{{ book.hasContent ? `${book.chapterCount.toLocaleString()} 章` : '暂无正文' }}</span></p>
        <p v-if="sortBy === 'xiancao' && book.xiancaoCount !== undefined" class="book-extra">仙草 {{ book.xiancaoCount.toLocaleString() }} 票</p>
        <p v-if="sortBy === 'popularity' && book.popularity !== undefined" class="book-extra">{{ book.popularity.toLocaleString() }} 人评价</p>
      </slot>
    </div>
  </article>
</template>

<style scoped>
.book-card { display: flex; height: 100%; gap: 16px; padding: 20px; background: var(--paper); border: 1px solid var(--line); border-radius: var(--radius); }
.book-spine { flex: 0 0 70px; align-self: flex-start; display: block; text-decoration: none; }
.book-info { min-width: 0; flex: 1; }
.book-title { margin: 0; font: 650 20px/1.5 var(--serif); overflow-wrap: anywhere; }
.book-title a, .author a, .category a { text-decoration: none; }
.book-title a:hover, .author a:hover, .category a:hover { text-decoration: underline; }
.author { color: var(--muted); font-size: 13px; margin: 6px 0; overflow-wrap: anywhere; line-height: 1.6; }
.author a, .category a { color: inherit; }
.category { margin: 0; color: var(--muted); font-size: 12px; line-height: 1.7; overflow-wrap: anywhere; }
.book-meta { display: flex; flex-wrap: wrap; gap: 12px; margin: 12px 0 0; font-size: 12px; color: var(--muted); }
.score { color: var(--ochre); font-weight: 650; }
.book-extra { margin: 8px 0 0; font-size: 12px; color: var(--muted); }
@media (max-width: 600px) { .book-card { padding: 16px; gap: 14px; }.book-spine { flex-basis: 64px; }.book-title { font-size: 18px; } }
@media (max-width: 360px) { .book-card { padding: 14px 12px; gap: 12px; }.book-spine { flex-basis: 52px; } }
</style>
