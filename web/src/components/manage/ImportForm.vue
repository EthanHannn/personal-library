<script setup lang="ts">
import AppSubmit from '../ui/AppSubmit.vue'
import AppFileDrop from '../ui/AppFileDrop.vue'
import AppSelect from '../ui/AppSelect.vue'
import { onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import type { Job, Metadata } from '../../manage'
import { useMutation } from '../../composables/useMutation'
import RequestStatus from '../RequestStatus.vue'
import AppIcon from '../ui/AppIcon.vue'

const props = defineProps<{ bookId?: number; initialTitle?: string; initialAuthor?: string; initialPath?: string; metadata?: Metadata }>()
const emit = defineEmits<{ created: [job: Job] }>()
const form = ref({
  title: props.metadata?.title ?? props.initialTitle ?? '',
  author: props.metadata?.author ?? props.initialAuthor ?? '',
  tag1: props.metadata?.tag1 ?? '',
  tag2: props.metadata?.tag2 ?? '',
  intro: props.metadata?.intro ?? '',
  path: props.initialPath ?? '',
  encoding: 'utf-8',
})
const mode = shallowRef(props.initialPath ? 'path' : 'upload')
const txt = shallowRef<File | null>(null)
const cover = shallowRef<File | null>(null)
const coverPreview = shallowRef('')
const detectedEncoding = shallowRef('')
const uploadSeconds = shallowRef(0)
const validation = shallowRef('')
const { pending, error, run } = useMutation()
let detectGen = 0
let uploadTimer = 0
const ENCODING_CHUNK_BYTES = 64 * 1024
const ENCODING_SCAN_BYTES = 1024 * 1024

watch(pending, active => {
  clearInterval(uploadTimer)
  uploadSeconds.value = 0
  if (active && mode.value === 'upload') {
    uploadTimer = window.setInterval(() => { uploadSeconds.value++ }, 1000)
  }
})

// 现有图片策略只允许同源和内嵌图片。读取限于校验过的封面，上传仍使用原文件。
watch(cover, (file, _, onCleanup) => {
  coverPreview.value = ''
  if (!file) return
  const reader = new FileReader()
  const format = file.name.split('.').pop()!.toLowerCase().replace(/^jpg$/, 'jpeg')
  reader.onload = () => {
    if (cover.value === file && typeof reader.result === 'string') coverPreview.value = reader.result
  }
  onCleanup(() => {
    reader.onload = null
    if (reader.readyState === FileReader.LOADING) reader.abort()
  })
  reader.readAsDataURL(file.slice(0, file.size, 'image/' + format))
})
onBeforeUnmount(() => { detectGen++; clearInterval(uploadTimer) })

async function detectTxtEncoding(file: File, gen: number) {
  if (typeof file.slice !== 'function') return
  try {
    const scanEnd = Math.min(ENCODING_SCAN_BYTES, file.size)
    for (let offset = 0; offset < scanEnd; offset += ENCODING_CHUNK_BYTES) {
      const windowSize = Math.min(ENCODING_CHUNK_BYTES, scanEnd - offset)
      // 多读三个字节，供窗口末尾的多字节字符完成解码。
      const end = Math.min(offset + windowSize + 3, file.size)
      const slice = file.slice(offset, end)
      if (typeof slice.arrayBuffer !== 'function') return
      const bytes = new Uint8Array(await slice.arrayBuffer())
      if (gen !== detectGen) return
      if (!bytes.subarray(0, windowSize).some(byte => byte >= 0x80)) continue
      if (offset === 0 && bytes[0] === 0xef && bytes[1] === 0xbb && bytes[2] === 0xbf) {
        form.value.encoding = 'utf-8'
        detectedEncoding.value = '已自动识别为 UTF-8（含 BOM）'
        return
      }
      try {
        new TextDecoder('utf-8', { fatal: true }).decode(bytes, { stream: end < file.size })
        form.value.encoding = 'utf-8'
        detectedEncoding.value = '已自动识别为 UTF-8（可手动调整）'
      } catch {
        form.value.encoding = 'gb18030'
        detectedEncoding.value = '已自动识别为 GB18030 / GBK（可手动调整）'
      }
      return
    }
    detectedEncoding.value = '前部均为纯 ASCII，暂无法区分 UTF-8 / GBK，可手动确认编码'
  } catch {
    // 读取样本失败时保留当前编码。
  }
}

function changeEncoding() {
  detectGen++
  detectedEncoding.value = ''
}

function applyFile(kind: 'txt' | 'cover', file: File | null) {
  if (file && kind === 'txt' && (!/\.txt$/i.test(file.name) || !file.size || file.size > 512 * 1024 * 1024)) {
    validation.value = '请选择 1 字节至 512 MiB 的 TXT 文件。'
    return
  }
  if (file && kind === 'cover' && (!/\.(jpe?g|png|webp|gif)$/i.test(file.name) || !file.size || file.size > 6 * 1024 * 1024)) {
    validation.value = '请选择不超过 6 MiB 的 JPG、PNG、WebP 或 GIF 图片。'
    return
  }
  if (kind === 'txt') {
    txt.value = file
    detectedEncoding.value = ''
    detectGen++
    if (file && !form.value.title) form.value.title = file.name.replace(/\.txt$/i, '')
    if (file) void detectTxtEncoding(file, detectGen)
  } else {
    cover.value = file
  }
  validation.value = ''
}

function formatSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KiB`
  return `${(bytes / (1024 * 1024)).toFixed(2)} MiB`
}

async function submit() {
  validation.value = ''
  const { title, author, tag1, tag2, intro, encoding, path } = form.value
  const metadata = { title, author, tag1, tag2, intro, encoding, bookId: props.bookId ?? 0 }
  let job: Job | null
  if (mode.value === 'upload') {
    if (!txt.value || !/\.txt$/i.test(txt.value.name) || txt.value.size < 1 || txt.value.size > 512 * 1024 * 1024) { validation.value = '请选择 1 字节至 512 MiB 的 TXT 文件。'; return }
    if (cover.value && (cover.value.size < 1 || cover.value.size > 6 * 1024 * 1024)) { validation.value = '封面图片不能超过 6 MiB。'; return }
    const body = new FormData()
    body.append('metadata', JSON.stringify(metadata))
    body.append('txt', txt.value)
    if (cover.value) body.append('cover', cover.value)
    job = await run<Job>('/api/v1/manage/uploads', 'POST', body)
  } else job = await run<Job>('/api/v1/manage/jobs', 'POST', { kind: 'import', input: { ...metadata, path } })
  if (job) emit('created', job)
}
</script>

<template>
  <form v-if="error?.status !== 401" class="manage-form" @submit.prevent="submit">
    <h2>{{ bookId ? `补充正文 · ${initialTitle}` : '导入本地 TXT' }}</h2>
    <label>正文来源
      <AppSelect v-model="mode" :disabled="pending">
        <option value="upload">从本机上传</option>
        <option value="path">服务器已有文件</option>
      </AppSelect>
    </label>
    <template v-if="mode === 'upload'">
      <div class="upload-field">
        <span class="upload-label">TXT 文件（最多 512 MiB）</span>
        <AppFileDrop label="TXT 文件（最多 512 MiB）" accept="text/plain,.txt"
          :disabled="pending" @select="applyFile('txt', $event)">
          <AppIcon name="upload" />
          <span class="dropzone-title">{{ txt ? txt.name : '选择或拖入 TXT' }}</span>
          <span class="dropzone-sub tabular">{{ txt ? formatSize(txt.size) : 'UTF-8 / GB18030 / GBK' }}</span>
        </AppFileDrop>
      </div>
      <div class="upload-field">
        <span class="upload-label">封面图片（可选，最多 6 MiB）</span>
        <div class="cover-upload-row">
          <AppFileDrop class="cover-dropzone" label="封面图片（可选，最多 6 MiB）" accept="image/jpeg,image/png,image/webp,image/gif"
            :disabled="pending" @select="applyFile('cover', $event)">
            <span class="dropzone-title">{{ cover ? cover.name : '选择或拖入封面' }}</span>
            <span class="dropzone-sub tabular">{{ cover ? formatSize(cover.size) : 'JPG / PNG / WebP / GIF' }}</span>
          </AppFileDrop>
          <img v-if="coverPreview" class="cover-preview" :src="coverPreview" alt="封面预览" @error="coverPreview = ''" />
        </div>
      </div>
      <p v-if="bookId && !cover" class="muted">保留原封面</p>
    </template>
    <label v-else>TXT 相对路径<input v-model="form.path" required maxlength="1000" placeholder="例如：新书/作品.txt" :disabled="pending"></label>
    <label>文件编码<AppSelect v-model="form.encoding" @change="changeEncoding"><option value="utf-8">UTF-8</option><option value="gb18030">GB18030 / GBK</option></AppSelect><span v-if="detectedEncoding" class="muted">{{ detectedEncoding }}</span></label>
    <div class="form-pair"><label>书名<input v-model="form.title" required maxlength="200"></label><label>作者<input v-model="form.author" maxlength="200"></label></div>
    <div class="form-pair"><label>主分类<input v-model="form.tag1" maxlength="100"></label><label>副分类<input v-model="form.tag2" maxlength="100"></label></div>
    <label>简介<textarea v-model="form.intro" rows="4" maxlength="4000" /></label>
    <p class="muted">确认预览后入库，无法覆盖或追加已有正文。</p>
    <p v-if="validation" class="form-feedback" role="alert">{{ validation }}</p>
    <AppSubmit :pending="pending" :pending-label="mode === 'upload' ? (uploadSeconds > 0 ? `正在上传（已用时 ${uploadSeconds} 秒）…` : '正在上传，请稍候…') : '正在创建…'">生成导入预览</AppSubmit>
  </form>
  <RequestStatus :pending="false" :error="error" @retry="submit" />
</template>

<style scoped>
.upload-field { margin-bottom: 16px; }
.upload-label { display: block; font-size: 14px; font-weight: 500; color: var(--ink); margin-bottom: 7px; }
.cover-upload-row { display: flex; align-items: stretch; gap: 14px; }
.cover-dropzone { flex: 1; min-height: 96px; }
.cover-preview { width: 72px; height: 96px; object-fit: cover; border-radius: 8px; border: 1px solid var(--line); box-shadow: var(--shadow-card); }
.dropzone .app-icon { width: 22px; height: 22px; color: var(--accent); }
</style>
