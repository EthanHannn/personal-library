<script setup lang="ts">
import { computed, nextTick, shallowRef, useTemplateRef, watch } from 'vue'
import { useRoute } from 'vue-router'
import type { CollectionPage } from '../../api'
import { useRequest } from '../../composables/useRequest'
import RequestStatus from '../RequestStatus.vue'
import CollectionList from './CollectionList.vue'
import AppIcon from '../ui/AppIcon.vue'

const route = useRoute()
const view = computed(() => route.query.view === 'reading' ? 'reading' : 'shelf')
const cursor = computed(() => typeof route.query.cursor === 'string' ? route.query.cursor : '')
const { data, pending, error, reload, cancelSilent } = useRequest<CollectionPage>(() => `/api/v1/${view.value}?limit=24&cursor=${encodeURIComponent(cursor.value)}`, { refreshOnFocus: true })
const notice = shallowRef('')
const filterText = shallowRef('')
const heading = useTemplateRef<HTMLHeadingElement>('heading')
watch([view, cursor], () => { notice.value = ''; filterText.value = '' })

const visibleEntries = computed(() => {
  const entries = data.value?.entries ?? []
  const q = filterText.value.trim().toLowerCase()
  if (!q) return entries
  return entries.filter(entry => entry.book.title.toLowerCase().includes(q) || entry.book.author.toLowerCase().includes(q))
})

async function changed(bookId: number, inShelf: boolean) {
  const page = data.value
  const old = page?.entries.find(entry => entry.book.id === bookId)
  if (!page || !old) return
  cancelSilent()
  const delta = Number(inShelf) - Number(old.inShelf)
  data.value = { ...page, counts: { ...page.counts, shelf: page.counts.shelf + delta }, entries: view.value === 'shelf' && !inShelf
    ? page.entries.filter(entry => entry.book.id !== bookId)
    : page.entries.map(entry => entry.book.id === bookId ? { ...entry, inShelf } : entry) }
  notice.value = inShelf ? `已将《${old.book.title}》加入书架。` : `已将《${old.book.title}》移出书架，阅读进度已保留。`
  if (view.value === 'shelf' && !inShelf) { await nextTick(); heading.value?.focus() }
}
</script>

<template>
  <header class="shelf-heading">
    <h1 ref="heading" tabindex="-1">书架</h1>
    <RouterLink class="text-button" to="/search"><span>在线找书</span><AppIcon name="chevron-right" /></RouterLink>
  </header>
  <div class="shelf-controls">
    <nav class="section-tabs shelf-tabs" aria-label="书架内容">
      <RouterLink v-slot="{ href, navigate }" custom :to="{ path: '/bookshelf' }"><a :href="href" :aria-current="view === 'shelf' ? 'page' : undefined" @click="navigate">已收藏<span v-if="data" class="tab-count tabular">{{ data.counts.shelf.toLocaleString() }}</span></a></RouterLink>
      <RouterLink v-slot="{ href, navigate }" custom :to="{ path: '/bookshelf', query: { view: 'reading' } }"><a :href="href" :aria-current="view === 'reading' ? 'page' : undefined" @click="navigate">最近阅读<span v-if="data" class="tab-count tabular">{{ data.counts.reading.toLocaleString() }}</span></a></RouterLink>
    </nav>
    <button class="text-button" :disabled="pending" @click="reload">刷新</button>
  </div>
  <div v-if="data && data.entries.length" class="shelf-search">
    <AppIcon name="search" />
    <label class="sr-only" for="shelf-filter">书架内筛选</label>
    <input id="shelf-filter" v-model="filterText" type="search" maxlength="100" placeholder="在当前书架中查找书名或作者…" />
  </div>
  <p class="collection-notice" role="status">{{ notice }}</p>
  <RequestStatus :pending="pending" :error="error" @retry="reload" />
  <template v-if="data">
    <CollectionList v-if="visibleEntries.length" :entries="visibleEntries" @change="changed" />
    <div v-else class="collection-empty">
      <h2>{{ filterText.trim() ? '当前页没有匹配的作品' : cursor ? '这一页已经没有作品了' : view === 'shelf' ? '书架还是空的' : '还没有阅读记录' }}</h2>
      <p class="muted">{{ filterText.trim() ? '换个关键词试试，或清空筛选查看本页全部。' : view === 'shelf' ? '在书目详情中加入想读的作品，随时从这里打开。' : '打开任意有正文的作品，阅读后会自动留下位置。' }}</p>
      <button v-if="filterText.trim()" class="button secondary" type="button" @click="filterText = ''">清空筛选</button>
      <RouterLink v-else class="button" to="/library">去书库找书</RouterLink>
    </div>
    <nav class="collection-pagination" aria-label="书架翻页">
      <RouterLink v-if="cursor" class="button secondary" :to="{ path: '/bookshelf', query: { view } }">返回第一页</RouterLink>
      <RouterLink v-if="data.nextCursor" class="button" :to="{ path: '/bookshelf', query: { view, cursor: data.nextCursor } }"><span>下一页</span><AppIcon name="chevron-right" /></RouterLink>
    </nav>
  </template>
  <RouterLink v-if="error?.code === 'invalid_cursor'" class="button secondary" :to="{ path: '/bookshelf', query: { view } }">返回第一页</RouterLink>
</template>

<style scoped>
.shelf-heading { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 8px 20px; }
.shelf-heading h1 { margin: 0; }
.shelf-controls { display: flex; justify-content: space-between; align-items: center; border-bottom: 1px solid var(--line); margin: 8px 0 14px; gap: 16px; }
.shelf-tabs { border: 0; }
.tab-count { font-size: 12px; font-weight: 400; color: var(--muted); }
.shelf-search {
  display: flex; align-items: center; gap: 10px; min-height: 44px; padding: 0 14px; margin-bottom: 14px;
  background: var(--surface); border: 1px solid var(--line); border-radius: 12px;
}
.shelf-search:focus-within { outline: 2px solid var(--accent); outline-offset: 2px; border-color: var(--accent); }
.shelf-search .app-icon { width: 18px; height: 18px; color: var(--muted); }
.shelf-search input { flex: 1; min-width: 0; border: 0; background: transparent; height: 42px; color: var(--ink); font-size: 15px; }
.shelf-search input:focus-visible { outline: none; }
.collection-notice { color: var(--accent); font-size: 14px; line-height: 1.7; }
.collection-notice:empty { margin: 0; }
.collection-empty {
  padding: 32px 20px; text-align: center; border: 1px dashed var(--line);
  border-radius: var(--radius); background: var(--surface); box-shadow: var(--shadow-card);
}
.collection-empty h2 { font: 600 18px var(--display); color: var(--ink); margin: 0 0 8px; }
.collection-empty p { font-size: 14px; margin: 0 0 16px; }
.collection-pagination { display: flex; flex-wrap: wrap; justify-content: flex-end; gap: 12px; margin-top: 24px; }
@media (max-width: 360px) { .shelf-tabs { gap: 16px; } }
</style>
