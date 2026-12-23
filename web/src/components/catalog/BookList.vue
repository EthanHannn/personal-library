<script setup lang="ts">
import BookCard from '../book/BookCard.vue'
import type { Book, CatalogBook } from '../../api'
withDefaults(defineProps<{ books: (Book & Partial<Pick<CatalogBook, 'popularity' | 'xiancaoCount'>>)[]; headingTag?: 'h2' | 'h3'; sortBy?: string }>(), { headingTag: 'h2', sortBy: 'score' })
</script>

<template>
  <ul class="book-list"><li v-for="book in books" :key="book.id"><BookCard :book="book" :heading-tag="headingTag" :sort-by="sortBy" /></li></ul>
</template>

<style scoped>
.book-list { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 0 clamp(20px, 3vw, 44px); }
@media (max-width: 1050px) { .book-list { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@media (max-width: 660px) { .book-list { grid-template-columns: minmax(0, 1fr); } }
</style>
