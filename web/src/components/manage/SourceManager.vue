<script setup lang="ts">
import { shallowRef } from 'vue'
import type { Job } from '../../manage'
import type { BookSource, SourcesPage } from '../../sources'
import { sourceHealth } from '../../sources'
import { useRequest } from '../../composables/useRequest'
import { useMutation } from '../../composables/useMutation'
import RequestStatus from '../RequestStatus.vue'
import SourceEditor from './SourceEditor.vue'
import SourceCheckForm from './SourceCheckForm.vue'

const emit = defineEmits<{ created: [job: Job] }>()
const { data, pending, error, reload } = useRequest<SourcesPage>('/api/v1/manage/sources')
const action = useMutation()
const editing = shallowRef<BookSource | 'new' | null>(null)
const checking = shallowRef('')
const confirmingDelete = shallowRef('')
function saved() { editing.value = null; reload() }
async function toggle(source: BookSource) {
  const result = await action.run(`/api/v1/manage/sources/${encodeURIComponent(source.id)}`, 'PUT', { config: source.config, enabled: !source.enabled, expectedVersion: source.version })
  if (result) reload()
}
async function remove(source: BookSource) {
  const result = await action.run(`/api/v1/manage/sources/${encodeURIComponent(source.id)}`, 'DELETE', {})
  if (result) { confirmingDelete.value = ''; reload() }
}
function healthBadge(source: BookSource): string {
  const text = sourceHealth(source)
  if (text.includes('通过')) return 'badge-accent'
  if (text.includes('失败') || text.includes('异常') || text.includes('冷却')) return 'badge-warn'
  return 'badge-muted'
}
</script>
<template>
  <RequestStatus :pending="pending" :error="error" @retry="reload" />
  <section v-if="data && action.error.value?.status !== 401" class="source-manager">
    <div class="section-heading"><h2>我的书源</h2><button class="button" @click="editing = 'new'">添加书源</button></div>
    <p class="muted">为不同网站保存解析规则。启用的书源可用于网络采集；有搜索规则的书源也可参与多源搜书。</p>
    <SourceEditor v-if="editing" :key="editing === 'new' ? 'new' : editing.id" :source="editing === 'new' ? undefined : editing" :templates="data.templates" @saved="saved" @cancel="editing = null" />
    <ul class="sources-list">
      <li v-for="source in data.sources" :key="source.id">
        <div class="source-head">
          <h3>{{ source.config.name }}</h3>
          <div class="source-badges">
            <span class="badge" :class="source.enabled ? 'badge-accent' : 'badge-muted'">{{ source.enabled ? '已启用' : '已停用' }}</span>
            <span class="badge" :class="healthBadge(source)" role="status">{{ sourceHealth(source) }}</span>
          </div>
        </div>
        <p class="muted">{{ source.config.group || '未分组' }} · {{ source.config.search ? '支持搜书和链接采集' : '作品链接采集' }} · 规则 v{{ source.version }}<span v-if="source.checkedAt" class="tabular"> · {{ new Date(source.checkedAt).toLocaleString('zh-CN') }}</span></p>
        <p class="muted source-url">{{ source.config.baseUrl }}</p>
        <div class="manage-actions">
          <button v-if="source.config.kind !== 'qidian'" class="text-button" @click="editing = source">编辑规则</button>
          <button class="text-button" :disabled="action.pending.value" @click="toggle(source)">{{ source.enabled ? '停用' : '启用' }}</button>
          <button v-if="source.config.kind !== 'qidian'" class="text-button" @click="checking = checking === source.id ? '' : source.id">{{ checking === source.id ? '收起检查' : '检查书源' }}</button>
          <template v-if="source.config.kind !== 'qidian'">
            <button v-if="confirmingDelete !== source.id" class="text-button danger-link" :disabled="action.pending.value" @click="confirmingDelete = source.id">删除</button>
            <template v-else>
              <button class="text-button danger-link" :disabled="action.pending.value" @click="remove(source)">确认删除</button>
              <button class="text-button" :disabled="action.pending.value" @click="confirmingDelete = ''">取消</button>
            </template>
          </template>
        </div>
        <p v-if="source.config.kind === 'qidian'" class="muted">内置规则；可用少量章节的采集任务检查公开章节访问情况。</p>
        <SourceCheckForm v-if="checking === source.id" :source="source" @created="emit('created', $event)" />
      </li>
    </ul>
  </section>
  <p v-if="action.error.value" class="form-feedback" role="alert">{{ action.error.value.message }} <button class="text-button" @click="reload">刷新书源</button></p>
</template>
<style scoped>
.source-manager { max-width: 900px; }
.source-manager h2 { font: 600 18px/1.45 var(--display); }
.source-manager > p { font-size: 14px; line-height: 1.8; overflow-wrap: anywhere; }
.sources-list { list-style: none; padding: 0; margin: 18px 0 0; display: grid; gap: 14px; }
.sources-list > li {
  padding: 20px 22px; border: 1px solid var(--line); border-radius: var(--radius);
  background: var(--surface); box-shadow: var(--shadow-card);
}
.source-head { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 10px; margin-bottom: 6px; }
.sources-list h3 { margin: 0; font-size: 17px; color: var(--ink); }
.source-badges { display: flex; flex-wrap: wrap; gap: 6px; }
.sources-list p { font-size: 13px; margin: 4px 0; overflow-wrap: anywhere; }
.source-url { font-family: var(--mono); font-size: 12px; }
.danger-link { color: var(--danger); }
</style>
