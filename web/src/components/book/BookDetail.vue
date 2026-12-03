<script setup lang="ts">
import { useRoute } from 'vue-router'
import { shallowRef, watch } from 'vue'
import type { BookState, VoteSummary } from '../../api'
import { useRequest } from '../../composables/useRequest'
import RequestStatus from '../RequestStatus.vue'
import BookOverview from './BookOverview.vue'
import BookIntroduction from './BookIntroduction.vue'
import BookDirectory from './BookDirectory.vue'
import CoverRequest from './CoverRequest.vue'
import BookVote from './BookVote.vue'
import BookRecommendations from './BookRecommendations.vue'

const route = useRoute()
const { data, pending, error, reload, cancelSilent } = useRequest<BookState>(() => `/api/v1/books/${route.params.id}`, { refreshOnFocus: true })
const notice = shallowRef('')
const directoryOpen = shallowRef(false)
watch(() => route.params.id, () => { notice.value = ''; directoryOpen.value = false })
function changed(inShelf: boolean) {
  if (!data.value) return
  cancelSilent()
  data.value = { ...data.value, inShelf }
  notice.value = inShelf ? '已加入书架。' : '已移出书架，阅读进度已保留。'
}
function voted(vote: VoteSummary) {
  if (data.value?.book.id !== vote.bookId) return
  cancelSilent()
  data.value = { ...data.value, vote }
}
function coverUploaded(url: string) {
  if (!data.value) return
  cancelSilent()
  data.value = { ...data.value, book: { ...data.value.book, coverUrl: url } }
}
</script>

<template>
  <RequestStatus :pending="pending" :error="error" @retry="reload" />
  <article v-if="data" :key="data.book.id" class="book-detail">
    <BookOverview :state="data" @change="changed" />
    <p role="status" class="detail-notice">{{ notice }}</p>
    <BookIntroduction :intro="data.book.intro" />
    <details v-if="data.book.hasContent" class="detail-directory" @toggle="directoryOpen = ($event.target as HTMLDetailsElement).open">
      <summary><span>目录</span><span class="muted tabular">{{ data.book.chapterCount.toLocaleString() }} 章</span></summary>
      <BookDirectory v-if="directoryOpen" :book-id="data.book.id" :current="data.progress?.chapterIdx ?? 0" :total="data.book.chapterCount" />
    </details>
    <CoverRequest :book-id="data.book.id" :has-cover="!!data.book.coverUrl" @uploaded="coverUploaded" />
    <BookVote :key="data.book.id" :summary="data.vote" @change="voted" />
    <BookRecommendations :key="data.book.id" :book-id="data.book.id" />
  </article>
</template>

<style scoped>
.book-detail { max-width: 780px; margin: 4px auto; }
.detail-notice { font-size: 13px; color: var(--accent); margin: 12px 0 0; }
.detail-notice:empty { margin: 0; }
.detail-directory {
  margin-top: 20px; padding: 0 22px;
  border: 1px solid var(--line); border-radius: var(--radius); background: var(--surface);
  box-shadow: var(--shadow-card);
}
.detail-directory summary { padding-block: 16px; min-height: 56px; cursor: pointer; color: var(--ink); font-weight: 600; }
.detail-directory summary .muted { float: right; font-weight: 400; font-size: 13px; }
</style>
