<script setup lang="ts">
import { computed } from 'vue'
const props = defineProps<{ name: 'book' | 'home' | 'library' | 'shelf' | 'search' | 'user' | 'arrow-left' | 'chevron-down' | 'chevron-left' | 'chevron-right' | 'close' | 'filter' | 'locate' | 'list' | 'settings' | 'headphones' | 'briefcase' | 'sparkles' | 'upload' | 'refresh' | 'palette' | 'check' | 'play' | 'pause' | 'stop' }>()
const paths: Record<string, string[]> = {
  book: ['M12 6c-3-2-6-2-10-2v15c4 0 7 0 10 2 3-2 6-2 10-2V4c-4 0-7 0-10 2v15'],
  home: ['m3 10 9-7 9 7', 'M5 9v11h5v-6h4v6h5V9'],
  library: ['M4 4h4v16H4z', 'M10 4h4v16h-4z', 'm17 4 4 15-4 1-4-15'],
  shelf: ['M5 4h14v17l-7-4-7 4z'],
  search: ['M19 11a8 8 0 1 1-16 0 8 8 0 0 1 16 0', 'm17 17 4 4'],
  user: ['M16 7a4 4 0 1 1-8 0 4 4 0 0 1 8 0', 'M4 21v-2a8 6 0 0 1 16 0v2'],
  'arrow-left': ['m10 5-7 7 7 7', 'M3 12h18'],
  'chevron-down': ['m6 9 6 6 6-6'],
  'chevron-left': ['m15 5-7 7 7 7'],
  'chevron-right': ['m9 5 7 7-7 7'],
  close: ['m6 6 12 12', 'M18 6 6 18'],
  filter: ['M4 6h16M7 12h10M10 18h4'],
  locate: ['M18 12a6 6 0 1 1-12 0 6 6 0 0 1 12 0', 'M12 2v4m0 12v4M2 12h4m12 0h4'],
  list: ['M8 6h13M8 12h13M8 18h13M3 6h.01M3 12h.01M3 18h.01'],
  settings: ['M4 6h16M4 18h16M8 3v6m8 6v6'],
  headphones: ['M4 14v-3a8 8 0 0 1 16 0v3', 'M4 12h3v8H4a2 2 0 0 1-2-2v-4a2 2 0 0 1 2-2', 'M20 12h-3v8h3a2 2 0 0 0 2-2v-4a2 2 0 0 0-2-2'],
  briefcase: ['M9 7V5a2 2 0 0 1 2-2h2a2 2 0 0 1 2 2v2', 'M3 7h18v13H3z', 'M3 12h18'],
  sparkles: ['m12 3 1.9 4.6L18.5 9.5l-4.6 1.9L12 16l-1.9-4.6L5.5 9.5l4.6-1.9L12 3z', 'M5 18l.8 2 .8-2 2-.8-2-.8-.8-2-.8 2-2 .8 2 .8z', 'M18 15l.7 1.7.7-1.7 1.7-.7-1.7-.7-.7-1.7-.7 1.7-1.7.7 1.7.7z'],
  upload: ['M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4', 'm17 8-5-5-5 5', 'M12 3v12'],
  refresh: ['M21 12a9 9 0 1 1-2.64-6.36', 'M21 3v6h-6'],
  palette: ['M12 22a10 10 0 1 1 10-10c0 2.5-1.8 4-4 4h-1.8a2 2 0 0 0-2 2c0 .6.2 1.2.6 1.7.4.5.3 1.3-.3 1.7-.8.4-1.6.6-2.5.6Z', 'M7.5 10.5h.01', 'M10.5 7.5h.01', 'M15 8h.01', 'M17 12h.01'],
  check: ['m5 12.5 4.5 4.5L19 7.5'],
  play: ['m8 5 12 7-12 7z'],
  pause: ['M9 5v14M15 5v14'],
  stop: ['M6 6h12v12H6z'],
}
const strokes = computed(() => paths[props.name] ?? [])
</script>

<template>
  <svg class="app-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false"><path v-for="(path, index) in strokes" :key="index" :d="path" /></svg>
</template>

<style scoped>
.app-icon { width: 20px; height: 20px; flex: 0 0 auto; }
</style>
