<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import type { FeaturedBook } from '../../api'
import BookCover from '../book/BookCover.vue'
import AppIcon from '../ui/AppIcon.vue'

const props = defineProps<{ books: FeaturedBook[] }>()
const selected = shallowRef(0)
const book = computed(() => props.books[selected.value])
watch(() => props.books, () => { selected.value = 0 })
function step(delta: number) { selected.value = (selected.value + delta + props.books.length) % props.books.length }
function select(index: number) { selected.value = index }
</script>

<template>
  <section class="featured" aria-label="书房精选" aria-roledescription="轮播" @keydown.left="books.length > 1 && step(-1)" @keydown.right="books.length > 1 && step(1)">
    <header class="featured-heading">
      <span class="featured-kicker"><AppIcon name="sparkles" /><span>书房精选</span></span>
      <div v-if="books.length > 1" class="featured-controls">
        <button class="icon-button" aria-label="上一本精选" @click="step(-1)"><AppIcon name="chevron-left" /></button>
        <span class="tabular">{{ selected + 1 }} / {{ books.length }}</span>
        <button class="icon-button" aria-label="下一本精选" @click="step(1)"><AppIcon name="chevron-right" /></button>
      </div>
    </header>
    <div :key="book?.id ?? 'empty'" class="featured-main" aria-live="polite" aria-atomic="true">
      <div class="featured-copy">
        <template v-if="book">
          <h1 class="featured-title">{{ book.title }}</h1>
          <div class="featured-meta-row">
            <RouterLink v-if="book.author" class="featured-author-link" :to="`/author/${encodeURIComponent(book.author)}`">{{ book.author }}</RouterLink>
            <span v-else class="featured-author-text">作者未详</span>
            <RouterLink v-if="book.tag1" class="featured-tag" :to="`/category/${encodeURIComponent(book.tag1)}`">{{ book.tag1 }}</RouterLink>
            <RouterLink v-if="book.tag2" class="featured-tag" :to="`/category/${encodeURIComponent(book.tag2)}`">{{ book.tag2 }}</RouterLink>
            <span v-if="book.wordCount" class="featured-words tabular">{{ (book.wordCount / 10000).toLocaleString('zh-CN', { maximumFractionDigits: 1 }) }} 万字</span>
          </div>
          <p class="featured-intro">{{ book.intro || '打开书页，开始一段新的阅读。' }}</p>
          <div class="featured-rating">
            <span class="featured-score tabular"><strong>{{ book.score.toFixed(1) }}</strong> 分</span>
            <span v-if="book.popularity" class="featured-stat tabular">{{ book.popularity.toLocaleString() }} 人评</span>
            <span v-if="book.xiancaoCount" class="featured-stat tabular">仙草 {{ book.xiancaoCount.toLocaleString() }} 票</span>
          </div>
        </template>
        <template v-else>
          <h1 class="featured-title">挑一本，慢慢读</h1>
          <div class="featured-meta-row" aria-hidden="true" />
          <p class="featured-intro">从书库中找一本想读的书，留下一段自己的阅读印记。</p>
          <div class="featured-rating" aria-hidden="true" />
        </template>
      </div>
      <RouterLink v-if="book" class="featured-cover" :to="'/book/' + book.id" :aria-label="'查看《' + book.title + '》详情'">
        <BookCover :title="book.title" :src="book.coverUrl" eager />
      </RouterLink>
    </div>
    <footer class="featured-footer">
      <div class="featured-actions">
        <template v-if="book">
          <RouterLink class="button featured-primary" :to="'/read/' + book.id">打开阅读</RouterLink>
          <RouterLink class="featured-detail" :to="'/book/' + book.id"><span>作品详情</span><AppIcon name="chevron-right" /></RouterLink>
        </template>
        <RouterLink v-else class="button featured-primary" to="/library">浏览书库</RouterLink>
      </div>
      <div v-if="books.length > 1" class="featured-dots" role="tablist" aria-label="选择精选作品">
        <button
          v-for="(item, index) in books"
          :key="item.id"
          type="button"
          class="featured-dot"
          role="tab"
          :aria-selected="index === selected"
          :aria-label="`第 ${index + 1} 本：${item.title}`"
          @click="select(index)"
        />
      </div>
    </footer>
  </section>
</template>

<style scoped>
@keyframes featured-fade-in {
  from { opacity: .35; transform: translateY(2px); }
  to { opacity: 1; transform: none; }
}
.featured {
  position: relative;
  overflow: hidden;
  border-radius: 20px;
  padding: 18px 32px 26px;
  color: var(--banner-ink);
  background: var(--banner-bg);
  border: 1px solid var(--banner-border);
  box-shadow: var(--banner-shadow);
  transition: background .24s ease, border-color .24s ease, box-shadow .24s ease;
}
.featured-heading { display: flex; justify-content: space-between; align-items: center; min-height: 44px; margin-bottom: 14px; gap: 12px; }
.featured-kicker {
  display: inline-flex; align-items: center; gap: 6px; padding: 4px 11px; border-radius: 999px;
  background: var(--banner-kicker-bg); border: 1px solid var(--banner-kicker-border);
  color: var(--banner-kicker-ink); font-size: 12px; font-weight: 600; letter-spacing: .2px;
}
.featured-kicker .app-icon { width: 14px; height: 14px; }
.featured-controls { display: flex; align-items: center; gap: 4px; font-size: 12px; color: var(--banner-muted); }
.featured-controls .icon-button { color: var(--banner-ink); }
.featured-controls .icon-button:hover { background: var(--banner-ctrl-hover); color: var(--banner-ink); }
.featured-controls .app-icon { width: 17px; height: 17px; }
.featured-main {
  display: flex; align-items: flex-start; gap: 32px; min-height: 196px;
  animation: featured-fade-in 180ms ease-out;
}
.featured-copy { flex: 1; min-width: 0; }
.featured-title {
  color: var(--banner-ink); font: 700 clamp(24px, 3vw, 32px)/1.35 var(--serif); margin: 0; letter-spacing: -.2px;
  height: 1.35em; white-space: nowrap; overflow: hidden; text-overflow: ellipsis;
}
.featured-meta-row {
  display: flex; align-items: center; flex-wrap: nowrap; gap: 8px; margin: 12px 0 0;
  height: 26px; min-height: 26px; overflow: hidden; font-size: 13px; color: var(--banner-muted);
}
.featured-author-link {
  color: var(--banner-ink); font-weight: 600; text-decoration: none;
  min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
.featured-author-link:hover { text-decoration: underline; }
.featured-author-text {
  color: var(--banner-muted);
  min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
.featured-tag {
  display: inline-flex; align-items: center; flex-shrink: 0; white-space: nowrap;
  padding: 2px 9px; border-radius: 999px;
  background: var(--banner-tag-bg); color: var(--banner-tag-ink); font-size: 12px; text-decoration: none;
  transition: filter .15s;
}
.featured-tag:hover { filter: brightness(.95); }
.featured-words { font-size: 12px; color: var(--banner-muted); flex-shrink: 0; white-space: nowrap; }
.featured-intro {
  max-width: 48em; font-size: 14px; line-height: 1.8; margin: 12px 0 0; color: var(--banner-muted);
  display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 3; overflow: hidden; overflow-wrap: anywhere;
  height: calc(1.8em * 3); min-height: calc(1.8em * 3);
}
.featured-rating {
  display: flex; align-items: baseline; flex-wrap: nowrap; gap: 12px; margin-top: 14px;
  min-height: 32px; overflow: hidden;
}
.featured-score { color: var(--banner-score-ink); font-size: 13px; font-weight: 600; white-space: nowrap; }
.featured-score strong { font-size: 22px; font-weight: 700; margin-right: 2px; }
.featured-stat {
  font-size: 12px; color: var(--banner-stat-ink); padding: 2px 8px; border-radius: 6px;
  background: var(--banner-stat-bg); white-space: nowrap; flex-shrink: 0;
}
.featured-cover {
  width: 128px; flex: 0 0 auto; text-decoration: none; border-radius: 8px;
  box-shadow: var(--banner-cover-shadow); transition: transform .2s;
}
.featured-cover:hover { transform: translateY(-2px); }
.featured-footer { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 14px; margin-top: 22px; }
.featured-actions { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
.featured-primary {
  background: var(--banner-primary-bg); color: var(--banner-primary-ink); border-color: var(--banner-primary-bg);
  box-shadow: 0 2px 8px rgba(0, 0, 0, .10);
}
.featured-primary:hover:not(:disabled) {
  background: var(--banner-primary-hover); color: var(--banner-primary-ink); border-color: var(--banner-primary-hover);
}
.featured-detail {
  display: inline-flex; align-items: center; gap: 4px; color: var(--banner-secondary-ink); min-height: 44px; padding: 0 14px;
  border-radius: var(--radius-sm); background: var(--banner-secondary-bg); border: 1px solid var(--banner-secondary-border);
  font-size: 13px; font-weight: 500; text-decoration: none; transition: filter .15s;
}
.featured-detail:hover { filter: brightness(.97); }
.featured-detail .app-icon { width: 15px; height: 15px; }
.featured-dots { display: flex; align-items: center; gap: 6px; }
.featured-dot {
  width: 8px; height: 8px; padding: 0; border: 0; border-radius: 999px;
  background: var(--banner-dot); transition: width .2s, background-color .2s;
}
.featured-dot[aria-selected=true] { width: 22px; background: var(--banner-dot-active); }
@media (max-width: 600px) {
  .featured { padding: 14px 16px 16px; border-radius: 16px; }
  .featured-heading { min-height: 36px; margin-bottom: 10px; }
  .featured-controls .icon-button { width: 36px; height: 36px; }
  .featured-main {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 74px;
    grid-template-rows: auto 1fr auto auto;
    column-gap: 14px;
    row-gap: 0;
    min-height: auto;
    align-items: start;
  }
  .featured-main:not(:has(.featured-cover)) { grid-template-columns: minmax(0, 1fr); }
  .featured-copy { display: contents; }
  .featured-cover {
    grid-column: 2; grid-row: 1 / span 2;
    width: 74px; align-self: start;
  }
  .featured-title {
    grid-column: 1; grid-row: 1;
    font-size: 20px; line-height: 1.3; white-space: normal;
    display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 2;
    height: auto; min-height: 0;
  }
  .featured-meta-row {
    grid-column: 1; grid-row: 2;
    font-size: 12px; margin-top: 8px; gap: 6px; row-gap: 6px;
    flex-wrap: wrap; align-content: flex-start;
    height: auto; min-height: 0; overflow: visible;
  }
  .featured-author-link, .featured-author-text { flex-shrink: 0; max-width: 100%; }
  .featured-tag { padding: 2px 8px; font-size: 11.5px; }
  .featured-intro {
    grid-column: 1 / -1; grid-row: 3;
    -webkit-line-clamp: 2; font-size: 13px; line-height: 1.65; margin-top: 12px;
    height: auto; min-height: calc(1.65em * 2);
  }
  .featured-rating {
    grid-column: 1 / -1; grid-row: 4;
    margin-top: 10px; gap: 8px; row-gap: 6px;
    align-items: center; flex-wrap: wrap;
    height: auto; min-height: 0; overflow: visible;
  }
  .featured-score strong { font-size: 20px; }
  .featured-footer { margin-top: 14px; gap: 10px; }
  .featured-actions { gap: 8px; }
  .featured-primary { min-height: 38px; padding: 0 14px; font-size: 13px; }
  .featured-detail { min-height: 38px; padding: 0 11px; font-size: 13px; }
}
@media (max-width: 360px) {
  .featured { padding: 12px 14px 16px; }
  .featured-main { grid-template-columns: minmax(0, 1fr) 68px; column-gap: 12px; }
  .featured-cover { width: 68px; }
  .featured-title { font-size: 19px; }
}
</style>
