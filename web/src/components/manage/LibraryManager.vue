<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import '../../manage.css'
import { useRoute, useRouter } from 'vue-router'
import type { Job } from '../../manage'
import { jobNames, jobStates } from '../../manage'
import { useRequest } from '../../composables/useRequest'
import { useMutation } from '../../composables/useMutation'
import RequestStatus from '../RequestStatus.vue'
import ManagedCatalog from './ManagedCatalog.vue'
import CollectForm from './CollectForm.vue'
import ImportForm from './ImportForm.vue'
import JobDetail from './JobDetail.vue'
import SourceManager from './SourceManager.vue'
const route = useRoute(), router = useRouter()
const tab = computed(() => typeof route.query.tab === 'string' ? route.query.tab : 'books')
const job = computed(() => typeof route.query.job === 'string' ? route.query.job : '')
const path = computed(() => typeof route.query.path === 'string' ? route.query.path : '')
const { data, pending, error, reload } = useRequest<{ jobs: Job[]; nextCursor: string | null }>(() => `/api/v1/manage/jobs?cursor=${typeof route.query.cursor === 'string' ? encodeURIComponent(route.query.cursor) : ''}`)
const action = useMutation()
const cleanupNote = shallowRef('')
function created(job: Job) { reload(); void router.push({ path: '/manage', query: { tab: 'jobs', job: job.id } }) }
function updated(job: Job) { if (data.value) data.value = { ...data.value, jobs: data.value.jobs.map(item => item.id === job.id ? job : item) } }
async function scan() { const j = await action.run<Job>('/api/v1/manage/jobs', 'POST', { kind: 'scan', input: {} }); if (j) created(j) }
async function covers() { const result = await action.run<{ jobs: Job[] }>('/api/v1/manage/cover-batch', 'POST', {}); if (result?.jobs[0]) created(result.jobs[0]); else if (result) reload() }
async function cleanup() {
  cleanupNote.value = ''
  const report = await action.run<{ removedFiles: number; freedBytes: number }>('/api/v1/manage/cleanup', 'POST', {})
  if (report) {
    cleanupNote.value = report.removedFiles
      ? `已清理 ${report.removedFiles} 个暂存文件，释放 ${(report.freedBytes / (1024 * 1024)).toFixed(2)} MiB。`
      : '没有需要清理的废弃暂存文件。'
  }
}
</script>

<template>
  <header class="page-heading"><div><h1>书库管理</h1><p class="muted">整理藏书、导入作品与管理书源。</p></div></header>
  <RequestStatus :pending="pending" :error="error" @retry="reload" />
  <template v-if="data && action.error.value?.status !== 401">
    <nav class="section-tabs manage-tabs" aria-label="管理功能"><RouterLink v-for="(label, key) in { books: '书目', import: '导入 TXT', collect: '网络采集', sources: '我的书源', jobs: '任务记录' }" :key="key" :to="{ path: '/manage', query: { tab: key } }" :aria-current="tab === key ? 'page' : undefined">{{ label }}</RouterLink></nav>
    <ManagedCatalog v-if="tab === 'books'" @created="created" />
    <ImportForm v-else-if="tab === 'import'" :key="path" :initial-path="path" @created="created" />
    <CollectForm v-else-if="tab === 'collect'" @created="created" />
    <SourceManager v-else-if="tab === 'sources'" @created="created" />
    <template v-else>
      <div class="manage-actions"><button class="button secondary" :disabled="action.pending.value" @click="scan">检查正文与发现新 TXT</button><button class="button secondary" :disabled="action.pending.value" @click="covers">批量补全封面（最多 10 本）</button><button class="button secondary" :disabled="action.pending.value" @click="cleanup">清理暂存文件</button><button class="text-button" @click="reload">刷新任务列表</button></div>
      <p v-if="cleanupNote" class="muted" role="status">{{ cleanupNote }}</p>
      <p class="muted">任务按顺序处理；关闭页面后继续运行。等待确认的作品不会自动加入书库。</p>
      <JobDetail v-if="job" :key="job" :id="job" @update="updated" @created="created" />
      <ul class="job-list"><li v-for="item in data.jobs" :key="item.id"><RouterLink :to="{ path: '/manage', query: { tab: 'jobs', job: item.id } }"><strong>{{ jobNames[item.kind] }}{{ item.input.title ? ` · ${item.input.title}` : item.input.bookId ? ` · 作品 ${item.input.bookId}` : '' }}</strong><span>{{ jobStates[item.status] }} · {{ new Date(item.createdAt).toLocaleString('zh-CN') }}</span></RouterLink></li></ul>
      <p v-if="!data.jobs.length" class="muted">还没有任务记录。</p>
      <div class="manage-actions"><RouterLink v-if="route.query.cursor" class="button secondary" to="/manage?tab=jobs">最近任务</RouterLink><RouterLink v-if="data.nextCursor" class="button secondary" :to="{ path: '/manage', query: { tab: 'jobs', cursor: data.nextCursor } }">更早的任务</RouterLink></div>
    </template>
  </template>
  <p v-if="action.error.value" role="alert">{{ action.error.value.message }}</p>
</template>
