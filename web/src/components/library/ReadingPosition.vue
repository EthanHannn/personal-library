<script setup lang="ts">
import { computed } from 'vue'
import type { ProgressSummary } from '../../api'
const props = defineProps<{ progress: ProgressSummary | null; chapterCount: number }>()
const completion = computed(() => props.progress && props.chapterCount > 0 ? Math.min(100, Math.max(0, (props.progress.chapterIdx - 1 + props.progress.percent) / props.chapterCount * 100)) : 0)
const percent = computed(() => Math.round(completion.value))
</script>

<template>
  <div class="reading-position">
    <div class="position-label tabular"><span>{{ progress ? (chapterCount > 0 ? `第 ${progress.chapterIdx.toLocaleString()} 章 · 已读 ${percent}%` : `第 ${progress.chapterIdx.toLocaleString()} 章 · ${Math.round(progress.percent * 100)}%`) : '尚未开始阅读' }}</span></div>
    <div v-if="progress && chapterCount > 0" class="progress-track" role="progressbar" aria-label="阅读进度" :aria-valuenow="percent" :aria-valuemin="0" :aria-valuemax="100"><span :style="{ width: `${completion}%` }" /></div>
  </div>
</template>

<style scoped>
.reading-position { margin-top: 10px; }
.position-label { display: flex; justify-content: space-between; flex-wrap: wrap; gap: 4px 12px; font-size: 12px; color: var(--muted); line-height: 1.5; }
.progress-track { height: 4px; border-radius: 999px; background: var(--subtle); margin-top: 6px; overflow: hidden; }
.progress-track span { display: block; height: 100%; background: var(--warm); border-radius: inherit; }
</style>
