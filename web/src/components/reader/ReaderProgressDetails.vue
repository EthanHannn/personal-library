<script setup lang="ts">
import { shallowRef } from 'vue'
defineProps<{ message: string; syncing: boolean; canRetry: boolean }>()
defineEmits<{ retry: [] }>()
const open = shallowRef(false)
</script>

<template>
  <details class="progress-details" @toggle="open = ($event.target as HTMLDetailsElement).open">
    <summary>阅读位置</summary>
    <div v-if="open">
      <p>{{ message }}</p>
      <button v-if="canRetry" class="reader-button" :disabled="syncing" @click="$emit('retry')">{{ syncing ? '正在保存…' : '立即保存' }}</button>
    </div>
  </details>
</template>

<style scoped>
.progress-details { margin-top: 24px; border-top: 1px solid var(--reader-border); font-size: 14px; }
.progress-details summary { padding-block: 14px; min-height: 48px; cursor: pointer; }
.progress-details p { margin: 0 0 12px; color: var(--reader-muted); line-height: 1.7; }
</style>
