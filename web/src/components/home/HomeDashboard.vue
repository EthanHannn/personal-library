<script setup lang="ts">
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
</script>

<template>
  <RequestStatus :pending="pending" :error="error" @retry="reload" />
  <template v-if="data">
    <FeaturedCarousel :books="data.featured" />
    <ContinueReading :entries="data.reading.slice(0, 3)" />
    <HomeRecommendations :books="data.recommended ?? []" />
    <section class="home-section" aria-labelledby="high-rated-title">
      <div class="section-heading">
        <h2 id="high-rated-title">高分精选</h2>
        <RouterLink to="/library?sortBy=score&amp;minScore=7.5&amp;minPopularity=10&amp;onlyContent=1"><span>更多</span><AppIcon name="chevron-right" /></RouterLink>
      </div>
      <BookList v-if="data.highRated.length" :books="data.highRated" heading-tag="h3" />
      <p v-else class="home-empty muted">还没有高分且有正文的作品，可到书库浏览<RouterLink to="/library">全部馆藏</RouterLink>。</p>
    </section>
    <CategoryShowcase :picks="data.categoryPicks ?? []" />
  </template>
</template>

<style scoped>
.home-section { margin-top: var(--space-section); }
.home-empty { border: 1px dashed var(--line); border-radius: var(--radius); padding: 22px 24px; background: var(--surface); font-size: 14px; }
</style>
