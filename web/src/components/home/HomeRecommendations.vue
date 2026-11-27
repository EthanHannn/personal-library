<script setup lang="ts">
import type { RecommendedBook } from '../../api'
import BookCard from '../book/BookCard.vue'

defineProps<{ books: RecommendedBook[] }>()
</script>

<template>
  <section class="home-section" aria-labelledby="recommended-title">
    <div class="section-heading">
      <div>
        <h2 id="recommended-title">为你推荐</h2>
        <p class="muted">结合你的阅读记录、收藏与好评偏好，筛选尚未读过的高口碑作品。</p>
      </div>
      <RouterLink to="/library?sortBy=score&amp;onlyContent=1">去书库逛逛 →</RouterLink>
    </div>
    <ul v-if="books.length" class="recommended-list">
      <li v-for="book in books" :key="book.id">
        <BookCard :book="book" heading-tag="h3">
          <div class="rec-meta">
            <span class="badge badge-warm tabular">{{ book.score.toFixed(1) }} 分<template v-if="book.popularity"> · {{ book.popularity.toLocaleString() }} 评</template></span>
            <span class="badge badge-accent">{{ book.reason }}</span>
          </div>
          <p class="rec-chapters muted tabular">{{ book.hasContent ? `${book.chapterCount.toLocaleString()} 章可读` : '暂无正文' }}</p>
        </BookCard>
      </li>
    </ul>
    <div v-else class="home-empty muted">
      <p>读过几本书、或把喜欢的小说加入书架/评为仙草后，这里会结合你的口味自动推荐未读好书。</p>
    </div>
  </section>
</template>

<style scoped>
.home-section { margin-top: var(--space-section); }
.recommended-list { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 16px; }
.rec-meta { display: flex; flex-wrap: wrap; align-items: center; gap: 6px; margin-top: 10px; }
.rec-chapters { margin: 8px 0 0; font-size: 12px; }
.home-empty { border: 1px dashed var(--line); border-radius: var(--radius); padding: 22px 24px; background: var(--surface); font-size: 14px; }
.home-empty p { margin: 0; }
@media (max-width: 1050px) { .recommended-list { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@media (max-width: 660px) { .recommended-list { grid-template-columns: minmax(0, 1fr); gap: 12px; } }
</style>
