<script setup lang="ts">
import type { Category } from '../../api'
defineProps<{ categories: Category[] }>()
</script>

<template>
  <details v-if="categories.length" class="category-directory">
    <summary>按分类浏览 <span class="muted tabular">{{ categories.length }} 类</span></summary>
    <nav class="category-links" aria-label="作品分类">
      <RouterLink v-for="category in categories" :key="category.name" :to="`/category/${encodeURIComponent(category.name)}`">
        <span>{{ category.name }}</span>
        <span class="tabular">{{ category.count.toLocaleString() }} 部</span>
      </RouterLink>
    </nav>
  </details>
</template>

<style scoped>
.category-directory { margin: 0 0 16px; border-bottom: 1px solid var(--line); }
.category-directory summary { min-height: 44px; padding: 10px 0; cursor: pointer; color: var(--accent); font-size: 13px; font-weight: 500; }
.category-directory summary span { margin-left: 10px; font-size: 12px; font-weight: 400; }
.category-links { display: flex; flex-wrap: wrap; gap: 8px; margin: 8px 0 16px; }
.category-links a {
  min-height: 44px; display: inline-flex; flex-wrap: wrap; align-items: center; gap: 8px; padding: 8px 14px;
  border: 1px solid var(--line); border-radius: var(--radius-sm); background: var(--surface); color: var(--ink);
  text-decoration: none; overflow-wrap: anywhere; font-size: 13px; font-weight: 500;
  transition: border-color .15s, background-color .15s, color .15s;
}
.category-links a:hover { border-color: var(--accent-border-strong); background: var(--accent-soft); color: var(--accent); }
.category-links span:last-child { font-size: 12px; color: var(--muted); font-weight: 400; }
</style>
