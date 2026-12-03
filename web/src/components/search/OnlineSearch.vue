<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type { Job } from '../../manage'
import CollectForm from '../manage/CollectForm.vue'
import JobDetail from '../manage/JobDetail.vue'
import AppIcon from '../ui/AppIcon.vue'
import '../../manage.css'

const route = useRoute(), router = useRouter()
const job = computed(() => typeof route.query.job === 'string' ? route.query.job : '')
const initialQuery = computed(() => typeof route.query.q === 'string' ? route.query.q : '')
const initialAuthor = computed(() => typeof route.query.author === 'string' ? route.query.author : '')
const bookId = computed(() => {
  const raw = typeof route.query.bookId === 'string' ? Number(route.query.bookId) : 0
  return Number.isSafeInteger(raw) && raw > 0 ? raw : 0
})
function created(value: Job) {
  const query: Record<string, string> = { job: value.id }
  if (bookId.value > 0 && value.kind === 'search') query.bookId = String(bookId.value)
  void router.push({ path: '/search', query })
}
</script>

<template>
  <header class="page-heading search-heading">
    <h1>在线找书</h1>
    <RouterLink class="text-button" to="/manage?tab=sources">管理书源</RouterLink>
  </header>
  <p v-if="bookId > 0" class="backfill-banner">正在为书库作品 #{{ bookId }} 补充缺失正文；采集确认后将保留原有评分与书架记录。</p>
  <template v-if="job">
    <RouterLink class="text-button" to="/search"><AppIcon name="chevron-left" /><span>继续找书</span></RouterLink>
    <JobDetail :key="job" :id="job" :book-id="bookId" @created="created" />
  </template>
  <CollectForm v-else initial-mode="search" :initial-query="initialQuery" :initial-author="initialAuthor" :book-id="bookId" @created="created" />
</template>

<style scoped>
.search-heading p { font-size: 14px; margin-bottom: 0; }
.backfill-banner {
  margin: 0 0 14px; padding: 10px 14px; border-radius: 10px;
  border: 1px solid var(--accent-border-strong); background: var(--accent-soft);
  color: var(--ink); font-size: 13px; line-height: 1.6;
}
</style>
