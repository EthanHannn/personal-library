<script setup lang="ts">
import AppSubmit from '../ui/AppSubmit.vue'
import AppSelect from '../ui/AppSelect.vue'
import { computed, shallowRef } from 'vue'
import type { Job } from '../../manage'
import type { SourcesPage } from '../../sources'
import { useMutation } from '../../composables/useMutation'
import { useRequest } from '../../composables/useRequest'
import RequestStatus from '../RequestStatus.vue'
import SourceSearchForm from './SourceSearchForm.vue'
const props = withDefaults(defineProps<{ initialMode?: 'url' | 'search'; initialQuery?: string; initialAuthor?: string; bookId?: number }>(), { initialMode: 'url', initialQuery: '', initialAuthor: '', bookId: 0 })
const emit = defineEmits<{ created: [job: Job] }>()
const { data, pending: loading, error: loadError, reload } = useRequest<SourcesPage>('/api/v1/manage/sources')
const mode = shallowRef<'url' | 'search'>(props.initialMode)
const sourceId = shallowRef('qidian'), url = shallowRef('')
const limit = shallowRef(200)
const enabled = computed(() => data.value?.sources.filter(s => s.enabled) ?? [])
const selected = computed(() => enabled.value.find(s => s.id === sourceId.value))
const { pending, error, run } = useMutation()
async function submit() {
  if (!selected.value) return
  const input: Record<string, unknown> = { url: url.value, maxChapters: limit.value, sourceId: sourceId.value, sourceVersion: selected.value.version }
  if (props.bookId > 0) input.bookId = props.bookId
  const job = await run<Job>('/api/v1/manage/jobs', 'POST', { kind: 'collect', input })
  if (job) emit('created', job)
}
</script>

<template>
  <RequestStatus :pending="loading" :error="loadError" @retry="reload" />
  <section v-if="data && error?.status !== 401">
    <div class="section-tabs collect-modes" role="group" aria-label="找书方式"><button :aria-pressed="mode === 'search'" @click="mode = 'search'">多源搜书</button><button :aria-pressed="mode === 'url'" @click="mode = 'url'">作品链接</button></div>
    <SourceSearchForm v-if="mode === 'search'" :sources="data.sources" :initial-query="initialQuery" :initial-author="initialAuthor" @created="emit('created', $event)" />
    <form v-else class="manage-form" @submit.prevent="submit">
      <h2>网络采集</h2><p class="muted">选择书源并填写作品链接，采集书目、目录和正文。完成后检查预览，再确认加入本地书库。</p>
      <label>正文书源<AppSelect v-model="sourceId" required><option value="" disabled>请选择书源</option><option v-for="source in enabled" :key="source.id" :value="source.id">{{ source.config.name }} · {{ source.config.group }}</option></AppSelect></label>
      <p v-if="!enabled.length" class="muted">请先在“我的书源”添加或启用书源。</p>
      <label>作品链接<input v-model="url" type="url" required maxlength="2000" :placeholder="selected?.config.baseUrl || 'https://…'"></label>
      <label>本次最多采集章数<input v-model.number="limit" type="number" required min="1" max="5000"></label>
      <div class="limit-presets" role="group" aria-label="快速选择采集章数">
        <button v-for="n in [200, 500, 1000, 5000]" :key="n" type="button" class="text-button" :aria-pressed="limit === n" @click="limit = n">{{ n === 5000 ? '全本上限 (5000)' : `${n} 章` }}</button>
      </div>
      <p v-if="sourceId === 'qidian'" class="muted">起点适配器只读取公开免费章节，付费章节不采集。其他网站请添加对应书源后选择。</p>
      <p class="muted">任务逐章保存进度。部分正文入库后，暂不支持自动追更或替换已有正文。</p>
      <AppSubmit :pending="pending" :disabled="!selected">开始采集并预览</AppSubmit>
    </form>
  </section>
  <RequestStatus :pending="false" :error="error" @retry="submit" />
</template>
<style scoped>
.limit-presets { display: flex; flex-wrap: wrap; gap: 6px; margin: -6px 0 12px; }
.limit-presets .text-button { min-height: 36px; padding: 4px 10px; border: 1px solid var(--line); border-radius: 999px; font-size: 12px; }
.limit-presets .text-button[aria-pressed="true"] { border-color: var(--accent); color: var(--accent); background: var(--accent-soft); }
</style>
