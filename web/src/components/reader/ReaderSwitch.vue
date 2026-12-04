<script setup lang="ts">
defineProps<{ label: string; description?: string; checked: boolean }>()
const emit = defineEmits<{ change: [enabled: boolean] }>()
</script>

<template>
  <label class="reader-switch">
    <span>
      <strong>{{ label }}</strong>
      <small v-if="description">{{ description }}</small>
    </span>
    <input type="checkbox" role="switch" :aria-label="label" :checked="checked"
      @change="emit('change', ($event.target as HTMLInputElement).checked)">
  </label>
</template>

<style scoped>
.reader-switch { display: flex; align-items: center; justify-content: space-between; gap: 10px; min-height: 42px; cursor: pointer; }
.reader-switch strong { display: block; font-size: 13px; font-weight: 600; }
.reader-switch small { color: var(--reader-muted); font-size: 11px; }
.reader-switch input { appearance: none; flex: 0 0 36px; height: 22px; margin: 0; border: 1px solid var(--reader-border); border-radius: 999px; background: var(--reader-soft); cursor: pointer; transition: background-color .15s; }
.reader-switch input::before { display: block; content: ''; width: 14px; height: 14px; margin: 3px; border-radius: 50%; background: var(--reader-muted); transition: transform .15s; }
.reader-switch input:checked { background: var(--reader-accent); }
.reader-switch input:checked::before { background: var(--reader-paper); transform: translateX(14px); }
@media (prefers-reduced-motion: reduce) { .reader-switch input, .reader-switch input::before { transition: none; } }
</style>
