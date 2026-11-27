<script setup lang="ts">
import { useRoute } from 'vue-router'
import AppIcon from './ui/AppIcon.vue'

const route = useRoute()
const items = [
  { to: '/', label: '首页', icon: 'home' },
  { to: '/library', label: '书库', icon: 'library' },
  { to: '/bookshelf', label: '书架', icon: 'shelf' },
  { to: '/search', label: '找书', accessible: '在线找书', icon: 'search' },
  { to: '/profile', label: '我的', icon: 'user' },
] as const
function active(path: string) {
  if (path === '/library') return /^\/(library|category|author|book)(\/|$)/.test(route.path)
  if (path === '/profile') return /^\/(profile|manage)(\/|$)/.test(route.path)
  return route.path === path
}
</script>

<template>
  <nav class="app-navigation" aria-label="主导航">
    <RouterLink v-for="item in items" :key="item.to" v-slot="{ href, navigate }" :to="item.to" custom>
      <a :href="href" :aria-label="'accessible' in item ? item.accessible : item.label" :aria-current="active(item.to) ? 'page' : undefined" @click="navigate"><span class="nav-symbol"><AppIcon :name="item.icon" /></span><span>{{ item.label }}</span></a>
    </RouterLink>
  </nav>
</template>

<style scoped>
.app-navigation { display: flex; gap: 6px; align-items: center; }
.app-navigation a {
  display: flex; align-items: center; gap: 7px; min-height: 44px; padding: 8px 14px;
  color: var(--muted); font-size: 14px; text-decoration: none; border-radius: var(--radius-sm);
  transition: color .15s, background-color .15s;
}
.app-navigation a:hover { color: var(--accent); background: var(--accent-soft); }
.app-navigation a[aria-current=page] { color: var(--accent); background: var(--accent-soft); font-weight: 600; }
.nav-symbol { display: flex; align-items: center; justify-content: center; }
@media (max-width: 760px) {
  .app-navigation {
    position: fixed; z-index: 20; inset: auto 0 0; display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); gap: 0;
    padding: 6px max(8px, env(safe-area-inset-right)) max(6px, env(safe-area-inset-bottom)) max(8px, env(safe-area-inset-left));
    border-top: 1px solid var(--line); background: rgba(255, 255, 255, .94); backdrop-filter: blur(12px);
  }
  .app-navigation a { min-width: 0; min-height: 54px; flex-direction: column; justify-content: center; gap: 2px; padding: 0; font-size: 11px; border-radius: 0; }
  .app-navigation a:hover, .app-navigation a[aria-current=page] { background: transparent; }
  .nav-symbol { width: 46px; height: 28px; border-radius: 16px; transition: background-color .15s; }
  .app-navigation a[aria-current=page] .nav-symbol { background: var(--accent-soft); color: var(--accent); }
  .nav-symbol .app-icon { width: 21px; height: 21px; }
}
</style>
