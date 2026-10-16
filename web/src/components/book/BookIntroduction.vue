<script setup lang="ts">
import { computed, shallowRef } from 'vue'
const props = defineProps<{ intro?: string }>()
const expanded = shallowRef(false)
const long = computed(() => (props.intro?.length ?? 0) > 180 || (props.intro?.split('\n').length ?? 0) > 5)
</script>

<template>
  <section class="book-introduction" aria-labelledby="intro-title">
    <h2 id="intro-title">简介</h2>
    <p id="book-intro" class="intro" :class="{ collapsed: long && !expanded }">{{ intro || '这本书还没有简介。' }}</p>
    <button v-if="long" class="text-button" :aria-expanded="expanded" aria-controls="book-intro" @click="expanded = !expanded">{{ expanded ? '收起简介' : '展开全部' }}</button>
  </section>
</template>

<style scoped>
.book-introduction { border-top: 1px solid var(--line); margin-top: 28px; padding-top: 22px; }
.book-introduction h2 { font: 700 20px/1.5 var(--serif); color: var(--green); margin: 0 0 12px; }
.intro { line-height: 1.95; white-space: pre-wrap; overflow-wrap: anywhere; font-size: 15px; margin: 0; }
.intro.collapsed { display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 5; overflow: hidden; }
</style>
