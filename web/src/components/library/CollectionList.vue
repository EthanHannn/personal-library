<script setup lang="ts">
import type { CollectionEntry } from '../../api'
import BookCard from '../book/BookCard.vue'
import ReadingPosition from './ReadingPosition.vue'
import ShelfButton from './ShelfButton.vue'
defineProps<{ entries: CollectionEntry[] }>()
defineEmits<{ change: [bookId: number, inShelf: boolean] }>()
</script>

<template>
  <ul class="collection-list">
    <li v-for="entry in entries" :key="entry.book.id" class="collection-card">
      <BookCard :book="entry.book">
        <ReadingPosition :progress="entry.progress" :chapter-count="entry.book.chapterCount" />
        <div class="collection-actions compact-actions">
          <RouterLink v-if="entry.book.hasContent" class="button" :to="'/read/' + entry.book.id">{{ entry.progress ? '继续阅读' : '开始阅读' }}</RouterLink>
          <span v-else class="muted no-content">暂未收录正文</span>
          <ShelfButton :book-id="entry.book.id" :in-shelf="entry.inShelf" @change="$emit('change', entry.book.id, $event)" />
        </div>
      </BookCard>
    </li>
  </ul>
</template>

<style scoped>
.collection-list { list-style: none; padding: 0; margin: 0; display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 0 clamp(20px, 3vw, 44px); }
.collection-actions { display: flex; align-items: center; gap: 8px; margin-top: 10px; flex-wrap: wrap; }
.collection-actions .button, .collection-actions :deep(.shelf-button) { white-space: nowrap; }
.no-content { font-size: 12.5px; min-height: var(--compact-height); display: flex; align-items: center; }
@media (max-width: 1000px) { .collection-list { grid-template-columns: minmax(0, 1fr); } }
@media (max-width: 360px) { .collection-actions { gap: 6px; }.collection-actions .button, .collection-actions :deep(.shelf-button) { padding-inline: 8px; } }
</style>
