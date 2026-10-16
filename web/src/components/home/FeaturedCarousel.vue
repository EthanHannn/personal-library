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
</script>

<template>
  <section class="featured" aria-label="书房精选" aria-roledescription="轮播">
    <header class="featured-heading">
      <span class="featured-kicker">书房精选</span>
      <div v-if="books.length > 1" class="featured-controls"><button class="icon-button" aria-label="上一本精选" @click="step(-1)"><AppIcon name="chevron-left" /></button><span>{{ selected + 1 }} / {{ books.length }}</span><button class="icon-button" aria-label="下一本精选" @click="step(1)"><AppIcon name="chevron-right" /></button></div>
    </header>
    <div class="featured-main" aria-live="polite" aria-atomic="true">
      <div class="featured-copy">
        <template v-if="book">
          <h1 class="featured-title">{{ book.title }}</h1>
          <p class="featured-author">{{ book.author }}<span v-if="book.tag1"> · {{ book.tag1 }}</span></p>
          <p class="featured-intro">{{ book.intro || '打开书页，开始一段新的阅读。' }}</p>
          <p class="featured-rating"><strong>{{ book.score.toFixed(1) }}</strong> 分</p>
        </template>
        <template v-else><h1 class="featured-title">挑一本，慢慢读</h1><p class="featured-intro">从书库中找一本想读的书。</p></template>
      </div>
      <RouterLink v-if="book" class="featured-cover" :to="'/book/' + book.id" :aria-label="'查看《' + book.title + '》详情'"><BookCover :title="book.title" :src="book.coverUrl" eager /></RouterLink>
    </div>
    <div class="featured-actions">
      <template v-if="book"><RouterLink class="button" :to="'/read/' + book.id">打开阅读</RouterLink><RouterLink class="featured-detail" :to="'/book/' + book.id">作品详情<AppIcon name="chevron-right" /></RouterLink></template>
      <RouterLink v-else class="button" to="/library">浏览书库</RouterLink>
    </div>
  </section>
</template>

<style scoped>
.featured { background: var(--green); color: #e7eee7; border-radius: var(--radius); padding: 16px 32px 28px; }
.featured-heading { display: flex; justify-content: space-between; align-items: center; min-height: 44px; margin-bottom: 16px; }
.featured-kicker { color: #c5d6c6; font-size: 12px; }
.featured-controls { display: flex; align-items: center; gap: 4px; font-size: 12px; font-variant-numeric: tabular-nums; color: #d1ddd3; }
.featured-controls .icon-button:hover { background: #ffffff15; }
.featured-controls .app-icon { width: 17px; height: 17px; }
.featured-main { display: flex; align-items: flex-start; gap: 32px; }
.featured-copy { flex: 1; min-width: 0; }
.featured-title { color: #fff; font: 700 clamp(24px, 3vw, 36px)/1.4 var(--serif); margin: 0; }
.featured-author { margin: 10px 0; font-size: 13px; color: #cddbcf; line-height: 1.7; }
.featured-intro { max-width: 48em; font-size: 14px; line-height: 1.8; margin: 12px 0 0; display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 3; overflow: hidden; overflow-wrap: anywhere; }
.featured-cover { width: 110px; flex: 0 0 auto; text-decoration: none; border-radius: 6px; box-shadow: 0 8px 18px #0003; }
.featured-rating { margin: 12px 0 0; font-size: 11px; color: #e7c299; }.featured-rating strong { font-size: 18px; }
.featured-actions { display: flex; align-items: center; gap: 20px; margin-top: 20px; }
.featured .button { background: #f1f5ed; color: var(--green); border-color: #f1f5ed; }
.featured-detail { display: inline-flex; align-items: center; gap: 4px; color: #eef4eb; min-height: 44px; font-size: 13px; text-decoration: none; }
.featured-detail .app-icon { width: 14px; height: 14px; }
@media (max-width: 600px) {
  .featured { padding: 8px 20px 20px; }.featured-heading { margin-bottom: 12px; }.featured-main { gap: 16px; }.featured-cover { width: 78px; }.featured-title { font-size: 24px; }.featured-author { font-size: 12px; margin: 8px 0; }.featured-intro { -webkit-line-clamp: 2; font-size: 13px; margin-top: 8px; }.featured-actions { margin-top: 16px; }
}
@media (max-width: 360px) { .featured { padding-inline: 16px; }.featured-cover { width: 64px; }.featured-title { font-size: 22px; } }
</style>
