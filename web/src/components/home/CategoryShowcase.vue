<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import type { CategoryPick } from '../../api'
import AppTabs from '../ui/AppTabs.vue'
import BookList from '../catalog/BookList.vue'
import AppIcon from '../ui/AppIcon.vue'

const props = defineProps<{ picks: CategoryPick[] }>()
const activeName = shallowRef(props.picks[0]?.name ?? '')
watch(() => props.picks, (next) => {
  if (!next.some(item => item.name === activeName.value)) {
    activeName.value = next[0]?.name ?? ''
  }
})
const options = computed(() => props.picks.map(({ name, count }) => ({ value: name, label: name, count })))
const current = computed(() => props.picks.find(item => item.name === activeName.value) ?? props.picks[0] ?? null)
</script>

<template>
  <section v-if="picks.length" class="home-section" aria-labelledby="category-picks-title">
    <div class="section-heading">
      <h2 id="category-picks-title">分类精选</h2>
      <RouterLink v-if="current" :to="`/category/${encodeURIComponent(current.name)}`"><span>查看全部</span><AppIcon name="chevron-right" /></RouterLink>
    </div>
    <div class="category-tabs-wrap">
      <AppTabs label="热门分类" :options="options" :active="current?.name ?? ''" panel="category-results" @select="activeName = $event" />
    </div>
    <div id="category-results" role="tabpanel" :aria-label="current?.name">
      <BookList v-if="current?.books.length" :books="current.books" heading-tag="h3" />
    </div>
  </section>
</template>

<style scoped>
.home-section { margin-top: var(--space-section); }
.category-tabs-wrap { margin-bottom: 12px; overflow-x: auto; scrollbar-width: none; padding-bottom: 2px; }
.category-tabs-wrap::-webkit-scrollbar { display: none; }
</style>
