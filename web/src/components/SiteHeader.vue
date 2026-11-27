<script setup lang="ts">
import type { Identity } from '../api'
import { useRequest } from '../composables/useRequest'
import SiteNavigation from './SiteNavigation.vue'
import ThemeSwitcher from './ThemeSwitcher.vue'
import AppIcon from './ui/AppIcon.vue'
import logo from '../assets/reading-room-logo.png'

const { data } = useRequest<Identity>('/api/v1/me')
</script>

<template>
  <header class="site-header">
    <div class="header-inner">
      <RouterLink class="brand" to="/" aria-label="书房首页"><img :src="logo" width="38" height="38" alt="" /><span class="brand-name">个人书房</span></RouterLink>
      <SiteNavigation />
      <div class="header-actions">
        <ThemeSwitcher />
        <a v-if="data" class="portal-link" :href="data.portalUrl"><AppIcon name="arrow-left" /><span>返回门户</span></a>
      </div>
    </div>
  </header>
</template>

<style scoped>
.site-header {
  position: sticky; top: 0; z-index: 15;
  border-bottom: 1px solid var(--line);
  background: var(--header-bg);
  backdrop-filter: blur(12px);
}
.header-inner { max-width: 1120px; margin: auto; padding: 10px 28px; display: flex; justify-content: space-between; align-items: center; gap: 16px; }
.brand { display: inline-flex; align-items: center; gap: 10px; min-height: 44px; flex: 0 0 auto; text-decoration: none; color: var(--ink); font-size: 15px; font-weight: 650; letter-spacing: -.1px; }
.brand img {
  display: block; width: 38px; height: 38px; object-fit: contain; padding: 5px;
  border-radius: 10px; background: linear-gradient(145deg, var(--accent), var(--accent-hover));
  box-shadow: 0 2px 6px rgba(21, 25, 34, .12);
}
.header-actions { display: inline-flex; align-items: center; gap: 4px; flex: 0 0 auto; }
.portal-link {
  display: inline-flex; align-items: center; gap: 6px; min-height: 44px; padding: 8px 12px; border-radius: 10px;
  color: var(--muted); white-space: nowrap; text-decoration: none; font-size: 13px; font-weight: 500;
  transition: color .15s, background-color .15s;
}
.portal-link:hover { color: var(--accent); background: var(--accent-soft); }
.portal-link .app-icon { width: 16px; height: 16px; }
@media (max-width: 760px) {
  .site-header { backdrop-filter: none; -webkit-backdrop-filter: none; background: var(--surface); }
  .header-inner { padding: 4px 16px; padding-top: max(4px, env(safe-area-inset-top)); }
  .brand-name { display: none; }
  .brand img { width: 38px; height: 38px; }
}
</style>
