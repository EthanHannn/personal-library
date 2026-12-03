<script setup lang="ts">
import SiteHeader from './components/SiteHeader.vue'
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { initEmbedMode } from './composables/useEmbedMode'
const route = useRoute()
const reading = computed(() => route.path.startsWith('/read/'))
const embedded = initEmbedMode()
</script>

<template>
  <a class="skip-link" href="#main">跳到正文</a>
  <SiteHeader v-if="!reading && !embedded" />
  <main id="main" :class="{ page: !reading }" tabindex="-1">
    <RouterView />
  </main>
</template>
