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
.book-introduction {
  margin-top: 24px; padding: 20px 24px;
  border: 1px solid var(--line); border-radius: var(--radius); background: var(--surface);
  box-shadow: var(--shadow-card);
}
.book-introduction h2 { font: 600 17px/1.45 var(--display); color: var(--ink); margin: 0 0 10px; }
.intro { line-height: 1.9; white-space: pre-wrap; overflow-wrap: anywhere; font-size: 14.5px; color: var(--ink); margin: 0; }
.intro.collapsed { display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 5; overflow: hidden; }
</style>
