<script setup lang="ts">
import { computed } from 'vue'
import type { ProfileData, Identity } from '../../api'
import { useRequest } from '../../composables/useRequest'
import { useReaderPreferences } from '../../composables/useReaderPreferences'
import RequestStatus from '../RequestStatus.vue'
import ReaderSettings from '../reader/ReaderSettings.vue'
import PersonalVotes from './PersonalVotes.vue'
import AppIcon from '../ui/AppIcon.vue'

const { data, pending, error, reload } = useRequest<ProfileData>('/api/v1/profile', { refreshOnFocus: true })
const { data: identity } = useRequest<Identity>('/api/v1/me')
const { preferences, warning, update, style } = useReaderPreferences()
const latestTitle = computed(() => data.value?.reading?.[0]?.book.title ?? '')
function logout() { window.dispatchEvent(new Event('library:auth-lost')) }
</script>

<template>
  <header class="page-heading profile-heading">
    <div>
      <h1>我的</h1>
      <p v-if="data" class="muted">{{ data.nickname }}</p>
    </div>
    <a v-if="identity" class="button secondary danger-button" :href="identity.logoutUrl" @click="logout">退出登录</a>
  </header>
  <RequestStatus :pending="pending" :error="error" @retry="reload" />
  <template v-if="data">
    <nav class="profile-stats" aria-label="我的阅读数据">
      <RouterLink to="/bookshelf"><strong class="tabular">{{ data.counts.shelf.toLocaleString() }}</strong><span>收藏</span></RouterLink>
      <RouterLink to="/bookshelf?view=reading"><strong class="tabular">{{ data.counts.reading.toLocaleString() }}</strong><span>读过</span></RouterLink>
      <a href="#my-votes"><strong class="tabular">{{ data.counts.votes.toLocaleString() }}</strong><span>评价</span></a>
    </nav>

    <section class="profile-menu" aria-label="书房工具">
      <RouterLink class="menu-row" :to="{ path: '/bookshelf', query: { view: 'reading' } }">
        <span class="menu-copy">
          <strong>阅读记录</strong>
          <small v-if="latestTitle" class="muted">最近读到《{{ latestTitle }}》</small>
          <small v-else class="muted">查看全部阅读历史</small>
        </span>
        <AppIcon name="chevron-right" />
      </RouterLink>
      <RouterLink class="menu-row" to="/manage?tab=sources">
        <span class="menu-copy">
          <strong>我的书源</strong>
          <small class="muted">管理与检测在线搜书来源</small>
        </span>
        <AppIcon name="chevron-right" />
      </RouterLink>
      <RouterLink class="menu-row" to="/manage">
        <span class="menu-copy">
          <strong>书库管理</strong>
          <small class="muted">导入文本、编辑书目与采集任务</small>
        </span>
        <AppIcon name="chevron-right" />
      </RouterLink>
      <details class="profile-preferences">
        <summary class="menu-row">
          <span class="menu-copy">
            <strong>网页阅读设置</strong>
            <small class="muted">字号与纸张底色</small>
          </span>
          <AppIcon name="chevron-right" class="prefs-chevron" />
        </summary>
        <div class="prefs-body" :style="style"><ReaderSettings :preferences="preferences" :warning="warning" @update="update" /></div>
      </details>
      <a class="menu-row portal-account-link" :href="data.accountUrl">
        <span class="menu-copy">
          <strong>门户账户设置</strong>
          <small class="muted">密码与登录会话</small>
        </span>
        <AppIcon name="chevron-right" />
      </a>
    </section>

    <PersonalVotes />
  </template>
</template>

<style scoped>
.profile-stats {
  display: grid; grid-template-columns: repeat(3, minmax(0, 1fr));
  border: 1px solid var(--line); border-radius: var(--radius); background: var(--surface);
  box-shadow: var(--shadow-card); overflow: hidden;
}
.profile-stats a {
  min-width: 0; padding: 14px 10px; text-align: center; text-decoration: none;
  font-size: 12px; color: var(--muted); transition: background-color .15s;
}
.profile-stats a:hover { background: var(--subtle); }
.profile-stats a + a { border-left: 1px solid var(--line); }
.profile-stats strong { font: 700 22px/1.2 var(--display); color: var(--accent); display: block; margin-bottom: 3px; }
.profile-menu {
  margin-top: 14px; border: 1px solid var(--line); border-radius: var(--radius);
  background: var(--surface); box-shadow: var(--shadow-card); overflow: hidden;
}
.menu-row {
  display: flex; align-items: center; justify-content: space-between; gap: 12px;
  min-height: 54px; padding: 11px 16px; text-decoration: none; color: var(--ink);
  transition: background-color .15s;
}
.menu-row:hover { background: var(--subtle); }
.profile-menu > :not(:first-child) { border-top: 1px solid var(--line); }
.menu-copy { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
.menu-copy strong { font-size: 14.5px; font-weight: 600; color: var(--ink); line-height: 1.35; }
.menu-copy small { font-size: 12px; line-height: 1.4; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.menu-row .app-icon { width: 16px; height: 16px; color: var(--muted); flex-shrink: 0; transition: transform .18s; }
.profile-preferences summary { list-style: none; cursor: pointer; }
.profile-preferences summary::-webkit-details-marker { display: none; }
.profile-preferences[open] .prefs-chevron { transform: rotate(90deg); }
.prefs-body { padding: 4px 16px 16px; border-top: 1px solid var(--line); }
</style>
