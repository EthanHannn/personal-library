<script setup lang="ts">
import type { RelatedBooks } from '../../api'
import { useRequest } from '../../composables/useRequest'
import RequestStatus from '../RequestStatus.vue'
import BookCard from './BookCard.vue'

const props = defineProps<{ bookId: number }>()
const { data, pending, error, reload } = useRequest<RelatedBooks>(() => `/api/v1/books/${props.bookId}/recommendations`)
</script>

<template>
  <section v-if="pending || error || data?.entries?.length" class="recommendations" aria-labelledby="related-title">
    <h2 id="related-title">书库里，还可以读</h2>
    <p class="muted">按作者、分类与篇幅挑选，均已收录正文。</p>
    <RequestStatus :pending="pending" :error="error" @retry="reload" />
    <ul v-if="data?.entries?.length">
      <li v-for="entry in data.entries" :key="entry.book.id">
        <BookCard :book="entry.book" heading-tag="h3">
          <p class="related-meta">
            <span class="badge badge-warm tabular">{{ entry.book.score.toFixed(1) }} 分<template v-if="entry.book.popularity"> · {{ entry.book.popularity.toLocaleString() }} 评</template></span>
            <span class="badge badge-accent">{{ entry.reason }}</span>
          </p>
        </BookCard>
      </li>
    </ul>
  </section>
</template>

<style scoped>
.recommendations { margin-top: var(--space-section); border-top: 1px solid var(--line); padding-top: 24px; }
.recommendations h2 { font: 600 18px/1.45 var(--display); color: var(--ink); margin: 0; }
.recommendations > p { font-size: 13px; margin: 4px 0 16px; }
.recommendations ul { list-style: none; padding: 0; margin: 0; display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 14px; }
.related-meta { display: flex; flex-wrap: wrap; gap: 6px; margin: 11px 0 0; }
@media (max-width: 700px) { .recommendations ul { grid-template-columns: minmax(0, 1fr); } }
</style>
