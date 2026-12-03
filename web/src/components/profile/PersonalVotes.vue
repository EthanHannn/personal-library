<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type { PersonalVotes, VoteType } from '../../api'
import { useRequest } from '../../composables/useRequest'
import RequestStatus from '../RequestStatus.vue'

const labels: Record<VoteType, string> = { XIANCAO: '仙草', LIANGCAO: '粮草', GANCAO: '干草', KUCAO: '枯草', DUCAO: '毒草' }
const options: { value: '' | VoteType; label: string }[] = [
  { value: '', label: '全部' },
  { value: 'XIANCAO', label: '仙草' },
  { value: 'LIANGCAO', label: '粮草' },
  { value: 'GANCAO', label: '干草' },
  { value: 'KUCAO', label: '枯草' },
  { value: 'DUCAO', label: '毒草' },
]
const badgeClass: Record<VoteType, string> = {
  XIANCAO: 'badge-accent',
  LIANGCAO: 'badge-accent',
  GANCAO: 'badge-muted',
  KUCAO: 'badge-warn',
  DUCAO: 'badge-danger',
}
const route = useRoute()
const router = useRouter()
const type = computed(() => typeof route.query.type === 'string' ? route.query.type : '')
const cursor = computed(() => typeof route.query.cursor === 'string' ? route.query.cursor : '')
const { data, pending, error, reload } = useRequest<PersonalVotes>(() => `/api/v1/votes?type=${encodeURIComponent(type.value)}&cursor=${encodeURIComponent(cursor.value)}`)
function selectType(value: '' | VoteType) {
  void router.push({ path: '/profile', query: value ? { type: value } : {}, hash: '#my-votes' })
}
</script>

<template>
  <section id="my-votes" class="my-votes" aria-labelledby="my-votes-title">
    <div class="section-heading">
      <h2 id="my-votes-title">我的评价</h2>
      <button class="text-button" :disabled="pending" @click="reload">刷新</button>
    </div>
    <div class="vote-filter-wrap">
      <div class="segmented" role="tablist" aria-label="筛选评价">
        <button
          v-for="opt in options"
          :key="opt.value || 'all'"
          type="button"
          class="segmented-item"
          role="tab"
          :aria-selected="type === opt.value"
          @click="selectType(opt.value)"
        >{{ opt.label }}</button>
      </div>
    </div>
    <RequestStatus :pending="pending" :error="error" @retry="reload" />
    <template v-if="data">
      <ul v-if="data.entries.length" class="vote-history">
        <li v-for="entry in data.entries" :key="entry.book.id">
          <div>
            <h3><RouterLink :to="`/book/${entry.book.id}`">{{ entry.book.title }}</RouterLink></h3>
            <p class="tabular">{{ entry.book.author }} · 评价于 {{ new Date(entry.createdAt).toLocaleDateString('zh-CN') }}</p>
          </div>
          <span class="badge" :class="badgeClass[entry.type]">{{ labels[entry.type] }}</span>
        </li>
      </ul>
      <p v-else class="empty">{{ cursor ? '这一页没有更多评价了。' : type ? '还没有这一档评价。' : '暂无评价，在作品详情页可为书籍打分。' }}</p>
      <nav class="pagination" aria-label="评价翻页">
        <RouterLink v-if="cursor" class="button secondary" :to="{ path: '/profile', query: type ? { type } : {}, hash: '#my-votes' }">返回第一页</RouterLink>
        <RouterLink v-if="data.nextCursor" class="button" :to="{ path: '/profile', query: { ...(type ? { type } : {}), cursor: data.nextCursor }, hash: '#my-votes' }">下一页</RouterLink>
      </nav>
    </template>
    <RouterLink v-if="error?.code === 'invalid_cursor'" to="/profile">返回第一页</RouterLink>
  </section>
</template>

<style scoped>
.my-votes { margin-top: var(--space-section); }
.vote-filter-wrap { margin-bottom: 12px; overflow-x: auto; scrollbar-width: none; padding-bottom: 2px; }
.vote-filter-wrap::-webkit-scrollbar { display: none; }
.vote-filter-wrap .segmented { flex-wrap: nowrap; }
.vote-history {
  padding: 0; margin: 0; list-style: none;
  border: 1px solid var(--line); border-radius: var(--radius);
  background: var(--surface); box-shadow: var(--shadow-card); overflow: hidden;
}
.vote-history li {
  padding: 12px 16px;
  display: flex; align-items: center; justify-content: space-between; gap: 12px;
}
.vote-history li + li { border-top: 1px solid var(--line); }
.vote-history li > div { min-width: 0; }
.vote-history h3 { margin: 0 0 3px; font: 650 15.5px/1.4 var(--serif); color: var(--ink); overflow-wrap: anywhere; }
.vote-history a { color: inherit; text-decoration: none; }
.vote-history a:hover { color: var(--accent); text-decoration: underline; }
.vote-history p { margin: 0; font-size: 12px; color: var(--muted); overflow-wrap: anywhere; }
.pagination { display: flex; gap: 10px; flex-wrap: wrap; justify-content: flex-end; margin-top: 14px; }
.empty { padding: 14px 16px; border: 1px solid var(--line); border-radius: var(--radius); background: var(--surface); color: var(--muted); font-size: 13px; text-align: center; margin: 0; }
</style>
