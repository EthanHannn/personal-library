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
      <p class="category">
        <RouterLink v-if="book.tag1" :to="`/category/${encodeURIComponent(book.tag1)}`">{{ book.tag1 }}</RouterLink>
        <span v-if="book.tag2"><template v-if="book.tag1"> · </template><RouterLink :to="`/category/${encodeURIComponent(book.tag2)}`">{{ book.tag2 }}</RouterLink></span>
        <span v-if="book.wordCount" class="tabular"><template v-if="book.tag1 || book.tag2"> · </template>{{ (book.wordCount / 10000).toLocaleString('zh-CN', { maximumFractionDigits: 1 }) }} 万字</span>
      </p>
      <slot>
        <p class="book-meta">
          <span class="badge badge-warm tabular">{{ book.score.toFixed(1) }} 分<template v-if="book.popularity"> · {{ book.popularity.toLocaleString() }} 评</template></span>
          <span class="badge" :class="book.hasContent ? 'badge-accent' : 'badge-muted'">{{ book.hasContent ? `${book.chapterCount.toLocaleString()} 章` : '暂无正文' }}</span>
        </p>
        <p v-if="sortBy === 'xiancao' && book.xiancaoCount !== undefined" class="book-extra tabular">仙草 {{ book.xiancaoCount.toLocaleString() }} 票</p>
        <p v-if="sortBy === 'popularity' && book.popularity !== undefined" class="book-extra tabular">{{ book.popularity.toLocaleString() }} 人评价</p>
      </slot>
    </div>
  </article>
</template>

<style scoped>
.book-card {
  display: flex; height: 100%; gap: 16px; padding: 18px 20px;
  background: var(--surface); border: 1px solid var(--line); border-radius: var(--radius);
  box-shadow: var(--shadow-card);
  transition: border-color .18s, transform .18s, box-shadow .18s;
}
.book-card:hover { border-color: var(--accent-border-strong); transform: translateY(-2px); box-shadow: var(--shadow-hover); }
.book-spine { flex: 0 0 70px; align-self: flex-start; display: block; text-decoration: none; }
.book-info { min-width: 0; flex: 1; }
.book-title { margin: 0; font: 650 18px/1.45 var(--serif); color: var(--ink); overflow-wrap: anywhere; }
.book-title a, .author a, .category a { color: inherit; text-decoration: none; }
.book-title a:hover, .author a:hover, .category a:hover { color: var(--accent); text-decoration: underline; }
.author { color: var(--muted); font-size: 13px; margin: 5px 0; overflow-wrap: anywhere; line-height: 1.5; }
.category { margin: 0; color: var(--muted); font-size: 12px; line-height: 1.65; overflow-wrap: anywhere; }
.book-meta { display: flex; flex-wrap: wrap; align-items: center; gap: 6px; margin: 11px 0 0; }
.book-extra { margin: 7px 0 0; font-size: 12px; color: var(--muted); }
@media (max-width: 600px) {
  .book-card { padding: 16px; gap: 14px; }
  .book-spine { flex-basis: 62px; }
  .book-title { font-size: 17px; }
}
@media (max-width: 360px) {
  .book-card { padding: 14px 12px; gap: 12px; }
  .book-spine { flex-basis: 52px; }
}
</style>
