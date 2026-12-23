<script setup lang="ts">
import AppSearch from '../ui/AppSearch.vue'
import AppSelect from '../ui/AppSelect.vue'
import { ref, shallowRef } from 'vue'
import type { Job, ManagedBook, ManagedPage } from '../../manage'
import { useRequest } from '../../composables/useRequest'
import { useMutation } from '../../composables/useMutation'
import RequestStatus from '../RequestStatus.vue'
import BookEditor from './BookEditor.vue'
import ImportForm from './ImportForm.vue'

const emit = defineEmits<{ created: [job: Job] }>()
const search = ref(''), query = ref(''), filter = ref('all'), after = ref(0)
const selected = shallowRef<ManagedBook | null>(null)
const editing = ref(false), importing = ref(false)
const { data, pending, error, reload } = useRequest<ManagedPage>(() => `/api/v1/manage/books?search=${encodeURIComponent(query.value)}&filter=${filter.value}&after=${after.value}`)
const action = useMutation()
function apply() { query.value = search.value; after.value = 0; selected.value = null; editing.value = false; importing.value = false; reload() }
function edit(book?: ManagedBook) { selected.value = book ?? null; editing.value = true; importing.value = false }
function saved() { editing.value = false; selected.value = null; reload() }
function attach(book: ManagedBook) { selected.value = book; importing.value = true; editing.value = false }
async function cover(book: ManagedBook) { const job = await action.run<Job>(`/api/v1/books/${book.id}/cover-jobs`, 'POST', { refresh: true }); if (job) emit('created', job) }
</script>

<template>
  <RequestStatus :pending="pending" :error="error" @retry="reload" />
  <template v-if="data && action.error.value?.status !== 401">
    <form class="catalog-search manage-form" @submit.prevent="apply">
      <div class="form-pair">
        <AppSearch id="managed-search" v-model="search" label="查找书名或作者" visible-label :max-length="200" placeholder="输入书名或作者…" />
        <label>书目筛选
          <AppSelect v-model="filter" @change="after = 0">
            <option value="all">全部书目</option>
            <option value="pending">草稿（仅管理可见）</option>
            <option value="no-text">缺少正文</option>
            <option value="no-cover">未登记真实封面</option>
          </AppSelect>
        </label>
      </div>
      <div class="manage-actions">
        <button class="button">查询</button>
        <button type="button" class="button secondary" @click="edit()">手工补充书目</button>
      </div>
    </form>
    <BookEditor v-if="editing" :key="`${selected?.id ?? 0}:${selected?.updatedAt ?? 0}`" :book="selected ?? undefined" @saved="saved" @close="editing = false" />
    <ImportForm v-if="importing && selected" :key="selected.id" :book-id="selected.id" :initial-title="selected.title" :initial-author="selected.author" :metadata="selected" @created="emit('created', $event)" />
    <ul class="managed-books">
      <li v-for="book in data.books" :key="book.id">
        <div class="managed-head">
          <h3><RouterLink v-if="book.status === 'APPROVED'" :to="`/book/${book.id}`">{{ book.title }}</RouterLink><span v-else>{{ book.title }}</span></h3>
          <div class="managed-badges">
            <span class="badge" :class="book.status === 'APPROVED' ? 'badge-accent' : 'badge-warn'">{{ book.status === 'APPROVED' ? '在库' : '草稿' }}</span>
            <span class="badge" :class="book.hasContent ? 'badge-accent' : 'badge-muted'">{{ book.hasContent ? '有正文' : '缺正文' }}</span>
            <span class="badge" :class="book.hasCover ? 'badge-accent' : 'badge-muted'">{{ book.hasCover ? '有封面' : '无封面' }}</span>
          </div>
        </div>
        <p class="muted">{{ book.author || '作者未详' }}<template v-if="book.tag1"> · {{ book.tag1 }}</template></p>
        <div class="manage-actions">
          <button class="text-button" @click="edit(book)">编辑书目</button>
          <button v-if="!book.hasContent" class="text-button" @click="attach(book)">补充 TXT</button>
          <button class="text-button" :disabled="action.pending.value" @click="cover(book)">{{ book.hasCover ? '检查封面' : '补全封面' }}</button>
        </div>
      </li>
    </ul>
    <p v-if="!data.books.length" class="muted">没有符合条件的书目。</p>
    <nav class="manage-actions" aria-label="管理书目翻页">
      <button v-if="after" class="button secondary" @click="after = 0">第一页</button>
      <button v-if="data.next" class="button" @click="after = data.next">下一页</button>
    </nav>
  </template>
  <p v-if="action.error.value" class="form-feedback" role="alert">{{ action.error.value.message }}</p>
</template>

<style scoped>
.managed-books { list-style: none; padding: 0; display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px; margin: 24px 0; }
.managed-books li {
  border: 1px solid var(--line); background: var(--surface); border-radius: var(--radius);
  padding: 20px; box-shadow: var(--shadow-card);
  transition: border-color .18s, box-shadow .18s;
}
.managed-books li:hover { border-color: var(--accent-border-strong); box-shadow: var(--shadow-hover); }
.managed-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 10px; flex-wrap: wrap; }
.managed-books h3 { margin: 0; font: 650 19px/1.45 var(--serif); color: var(--ink); overflow-wrap: anywhere; }
.managed-badges { display: flex; flex-wrap: wrap; gap: 5px; }
.managed-books p { font-size: 13px; margin: 8px 0 12px; overflow-wrap: anywhere; }
.managed-books a { color: inherit; text-decoration: none; }
.managed-books a:hover { color: var(--accent); text-decoration: underline; }
@media (max-width: 640px) { .managed-books { grid-template-columns: minmax(0, 1fr); } }
</style>
