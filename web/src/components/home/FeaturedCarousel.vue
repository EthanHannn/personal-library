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
  <section class="featured" aria-label="书房精选" aria-roledescription="轮播">
    <header class="featured-heading">
      <span class="featured-kicker"><AppIcon name="sparkles" /><span>书房精选</span></span>
      <div v-if="books.length > 1" class="featured-controls">
        <button class="icon-button" aria-label="上一本精选" @click="step(-1)"><AppIcon name="chevron-left" /></button>
        <span class="tabular">{{ selected + 1 }} / {{ books.length }}</span>
        <button class="icon-button" aria-label="下一本精选" @click="step(1)"><AppIcon name="chevron-right" /></button>
      </div>
    </header>
    <div class="featured-main" aria-live="polite" aria-atomic="true">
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
          <p class="featured-intro">从书库中找一本想读的书，留下一段自己的阅读印记。</p>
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
.featured {
  position: relative;
  overflow: hidden;
  border-radius: 20px;
  padding: 18px 32px 26px;
  color: #edf3ef;
  background:
    radial-gradient(64% 90% at 92% 10%, rgba(184, 122, 61, .20), transparent 65%),
    radial-gradient(50% 70% at 10% 100%, rgba(255, 255, 255, .06), transparent 60%),
    linear-gradient(135deg, #16483d 0%, #1f6e5c 56%, #245b4e 100%);
  border: 1px solid rgba(255, 255, 255, .14);
  box-shadow: 0 2px 6px rgba(20, 48, 40, .14), 0 18px 40px -18px rgba(20, 48, 40, .42);
}
.featured-heading { display: flex; justify-content: space-between; align-items: center; min-height: 44px; margin-bottom: 14px; gap: 12px; }
.featured-kicker {
  display: inline-flex; align-items: center; gap: 6px; padding: 4px 11px; border-radius: 999px;
  background: rgba(255, 255, 255, .12); border: 1px solid rgba(255, 255, 255, .14);
  color: #f4d6a8; font-size: 12px; font-weight: 600; letter-spacing: .2px;
}
.featured-kicker .app-icon { width: 14px; height: 14px; }
.featured-controls { display: flex; align-items: center; gap: 4px; font-size: 12px; color: rgba(237, 243, 239, .85); }
.featured-controls .icon-button { color: #ffffff; }
.featured-controls .icon-button:hover { background: rgba(255, 255, 255, .14); color: #ffffff; }
.featured-controls .app-icon { width: 17px; height: 17px; }
.featured-main { display: flex; align-items: flex-start; gap: 32px; }
.featured-copy { flex: 1; min-width: 0; }
.featured-title { color: #ffffff; font: 700 clamp(24px, 3vw, 34px)/1.35 var(--serif); margin: 0; letter-spacing: -.2px; }
.featured-meta-row { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; margin: 12px 0 0; font-size: 13px; color: rgba(237, 243, 239, .86); }
.featured-author-link { color: #ffffff; font-weight: 500; text-decoration: none; }
.featured-author-link:hover { text-decoration: underline; }
.featured-author-text { color: rgba(237, 243, 239, .82); }
.featured-tag {
  display: inline-flex; align-items: center; padding: 2px 9px; border-radius: 999px;
  background: rgba(255, 255, 255, .12); color: #eef5f0; font-size: 12px; text-decoration: none;
  transition: background-color .15s;
}
.featured-tag:hover { background: rgba(255, 255, 255, .22); }
.featured-words { font-size: 12px; color: rgba(237, 243, 239, .78); }
.featured-intro {
  max-width: 48em; font-size: 14px; line-height: 1.8; margin: 12px 0 0; color: rgba(237, 243, 239, .9);
  display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 3; overflow: hidden; overflow-wrap: anywhere;
}
.featured-rating { display: flex; align-items: baseline; flex-wrap: wrap; gap: 12px; margin-top: 14px; }
.featured-score { color: #f6cf95; font-size: 13px; font-weight: 600; }
.featured-score strong { font-size: 22px; font-weight: 700; margin-right: 2px; }
.featured-stat { font-size: 12px; color: rgba(237, 243, 239, .82); padding: 2px 8px; border-radius: 6px; background: rgba(0, 0, 0, .14); }
.featured-cover {
  width: 128px; flex: 0 0 auto; text-decoration: none; border-radius: 8px;
  box-shadow: 0 12px 26px rgba(10, 24, 19, .45); transition: transform .2s;
}
.featured-cover:hover { transform: translateY(-2px); }
.featured-footer { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 14px; margin-top: 22px; }
.featured-actions { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
.featured-primary { background: #f7f6f2; color: #16483d; border-color: #f7f6f2; box-shadow: 0 2px 8px rgba(0, 0, 0, .14); }
.featured-primary:hover:not(:disabled) { background: #ffffff; color: #16483d; }
.featured-detail {
  display: inline-flex; align-items: center; gap: 4px; color: #ffffff; min-height: 44px; padding: 0 14px;
  border-radius: var(--radius-sm); background: rgba(255, 255, 255, .10); border: 1px solid rgba(255, 255, 255, .18);
  font-size: 13px; font-weight: 500; text-decoration: none; transition: background-color .15s;
}
.featured-detail:hover { background: rgba(255, 255, 255, .18); }
.featured-detail .app-icon { width: 15px; height: 15px; }
.featured-dots { display: flex; align-items: center; gap: 6px; }
.featured-dot {
  width: 8px; height: 8px; padding: 0; border: 0; border-radius: 999px;
  background: rgba(255, 255, 255, .32); transition: width .2s, background-color .2s;
}
.featured-dot[aria-selected=true] { width: 22px; background: #f6cf95; }
@media (max-width: 600px) {
  .featured { padding: 12px 18px 20px; border-radius: 16px; }
  .featured-heading { margin-bottom: 10px; }
  .featured-main { gap: 16px; }
  .featured-cover { width: 84px; }
  .featured-title { font-size: 22px; }
  .featured-meta-row { font-size: 12px; margin-top: 8px; }
  .featured-intro { -webkit-line-clamp: 2; font-size: 13px; margin-top: 8px; }
  .featured-rating { margin-top: 10px; gap: 8px; }
  .featured-footer { margin-top: 16px; }
}
@media (max-width: 360px) {
  .featured { padding-inline: 14px; }
  .featured-cover { width: 68px; }
  .featured-title { font-size: 20px; }
}
</style>
