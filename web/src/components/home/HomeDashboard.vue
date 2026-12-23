<script setup lang="ts">
import { computed } from 'vue'
import type { HomeData } from '../../api'
import { useRequest } from '../../composables/useRequest'
import RequestStatus from '../RequestStatus.vue'
import BookList from '../catalog/BookList.vue'
import FeaturedCarousel from './FeaturedCarousel.vue'
import ContinueReading from './ContinueReading.vue'
import HomeRecommendations from './HomeRecommendations.vue'
import CategoryShowcase from './CategoryShowcase.vue'
import AppIcon from '../ui/AppIcon.vue'

const { data, pending, error, reload } = useRequest<HomeData>('/api/v1/home', { refreshOnFocus: true })
// 依次分配首页作品，保留服务端的组内顺序。
const selections = computed(() => {
  const home = data.value
  const seen = new Set<number>()
  const resume = home?.reading[0]
  if (resume) seen.add(resume.book.id)
  function unique<T extends { id: number }>(items: T[] = []) {
    return items.filter(item => {
      if (seen.has(item.id)) return false
      seen.add(item.id)
      return true
    })
  }
  const featured = unique(home?.featured)
  const recommended = unique(home?.recommended)
  const highRated = unique(home?.highRated)
  return { featured, recommended, highRated }
})
const isEmpty = computed(() => {
  const home = data.value
  return home && ![home.reading, home.featured, home.recommended, home.highRated, home.categoryPicks].some(items => items?.length)
})
</script>

<template>
  <RequestStatus :pending="pending" :error="error" @retry="reload" />
  <template v-if="data">
    <ContinueReading v-if="data.reading[0]" :entry="data.reading[0]" />
    <FeaturedCarousel v-if="selections.featured.length" :books="selections.featured" />
    <HomeRecommendations v-if="selections.recommended.length" :books="selections.recommended" />
    <section v-if="selections.highRated.length" class="home-section" aria-labelledby="high-rated-title">
      <div class="section-heading">
        <h2 id="high-rated-title">高分精选</h2>
        <RouterLink to="/library?sortBy=score&amp;minScore=7.5&amp;minPopularity=10&amp;onlyContent=1"><span>更多</span><AppIcon name="chevron-right" /></RouterLink>
      </div>
      <BookList :books="selections.highRated" heading-tag="h3" />
    </section>
    <CategoryShowcase v-if="data.categoryPicks?.length" :picks="data.categoryPicks" />
    <section v-if="isEmpty" class="home-empty">
      <h1>还没有阅读记录</h1>
      <RouterLink class="button" to="/library">浏览书库</RouterLink>
    </section>
  </template>
</template>

<style scoped>
.home-section { margin-top: var(--space-section); }
.home-empty h1 { margin-bottom: 16px; }
</style>
