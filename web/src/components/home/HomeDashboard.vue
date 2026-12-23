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
const isEmpty = computed(() => {
  const home = data.value
  return home && ![home.reading, home.featured, home.recommended, home.highRated, home.categoryPicks].some(items => items?.length)
})
</script>

<template>
  <RequestStatus :pending="pending" :error="error" @retry="reload" />
  <template v-if="data">
    <ContinueReading v-if="data.reading.length" :entries="data.reading.slice(0, 3)" />
    <FeaturedCarousel v-if="data.featured.length" :books="data.featured" />
    <HomeRecommendations v-if="data.recommended?.length" :books="data.recommended" />
    <section v-if="data.highRated.length" class="home-section" aria-labelledby="high-rated-title">
      <div class="section-heading">
        <h2 id="high-rated-title">高分精选</h2>
        <RouterLink to="/library?sortBy=score&amp;minScore=7.5&amp;minPopularity=10&amp;onlyContent=1"><span>更多</span><AppIcon name="chevron-right" /></RouterLink>
      </div>
      <BookList :books="data.highRated" heading-tag="h3" />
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
