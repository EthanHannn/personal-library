<script setup lang="ts">
import type { Identity } from '../api'
import { useRequest } from '../composables/useRequest'
import SiteNavigation from './SiteNavigation.vue'
import AppIcon from './ui/AppIcon.vue'
import logo from '../assets/reading-room-logo.png'

const { data } = useRequest<Identity>('/api/v1/me')
</script>

<template>
  <header class="site-header">
    <div class="header-inner">
      <RouterLink class="brand" to="/" aria-label="书房首页"><img :src="logo" width="44" height="44" alt="" /></RouterLink>
      <SiteNavigation />
      <a v-if="data" class="portal-link" :href="data.portalUrl"><AppIcon name="arrow-left" /><span>返回门户</span></a>
    </div>
  </header>
</template>

<style scoped>
.site-header { border-bottom: 1px solid var(--line); background: var(--paper); }
.header-inner { max-width: 1180px; margin: auto; padding: 10px 28px; display: flex; justify-content: space-between; align-items: center; gap: 20px; }
.brand { display: flex; align-items: center; justify-content: center; width: 48px; height: 48px; flex: 0 0 auto; }
.brand img { display: block; width: 44px; height: 44px; object-fit: contain; }
.portal-link { display: inline-flex; align-items: center; gap: 7px; min-height: 44px; white-space: nowrap; text-decoration: none; font-size: 13px; }
.portal-link .app-icon { width: 16px; height: 16px; }
@media (max-width: 760px) { .header-inner { padding: 4px 16px; padding-top: max(4px, env(safe-area-inset-top)); }.brand { height: 44px; }.brand img { width: 40px; height: 40px; } }
</style>
