<script setup lang="ts">
import { useRouter } from 'vue-router'
import ChapterBrowser from '../chapters/ChapterBrowser.vue'
defineProps<{ bookId: number; current: number; total: number }>()
const router = useRouter()
</script>

<template>
  <div class="book-directory">
    <ChapterBrowser :book-id="bookId" :current="current" :total="total" @navigate="router.push({ path: '/read/' + bookId, query: { c: $event } })" />
  </div>
</template>

<style scoped>
.book-directory { height: min(640px, 82dvh); min-height: 320px; padding-block: 16px; }
</style>
