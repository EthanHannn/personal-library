<script setup lang="ts">
import { ref, shallowRef } from 'vue'
import type { Job, Metadata } from '../../manage'
import { useMutation } from '../../composables/useMutation'
import RequestStatus from '../RequestStatus.vue'

const props = defineProps<{ bookId?: number; initialTitle?: string; initialAuthor?: string; initialPath?: string; metadata?: Metadata }>()
const emit = defineEmits<{ created: [job: Job] }>()
const form = ref({ title: props.initialTitle ?? '', author: props.initialAuthor ?? '', tag1: '', tag2: '', intro: '', ...props.metadata, path: props.initialPath ?? '', encoding: 'utf-8' })
const mode = shallowRef(props.initialPath ? 'path' : 'upload')
const txt = shallowRef<File | null>(null)
const cover = shallowRef<File | null>(null)
const validation = shallowRef('')
const { pending, error, run } = useMutation()
function choose(event: Event, kind: 'txt' | 'cover') {
  const file = (event.target as HTMLInputElement).files?.[0] ?? null
  if (kind === 'txt') {
    txt.value = file
    if (file && !form.value.title) form.value.title = file.name.replace(/\.txt$/i, '')
  } else cover.value = file
  validation.value = ''
}
async function submit() {
  validation.value = ''
  let job: Job | null
  if (mode.value === 'upload') {
    if (!txt.value || !/\.txt$/i.test(txt.value.name) || txt.value.size < 1 || txt.value.size > 512 * 1024 * 1024) { validation.value = '请选择 1 字节至 512 MiB 的 TXT 文件。'; return }
    if (cover.value && (cover.value.size < 1 || cover.value.size > 6 * 1024 * 1024)) { validation.value = '封面图片不能超过 6 MiB。'; return }
    const { path: _path, ...metadata } = form.value
    const body = new FormData()
    body.append('metadata', JSON.stringify({ ...metadata, bookId: props.bookId ?? 0 }))
    body.append('txt', txt.value)
    if (cover.value) body.append('cover', cover.value)
    job = await run<Job>('/api/v1/manage/uploads', 'POST', body)
  } else job = await run<Job>('/api/v1/manage/jobs', 'POST', { kind: 'import', input: { ...form.value, bookId: props.bookId ?? 0 } })
  if (job) emit('created', job)
}
</script>

<template>
  <form v-if="error?.status !== 401" class="manage-form" @submit.prevent="submit">
    <h2>{{ bookId ? `补充正文 · ${initialTitle}` : '导入本地 TXT' }}</h2>
    <p class="muted">选择 TXT 和可选封面，先预览书籍与目录，确认后才正式入库。已有正文暂不支持覆盖或追加。</p>
    <label>正文来源<select v-model="mode" :disabled="pending"><option value="upload">从本机上传</option><option value="path">服务器已有文件</option></select></label>
    <template v-if="mode === 'upload'">
      <label>TXT 文件（最多 512 MiB）<input type="file" accept=".txt,text/plain" required :disabled="pending" @change="choose($event, 'txt')"></label>
      <label>封面图片（可选，最多 6 MiB）<input type="file" accept=".jpg,.jpeg,.png,.webp,.gif" :disabled="pending" @change="choose($event, 'cover')"></label>
      <p class="muted">封面会在确认入库时绑定；未选择时保留书目原有封面，也可稍后自动补全。</p>
    </template>
    <label v-else>TXT 相对路径<input v-model="form.path" required maxlength="1000" placeholder="例如：新书/作品.txt" :disabled="pending"></label>
    <label>文件编码<select v-model="form.encoding"><option value="utf-8">UTF-8</option><option value="gb18030">GB18030 / GBK</option></select></label>
    <div class="form-pair"><label>书名<input v-model="form.title" required maxlength="200"></label><label>作者<input v-model="form.author" maxlength="200"></label></div>
    <div class="form-pair"><label>主分类<input v-model="form.tag1" maxlength="100"></label><label>副分类<input v-model="form.tag2" maxlength="100"></label></div>
    <label>简介<textarea v-model="form.intro" rows="4" maxlength="4000" /></label>
    <p v-if="validation" role="alert">{{ validation }}</p>
    <button class="button" :disabled="pending">{{ pending ? (mode === 'upload' ? '正在上传，请稍候…' : '正在创建…') : '生成导入预览' }}</button>
  </form>
  <RequestStatus :pending="false" :error="error" @retry="submit" />
</template>
