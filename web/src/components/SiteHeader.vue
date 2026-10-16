<script setup lang="ts">
import type { Identity } from '../api'
import { useRequest } from '../composables/useRequest'

const { data } = useRequest<Identity>('/api/v1/me')
function logout() { window.dispatchEvent(new Event('library:auth-lost')) }
</script>

<template>
  <header class="site-header">
    <div class="header-inner">
      <RouterLink class="wordmark" to="/" aria-label="个人书房首页">个人书房</RouterLink>
      <nav class="nav" aria-label="主导航">
        <RouterLink to="/library">书库</RouterLink>
        <RouterLink to="/bookshelf">书架</RouterLink>
        <RouterLink to="/search">在线找书</RouterLink>
        <RouterLink to="/profile">我的</RouterLink>
      </nav>
      <div v-if="data" class="header-tools">
        <a class="portal-link" :href="data.portalUrl">← 返回门户</a>
        <a class="logout-link" :href="data.logoutUrl" @click="logout">退出</a>
      </div>
    </div>
  </header>
</template>

<style scoped>
.site-header { border-bottom: 1px solid var(--line); background: var(--paper); }
.header-inner { max-width: 1180px; margin: auto; padding: 12px 28px; display: flex; justify-content: space-between; align-items: center; gap: 28px; }
.wordmark { font-family: var(--serif); font-size: 26px; font-weight: 700; text-decoration: none; white-space: nowrap; }
.nav { display: flex; align-items: center; gap: 24px; font-size: 14px; }
.nav a { display: flex; align-items: center; justify-content: center; min-height: 44px; text-decoration: none; border-bottom: 2px solid transparent; }
.nav .router-link-active { border-color: var(--green); font-weight: 700; }
.header-tools { display: flex; align-items: center; gap: 20px; font-size: 13px; }
.header-tools a { display: inline-flex; align-items: center; min-height: 44px; white-space: nowrap; text-decoration: none; }
.portal-link { font-weight: 600; }.logout-link { color: var(--muted); }
@media (max-width: 760px) {
  .header-inner { padding: 6px 18px 0; display: grid; grid-template-columns: 1fr auto; gap: 0 12px; }
  .wordmark { font-size: 22px; }
  .header-tools { grid-column: 2; grid-row: 1; gap: 14px; }
  .nav { grid-column: 1 / -1; grid-row: 2; display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 12px; }
}
</style>
