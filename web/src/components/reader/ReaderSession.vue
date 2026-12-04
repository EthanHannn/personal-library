<script setup lang="ts">
import { computed, nextTick, onMounted, onBeforeUnmount, shallowRef, useTemplateRef, watch } from 'vue'
import { onBeforeRouteLeave, useRoute, useRouter } from 'vue-router'
import { requestJSON } from '../../api'
import type { ContentBlock, Identity, Position } from '../../api'
import { useChapterLoader } from '../../composables/useChapterLoader'
import { useReadingProgress } from '../../composables/useReadingProgress'
import { useReaderPreferences } from '../../composables/useReaderPreferences'
import { useReaderTts } from '../../composables/useReaderTts'
import type { ContinueBlockResult } from '../../composables/useReaderTts'
import { speechRates } from '../../reader/ttsPreferences'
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
import TtsMiniBar from './TtsMiniBar.vue'

const props = defineProps<{ bookId: number }>()
const route = useRoute(); const router = useRouter()
const loader = useChapterLoader(props.bookId)
const progress = useReadingProgress(props.bookId)
const prefs = useReaderPreferences()
const viewport = useTemplateRef('viewport')
const panel = shallowRef<'directory' | 'settings' | 'tts' | null>(null)
const chromeHidden = shallowRef(false)
const panelTrigger = shallowRef<HTMLElement | null>(null)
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
type AutoContinue = { bookId: number; fromChapter: number; toChapter: number; token: number }
const pendingAutoContinue = shallowRef<AutoContinue | null>(null)
let autoToken = 0
const tts = useReaderTts(paragraphs, prefs.preferences, index => viewport.value?.follow(index), continueBlock, autoContinue)
const readingBlocked = computed(() => progress.expired.value || progress.taken.value || !!progress.conflict.value)
const blocked = computed(() => readingBlocked.value || checkingSession.value)
const ttsStatus = computed(() => pendingAutoContinue.value ? 'loading' : tts.status.value)
const showMiniBar = computed(() => !workMode.value && !blocked.value && (ttsStatus.value !== 'idle' || !!tts.error.value))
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
let appendTask: Promise<{ loaded: boolean; replaced: boolean }> | undefined
let layoutAnchor: Position | null = null
let layoutRevision = 0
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

function cancelAutoContinue() { pendingAutoContinue.value = null }

function openPanel(name: NonNullable<typeof panel.value>, event: MouseEvent) {
  panelTrigger.value = event.currentTarget instanceof HTMLElement ? event.currentTarget : null
  panel.value = name
}

function stopSpeech() {
  cancelAutoContinue()
  tts.stop()
}

function toggleSpeech() {
  if (pendingAutoContinue.value) cancelAutoContinue()
  else if (!blocked.value && progress.ready.value && !loader.loading.value) tts.toggle(visibleIndex.value)
  else if (tts.status.value !== 'idle' && !blocked.value) tts.toggle()
}

function stepSpeech(direction: 'previous' | 'next') {
  cancelAutoContinue()
  if (!blocked.value && progress.ready.value && !loader.loading.value) tts[direction]()
}

function retrySpeech() {
  if (!blocked.value && progress.ready.value && !loader.loading.value) tts.retry()
}

function cycleRate() {
  const index = speechRates.findIndex(rate => rate === prefs.preferences.value.rate)
  prefs.update({ ...prefs.preferences.value, rate: speechRates[(index + 1) % speechRates.length] })
}

async function continueBlock(isCurrent: () => boolean): Promise<ContinueBlockResult> {
  const ownGeneration = generation
  let nextIndex = paragraphs.value.length
  while (isCurrent() && !blocked.value && !recovery.value && !document.hidden && ownGeneration === generation) {
    if (loader.error.value) return { kind: 'error' }
    if (!loader.blocks.value.length) return { kind: 'blocked' }
    const cursor = loader.blocks.value.at(-1)?.nextCursor
    if (!cursor) return { kind: 'chapter-end' }
    if (loader.loading.value && !appendTask) return { kind: 'blocked' }
    const { loaded, replaced } = await more()
    if (!isCurrent() || ownGeneration !== generation || blocked.value || recovery.value || document.hidden) return { kind: 'blocked' }
    if (!loaded || loader.blocks.value.at(-1)?.nextCursor === cursor) return { kind: 'error' }
    if (replaced) nextIndex = 0
    if (paragraphs.value.length > nextIndex) return { kind: 'loaded', nextIndex }
  }
  return { kind: 'blocked' }
}

function autoContinue() {
  const from = loader.state.value?.content
  const next = loader.state.value?.next?.idx
  if (!from || from.book.id !== props.bookId || next === undefined || !Number.isSafeInteger(next) || next <= from.chapter.idx ||
    !prefs.preferences.value.autoNextChapter || document.hidden || blocked.value || recovery.value || loader.error.value) return
  const intent = { bookId: props.bookId, fromChapter: from.chapter.idx, toChapter: next, token: ++autoToken }
  pendingAutoContinue.value = intent
  const cancelIfCurrent = () => { if (pendingAutoContinue.value === intent) cancelAutoContinue() }
  void router.push({ path: `/read/${props.bookId}`, query: { c: String(next) }, state: { readerAutoContinue: intent.token } })
    .then(failure => { if (failure) cancelIfCurrent() }, cancelIfCurrent)
}

async function open(auto: AutoContinue | null = null) {
  if (!auto) cancelAutoContinue()
  try {
    await loadChapter(auto)
  } finally {
    if (auto && pendingAutoContinue.value === auto) cancelAutoContinue()
  }
}

async function loadChapter(auto: AutoContinue | null) {
  const ownGeneration = ++generation
  appendTask = undefined
  layoutAnchor = null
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
    const current = loader.state.value?.content
    if (auto && pendingAutoContinue.value === auto && progress.ready.value && current?.book.id === auto.bookId &&
      current.chapter.idx === auto.toChapter && !startsMidChapter.value && paragraphs.value.length &&
      !document.hidden && !blocked.value && !recovery.value && !loader.error.value && prefs.preferences.value.autoNextChapter) {
      cancelAutoContinue()
      tts.start(0)
    }
  }
}

async function navigate(index: number) {
  cancelAutoContinue()
  if (blocked.value || !Number.isSafeInteger(index) || index < 1) return
  tts.stop()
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
  cancelAutoContinue()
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
  stopSpeech()
  const index = loader.state.value?.content?.chapter.idx ?? 1
  const state = await loader.load(index)
  if (state) { await progress.restartConfirmed(); recovery.value = false; if (await restore(null)) started = true }
}

async function restartChapter() {
  cancelAutoContinue()
  if (blocked.value || loader.loading.value) return
  tts.stop()
  const loaded = await loader.load(chapter.value, null, true)
  if (!loaded || disposed) return
  await restore(null)
}

function more() {
  if (appendTask) return appendTask
  const ownGeneration = generation
  const task = (async () => {
    snapshot()
    await progress.persist()
    if (ownGeneration !== generation || disposed || blocked.value) return { loaded: false, replaced: false }
    const result = await loader.append()
    if (result.replaced && ownGeneration === generation) await restore(null)
    return result
  })()
  appendTask = task
  const clear = () => { if (appendTask === task) appendTask = undefined }
  void task.then(clear, clear)
  return task
}

async function settings(value: Preferences) {
  const old = prefs.preferences.value
  const reflow = value.fontSize !== old.fontSize || value.workMode !== old.workMode || value.lineHeight !== old.lineHeight ||
    value.pageWidth !== old.pageWidth || value.fontFamily !== old.fontFamily
  const revision = reflow ? ++layoutRevision : layoutRevision
  const ownGeneration = generation
  if (reflow) layoutAnchor ??= viewport.value?.capture() ?? null
  const enteringWorkMode = value.workMode && !old.workMode
  prefs.update(value)
  if (enteringWorkMode) {
    workHint.value = true
    clearTimeout(workHintTimer)
    workHintTimer = window.setTimeout(() => { workHint.value = false }, 2600)
  } else if (!value.workMode) {
    workHint.value = false
    clearTimeout(workHintTimer)
  }
  if (!reflow) return
  await nextTick()
  if (ownGeneration !== generation || revision !== layoutRevision) return
  if (layoutAnchor) await viewport.value?.restore(layoutAnchor)
  if (revision === layoutRevision) layoutAnchor = null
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
    loader.setInShelf(next)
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
    cancelAutoContinue()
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
function leave() { snapshot(); void progress.persist(); void progress.flush(true); stopSpeech(); loader.pausePrefetch() }
const unlistenHistory = router.options.history.listen(cancelAutoContinue)
watch(router.currentRoute, (to, from) => {
  if (String(to.params.id) !== String(props.bookId)) { stopSpeech(); return }
  if (from?.fullPath === to.fullPath) return
  const intent = pendingAutoContinue.value
  const matches = intent && from?.params.id === to.params.id && loader.state.value?.content?.chapter.idx === intent.fromChapter &&
    to.query.c === String(intent.toChapter) && router.options.history.state.readerAutoContinue === intent.token
  void open(matches ? intent : null)
}, { immediate: true })
watch(blocked, value => {
  if (value) { cancelAutoContinue(); panel.value = null; chromeHidden.value = false; loader.pausePrefetch() }
}, { flush: 'sync' })
watch(readingBlocked, value => { if (value) stopSpeech() }, { flush: 'sync' })
watch([recovery, loader.error, () => prefs.preferences.value.autoNextChapter], ([recovering, error, auto]) => {
  if (recovering || error || !auto) cancelAutoContinue()
}, { flush: 'sync' })
watch(panel, value => {
  if (value) chromeHidden.value = false
  if (value === 'tts') void tts.refreshGoogleConfig()
})
onMounted(() => { window.addEventListener('keydown', keyboard); window.addEventListener('pagehide', leave); document.addEventListener('visibilitychange', visibility) })
onBeforeRouteLeave(async () => { stopSpeech(); snapshot(); await progress.persist(); void progress.flush(true) })
onBeforeUnmount(() => {
  leave(); disposed = true; generation++; unlistenHistory()
  clearTimeout(workHintTimer)
  document.title = baseTitle
  if (iconLink) iconLink.href = baseIcon
  if (themeMeta) themeMeta.content = baseTheme
  window.removeEventListener('keydown', keyboard); window.removeEventListener('pagehide', leave); document.removeEventListener('visibilitychange', visibility)
})
</script>

<template>
  <section class="reader-session" :class="{ 'work-mode': workMode }" :style="prefs.style.value">
    <WorkModeHeader v-if="workMode" :file-name="workDoc.fileName" :chapter="chapter" :chapter-count="loader.state.value?.book.chapterCount ?? 0"
      :previous="loader.state.value?.previous?.idx ?? null" :next="loader.state.value?.next?.idx ?? null" :blocked="blocked" :tts-status="ttsStatus"
      @navigate="navigate" @panel="openPanel" @exit="toggleWorkMode(false)" @toggle-speech="toggleSpeech" @stop-speech="stopSpeech" />
    <ReaderToolbar v-else :hidden="chromeHidden" :book="loader.state.value?.book ?? null" :book-id="bookId" :chapter="chapter"
      :previous="loader.state.value?.previous?.idx ?? null" :next="loader.state.value?.next?.idx ?? null" :in-shelf="loader.state.value?.inShelf ?? false"
      :blocked="blocked" :speaking="ttsStatus === 'playing'" :shelf-pending="shelfPending"
      @navigate="navigate" @panel="openPanel" @toggle-work="toggleWorkMode(true)" @toggle-shelf="toggleShelf" />
    <ReaderNotice :book-id="bookId" :expired="progress.expired.value" :taken="progress.taken.value" :storage-unavailable="progress.storageError.value"
      :conflict="progress.conflict.value" :recovery="recovery" :error="loader.error.value" @choose="choose" @restart="restart" @retry="open()" />
    <ReaderViewport v-if="loader.blocks.value.length" ref="viewport" :paragraphs="paragraphs" :title="loader.state.value?.content?.chapter.title ?? ''"
      :heading="workMode ? workHeading : undefined" :document-title="workDoc.title" :document-meta="workDoc.meta" :variant="workMode ? 'work' : 'reader'"
      :font-size="prefs.preferences.value.fontSize" :colorize="prefs.preferences.value.colorize" :line-height="prefs.preferences.value.lineHeight"
      :page-width="prefs.preferences.value.pageWidth" :font-family="prefs.preferences.value.fontFamily" :highlight-range="tts.activeRange.value"
      :has-more="!!loader.blocks.value.at(-1)?.nextCursor" :starts-mid-chapter="startsMidChapter" :loading="loader.loading.value"
      :previous="loader.state.value?.previous?.idx ?? null" :next="loader.state.value?.next?.idx ?? null" :blocked="blocked"
      @position="progress.capture" @visible="visibleIndex = $event" @more="more" @navigate="navigate" @restart-chapter="restartChapter" @toggle-chrome="chromeHidden = !chromeHidden" />
    <div v-else class="reader-empty" role="status">{{ loader.loading.value ? '正在翻开书页…' : '请选择章节或恢复阅读位置' }}</div>
    <WorkModeStatusBar v-if="workMode" :page="workPage" :pages="workPages" :words="wordCount" />
    <Transition name="work-hint">
      <div v-if="workHint" class="work-hint" role="status">搬砖模式已开启 · 按 Esc 或右上角 × 退出</div>
    </Transition>
    <TtsMiniBar v-if="showMiniBar" v-show="!panel" :status="ttsStatus" :voice="tts.voiceName.value" :range="tts.activeRange.value"
      :rate="prefs.preferences.value.rate" :error="tts.error.value" :google="tts.usingGoogle.value" :chrome-hidden="chromeHidden"
      :can-previous="!loader.loading.value && tts.stepIndex.value > 0" :can-next="!loader.loading.value && tts.stepIndex.value + 1 < tts.stepCount.value"
      @toggle="toggleSpeech" @previous="stepSpeech('previous')" @next="stepSpeech('next')" @rate="cycleRate" @settings="openPanel('tts', $event)" @stop="stopSpeech" @retry="retrySpeech" />
    <ReaderDialog v-if="panel" :title="panelTitle" :variant="panel === 'directory' ? 'drawer-left' : 'sheet'" :return-focus="panelTrigger" @close="panel = null">
      <ChapterDrawer v-if="panel === 'directory'" :book-id="bookId" :current="chapter" :total="loader.state.value?.book.chapterCount ?? 0" @navigate="navigate" />
      <ReaderSettings v-else-if="panel === 'settings'" :preferences="prefs.preferences.value" :warning="prefs.warning.value" @update="settings">
        <ReaderProgressDetails :message="progress.message.value" :syncing="progress.syncing.value"
          :can-retry="!blocked && !progress.storageError.value && !!(progress.local.value?.draft || progress.local.value?.pending)" @retry="progress.flush()" />
      </ReaderSettings>
      <TtsControls v-else :supported="tts.supported.value" :voices="tts.voices.value" :google-config="tts.googleConfig.value" :status="ttsStatus"
        :preferences="prefs.preferences.value" :index="tts.stepIndex.value" :total="tts.stepCount.value" :error="tts.error.value"
        :busy="blocked || !progress.ready.value || loader.loading.value" @toggle="toggleSpeech" @stop="stopSpeech"
        @previous="stepSpeech('previous')" @next="stepSpeech('next')" @update="prefs.update({ ...prefs.preferences.value, ...$event })" />
    </ReaderDialog>
  </section>
</template>

<style>
.reader-session {
  --reader-top-extent: calc(62px + env(safe-area-inset-top));
  --reader-bottom-extent: calc(55px + env(safe-area-inset-bottom));
  height: 100dvh; display: flex; flex-direction: column; background: var(--reader-shell); color: var(--reader-text); }
.reader-session:not(.work-mode) .reader-notice { margin-top: var(--reader-top-extent); }
.reader-setting-card { min-width: 0; padding: 11px; border: 1px solid var(--reader-border); border-radius: 12px; background: color-mix(in srgb, var(--reader-paper), var(--reader-shell) 38%); }
.reader-setting-card h3 { margin: 0 0 8px; font: 650 15px var(--serif); }
.reader-segments { display: flex; gap: 3px; padding: 3px; border: 1px solid var(--reader-border); border-radius: 9px; background: var(--reader-soft); }
.reader-segments button { flex: 1 1 0; min-height: 34px; padding: 3px; border: 1px solid transparent; border-radius: 6px; background: transparent; color: var(--reader-text); font: 12px var(--sans); }
.reader-segments button[aria-pressed=true] { border-color: var(--reader-border); background: var(--reader-paper); color: var(--reader-title); font-weight: 650; }
.reader-segments button:disabled { opacity: .45; }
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
