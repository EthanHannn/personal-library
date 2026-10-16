<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, shallowRef, useId, useTemplateRef, watch } from 'vue'
import { useChapterDirectory } from '../../composables/useChapterDirectory'
import AppIcon from '../ui/AppIcon.vue'
import PaginationControls from '../ui/PaginationControls.vue'

const props = defineProps<{ bookId: number; current: number; total: number }>()
const emit = defineEmits<{ navigate: [chapter: number] }>()
const { data, error, pending, reload, input, query, page, pages, hasPrevious, hasNext, search, next, previous, locate } = useChapterDirectory(() => props.bookId, () => props.current, () => props.total)
const id = useId()
const jumpOpen = shallowRef(false)
const jump = shallowRef<number | string>(Math.max(1, props.current))
const jumpError = shallowRef('')
const scrollTop = shallowRef(0)
const viewportHeight = shallowRef(360)
const active = shallowRef(0)
const list = useTemplateRef<HTMLDivElement>('list')
const jumpInput = useTemplateRef<HTMLInputElement>('jumpInput')
const rowHeight = 64
const start = computed(() => Math.max(0, Math.floor(scrollTop.value / rowHeight) - 2))
const count = computed(() => Math.ceil(viewportHeight.value / rowHeight) + 4)
const visible = computed(() => data.value?.chapters.slice(start.value, start.value + count.value) ?? [])
const activeId = computed(() => data.value?.chapters[active.value] ? `${id}-chapter-${data.value.chapters[active.value]!.idx}` : undefined)
let observer: ResizeObserver | undefined
watch(list, element => {
  observer?.disconnect()
  if (!element || typeof ResizeObserver === 'undefined') return
  observer = new ResizeObserver(() => { viewportHeight.value = element.clientHeight || 360 })
  observer.observe(element)
}, { flush: 'post' })
onBeforeUnmount(() => observer?.disconnect())
watch(data, async value => {
  active.value = Math.max(0, value?.chapters.findIndex(chapter => chapter.idx === props.current) ?? 0)
  await nextTick()
  if (list.value) {
    list.value.scrollTop = Math.max(0, active.value * rowHeight - (list.value.clientHeight - rowHeight) / 2)
    scrollTop.value = list.value.scrollTop
  }
})
async function toggleJump() {
  jumpOpen.value = !jumpOpen.value
  jumpError.value = ''
  if (jumpOpen.value) { await nextTick(); jumpInput.value?.focus() }
}
function go() {
  const chapter = Number(jump.value)
  if (!Number.isSafeInteger(chapter) || chapter < 1 || chapter > props.total) { jumpError.value = `请输入 1–${props.total} 之间的章号`; return }
  jumpError.value = ''; emit('navigate', chapter)
}
function scroll(event: Event) {
  scrollTop.value = (event.target as HTMLElement).scrollTop
  if (active.value < start.value || active.value >= start.value + count.value) active.value = Math.floor(scrollTop.value / rowHeight)
}
function keyboard(event: KeyboardEvent) {
  const items = data.value?.chapters ?? []
  if (!items.length || pending.value) return
  if (event.key === 'Enter' || event.key === ' ') { event.preventDefault(); const selected = items[active.value]; if (selected) emit('navigate', selected.idx); return }
  const offset = event.key === 'ArrowDown' ? 1 : event.key === 'ArrowUp' ? -1 : 0
  if (!offset && event.key !== 'Home' && event.key !== 'End') return
  event.preventDefault()
  active.value = event.key === 'Home' ? 0 : event.key === 'End' ? items.length - 1 : Math.max(0, Math.min(items.length - 1, active.value + offset))
  if (list.value) { list.value.scrollTop = Math.max(0, active.value * rowHeight - rowHeight * 2); scrollTop.value = list.value.scrollTop }
}
</script>

<template>
  <section class="chapter-browser" aria-label="选择章节">
    <form class="directory-search" role="search" aria-label="查找本书章节" @submit.prevent="search">
      <label class="sr-only" :for="`${id}-search`">章节标题</label><AppIcon name="search" />
      <input :id="`${id}-search`" v-model="input" type="search" maxlength="80" placeholder="搜索章节标题" />
      <button class="directory-search-button" type="submit">搜索</button>
    </form>
    <div class="directory-tools">
      <span class="directory-total">共 {{ total.toLocaleString() }} 章</span>
      <button class="directory-tool" type="button" :disabled="pending" @click="locate"><AppIcon name="locate" />{{ current > 0 ? '当前章' : '回到开头' }}</button>
      <button class="directory-tool" type="button" :aria-expanded="jumpOpen" :aria-controls="`${id}-jump`" @click="toggleJump">跳章</button>
    </div>
    <form v-if="jumpOpen" :id="`${id}-jump`" class="chapter-jump" @submit.prevent="go">
      <label :for="`${id}-number`">前往章号</label><input :id="`${id}-number`" ref="jumpInput" v-model="jump" type="number" inputmode="numeric" min="1" :max="total" step="1" required /><button class="directory-go" type="submit">前往</button>
      <p v-if="jumpError" role="alert">{{ jumpError }}</p>
    </form>
    <p v-if="query" class="directory-query">“{{ query }}”的搜索结果<button class="directory-tool" type="button" @click="locate">清除</button></p>
    <div v-if="error" class="directory-message" role="alert"><p>{{ error.message }}</p><button v-if="error.status !== 401" class="directory-go" @click="reload">重试</button></div>
    <p v-else-if="pending" class="directory-message" role="status">正在加载目录…</p>
    <p v-else-if="!data?.chapters.length" class="directory-message" role="status">没有找到章节，试试更短的标题。</p>
    <div ref="list" class="directory-list" :class="{ 'is-empty': !data?.chapters.length }" role="listbox" tabindex="0" aria-label="章节目录" :aria-busy="pending" :aria-activedescendant="activeId" @scroll.passive="scroll" @keydown="keyboard">
      <div class="directory-space" :style="{ height: `${(data?.chapters.length ?? 0) * rowHeight}px` }">
        <div v-for="(chapter, index) in visible" :id="`${id}-chapter-${chapter.idx}`" :key="chapter.idx" role="option" :aria-selected="chapter.idx === current" :aria-posinset="start + index + 1" :aria-setsize="data?.chapters.length" class="directory-entry" :class="{ current: chapter.idx === current, active: start + index === active }" :style="{ transform: `translateY(${(start + index) * rowHeight}px)` }" :title="chapter.title" @click="emit('navigate', chapter.idx)">
          <span class="chapter-index">{{ chapter.idx }}</span><span class="chapter-title">{{ chapter.title }}</span><span v-if="chapter.idx === current" class="chapter-current">在读</span>
        </div>
      </div>
    </div>
    <PaginationControls class="directory-pages" label="目录翻页" :page="page" :pages="pages" :previous="hasPrevious" :next="hasNext" :pending="pending || !!error" @previous="previous" @next="next" />
  </section>
</template>

<style scoped>
.chapter-browser { display: flex; flex-direction: column; height: 100%; min-height: 0; overflow-y: auto; color: var(--reader-text, var(--ink)); }
.directory-search { display: flex; align-items: center; gap: 8px; padding-left: 12px; min-height: 46px; border: 1px solid var(--reader-border, var(--line)); border-radius: var(--radius-sm); background: var(--reader-soft, var(--background)); flex-shrink: 0; }
.directory-search > .app-icon { width: 17px; height: 17px; color: var(--reader-muted, var(--muted)); }
.chapter-browser .directory-search input { min-width: 0; width: 100%; height: 44px; padding: 8px 0; border: 0; background: transparent; color: inherit; font-size: 16px; }
.directory-search-button { min-height: 44px; padding: 8px 12px; border: 0; border-radius: var(--radius-sm); background: transparent; color: var(--reader-title, var(--green)); white-space: nowrap; font-size: 14px; }
.directory-tools { display: flex; align-items: center; gap: 14px; padding: 6px 0; flex-shrink: 0; }
.directory-total { margin-right: auto; font-size: 12px; color: var(--reader-muted, var(--muted)); }
.directory-tool { display: inline-flex; gap: 5px; align-items: center; min-height: 44px; padding: 5px 0; border: 0; background: transparent; color: var(--reader-title, var(--green)); font-size: 13px; white-space: nowrap; }
.directory-tool .app-icon { width: 16px; height: 16px; }
.directory-tool:disabled { opacity: .5; }
.chapter-jump { display: grid; grid-template-columns: auto minmax(0, 1fr) auto; align-items: center; gap: 10px; padding: 0 0 12px; font-size: 13px; flex-shrink: 0; }
.chapter-browser .chapter-jump input { min-width: 0; width: 100%; min-height: 44px; border: 1px solid var(--reader-border, var(--line)); border-radius: var(--radius-sm); padding: 8px 10px; color: inherit; background: var(--reader-paper, var(--paper)); font-size: 16px; }
.chapter-jump p { grid-column: 1 / -1; margin: 0; }
.directory-go { min-height: 44px; border: 1px solid var(--reader-border, var(--line)); border-radius: var(--radius-sm); padding: 8px 14px; background: var(--reader-soft, var(--soft)); color: var(--reader-title, var(--green)); font-size: 14px; }
.directory-query { display: flex; justify-content: space-between; align-items: center; gap: 10px; margin: 0; font-size: 13px; overflow-wrap: anywhere; }
.directory-message { padding: 20px 4px; font-size: 14px; color: var(--reader-muted, var(--muted)); }
.directory-list { flex: 1; min-height: 64px; overflow-y: auto; overscroll-behavior: contain; border-block: 1px solid var(--reader-border, var(--line)); scrollbar-width: thin; }
.directory-list.is-empty { min-height: 0; border: 0; }
.directory-space { position: relative; }
.directory-entry { position: absolute; inset: 0 0 auto; height: 64px; display: flex; align-items: center; gap: 10px; padding: 8px 10px; border-bottom: 1px solid var(--reader-border, var(--line)); cursor: pointer; }
.chapter-index { flex: 0 0 34px; font-size: 12px; font-variant-numeric: tabular-nums; color: var(--reader-muted, var(--muted)); }
.chapter-title { min-width: 0; flex: 1; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; overflow-wrap: anywhere; font-size: 14px; line-height: 22px; }
.chapter-current { flex: 0 0 auto; font-size: 11px; color: var(--reader-title, var(--green)); }
.directory-entry.current { color: var(--reader-title, var(--green)); background: var(--reader-soft, var(--soft)); box-shadow: inset 3px 0 var(--reader-accent, var(--green)); font-weight: 650; }
.directory-entry:hover { background: var(--reader-soft, var(--soft)); }
.directory-list:focus-visible .directory-entry.active { outline: 2px solid var(--reader-accent, var(--green)); outline-offset: -3px; }
.directory-pages { flex-shrink: 0; padding-top: 14px; }
@media (max-height: 500px) { .directory-tools { padding-block: 0; }.directory-pages { padding-top: 6px; } }
</style>
