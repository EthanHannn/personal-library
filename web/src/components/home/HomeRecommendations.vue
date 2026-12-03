<script setup lang="ts">
import type { RecommendedBook } from '../../api'
import BookCard from '../book/BookCard.vue'
import AppIcon from '../ui/AppIcon.vue'

defineProps<{ books: RecommendedBook[] }>()
</script>

<template>
  <section class="home-section" aria-labelledby="recommended-title">
    <div class="section-heading">
      <h2 id="recommended-title">为你推荐</h2>
      <RouterLink to="/library?sortBy=score&amp;onlyContent=1"><span>更多</span><AppIcon name="chevron-right" /></RouterLink>
    </div>
    <ul v-if="books.length" class="recommended-list">
      <li v-for="book in books" :key="book.id">
        <BookCard :book="book" heading-tag="h3">
          <div class="rec-meta">
            <span class="badge badge-warm tabular">{{ book.score.toFixed(1) }} 分<template v-if="book.popularity"> · {{ book.popularity.toLocaleString() }} 评</template></span>
            <span class="badge badge-accent">{{ book.reason }}</span>
            <span class="rec-chapters muted tabular">{{ book.hasContent ? `${book.chapterCount.toLocaleString()} 章` : '暂无正文' }}</span>
          </div>
        </BookCard>
      </li>
    </ul>
    <div v-else class="home-empty muted">
      <p>读过或收藏几本书后，这里会自动推荐未读好书。</p>
    </div>
  </section>
</template>

<style scoped>
.home-section { margin-top: var(--space-section); }
.recommended-list { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 14px; }
.rec-meta { display: flex; flex-wrap: wrap; align-items: center; gap: 5px 6px; margin-top: 8px; }
.rec-chapters { font-size: 11.5px; line-height: 1.4; }
.home-empty { border: 1px dashed var(--line); border-radius: var(--radius); padding: 18px 20px; background: var(--surface); font-size: 13.5px; }
.home-empty p { margin: 0; }
@media (max-width: 1050px) { .recommended-list { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@media (max-width: 660px) { .recommended-list { grid-template-columns: minmax(0, 1fr); gap: 10px; } }
</style>
