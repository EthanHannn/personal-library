<script setup lang="ts">
import { shallowRef } from 'vue'
import type { ContentBlock } from '../../api'
import { useRequest } from '../../composables/useRequest'
import RequestStatus from '../RequestStatus.vue'

const props = defineProps<{ bookId: number }>()
const after = shallowRef(0)
const history = shallowRef<number[]>([])
const { data, pending, error, reload } = useRequest<{ chapters: ContentBlock['chapter'][]; nextAfter: number | null }>(() => `/api/v1/books/${props.bookId}/chapters?after=${after.value}&limit=50`)
function next() {
  if (data.value?.nextAfter) { history.value = [...history.value, after.value]; after.value = data.value.nextAfter }
}
function previous() { after.value = history.value.at(-1) ?? 0; history.value = history.value.slice(0, -1) }
</script>

<template>
  <div class="book-directory">
    <RequestStatus :pending="pending" :error="error" @retry="reload" />
    <ol v-if="data" class="chapter-links">
      <li v-for="chapter in data.chapters" :key="chapter.idx"><RouterLink :to="{ path: `/read/${bookId}`, query: { c: chapter.idx } }">{{ chapter.title }}</RouterLink></li>
    </ol>
    <p v-if="data && !data.chapters.length" class="muted">暂无章节。</p>
    <nav class="directory-pages" aria-label="目录翻页">
      <button v-if="after > 0" class="text-button" :disabled="pending" @click="previous">上一页</button>
      <button v-if="data?.nextAfter" class="text-button" :disabled="pending" @click="next">下一页</button>
    </nav>
  </div>
</template>

<style scoped>
.chapter-links { list-style: none; display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 0 24px; margin: 0; padding: 0; }
.chapter-links a { display: block; min-height: 44px; padding: 12px 0; border-top: 1px solid var(--line); font-size: 14px; text-decoration: none; overflow-wrap: anywhere; }
.directory-pages { display: flex; justify-content: flex-end; gap: 24px; }
@media (max-width: 600px) { .chapter-links { grid-template-columns: minmax(0, 1fr); } }
</style>
