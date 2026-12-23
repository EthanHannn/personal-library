<script setup lang="ts">
import { computed } from 'vue'
import type { CatalogScope } from '../../catalog/query'
import { useCatalog } from '../../composables/useCatalog'
import BookList from './BookList.vue'
import CatalogFilters from './CatalogFilters.vue'
import CatalogPagination from './CatalogPagination.vue'
import CategoryDirectory from './CategoryDirectory.vue'
import RequestStatus from '../RequestStatus.vue'
import AppIcon from '../ui/AppIcon.vue'

const props = withDefaults(defineProps<{ kind?: CatalogScope['kind']; name?: string }>(), { kind: 'library', name: '' })
const scope = computed(() => ({ kind: props.kind, name: props.name }))
const { data, pending, error, reload, categories, filters, apply, reset, showAll, pageLink } = useCatalog(scope)
const { data: categoryData, error: categoryError, reload: reloadCategories } = categories
const title = computed(() => props.kind === 'library' ? '书库' : props.name)
const description = computed(() => props.kind === 'author' ? '这位作者在书房中的全部作品。'
  : props.kind === 'category' ? '收录于这一分类的作品。按评分、篇幅或入库时间，找下一本想读的书。'
    : '从书名、作者或分类出发，找下一本想读的书。')
</script>

<template>
  <header class="page-heading" :class="{ 'catalog-root-heading': kind === 'library' }">
    <div><RouterLink v-if="kind !== 'library'" class="back-link" to="/library"><AppIcon name="chevron-left" /><span>书库</span></RouterLink><h1>{{ title }}</h1><p v-if="kind !== 'library'" class="muted">{{ description }}</p></div>
    <RouterLink v-if="kind === 'library'" class="text-button" to="/search"><span>在线找书</span><AppIcon name="chevron-right" /></RouterLink>
  </header>
  <CatalogFilters :filters="filters" :categories="categoryData?.categories ?? []" @apply="apply" @reset="reset" />
  <CategoryDirectory v-if="categoryData" :categories="categoryData.categories" />
  <RequestStatus v-if="categoryError && !error" :pending="false" :error="categoryError" @retry="reloadCategories" />
  <p v-if="filters.author || filters.tag" class="muted">限定范围：{{ filters.author }} {{ filters.tag }} · <button class="text-button" @click="reset">清除限定</button></p>
  <section class="catalog-results" aria-label="检索结果" :aria-busy="pending">
    <RequestStatus :pending="pending" :error="error" @retry="reload" />
    <template v-if="data">
      <div class="result-summary" role="status"><p>{{ data.pagination.total.toLocaleString() }} 部作品</p><p v-if="data.pagination.totalPages">第 {{ data.pagination.page }} / {{ data.pagination.totalPages }} 页</p></div>
      <BookList v-if="data.books.length" :books="data.books" :sort-by="filters.sortBy" />
      <div v-else class="empty-state" role="status" data-kind="empty"><h2>没有符合条件的作品</h2><p class="muted">试试更短的书名或作者名，或放宽评分、分类和正文条件。</p><button class="button secondary" @click="showAll">{{ kind === 'library' ? '查看全部馆藏' : '查看本页全部作品' }}</button></div>
      <CatalogPagination :pagination="data.pagination" :page-link="pageLink" />
    </template>
  </section>
</template>

<style scoped>
.catalog-root-heading { align-items: center; }
.back-link { display: inline-flex; align-items: center; min-height: 44px; font-size: 13px; text-decoration: none; }.catalog-results { margin-top: 16px; }
.result-summary { display: flex; justify-content: space-between; align-items: baseline; gap: 6px 16px; margin-bottom: 14px; font-size: 12px; color: var(--muted); }.result-summary p { margin: 0; line-height: 1.7; }
</style>
