<script setup lang="ts">
import { computed } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import type { CatalogPage } from '../../api'
import PaginationControls from '../ui/PaginationControls.vue'
const props = defineProps<{ pagination: CatalogPage['pagination']; pageLink: (page: number) => RouteLocationRaw }>()
const pages = computed(() => {
  const { page, totalPages } = props.pagination
  const selected = [...new Set([1, page - 1, page, page + 1, totalPages].filter(p => p >= 1 && p <= totalPages))].sort((a, b) => a - b)
  return selected.flatMap((p, i) => i > 0 && p - selected[i - 1]! > 1 ? [0, p] : [p])
})
</script>

<template>
  <PaginationControls v-if="pagination.totalPages > 1" class="pagination" label="书库翻页" :page="pagination.page" :pages="pagination.totalPages" :previous="pagination.page > 1" :next="pagination.page < pagination.totalPages" :previous-to="pageLink(pagination.page - 1)" :next-to="pageLink(pagination.page + 1)">
    <div class="page-numbers"><template v-for="(page, index) in pages" :key="index"><RouterLink v-if="page" :to="pageLink(page)" :aria-label="`第 ${page} 页`" :aria-current="page === pagination.page ? 'page' : false">{{ page }}</RouterLink><span v-else aria-hidden="true">…</span></template></div>
    <span class="mobile-page">第 {{ pagination.page }} / {{ pagination.totalPages }} 页</span>
  </PaginationControls>
</template>

<style scoped>
.pagination { margin-top: 28px; }
.page-numbers { display: flex; gap: 5px; flex-wrap: wrap; align-items: center; justify-content: center; }
.page-numbers a {
  display: inline-flex; align-items: center; justify-content: center; min-width: 40px; min-height: 44px; padding: 8px;
  text-decoration: none; border-radius: var(--radius-sm); color: var(--muted); font-variant-numeric: tabular-nums;
  transition: background-color .15s, color .15s;
}
.page-numbers a:hover { background: var(--accent-soft); color: var(--accent); }
.page-numbers a[aria-current=page] { background: var(--accent); color: #ffffff; font-weight: 600; }
.page-numbers span { color: var(--muted); }
.mobile-page { display: none; font-variant-numeric: tabular-nums; }
@media (max-width: 600px) { .page-numbers { display: none; }.mobile-page { display: inline; } }
</style>
