<script setup lang="ts">
import type { RouteLocationRaw } from 'vue-router'
import AppIcon from './AppIcon.vue'

// 游标接口只能返回第一页或继续，不推算总页数。
defineProps<{ label: string; first?: RouteLocationRaw; next?: RouteLocationRaw; pending: boolean }>()
</script>

<template>
  <nav v-if="first || next" class="cursor-pages" :aria-label="label" :aria-busy="pending">
    <RouterLink v-if="first && !pending" class="secondary-button" :to="first">返回第一页</RouterLink>
    <button v-else-if="first" type="button" class="secondary-button" disabled>返回第一页</button>
    <RouterLink v-if="next && !pending" class="secondary-button" :to="next">下一页<AppIcon name="chevron-right" /></RouterLink>
    <button v-else-if="next" type="button" class="secondary-button" disabled>下一页<AppIcon name="chevron-right" /></button>
  </nav>
</template>

<style scoped>
.cursor-pages { display: flex; flex-wrap: wrap; justify-content: flex-end; gap: 10px; margin-top: 20px; }
.app-icon { width: 15px; height: 15px; }
</style>
