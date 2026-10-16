<script setup lang="ts">
import ChapterBrowser from '../chapters/ChapterBrowser.vue'
defineProps<{ bookId: number; current: number; total: number }>()
defineEmits<{ navigate: [chapter: number] }>()
</script>

<template>
  <ChapterBrowser :book-id="bookId" :current="current" :total="total" @navigate="$emit('navigate', $event)" />
</template>
