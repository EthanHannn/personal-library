<script setup lang="ts">
import { computed } from 'vue'
import type { Position, Progress } from '../../api'
const props = defineProps<{ bookId: number; expired: boolean; taken: boolean; storageUnavailable: boolean; conflict: { local: Position; remote: Progress | null; localUpdatedAt?: number | null } | null; recovery: boolean; error: string }>()
const emit = defineEmits<{ choose: [which: 'local' | 'remote']; restart: []; retry: [] }>()
function label(position: Position | null) { return position ? `第 ${position.chapterIdx} 章 · ${Math.round(position.percent * 100)}%` : '尚无阅读记录' }
function knownTime(stamp?: number | null): stamp is number {
  return stamp != null && Number.isFinite(stamp) && stamp >= 1_000_000_000_000
}
function formatTime(stamp?: number | null): string {
  if (!knownTime(stamp)) return '时间未知'
  const diff = Math.max(0, Date.now() - stamp)
  const minutes = Math.floor(diff / 60000)
  if (minutes < 1) return '刚刚'
  if (minutes < 60) return `${minutes} 分钟前`
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return `${hours} 小时前`
  return new Date(stamp).toLocaleString('zh-CN', { month: 'numeric', day: 'numeric', hour: '2-digit', minute: '2-digit' })
}
function formatChoice(position: Position | null, stamp?: number | null): string {
  return position ? `${label(position)} · ${formatTime(stamp)}` : label(position)
}
const preferred = computed(() => {
  const localTime = props.conflict?.localUpdatedAt
  const remoteTime = props.conflict?.remote?.updatedAt
  if (knownTime(remoteTime) && (!knownTime(localTime) || remoteTime >= localTime)) return 'remote'
  return knownTime(localTime) ? 'local' : null
})
</script>

<template>
  <aside v-if="expired || taken || conflict || recovery || error" class="reader-notice" role="alert">
    <template v-if="expired"><p>{{ storageUnavailable ? '登录已失效，浏览器未能暂存这次阅读位置。' : '登录已失效，阅读位置已留在本机。' }}</p><a class="reader-button" :href="`/read/${bookId}`">重新登录并恢复</a></template>
    <template v-else-if="taken"><p>另一标签页正在阅读此书，本页已暂停保存。</p><a class="reader-button" :href="`/read/${bookId}`">在本页继续</a></template>
    <template v-else-if="conflict"><p>发现另一处阅读位置，请选择从哪里继续。</p><div class="reader-row conflict-actions"><button class="reader-button" :class="{ primary: preferred === 'local' }" @click="emit('choose', 'local')">本机：{{ formatChoice(conflict.local, conflict.localUpdatedAt) }}</button><button class="reader-button" :class="{ primary: preferred === 'remote' }" @click="emit('choose', 'remote')">服务端：{{ formatChoice(conflict.remote, conflict.remote?.updatedAt) }}</button></div></template>
    <template v-else-if="recovery"><p>{{ error || '正文或章节已变化，暂时无法恢复原位置。' }} 原位置仍保留。</p><div class="reader-row conflict-actions"><button class="reader-button" @click="emit('retry')">重试恢复</button><button class="reader-button" @click="emit('restart')">从本章开头阅读</button></div></template>
    <template v-else><p>{{ error }}</p><button class="reader-button" @click="emit('retry')">重新加载</button></template>
  </aside>
  <aside v-else-if="storageUnavailable" class="reader-notice" role="status">
    浏览器存储不可用，阅读进度暂时无法保存到本机。
  </aside>
</template>

<style scoped>
.reader-notice { padding: 12px 20px; background: var(--reader-soft); border-bottom: 1px solid var(--reader-border); font-size: 14px; max-height: 40dvh; overflow: auto; }.reader-notice p { margin: 0 0 12px; line-height: 1.7; }.conflict-actions { flex-wrap: wrap; }
</style>
