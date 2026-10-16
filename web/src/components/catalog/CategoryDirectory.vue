<script setup lang="ts">
import type { Category } from '../../api'
defineProps<{ categories: Category[] }>()
</script>

<template>
  <details v-if="categories.length" class="category-directory">
    <summary>按分类浏览 <span class="muted">全部馆藏</span></summary>
    <nav class="category-links" aria-label="作品分类"><RouterLink v-for="category in categories" :key="category.name" :to="`/category/${encodeURIComponent(category.name)}`">{{ category.name }}<span>{{ category.count.toLocaleString() }} 部</span></RouterLink></nav>
  </details>
</template>

<style scoped>
.category-directory { margin: 0 0 16px; border-bottom: 1px solid var(--line); }
.category-directory summary { min-height: 44px; padding: 10px 0; cursor: pointer; color: var(--green); font-size: 13px; }.category-directory summary span { margin-left: 10px; font-size: 12px; }
.category-links { display: flex; flex-wrap: wrap; gap: 8px; margin: 8px 0 16px; }.category-links a { min-height: 44px; display: inline-flex; flex-wrap: wrap; align-items: center; gap: 10px; padding: 8px 12px; border: 1px solid var(--line); border-radius: var(--radius-sm); text-decoration: none; overflow-wrap: anywhere; font-size: 13px; }.category-links a:hover { background: var(--paper); }.category-links span { font-size: 12px; color: var(--muted); }
</style>
