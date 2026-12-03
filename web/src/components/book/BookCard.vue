<script setup lang="ts">
import { useRouter } from 'vue-router'
import type { Book, CatalogBook } from '../../api'
import BookCover from './BookCover.vue'

const props = withDefaults(defineProps<{ book: Book & Partial<Pick<CatalogBook, 'popularity' | 'xiancaoCount'>>; headingTag?: 'h2' | 'h3'; sortBy?: string }>(), { headingTag: 'h2', sortBy: 'score' })
const router = useRouter()

function openCard(event: MouseEvent) {
  if (window.getSelection?.()?.toString()) return
  const target = event.target
  if (target instanceof Element && target.closest('a, button, input, select, textarea, summary, label')) return
  void router?.push(`/book/${props.book.id}`)
}
</script>

<template>
  <article class="book-card" @click="openCard">
    <RouterLink class="book-spine" :to="`/book/${book.id}`" tabindex="-1" aria-hidden="true"><BookCover :title="book.title" :src="book.coverUrl" /></RouterLink>
    <div class="book-info">
      <component :is="headingTag" class="book-title"><RouterLink :to="`/book/${book.id}`">{{ book.title }}</RouterLink></component>
      <p class="book-sub">
        <span class="author"><RouterLink v-if="book.author" :to="`/author/${encodeURIComponent(book.author)}`">{{ book.author }}</RouterLink><span v-else>作者未详</span></span>
        <span v-if="book.tag1" class="category"> · <RouterLink :to="`/category/${encodeURIComponent(book.tag1)}`">{{ book.tag1 }}</RouterLink></span>
        <span v-if="book.tag2" class="category"> · <RouterLink :to="`/category/${encodeURIComponent(book.tag2)}`">{{ book.tag2 }}</RouterLink></span>
        <span v-if="book.wordCount" class="category tabular"> · {{ (book.wordCount / 10000).toLocaleString('zh-CN', { maximumFractionDigits: 1 }) }} 万字</span>
      </p>
      <slot>
        <p class="book-meta">
          <span class="badge badge-warm tabular">{{ book.score.toFixed(1) }} 分<template v-if="book.popularity"> · {{ book.popularity.toLocaleString() }} 评</template></span>
          <span class="badge" :class="book.hasContent ? 'badge-accent' : 'badge-muted'">{{ book.hasContent ? `${book.chapterCount.toLocaleString()} 章` : '暂无正文' }}</span>
          <span v-if="sortBy === 'xiancao' && book.xiancaoCount !== undefined" class="book-extra tabular">仙草 {{ book.xiancaoCount.toLocaleString() }}</span>
        </p>
      </slot>
    </div>
  </article>
</template>

<style scoped>
.book-card {
  display: flex; height: 100%; gap: 14px; padding: 14px 16px; cursor: pointer;
  background: var(--surface); border: 1px solid var(--line); border-radius: var(--radius);
  box-shadow: var(--shadow-card);
  transition: border-color .18s, transform .18s, box-shadow .18s;
}
.book-card:hover { border-color: var(--accent-border-strong); transform: translateY(-2px); box-shadow: var(--shadow-hover); }
.book-spine { flex: 0 0 62px; align-self: flex-start; display: block; text-decoration: none; }
.book-info { min-width: 0; flex: 1; }
.book-title {
  margin: 0; font: 650 16.5px/1.4 var(--serif); color: var(--ink); overflow-wrap: anywhere;
  display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden;
}
.book-title a, .book-sub a { color: inherit; text-decoration: none; }
.book-title a:hover, .book-sub a:hover { color: var(--accent); text-decoration: underline; }
.book-sub {
  margin: 4px 0 0; color: var(--muted); font-size: 12.5px; line-height: 1.5;
  overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
.book-meta { display: flex; flex-wrap: wrap; align-items: center; gap: 5px 6px; margin: 8px 0 0; }
.book-extra { font-size: 11.5px; color: var(--muted); }
@media (max-width: 600px) {
  .book-card { padding: 12px 14px; gap: 12px; }
  .book-spine { flex-basis: 54px; }
  .book-title { font-size: 15.5px; line-height: 1.38; }
  .book-sub { font-size: 12px; }
}
@media (max-width: 360px) {
  .book-card { padding: 11px 12px; gap: 10px; }
  .book-spine { flex-basis: 48px; }
}
</style>
