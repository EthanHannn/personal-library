<script setup lang="ts">
import type { ProfileData, Identity } from '../../api'
import { useRequest } from '../../composables/useRequest'
import { useReaderPreferences } from '../../composables/useReaderPreferences'
import RequestStatus from '../RequestStatus.vue'
import ContinueReading from '../home/ContinueReading.vue'
import ReaderSettings from '../reader/ReaderSettings.vue'
import PersonalVotes from './PersonalVotes.vue'

const { data, pending, error, reload } = useRequest<ProfileData>('/api/v1/profile')
const { data: identity } = useRequest<Identity>('/api/v1/me')
const { preferences, warning, update, style } = useReaderPreferences()
function logout() { window.dispatchEvent(new Event('library:auth-lost')) }
</script>

<template>
  <header class="page-heading"><div><h1>我的</h1><p v-if="data" class="muted">{{ data.nickname }}</p></div><a v-if="identity" class="text-button" :href="identity.logoutUrl" @click="logout">退出登录</a></header>
  <RequestStatus :pending="pending" :error="error" @retry="reload" />
  <template v-if="data">
    <nav class="profile-stats" aria-label="我的阅读数据"><RouterLink to="/bookshelf"><strong>{{ data.counts.shelf.toLocaleString() }}</strong> 本收藏</RouterLink><RouterLink to="/bookshelf?view=reading"><strong>{{ data.counts.reading.toLocaleString() }}</strong> 本读过</RouterLink><a href="#my-votes"><strong>{{ data.counts.votes.toLocaleString() }}</strong> 本已评价</a></nav>
    <ContinueReading :entries="data.reading" />
    <PersonalVotes />
    <details class="profile-preferences"><summary>阅读设置<span class="muted">字号与底色</span></summary><p class="muted">保存在当前浏览器。</p><div :style="style"><ReaderSettings :preferences="preferences" :warning="warning" @update="update" /></div></details>
    <div class="account-settings"><RouterLink to="/manage">书库管理<span aria-hidden="true">›</span></RouterLink><a :href="data.accountUrl">门户账户设置<span aria-hidden="true">›</span></a></div>
  </template>
</template>

<style scoped>
.profile-stats { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); border: 1px solid var(--line); border-radius: var(--radius); background: var(--paper); overflow: hidden; }
.profile-stats a { min-width: 0; padding: 16px 12px; text-align: center; text-decoration: none; font-size: 12px; color: var(--muted); }.profile-stats a + a { border-left: 1px solid var(--line); }
.profile-stats strong { font: 650 24px var(--sans); color: var(--green); display: block; margin-bottom: 6px; }
.profile-preferences { margin-top: var(--space-section); padding: 0 20px 8px; border: 1px solid var(--line); background: var(--paper); border-radius: var(--radius); }
.profile-preferences summary { padding: 16px 0 8px; min-height: 56px; cursor: pointer; font-size: 16px; font-weight: 600; }.profile-preferences summary span { float: right; font-size: 12px; font-weight: 400; }
.profile-preferences > p { font-size: 13px; margin: 8px 0 20px; }.profile-preferences > div { max-width: 640px; padding-bottom: 16px; }
.account-settings { margin-top: 16px; border: 1px solid var(--line); border-radius: var(--radius); background: var(--paper); padding-inline: 20px; }
.account-settings a { display: flex; align-items: center; justify-content: space-between; gap: 16px; min-height: 56px; text-decoration: none; font-size: 14px; }.account-settings a + a { border-top: 1px solid var(--line); }.account-settings span { font-size: 22px; color: var(--muted); }
</style>
