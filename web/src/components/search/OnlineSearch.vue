<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type { Job } from '../../manage'
import CollectForm from '../manage/CollectForm.vue'
import JobDetail from '../manage/JobDetail.vue'
import '../../manage.css'

const route = useRoute(), router = useRouter()
const job = computed(() => typeof route.query.job === 'string' ? route.query.job : '')
function created(value: Job) { void router.push({ path: '/search', query: { job: value.id } }) }
</script>

<template>
  <header class="search-heading">
    <div><h1>在线找书</h1><p class="muted">在书源中搜索，找到后收进自己的书房。</p></div>
    <RouterLink class="text-button" to="/manage?tab=sources">管理书源</RouterLink>
  </header>
  <template v-if="job">
    <RouterLink class="text-button" to="/search">← 继续找书</RouterLink>
    <JobDetail :key="job" :id="job" @created="created" />
  </template>
  <CollectForm v-else initial-mode="search" @created="created" />
</template>

<style scoped>
.search-heading { display: flex; justify-content: space-between; align-items: baseline; flex-wrap: wrap; gap: 8px 24px; margin-bottom: 20px; }
.search-heading h1 { font-size: 28px; margin: 0; }.search-heading p { font-size: 14px; margin-bottom: 0; }
</style>
