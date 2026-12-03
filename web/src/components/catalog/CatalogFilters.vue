<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, shallowRef, useTemplateRef, watch } from 'vue'
import type { Category } from '../../api'
import type { CatalogFilters } from '../../catalog/query'
import { defaults, sorts } from '../../catalog/query'
import AppIcon from '../ui/AppIcon.vue'

const props = defineProps<{ filters: CatalogFilters; categories: Category[] }>()
const emit = defineEmits<{ apply: [filters: CatalogFilters]; reset: [] }>()
const draft = reactive({ ...props.filters })
const advanced = shallowRef(false)
const searchInput = useTemplateRef<HTMLInputElement>('searchInput')
const activeFilters = computed(() => [
  props.filters.tag1,
  props.filters.tag2,
  props.filters.minScore !== '0' || props.filters.maxScore !== '10',
  props.filters.minPopularity !== defaults.minPopularity,
  props.filters.minWords !== defaults.minWords || props.filters.maxWords !== defaults.maxWords,
  props.filters.onlyContent === '1',
  props.filters.sortBy !== defaults.sortBy,
].filter(Boolean).length)
watch(() => props.filters, filters => Object.assign(draft, filters))
const subcategories = computed(() => [...new Set(props.categories
  .filter(category => !draft.tag1 || category.name === draft.tag1)
  .flatMap(category => category.subcategories.map(sub => sub.name)))])
const words = [
  { value: `0,${defaults.maxWords}`, label: '不限字数' },
  { value: '1,500000', label: '50 万字及以下' },
  { value: '500001,1000000', label: '50–100 万字' },
  { value: '1000001,2000000', label: '100–200 万字' },
  { value: `2000001,${defaults.maxWords}`, label: '200 万字以上' },
]
const popularities = [
  { value: '0', label: '不限人数' },
  { value: '10', label: '至少 10 人评价' },
  { value: '50', label: '至少 50 人评价' },
  { value: '200', label: '至少 200 人评价' },
  { value: '500', label: '至少 500 人评价' },
]
const wordRange = computed({
  get: () => `${draft.minWords},${draft.maxWords}`,
  set: (value: string) => { const [min, max] = value.split(','); draft.minWords = min!; draft.maxWords = max! },
})
const customWords = computed(() => !words.some(item => item.value === wordRange.value))
const customPopularity = computed(() => !popularities.some(item => item.value === draft.minPopularity))
const all = computed(() => props.filters.minScore === '0' && props.filters.maxScore === '10' && props.filters.minPopularity === '0' && props.filters.onlyContent === '0')
const featured = computed(() => props.filters.minScore === '7.5' && props.filters.maxScore === '10' && props.filters.minPopularity === '0' && props.filters.onlyContent === '1')
const acclaimed = computed(() => props.filters.minScore === '8' && props.filters.maxScore === '10' && props.filters.minPopularity === '20' && props.filters.onlyContent === '1')

function preset(kind: 'all' | 'high' | 'acclaimed') {
  if (kind === 'all') {
    emit('apply', { ...draft, minScore: '0', maxScore: '10', minPopularity: '0', onlyContent: '0' })
  } else if (kind === 'high') {
    emit('apply', { ...draft, minScore: '7.5', maxScore: '10', minPopularity: '0', onlyContent: '1' })
  } else {
    emit('apply', { ...draft, minScore: '8', maxScore: '10', minPopularity: '20', onlyContent: '1', sortBy: 'score' })
  }
}
function quickSort(event: Event) {
  const sortBy = (event.target as HTMLSelectElement).value
  draft.sortBy = sortBy
  emit('apply', { ...draft, search: draft.search.trim(), sortBy })
}
function submit() { emit('apply', { ...draft, search: draft.search.trim() }); advanced.value = false }
function reset() { Object.assign(draft, defaults); emit('reset') }

function onKeydown(event: KeyboardEvent) {
  if (event.key === '/' && !event.ctrlKey && !event.metaKey && !event.altKey) {
    const tag = (event.target as HTMLElement | null)?.tagName
    if (tag !== 'INPUT' && tag !== 'TEXTAREA' && tag !== 'SELECT') {
      event.preventDefault()
      searchInput.value?.focus()
    }
  } else if (event.key === 'Escape' && document.activeElement === searchInput.value) {
    if (draft.search) {
      draft.search = ''
      if (props.filters.search) submit()
    } else {
      searchInput.value?.blur()
    }
  }
}
onMounted(() => window.addEventListener('keydown', onKeydown))
onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown))
</script>

<template>
  <section class="catalog-filters" aria-label="书库筛选">
    <form role="search" aria-label="搜索与筛选作品" @submit.prevent="submit" @invalid.capture="advanced = true">
      <div class="search-bar">
        <AppIcon name="search" />
        <label class="sr-only" for="catalog-search">书名 / 作者</label>
        <input id="catalog-search" ref="searchInput" v-model="draft.search" type="search" maxlength="100" placeholder="搜索书名或作者…" />
        <button class="text-button" type="submit">搜索</button>
      </div>
      <div class="filter-toolbar">
        <div class="presets" role="group" aria-label="馆藏预设">
          <button type="button" :aria-pressed="all" @click="preset('all')">全部馆藏</button>
          <button type="button" :aria-pressed="featured" @click="preset('high')">高分有正文</button>
          <button type="button" :aria-pressed="acclaimed" @click="preset('acclaimed')">口碑佳作</button>
        </div>
        <div class="toolbar-right">
          <label class="quick-sort">
            <span class="sr-only">快速排序</span>
            <select aria-label="快速排序" :value="filters.sortBy" @change="quickSort">
              <option v-for="sort in sorts" :key="sort.value" :value="sort.value">{{ sort.label }}</option>
            </select>
          </label>
          <button class="text-button filters-toggle" type="button" :aria-expanded="advanced" aria-controls="catalog-advanced" @click="advanced = !advanced">
            <AppIcon name="filter" /><span>筛选</span><span v-if="activeFilters" class="badge badge-accent">{{ activeFilters }}</span>
          </button>
        </div>
      </div>
      <div v-show="advanced" id="catalog-advanced" class="advanced-filters">
        <div class="filter-grid">
          <label class="field" for="catalog-tag1">主分类
            <select id="catalog-tag1" v-model="draft.tag1" @change="draft.tag2 = ''">
              <option value="">全部分类</option>
              <option v-if="draft.tag1 && !categories.some(c => c.name === draft.tag1)" :value="draft.tag1">{{ draft.tag1 }}</option>
              <option v-for="category in categories" :key="category.name" :value="category.name">{{ category.name }}</option>
            </select>
          </label>
          <label class="field" for="catalog-tag2">副分类
            <select id="catalog-tag2" v-model="draft.tag2">
              <option value="">全部副分类</option>
              <option v-if="draft.tag2 && !subcategories.includes(draft.tag2)" :value="draft.tag2">{{ draft.tag2 }}</option>
              <option v-for="name in subcategories" :key="name" :value="name">{{ name }}</option>
            </select>
          </label>
          <fieldset class="score-range">
            <legend>评分范围</legend>
            <div>
              <label class="field" for="catalog-min-score"><span class="sr-only">最低评分</span><input id="catalog-min-score" v-model="draft.minScore" type="number" min="0" :max="draft.maxScore || '10'" step="0.1" required /></label>
              <span aria-hidden="true">–</span>
              <label class="field" for="catalog-max-score"><span class="sr-only">最高评分</span><input id="catalog-max-score" v-model="draft.maxScore" type="number" min="draft.minScore || '0'" max="10" step="0.1" required /></label>
            </div>
          </fieldset>
          <label class="field" for="catalog-min-popularity">最少评价人数
            <select id="catalog-min-popularity" v-model="draft.minPopularity">
              <option v-if="customPopularity" :value="draft.minPopularity">至少 {{ draft.minPopularity }} 人评价</option>
              <option v-for="item in popularities" :key="item.value" :value="item.value">{{ item.label }}</option>
            </select>
          </label>
          <label class="field" for="catalog-words">作品字数
            <select id="catalog-words" v-model="wordRange">
              <option v-if="customWords" :value="wordRange">自定字数范围</option>
              <option v-for="range in words" :key="range.value" :value="range.value">{{ range.label }}</option>
            </select>
          </label>
          <label class="field" for="catalog-sort">排序
            <select id="catalog-sort" v-model="draft.sortBy">
              <option v-for="sort in sorts" :key="sort.value" :value="sort.value">{{ sort.label }}</option>
            </select>
          </label>
        </div>
        <div class="filter-actions">
          <label class="content-check"><input v-model="draft.onlyContent" type="checkbox" true-value="1" false-value="0" />只看有正文</label>
          <div class="submit-actions">
            <button class="text-button" type="button" @click="reset">重置筛选</button>
            <button class="button" type="submit">应用筛选</button>
          </div>
        </div>
      </div>
    </form>
  </section>
</template>

<style scoped>
.catalog-filters { margin-bottom: 14px; }
.search-bar {
  display: flex; align-items: center; gap: 10px; min-height: 48px; padding: 0 14px;
  background: var(--surface); border: 1px solid var(--line); border-radius: 12px;
  box-shadow: 0 1px 2px rgba(28, 25, 23, .03);
}
.search-bar:focus-within { outline: 2px solid var(--accent); outline-offset: 2px; border-color: var(--accent); }
.search-bar > .app-icon { color: var(--muted); width: 18px; height: 18px; }
.search-bar input[type=search] { border: 0; flex: 1; min-width: 0; height: 48px; padding-inline: 0; background: transparent; color: var(--ink); font-size: 16px; }
.search-bar input[type=search]:focus-visible { outline: none; }
.search-bar .text-button { flex-shrink: 0; }
.filter-toolbar { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 10px; margin-top: 12px; }
.presets { display: flex; flex-wrap: wrap; gap: 6px; }
.presets button {
  min-height: 44px; padding: 8px 14px; border: 1px solid transparent; background: transparent;
  color: var(--muted); border-radius: var(--radius-sm); font-size: 13px; transition: background-color .15s, color .15s, border-color .15s;
}
.presets button:hover { border-color: var(--line); background: var(--surface); color: var(--accent); }
.presets button[aria-pressed=true] { background: var(--accent-soft); color: var(--accent); border-color: var(--accent-border); font-weight: 600; }
.toolbar-right { display: flex; align-items: center; gap: 8px; }
.quick-sort select {
  min-height: 44px; padding: 8px 10px; border: 1px solid var(--line); background: var(--surface);
  color: var(--ink); border-radius: var(--radius-sm); font-size: 13px;
}
.filters-toggle { font-size: 13px; gap: 5px; white-space: nowrap; }
.filters-toggle .app-icon { width: 18px; height: 18px; }
.advanced-filters {
  margin-top: 12px; padding: 20px; border: 1px solid var(--line); border-radius: var(--radius);
  background: var(--surface); box-shadow: var(--shadow-card);
}
.field { display: grid; gap: 7px; min-width: 0; font-size: 13px; font-weight: 500; color: var(--muted); }
.advanced-filters input[type=number], .advanced-filters select {
  width: 100%; min-width: 0; height: 46px; padding: 8px 10px; border: 1px solid var(--line);
  background: var(--surface); color: var(--ink); border-radius: var(--radius-sm); font: 15px var(--sans);
}
.filter-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 16px; }
.score-range { min-width: 0; margin: 0; padding: 0; border: 0; }
.score-range legend { padding: 0; font-size: 13px; font-weight: 500; color: var(--muted); margin-bottom: 7px; }
.score-range > div { display: flex; align-items: center; gap: 6px; }
.score-range .field { flex: 1; }
.filter-actions { display: flex; align-items: center; justify-content: space-between; gap: 12px; flex-wrap: wrap; margin-top: 18px; padding-top: 14px; border-top: 1px solid var(--line); }
.content-check { display: flex; align-items: center; gap: 8px; min-height: 44px; font-size: 14px; color: var(--ink); cursor: pointer; }
.content-check input { width: 18px; height: 18px; accent-color: var(--accent); }
.submit-actions { display: flex; gap: 16px; align-items: center; }
@media (max-width: 860px) { .filter-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@media (max-width: 600px) {
  .search-bar { min-height: 44px; padding: 0 12px; }
  .search-bar input[type=search] { height: 42px; font-size: 15px; }
  .filter-toolbar { gap: 8px; margin-top: 10px; }
  .presets { flex-wrap: nowrap; overflow-x: auto; scrollbar-width: none; }
  .presets::-webkit-scrollbar { display: none; }
  .presets button { min-height: 34px; padding: 5px 10px; font-size: 12.5px; white-space: nowrap; }
  .quick-sort select { min-height: 34px; padding: 4px 8px; font-size: 12.5px; }
  .filters-toggle { min-height: 34px; padding: 4px 6px; font-size: 12.5px; }
}
@media (max-width: 480px) {
  .advanced-filters { padding: 16px; }
  .filter-grid { gap: 14px 10px; }
  .score-range { grid-column: span 2; }
  .toolbar-right { width: 100%; justify-content: space-between; }
  .submit-actions { width: 100%; justify-content: space-between; }
  .advanced-filters input[type=number], .advanced-filters select { font-size: 16px; }
}
</style>
