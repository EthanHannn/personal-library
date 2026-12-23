<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import type { FeaturedBook } from '../../api'
import BookCover from '../book/BookCover.vue'
import AppIcon from '../ui/AppIcon.vue'

const props = defineProps<{ books: FeaturedBook[] }>()
const selected = shallowRef(0)
const book = computed(() => props.books[selected.value])
watch(() => props.books, (books, previous) => {
  const current = previous[selected.value]?.id
  selected.value = Math.max(0, books.findIndex(item => item.id === current))
})
function step(delta: number) {
  selected.value = (selected.value + delta + props.books.length) % props.books.length
}
</script>

<template>
  <section v-if="book" class="featured" aria-label="书房精选" aria-roledescription="轮播"
    @keydown.left.prevent="step(-1)" @keydown.right.prevent="step(1)">
    <header class="section-heading">
      <h2>书房精选</h2>
      <div v-if="books.length > 1" class="featured-controls" role="group" aria-label="选择精选作品">
        <button class="icon-button" aria-label="上一本精选" @click="step(-1)"><AppIcon name="chevron-left" /></button>
        <button v-for="(item, index) in books" :key="item.id" type="button" class="featured-dot"
          :aria-pressed="index === selected" :aria-label="`第 ${index + 1} 本：${item.title}`" @click="selected = index" />
        <button class="icon-button" aria-label="下一本精选" @click="step(1)"><AppIcon name="chevron-right" /></button>
      </div>
    </header>
    <div class="featured-main" aria-live="polite" aria-atomic="true">
      <RouterLink class="featured-cover" :to="`/book/${book.id}`" :aria-label="`查看《${book.title}》详情`">
        <BookCover :key="book.id" :title="book.title" :src="book.coverUrl" eager />
      </RouterLink>
      <div class="featured-info">
        <h1 class="featured-title">{{ book.title }}</h1>
        <div class="featured-meta">
          <RouterLink v-if="book.author" :to="`/author/${encodeURIComponent(book.author)}`">{{ book.author }}</RouterLink>
          <span v-else>作者未详</span>
          <RouterLink v-if="book.tag1" :to="`/category/${encodeURIComponent(book.tag1)}`">{{ book.tag1 }}</RouterLink>
          <RouterLink v-if="book.tag2" :to="`/category/${encodeURIComponent(book.tag2)}`">{{ book.tag2 }}</RouterLink>
          <span v-if="book.wordCount">{{ (book.wordCount / 10000).toLocaleString('zh-CN', { maximumFractionDigits: 1 }) }} 万字</span>
        </div>
        <div class="featured-rating tabular">
          <strong>{{ book.score.toFixed(1) }} 分</strong>
          <span v-if="book.popularity">{{ book.popularity.toLocaleString() }} 人评</span>
          <span v-if="book.xiancaoCount">仙草 {{ book.xiancaoCount.toLocaleString() }} 票</span>
        </div>
      </div>
      <p v-if="book.intro" class="featured-intro">{{ book.intro }}</p>
      <div class="featured-actions">
        <RouterLink class="button" :to="`/read/${book.id}`">打开阅读</RouterLink>
        <RouterLink class="text-button" :to="`/book/${book.id}`">作品详情<AppIcon name="chevron-right" /></RouterLink>
      </div>
    </div>
  </section>
</template>

<style scoped>
.featured { max-width: 1056px; }
.featured .section-heading { justify-content: flex-start; gap: 18px; }
.featured-controls,.featured-dot,.featured-actions,.featured-meta,.featured-rating { display: flex; align-items: center; }
.featured-controls { color: var(--muted); }
.featured-controls .icon-button { width: 36px; height: 36px; }
.featured-dot { justify-content: center; background: none; border: 0; width: 24px; height: 36px; padding: 0; }
.featured-dot::before { content: ""; width: 6px; height: 6px; border-radius: 6px; background: var(--muted); opacity: .35; }
.featured-dot:hover::before { opacity: .85; }
.featured-dot[aria-pressed=true]::before { width: 18px; background: var(--accent); opacity: 1; }
.featured-main {
  display: grid; grid-template-columns: clamp(156px, 14vw, 190px) minmax(0, 1fr);
  grid-template-rows: auto 1fr auto; column-gap: clamp(24px, 2.4vw, 36px); row-gap: 14px;
}
.featured-cover { grid-row: 1 / 4; align-self: start; text-decoration: none; }
.featured-info { min-width: 0; }
.featured-title,.featured-intro { display: -webkit-box; -webkit-box-orient: vertical; overflow: hidden; overflow-wrap: anywhere; }
.featured-title { font: 650 clamp(26px, 2.4vw, 36px)/1.32 var(--serif); -webkit-line-clamp: 2; }
.featured-meta,.featured-rating { gap: 4px 14px; flex-wrap: wrap; color: var(--muted); font-size: 14px; margin-top: 9px; overflow-wrap: anywhere; }
.featured-meta a { color: inherit; text-decoration: none; }
.featured-meta :first-child { color: var(--ink); font-weight: 500; }
.featured-meta a:hover { color: var(--accent); text-decoration: underline; }
.featured-rating strong { font-size: 17px; color: var(--accent); }
.featured-intro { grid-row: 2; align-self: start; max-width: 40em; margin: 0; font-size: 15px; line-height: 1.85; -webkit-line-clamp: 3; }
.featured-actions { grid-row: 3; gap: 18px; align-self: end; }
.featured-actions .text-button { color: var(--muted); gap: 2px; }
.featured-actions .app-icon { width: 16px; }
@media (max-width: 700px) {
  .featured-main { grid-template-columns: clamp(88px, 26vw, 132px) minmax(0, 1fr); gap: 14px 16px; grid-template-rows: auto auto auto; }
  .featured-cover { grid-row: 1; }
  .featured-title { font-size: clamp(21px, 5vw, 26px); }
  .featured-meta,.featured-rating { gap: 2px 9px; font-size: 13px; margin-top: 6px; }
  .featured-rating strong { font-size: 15px; }
  .featured-intro,.featured-actions { grid-column: 1 / -1; }
  .featured-intro { font-size: 14px; line-height: 1.75; }
}
</style>
