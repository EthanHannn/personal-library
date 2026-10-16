<script setup lang="ts">
import { RouterLink, type RouteLocationRaw } from 'vue-router'
import AppIcon from './AppIcon.vue'
defineProps<{ page: number; pages?: number | null; previous: boolean; next: boolean; pending?: boolean; previousTo?: RouteLocationRaw; nextTo?: RouteLocationRaw; label: string }>()
defineEmits<{ previous: []; next: [] }>()
</script>

<template>
  <nav class="pagination-controls" :aria-label="label">
    <RouterLink v-if="previous && previousTo" class="page-control" :to="previousTo" :aria-current="false"><AppIcon name="chevron-left" />上一页</RouterLink>
    <button v-else class="page-control" type="button" :disabled="!previous || pending" @click="$emit('previous')"><AppIcon name="chevron-left" />上一页</button>
    <div class="page-indicator" aria-live="polite"><slot>第 {{ page }}<template v-if="pages"> / {{ pages }}</template> 页</slot></div>
    <RouterLink v-if="next && nextTo" class="page-control" :to="nextTo" :aria-current="false">下一页<AppIcon name="chevron-right" /></RouterLink>
    <button v-else class="page-control" type="button" :disabled="!next || pending" @click="$emit('next')">下一页<AppIcon name="chevron-right" /></button>
  </nav>
</template>

<style scoped>
.pagination-controls { display: grid; grid-template-columns: auto minmax(0, 1fr) auto; align-items: center; gap: 8px; }
.page-control { display: inline-flex; align-items: center; justify-content: center; gap: 4px; min-height: 44px; padding: 8px 10px; border: 1px solid var(--reader-border, var(--line)); border-radius: var(--radius-sm); background: var(--reader-paper, var(--paper)); color: var(--reader-title, var(--green)); text-decoration: none; font-size: 14px; white-space: nowrap; }
.page-control .app-icon { width: 15px; height: 15px; }
.page-control:disabled { opacity: .4; cursor: default; }
.page-indicator { min-width: 0; text-align: center; color: var(--reader-muted, var(--muted)); font-size: 12px; font-variant-numeric: tabular-nums; }
</style>
