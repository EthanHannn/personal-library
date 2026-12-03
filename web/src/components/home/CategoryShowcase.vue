<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import type { CategoryPick } from '../../api'
import BookList from '../catalog/BookList.vue'
import AppIcon from '../ui/AppIcon.vue'

const props = defineProps<{ picks: CategoryPick[] }>()
const activeName = shallowRef(props.picks[0]?.name ?? '')
watch(() => props.picks, (next) => {
  if (!next.some(item => item.name === activeName.value)) {
    activeName.value = next[0]?.name ?? ''
  }
})
const current = computed(() => props.picks.find(item => item.name === activeName.value) ?? props.picks[0] ?? null)
</script>

<template>
  <section v-if="picks.length" class="home-section" aria-labelledby="category-picks-title">
    <div class="section-heading">
      <h2 id="category-picks-title">分类精选</h2>
      <RouterLink v-if="current" :to="`/category/${encodeURIComponent(current.name)}`"><span>查看全部</span><AppIcon name="chevron-right" /></RouterLink>
    </div>
    <div class="category-tabs-wrap">
      <div class="segmented" role="tablist" aria-label="热门分类">
        <button
          v-for="item in picks"
          :key="item.name"
          type="button"
          class="segmented-item"
          role="tab"
          :aria-selected="current?.name === item.name"
          @click="activeName = item.name"
        >
          <span>{{ item.name }}</span>
          <span class="tab-count tabular">{{ item.count.toLocaleString() }}</span>
        </button>
      </div>
    </div>
    <BookList v-if="current?.books.length" :books="current.books" heading-tag="h3" />
  </section>
</template>

<style scoped>
.home-section { margin-top: var(--space-section); }
.category-tabs-wrap { margin-bottom: 12px; overflow-x: auto; scrollbar-width: none; padding-bottom: 2px; }
.category-tabs-wrap::-webkit-scrollbar { display: none; }
.category-tabs-wrap .segmented { flex-wrap: nowrap; }
.tab-count { font-size: 11.5px; color: var(--muted); font-weight: 400; }
.segmented-item[aria-selected=true] .tab-count { color: var(--accent); font-weight: 600; }
</style>
