<script setup lang="ts">
import { shallowRef } from 'vue'
import type { Job } from '../../manage'
import { useMutation } from '../../composables/useMutation'
const props = defineProps<{ bookId: number; hasCover?: boolean }>()
const { pending, error, run } = useMutation()
const job = shallowRef<Job | null>(null)
async function request() { job.value = await run<Job>(`/api/v1/books/${props.bookId}/cover-jobs`, 'POST', { refresh: !!props.hasCover }) }
</script>
<template>
  <details class="cover-request" :open="!hasCover">
    <summary>{{ hasCover ? '封面管理' : '补全封面' }}</summary>
    <p v-if="hasCover" class="muted">找到匹配的新封面后再替换；查找失败会保留当前封面。</p>
    <button v-if="!job" class="text-button" :disabled="pending" @click="request">{{ pending ? '正在排队…' : hasCover ? '重新检查并更新封面' : '检查并补全真实封面' }}</button>
    <RouterLink v-else :to="{ path: '/manage', query: { tab: 'jobs', job: job.id } }">封面任务已提交，查看进展 →</RouterLink>
    <p v-if="error" role="alert">{{ error.message }}</p>
  </details>
</template>
<style scoped>
.cover-request { font-size: 13px; margin-top: 8px; }.cover-request summary { color: var(--muted); cursor: pointer; padding: 12px 0; min-height: 44px; }.cover-request p { color: var(--ochre); }
</style>
