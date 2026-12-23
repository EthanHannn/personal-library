<script setup lang="ts">
import type { Identity } from '../api'
import { useRequest } from '../composables/useRequest'
import SiteNavigation from './SiteNavigation.vue'
import ThemeSwitcher from './ThemeSwitcher.vue'
import AppIcon from './ui/AppIcon.vue'

const { data } = useRequest<Identity>('/api/v1/me')
</script>

<template>
  <header class="site-header">
    <div class="header-inner">
      <RouterLink class="brand" to="/" aria-label="书房首页"><AppIcon name="book" /><span class="brand-name">个人书房</span></RouterLink>
      <SiteNavigation />
      <div class="header-actions">
        <ThemeSwitcher />
        <a v-if="data" class="portal-link" aria-label="返回门户" title="返回门户" :href="data.portalUrl"><AppIcon name="arrow-left" /><span>返回门户</span></a>
      </div>
    </div>
  </header>
</template>

<style scoped>
.site-header { position: fixed; inset: 0 auto 0 0; width: var(--rail-width, 212px); z-index: 15; background: var(--paper); border-right: 1px solid var(--line); }
.header-inner { display: flex; flex-direction: column; height: 100%; padding: 22px 14px 18px; gap: 28px; }
.brand,.portal-link { display: flex; align-items: center; gap: 12px; min-height: 42px; padding: 8px 12px; text-decoration: none; }
.brand { color: var(--accent); font-size: 18px; font-weight: 650; }
.brand .app-icon { width: 26px; height: 26px; }
.header-actions { display: grid; margin-top: auto; gap: 4px; }
.portal-link { border-radius: var(--radius-sm); color: var(--ink); font-size: 14px; }
.portal-link:hover { background: var(--subtle-hover); }
@media (min-width: 881px) and (max-height: 510px) {
  .header-inner { gap: 8px; padding-block: 6px; }
  .header-inner :deep(.app-navigation) { overflow-y: auto; }
}
@media (min-width: 881px) and (max-width: 1120px) {
  .brand-name,.portal-link span,:deep(.theme-trigger-label),:deep(.app-navigation a > span:last-child) { display: none; }
  .brand,.portal-link,:deep(.theme-trigger),:deep(.app-navigation a) { justify-content: center; padding-inline: 0; }
  .header-inner { padding-inline: 12px; }
}
@media (max-width: 880px) {
  .site-header { position: sticky; top: 0; width: 100%; border: none; background: var(--surface); }
  .header-inner { flex-direction: row; align-items: center; justify-content: space-between; padding: max(4px,env(safe-area-inset-top)) 16px 4px; gap: 4px; }
  .brand,.portal-link { padding-inline: 0; gap: 6px; }
  .brand .app-icon { width: 21px; height: 21px; }
  .header-actions { display: flex; align-items: center; }
  .portal-link { font-size: 13px; color: var(--muted); }
}
</style>
