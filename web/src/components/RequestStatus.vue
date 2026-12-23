<script setup lang="ts">
import type { APIError } from '../api'

defineProps<{ pending: boolean; error: APIError | null }>()
defineEmits<{ retry: [] }>()
const refresh = () => window.location.reload()
</script>

<template>
  <p v-if="pending" class="request-pending muted" role="status" data-kind="pending">正在加载…</p>
  <div v-else-if="error" class="request-error" role="alert" data-kind="error">
    <p>{{ error.status === 401 ? '登录已过期，请重新登录后继续。' : error.message }}</p>
    <button v-if="error.status === 401" class="button" @click="refresh">重新登录</button>
    <button v-else class="button" @click="$emit('retry')">重试</button>
  </div>
</template>

<style scoped>
.request-pending { padding: 20px 0; font-size: 14px; }
.request-error {
  margin: 16px 0; padding: 24px; background: var(--surface);
  border: 1px solid var(--line); border-radius: var(--radius); box-shadow: var(--shadow-card);
}
.request-error p { margin: 0 0 14px; color: var(--ink); font-size: 14px; line-height: 1.7; }
</style>
