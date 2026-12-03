<script setup lang="ts">
import { computed, nextTick, onMounted, onBeforeUnmount, shallowRef, useTemplateRef, watch } from 'vue'
import { onBeforeRouteLeave, useRoute, useRouter } from 'vue-router'
import { requestJSON } from '../../api'
import type { ContentBlock, Identity, Position } from '../../api'
import { useChapterLoader } from '../../composables/useChapterLoader'
import { useReadingProgress } from '../../composables/useReadingProgress'
import { useReaderPreferences } from '../../composables/useReaderPreferences'
import { useReaderTts } from '../../composables/useReaderTts'
import { paragraphs as parseParagraphs } from '../../reader/text'
import type { Paragraph } from '../../reader/text'
import type { Preferences } from '../../reader/themes'
import { workDocument, workHeading as formatWorkHeading } from '../../reader/workDocument'
import WorkModeHeader from './WorkModeHeader.vue'
import WorkModeStatusBar from './WorkModeStatusBar.vue'
import ReaderToolbar from './ReaderToolbar.vue'
import ReaderNotice from './ReaderNotice.vue'
import ReaderViewport from './ReaderViewport.vue'
import ReaderDialog from './ReaderDialog.vue'
import ChapterDrawer from './ChapterDrawer.vue'
import ReaderSettings from './ReaderSettings.vue'
import ReaderProgressDetails from './ReaderProgressDetails.vue'
import TtsControls from './TtsControls.vue'

const props = defineProps<{ bookId: number }>()
const route = useRoute(); const router = useRouter()
const loader = useChapterLoader(props.bookId)
const progress = useReadingProgress(props.bookId)
const prefs = useReaderPreferences()
const viewport = useTemplateRef('viewport')
const panel = shallowRef<'directory' | 'settings' | 'tts' | null>(null)
const chromeHidden = shallowRef(false)
const shelfPending = shallowRef(false)
const recovery = shallowRef(false)
const checkingSession = shallowRef(false)
const visibleIndex = shallowRef(0)
const paragraphCache = new WeakMap<ContentBlock, Paragraph[]>()
const paragraphs = computed(() => loader.blocks.value.flatMap(block => {
  let value = paragraphCache.get(block)
  if (!value) { value = parseParagraphs(block); paragraphCache.set(block, value) }
  return value
}))
const tts = useReaderTts(paragraphs, prefs.preferences, index => viewport.value?.follow(index), async () => {
  if (blocked.value || document.hidden || !loader.blocks.value.at(-1)?.nextCursor) return null
  const count = paragraphs.value.length
  const previousBlock = loader.blocks.value.at(-1)
  await more(true)
  if (blocked.value || previousBlock === loader.blocks.value.at(-1)) return null
  return paragraphs.value.length > count ? count : 0
})
const blocked = computed(() => progress.expired.value || progress.taken.value || !!progress.conflict.value || checkingSession.value)
const chapter = computed(() => loader.state.value?.content?.chapter.idx ?? (Number(route.query.c) || 1))
const workMode = computed(() => prefs.preferences.value.workMode)
const workDoc = workDocument()
const workHeading = computed(() => formatWorkHeading(chapter.value, loader.state.value?.content?.chapter.title ?? ''))
const wordCount = computed(() => paragraphs.value.reduce((total, paragraph) => total + Array.from(paragraph.text.replace(/\s+/g, '')).length, 0))
const workPages = computed(() => Math.max(1, Math.ceil(wordCount.value / 850)))
const workPage = computed(() => Math.min(workPages.value, Math.max(1, Math.ceil(((visibleIndex.value + 1) / Math.max(1, paragraphs.value.length)) * workPages.value))))
const workHint = shallowRef(false)
const startsMidChapter = computed(() => {
  const first = loader.blocks.value[0]
  return !!first && first.blockStart > first.chapterStart
})
const panelTitle = computed(() => ({ directory: '章节目录', settings: '阅读设置', tts: '语音朗读' })[panel.value ?? 'directory'])
let generation = 0
let startup: Promise<Position | null> | null = null
let resumeOnce: { chapter: number; position: Position | null } | null = null
let started = false
let disposed = false
let workHintTimer = 0
const baseTitle = document.title
const iconLink = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
const baseIcon = iconLink?.getAttribute('href') ?? ''
const themeMeta = document.querySelector<HTMLMetaElement>('meta[name="theme-color"]')
const baseTheme = themeMeta?.content ?? ''
const wordIcon = 'data:image/svg+xml,' + encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><rect width="32" height="32" rx="5" fill="#185abd"/><path d="M7 9h4l2.4 8.6L16 9h3.6l2.6 8.6L24.6 9H29l-4.4 14h-3.9l-2.5-8-2.5 8h-3.9z" fill="#fff"/></svg>')
watch(workMode, value => {
  document.title = value ? `${workDoc.fileName} - Word` : baseTitle
  if (iconLink) iconLink.href = value ? wordIcon : baseIcon
  if (themeMeta) themeMeta.content = value ? '#2b579a' : baseTheme
}, { immediate: true })

function snapshot() {
  const position = viewport.value?.capture()
  if (position) progress.capture(position)
}

async function restore(position: Position | null) {
  const ownGeneration = generation
  await nextTick()
  if (disposed || ownGeneration !== generation) return false
  const ok = await viewport.value?.restore(position)
  if (disposed || ownGeneration !== generation) return false
  if (ok === false) { recovery.value = true; progress.ready.value = false; return false }
  progress.restored(viewport.value?.capture() ?? null)
  if (!blocked.value) loader.prefetch()
  return true
}

async function open() {
  const ownGeneration = ++generation
  const requestedRestore = resumeOnce
  snapshot(); progress.ready.value = false; tts.stop(); panel.value = null
  void progress.persist(); void progress.flush()
  const raw = route.query.c
  const explicit = raw !== undefined
  const selected = explicit && typeof raw === 'string' && /^[1-9]\d*$/.test(raw) ? Number(raw) : undefined
  if (explicit && (!selected || !Number.isSafeInteger(selected))) { loader.error.value = '章节编号无效，请从目录选择章节'; return }
  const first = !started
  let state = await loader.load(selected, null, first)
  if (!state || ownGeneration !== generation || disposed) return
  checkingSession.value = false
  if (!startup) startup = progress.start(state.progress, { explicitChapter: selected })
  const saved = await startup
  if (ownGeneration !== generation || disposed) return
  recovery.value = state.recoveryRequired
  const target = requestedRestore && requestedRestore.chapter === selected ? requestedRestore.position : first && (!explicit || saved?.chapterIdx === selected) ? saved : null
  if (recovery.value && !explicit) return
  if (target && (target.chapterIdx !== state.content?.chapter.idx || (target.anchor && target.anchor.block !== state.content?.blockToken) || (!target.anchor && target.percent > 0 && state.content?.nextCursor))) {
    state = await loader.load(target.chapterIdx, target)
    if (!state || ownGeneration !== generation || disposed) { if (ownGeneration === generation) recovery.value = true; return }
  }
  if (ownGeneration === generation && await restore(target)) {
    started = true
    if (resumeOnce === requestedRestore) resumeOnce = null
  }
}

async function navigate(index: number) {
  if (blocked.value || !Number.isSafeInteger(index) || index < 1) return
  if (recovery.value) {
    const state = await loader.load(index)
    if (!state) return
    await progress.restartConfirmed(); recovery.value = false; started = true
    resumeOnce = { chapter: index, position: null }
  }
  panel.value = null
  if (String(index) === route.query.c) void open()
  else void router.push({ path: `/read/${props.bookId}`, query: { c: String(index) } })
}

async function choose(which: 'local' | 'remote') {
  const ownGeneration = ++generation
  tts.stop(); progress.ready.value = false
  const position = await progress.choose(which)
  if (ownGeneration !== generation || disposed || progress.conflict.value) return
  const chapter = position?.chapterIdx ?? 1
  resumeOnce = { chapter, position }
  recovery.value = false
  if (String(chapter) === route.query.c) await open()
  else await router.replace({ path: `/read/${props.bookId}`, query: { c: String(chapter) } })
}

async function restart() {
  const index = loader.state.value?.content?.chapter.idx ?? 1
  const state = await loader.load(index)
  if (state) { await progress.restartConfirmed(); recovery.value = false; if (await restore(null)) started = true }
}

async function restartChapter() {
  if (blocked.value || loader.loading.value) return
  const loaded = await loader.load(chapter.value, null, true)
  if (!loaded || disposed) return
  tts.stop()
  await restore(null)
}

async function more(fromSpeech = false) {
  snapshot(); await progress.persist()
  const replaced = await loader.append()
  if (replaced) { if (!fromSpeech) tts.stop(); await restore(null) }
}

async function settings(value: Preferences) {
  const position = viewport.value?.capture() ?? null
  const enteringWorkMode = value.workMode && !prefs.preferences.value.workMode
  prefs.update(value)
  if (enteringWorkMode) {
    workHint.value = true
    clearTimeout(workHintTimer)
    workHintTimer = window.setTimeout(() => { workHint.value = false }, 2600)
  } else if (!value.workMode) {
    workHint.value = false
    clearTimeout(workHintTimer)
  }
  await nextTick()
  if (position) await viewport.value?.restore(position)
}

function toggleWorkMode(value = !workMode.value) {
  if (value) chromeHidden.value = false
  return settings({ ...prefs.preferences.value, workMode: value })
}

async function toggleShelf() {
  if (!loader.state.value || blocked.value || shelfPending.value) return
  const next = !loader.state.value.inShelf
  shelfPending.value = true
  try {
    await requestJSON(`/api/v1/books/${props.bookId}/shelf`, {
      method: next ? 'PUT' : 'DELETE',
      headers: { 'Content-Type': 'application/json' },
      body: '{}',
    })
    if (loader.state.value) loader.state.value = { ...loader.state.value, inShelf: next }
  } catch {
    // Transient errors leave shelf state unchanged; auth loss emits library:auth-lost.
  } finally {
    shelfPending.value = false
  }
}

function keyboard(event: KeyboardEvent) {
  if (event.key === 'Escape' && workMode.value && !panel.value) { event.preventDefault(); void toggleWorkMode(false); return }
  if (panel.value || blocked.value || event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return
  const target = event.target
  if (target instanceof Element && target.closest('input, textarea, select, [contenteditable=true]')) return
  const next = event.key === 'ArrowRight' ? loader.state.value?.next : event.key === 'ArrowLeft' ? loader.state.value?.previous : null
  if (next) { event.preventDefault(); navigate(next.idx) }
}

async function visibility() {
  if (document.hidden) {
    snapshot(); loader.pausePrefetch(); await progress.persist(); void progress.flush(true)
  } else if (!progress.expired.value) {
    checkingSession.value = true
    try {
      await requestJSON<Identity>('/api/v1/me', { signal: AbortSignal.timeout(5000) })
      await progress.revalidate(); checkingSession.value = false
      if (!blocked.value && !disposed) loader.prefetch()
    } catch { loader.pausePrefetch(); if (!progress.expired.value) loader.error.value = '无法确认登录状态，请恢复网络后重试' }
  }
}
function leave() { snapshot(); void progress.persist(); void progress.flush(true); tts.stop(); loader.pausePrefetch() }
watch(() => route.query.c, () => { void open() }, { immediate: true })
watch(blocked, value => { if (value) { panel.value = null; chromeHidden.value = false; tts.stop(); loader.pausePrefetch() } })
watch(panel, value => { if (value) chromeHidden.value = false })
onMounted(() => { window.addEventListener('keydown', keyboard); window.addEventListener('pagehide', leave); document.addEventListener('visibilitychange', visibility) })
onBeforeRouteLeave(async () => { snapshot(); await progress.persist(); void progress.flush(true); tts.stop() })
onBeforeUnmount(() => {
  leave(); disposed = true; generation++
  clearTimeout(workHintTimer)
  document.title = baseTitle
  if (iconLink) iconLink.href = baseIcon
  if (themeMeta) themeMeta.content = baseTheme
  window.removeEventListener('keydown', keyboard); window.removeEventListener('pagehide', leave); document.removeEventListener('visibilitychange', visibility)
})
</script>

<template>
  <section class="reader-session" :class="{ 'work-mode': workMode }" :style="prefs.style.value">
    <WorkModeHeader v-if="workMode" :file-name="workDoc.fileName" :chapter="chapter" :chapter-count="loader.state.value?.book.chapterCount ?? 0" :previous="loader.state.value?.previous?.idx ?? null" :next="loader.state.value?.next?.idx ?? null" :blocked="blocked" @navigate="navigate" @panel="panel = $event" @exit="toggleWorkMode(false)" />
    <ReaderToolbar v-else-if="!chromeHidden" :book="loader.state.value?.book ?? null" :book-id="bookId" :chapter="chapter" :previous="loader.state.value?.previous?.idx ?? null" :next="loader.state.value?.next?.idx ?? null" :in-shelf="loader.state.value?.inShelf ?? false" :blocked="blocked" :speaking="tts.status.value === 'playing'" :shelf-pending="shelfPending" @navigate="navigate" @panel="panel = $event" @toggle-work="toggleWorkMode(true)" @toggle-shelf="toggleShelf" />
    <ReaderNotice :book-id="bookId" :expired="progress.expired.value" :taken="progress.taken.value" :storage-unavailable="progress.storageError.value" :conflict="progress.conflict.value" :recovery="recovery" :error="loader.error.value" @choose="choose" @restart="restart" @retry="open" />
    <ReaderViewport v-if="loader.blocks.value.length" ref="viewport" :paragraphs="paragraphs" :title="loader.state.value?.content?.chapter.title ?? ''" :heading="workMode ? workHeading : undefined" :document-title="workDoc.title" :document-meta="workDoc.meta" :variant="workMode ? 'work' : 'reader'" :font-size="prefs.preferences.value.fontSize" :colorize="prefs.preferences.value.colorize" :highlight="tts.status.value === 'idle' ? -1 : tts.currentIndex.value" :has-more="!!loader.blocks.value.at(-1)?.nextCursor" :starts-mid-chapter="startsMidChapter" :loading="loader.loading.value" :previous="loader.state.value?.previous?.idx ?? null" :next="loader.state.value?.next?.idx ?? null" :blocked="blocked" @position="progress.capture" @visible="visibleIndex = $event" @more="more" @navigate="navigate" @restart-chapter="restartChapter" @toggle-chrome="chromeHidden = !chromeHidden" />
    <div v-else class="reader-empty" role="status">{{ loader.loading.value ? '正在翻开书页…' : '请选择章节或恢复阅读位置' }}</div>
    <WorkModeStatusBar v-if="workMode" :page="workPage" :pages="workPages" :words="wordCount" />
    <Transition name="work-hint">
      <div v-if="workHint" class="work-hint" role="status">搬砖模式已开启 · 按 Esc 或右上角 × 退出</div>
    </Transition>
    <ReaderDialog v-if="panel" :title="panelTitle" :directory="panel === 'directory'" @close="panel = null">
      <ChapterDrawer v-if="panel === 'directory'" :book-id="bookId" :current="chapter" :total="loader.state.value?.book.chapterCount ?? 0" @navigate="navigate" />
      <template v-else-if="panel === 'settings'">
        <ReaderSettings :preferences="prefs.preferences.value" :warning="prefs.warning.value" @update="settings" />
        <ReaderProgressDetails :message="progress.message.value" :syncing="progress.syncing.value" :can-retry="!blocked && !progress.storageError.value && !!(progress.local.value?.draft || progress.local.value?.pending)" @retry="progress.flush()" />
      </template>
      <TtsControls v-else :supported="tts.supported.value" :voices="tts.voices.value" :status="tts.status.value" :preferences="prefs.preferences.value" :index="tts.currentIndex.value" :total="paragraphs.length" :error="tts.error.value" @toggle="tts.toggle(visibleIndex)" @stop="tts.stop" @previous="tts.start(tts.currentIndex.value - 1)" @next="tts.start(tts.currentIndex.value + 1)" @update="prefs.update({ ...prefs.preferences.value, ...$event })" />
    </ReaderDialog>
  </section>
</template>

<style>
.reader-session { height: 100dvh; display: flex; flex-direction: column; background: var(--reader-shell); color: var(--reader-text); }
.reader-session a { color: var(--reader-title); }.reader-session :focus-visible { outline-color: var(--reader-accent); }
.reader-button { display: inline-flex; align-items: center; justify-content: center; min-height: 44px; padding: 9px 14px; border: 1px solid var(--reader-border); border-radius: var(--radius-sm); background: var(--reader-paper); color: var(--reader-text); font: 14px var(--sans); text-decoration: none; }
.reader-button:hover:not(:disabled) { background: var(--reader-soft); }.reader-button.primary { background: var(--reader-soft); border-color: var(--reader-accent); }.reader-button:disabled { opacity: .45; cursor: default; }
.reader-muted { color: var(--reader-muted); }.reader-row { display: flex; align-items: center; gap: 8px; }
.reader-session :where(input:not([type=range]):not([type=checkbox]), select) { min-height: 44px; border: 1px solid var(--reader-border); border-radius: var(--radius-sm); background: var(--reader-paper); color: var(--reader-text); padding: 8px; font: inherit; }
.reader-empty { flex: 1; display: grid; place-items: center; padding: 30px; color: var(--reader-muted); }
.work-hint { position: fixed; right: 18px; bottom: 38px; z-index: 40; padding: 8px 15px; border-radius: 999px; background: #202020d9; color: #fff; font: 12px var(--sans); pointer-events: none; box-shadow: 0 4px 16px #0003; }
.work-hint-enter-active, .work-hint-leave-active { transition: opacity .2s ease, transform .2s ease; }
.work-hint-enter-from, .work-hint-leave-to { opacity: 0; transform: translateY(4px); }
.reader-session.work-mode { background: #e6e6e6; }
.reader-session.work-mode .reader-notice { font-family: 'Microsoft YaHei', var(--sans); }
</style>
