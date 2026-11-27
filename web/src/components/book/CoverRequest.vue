<script setup lang="ts">
import { shallowRef } from 'vue'
import type { Job } from '../../manage'
import { useMutation } from '../../composables/useMutation'
const props = defineProps<{ bookId: number; hasCover?: boolean }>()
const emit = defineEmits<{ uploaded: [coverUrl: string] }>()
const { pending, error, run } = useMutation()
const job = shallowRef<Job | null>(null)
const uploadError = shallowRef('')
const uploadedNotice = shallowRef(false)
async function request() {
  uploadError.value = ''
  uploadedNotice.value = false
  job.value = await run<Job>(`/api/v1/books/${props.bookId}/cover-jobs`, 'POST', { refresh: true })
}
async function upload(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  uploadError.value = ''
  uploadedNotice.value = false
  if (file.size < 1 || file.size > 6 * 1024 * 1024) {
    uploadError.value = '封面图片不能超过 6 MiB。'
    return
  }
  const body = new FormData()
  body.append('cover', file)
  const res = await run<{ bookId: number; coverUrl: string }>(`/api/v1/books/${props.bookId}/cover`, 'POST', body)
  if (res?.coverUrl) {
    uploadedNotice.value = true
    emit('uploaded', res.coverUrl)
  }
}
</script>
<template>
  <details class="cover-request" :open="!hasCover">
    <summary>{{ hasCover ? '封面管理' : '补全封面' }}</summary>
    <p v-if="hasCover" class="muted">找到匹配的新封面后再替换；查找失败会保留当前封面。</p>
    <div class="cover-actions">
      <button v-if="!job" class="text-button" :disabled="pending" @click="request">{{ pending ? '正在排队…' : hasCover ? '重新检查并更新封面' : '检查并补全真实封面' }}</button>
      <RouterLink v-else :to="{ path: '/manage', query: { tab: 'jobs', job: job.id } }">封面任务已提交，查看进展 →</RouterLink>
      <label class="text-button upload-cover-label" :aria-disabled="pending">
        <input type="file" accept="image/jpeg,image/png,image/webp,image/gif" :disabled="pending" @change="upload">
        <span>手动上传封面</span>
      </label>
    </div>
    <p v-if="uploadedNotice" class="cover-ok" role="status">封面已更新。</p>
    <p v-if="uploadError" role="alert">{{ uploadError }}</p>
    <p v-if="error" role="alert">{{ error.message }}</p>
  </details>
</template>
<style scoped>
.cover-request { font-size: 13px; margin-top: 8px; }
.cover-request summary { color: var(--muted); cursor: pointer; padding: 12px 0; min-height: 44px; }
.cover-request p { color: var(--ochre); }
.cover-request .cover-ok { color: var(--accent); }
.cover-actions { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; }
.upload-cover-label { position: relative; cursor: pointer; }
.upload-cover-label input { position: absolute; width: 1px; height: 1px; opacity: 0; overflow: hidden; }
</style>
