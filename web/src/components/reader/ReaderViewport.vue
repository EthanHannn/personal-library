<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, shallowRef, useTemplateRef, watch } from 'vue'
import type { Position } from '../../api'
import { positionAt } from '../../reader/text'
import type { Paragraph } from '../../reader/text'
import { lineHeights, pageWidths } from '../../reader/themes'
import type { Preferences } from '../../reader/themes'

const props = defineProps<{ paragraphs: Paragraph[]; title: string; heading?: string; documentTitle?: string; documentMeta?: string; variant?: 'reader' | 'work'; fontSize: number; colorize: boolean; highlightRange: { start: number; end: number } | null; lineHeight?: Preferences['lineHeight']; pageWidth?: Preferences['pageWidth']; fontFamily?: Preferences['fontFamily']; hasMore: boolean; startsMidChapter?: boolean; loading: boolean; previous?: number | null; next?: number | null; blocked?: boolean }>()
const emit = defineEmits<{ position: [position: Position]; more: []; visible: [index: number]; navigate: [chapter: number]; 'restart-chapter': []; 'toggle-chrome': [] }>()
const scroller = useTemplateRef<HTMLDivElement>('scroller')
const restoring = shallowRef(false)
const paperFontSize = computed(() => props.variant === 'work' ? Math.min(18, Math.max(14, Math.round(props.fontSize * 0.82))) : props.fontSize)
const headingParagraph = computed(() => {
  const first = props.paragraphs[0]
  return first && first.start === 0 && first.block.blockStart === first.block.chapterStart && first.text.replace(/\r$/, '') === props.title ? first : null
})
const bodyParagraphs = computed(() => props.paragraphs.map((paragraph, index) => ({ paragraph, index })).filter(({ index }) => index !== 0 || !headingParagraph.value))
let timer = 0
let nodes: HTMLElement[] = []
let restoreRevision = 0
let pointerStart: { x: number; y: number } | null = null
let dragged = false
function collectNodes() {
  nodes = Array.from(scroller.value?.querySelectorAll<HTMLElement>('[data-paragraph]') ?? [])
}
onMounted(collectNodes)
watch(() => props.paragraphs, collectNodes, { flush: 'post' })

function visibleIndex() {
  const top = (scroller.value?.getBoundingClientRect().top ?? 0) + 24
  let low = 0; let high = nodes.length - 1
  while (low < high) { const middle = Math.floor((low + high) / 2); if (nodes[middle].getBoundingClientRect().bottom <= top) low = middle + 1; else high = middle }
  return low
}

function capture(): Position | null {
  const index = visibleIndex()
  const node = nodes[index]; const p = props.paragraphs[index]
  if (!node || !p || !scroller.value) return null
  const top = scroller.value.getBoundingClientRect().top + 24
  let character = 0
  if (node.getBoundingClientRect().top < top) {
    // 设置抽屉开启时，仍以底下正文的文字几何位置定位。
    let low = 0; let high = Array.from(p.text).length
    while (low < high) {
      const middle = Math.floor((low + high) / 2)
      const rect = point(node, middle)?.getBoundingClientRect()
      if (rect && rect.bottom < top) low = middle + 1
      else high = middle
    }
    character = low
  }
  emit('visible', index)
  return positionAt(p, character)
}

function report() {
  if (restoring.value) return
  clearTimeout(timer)
  timer = window.setTimeout(() => {
    if (restoring.value) return
    const position = capture()
    if (position) emit('position', position)
  }, 120)
}

function point(node: HTMLElement, character: number): Range | null {
  const walker = document.createTreeWalker(node, NodeFilter.SHOW_TEXT)
  let text: Node | null
  let remaining = character
  while ((text = walker.nextNode())) {
    const chars = Array.from(text.textContent ?? '')
    if (remaining <= chars.length) {
      const offset = chars.slice(0, remaining).join('').length
      const range = document.createRange()
      range.setStart(text, offset)
      range.setEnd(text, Math.min((text.textContent ?? '').length, offset + (chars[remaining]?.length ?? 0)))
      return range
    }
    remaining -= chars.length
  }
  return null
}

async function restore(position: Position | null): Promise<boolean> {
  const revision = ++restoreRevision
  restoring.value = true; clearTimeout(timer)
  await nextTick()
  if (revision !== restoreRevision) return false
  collectNodes()
  let index = 0; let character = 0
  if (position?.anchor) {
    index = props.paragraphs.findIndex(p => p.block.blockToken === position.anchor!.block && p.start === position.anchor!.paragraph)
    character = position.anchor.character
    if (index < 0) { restoring.value = false; return false }
  } else if (position && props.paragraphs.length) {
    const first = props.paragraphs[0]
    const b = first.block
    const target = Math.max(0, (position.percent * (b.chapterEnd - b.chapterStart) + b.chapterStart - b.blockStart) / (b.blockEnd - b.blockStart) * first.blockLength)
    for (let i = 0; i < props.paragraphs.length; i++) { if (props.paragraphs[i].start <= target) index = i }
    character = Math.min(Array.from(props.paragraphs[index].text).length, Math.max(0, Math.floor(target) - props.paragraphs[index].start))
  }
  const container = scroller.value
  if (container && nodes[index]) {
    if (!position) container.scrollTop = 0
    else {
      const rect = point(nodes[index], character)?.getBoundingClientRect() ?? nodes[index].getBoundingClientRect()
      container.scrollTop += rect.top - container.getBoundingClientRect().top - 24
    }
  }
  await new Promise<void>(resolve => requestAnimationFrame(() => resolve()))
  if (revision === restoreRevision) restoring.value = false
  return true
}

function follow(index: number) {
  const node = nodes[index]
  const container = scroller.value
  if (!node || !container || restoring.value) return
  const bounds = container.getBoundingClientRect()
  let top = bounds.top
  let bottom = bounds.bottom
  const overlays = container.closest('.reader-session')?.querySelectorAll<HTMLElement>('[data-reader-cover]:not([inert])')
  for (const overlay of overlays ?? []) {
    if (!overlay.getClientRects().length) continue
    const rect = overlay.getBoundingClientRect()
    if (overlay.dataset.readerCover === 'top') top = Math.max(top, rect.bottom)
    else bottom = Math.min(bottom, rect.top)
  }
  top += 24
  bottom -= 24
  if (bottom <= top) return
  const rect = node.getBoundingClientRect()
  if (rect.top >= top && (rect.bottom <= bottom || rect.height > bottom - top) && rect.top < bottom) return
  const behavior = window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth'
  container.scrollTo({ top: container.scrollTop + rect.top - top, behavior })
}

function pointerDown(event: PointerEvent) {
  if (!event.isPrimary || event.button !== 0) return
  pointerStart = { x: event.clientX, y: event.clientY }
  dragged = false
}

function pointerMove(event: PointerEvent) {
  if (pointerStart && Math.hypot(event.clientX - pointerStart.x, event.clientY - pointerStart.y) > 6) dragged = true
}

function pointerUp(event: PointerEvent) {
  pointerMove(event)
  pointerStart = null
}

function onCanvasClick(event: MouseEvent) {
  if (props.variant === 'work' || dragged || window.getSelection?.()?.toString()) return
  const target = event.target
  if (!(target instanceof Element) || !target.closest('.reader-paper') ||
    target.closest('button, a, input, select, textarea, label, summary, [contenteditable], [role="button"], [role="link"]')) return
  emit('toggle-chrome')
}

function highlighted(index: number) {
  const range = props.highlightRange
  return !!range && index >= range.start && index <= range.end
}

defineExpose({ capture, restore, follow })
onBeforeUnmount(() => clearTimeout(timer))
</script>

<template>
  <div ref="scroller" class="reader-scroll" :class="{ 'work-canvas': variant === 'work' }" role="region" tabindex="0" aria-label="小说正文" @scroll.passive="report" @pointerdown="pointerDown" @pointermove.passive="pointerMove" @pointerup="pointerUp" @pointercancel="pointerStart = null; dragged = true" @click="onCanvasClick">
    <article class="reader-paper" :class="{ colorized: colorize && variant !== 'work', 'work-page': variant === 'work' }" :style="{ fontSize: `${paperFontSize}px`, '--paper-width': `${pageWidths[pageWidth ?? 'medium']}px`,
      '--paper-line-height': lineHeights[lineHeight ?? 'normal'], '--paper-font': fontFamily === 'sans' ? 'var(--sans)' : 'var(--serif)' }">
      <div v-if="variant === 'work'" class="work-doc-head">
        <p class="work-doc-kicker">综合管理部 · 内部资料</p>
        <div class="work-doc-title">{{ documentTitle }}</div>
        <p class="work-doc-meta">{{ documentMeta }}</p>
      </div>
      <header class="reader-chapter-heading" :class="{ 'work-section-heading': variant === 'work' }"><h1 class="reader-chapter-title" :data-paragraph="headingParagraph?.id" :class="{ speaking: !!headingParagraph && highlighted(0) }">{{ heading ?? title }}</h1></header>
      <div v-if="startsMidChapter" class="reader-block-start">
        <span class="reader-muted">已定位到本章后段内容</span>
        <button type="button" class="reader-button" :disabled="loading || blocked" @click="emit('restart-chapter')">从本章开头阅读</button>
      </div>
      <p v-for="{ paragraph, index } in bodyParagraphs" :key="paragraph.id" :data-paragraph="paragraph.id" class="reader-paragraph" :class="{ speaking: highlighted(index) }">
        <span v-for="(token, tokenIndex) in paragraph.tokens" :key="tokenIndex" :class="`token-${token.kind}`">{{ token.text }}</span>
      </p>
      <div class="reader-block-end">
        <button v-if="hasMore" class="reader-button" :disabled="loading" @click="emit('more')">{{ loading ? '正在加载…' : variant === 'work' ? '继续阅读' : '继续本章' }}</button>
        <template v-else>
          <p class="reader-muted">{{ variant === 'work' ? '—— 本节完 ——' : '本章结束' }}</p>
          <div v-if="variant !== 'work' && ((previous !== null && previous !== undefined) || (next !== null && next !== undefined))" class="reader-end-nav">
            <button v-if="previous !== null && previous !== undefined" type="button" class="reader-button" :disabled="blocked" @click="emit('navigate', previous)">上一章</button>
            <button v-if="next !== null && next !== undefined" type="button" class="reader-button primary" :disabled="blocked" @click="emit('navigate', next)">下一章</button>
          </div>
        </template>
      </div>
    </article>
  </div>
</template>

<style scoped>
.reader-scroll { flex: 1; min-height: 0; overflow: auto; overscroll-behavior: contain; scrollbar-color: var(--reader-border) var(--reader-shell); }
.reader-paper { max-width: var(--paper-width, 820px); min-height: 100%; margin: auto; padding: calc(var(--reader-top-extent) + 48px) 54px calc(var(--reader-bottom-extent) + 100px); background: var(--reader-paper); font-family: var(--paper-font, var(--serif)); line-height: var(--paper-line-height, 2); }
.reader-chapter-heading { border-bottom: 1px solid var(--reader-border); padding-bottom: 20px; margin-bottom: 32px; }
.reader-chapter-title { color: var(--reader-title); font-size: 1.5em; }
.reader-block-start { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 10px; margin: -12px 0 24px; padding: 10px 14px; border: 1px solid var(--reader-border); border-radius: var(--radius-sm); background: var(--reader-soft); font: 13px var(--sans); }
.reader-block-start .reader-button { min-height: 36px; padding: 6px 12px; font-size: 13px; }
.reader-paragraph { margin: 0 0 1em; white-space: pre-wrap; overflow-wrap: anywhere; scroll-margin-top: 24px; }
.reader-paragraph.speaking, .reader-chapter-title.speaking { background: var(--reader-soft); outline: 2px solid var(--reader-border); border-radius: 3px; }
.reader-paper ::selection { color: var(--reader-paper); background: var(--reader-accent); }
.reader-block-end { text-align: center; margin-top: 40px; font: 14px var(--sans); }
.reader-end-nav { display: flex; justify-content: center; gap: 12px; margin-top: 14px; }
.colorized .token-quote { color: var(--reader-quote); }.colorized .token-bracket { color: var(--reader-bracket); }.colorized .token-punctuation { color: var(--reader-punctuation); }.colorized .token-marker { color: var(--reader-marker); }.colorized .token-number { color: var(--reader-number); }.colorized .token-english { color: var(--reader-english); }

/* 搬砖模式：Word 白纸页面 */
.reader-scroll.work-canvas { padding: 28px 24px 72px; background: #e6e6e6; scrollbar-color: #b9b9b9 #e6e6e6; }
.reader-paper.work-page { width: min(816px, 100%); max-width: 816px; min-height: 1056px; padding: 84px 96px 96px; background: #ffffff; box-shadow: 0 1px 4px rgba(0, 0, 0, .2); font-family: 'Times New Roman', 'SimSun', '宋体', serif; line-height: 1.75; color: #1f1f1f; }
.work-doc-head { margin: 0 0 30px; text-align: center; }
.work-doc-kicker { margin: 0 0 8px; color: #8c8c8c; font: 11px 'Microsoft YaHei', 'PingFang SC', sans-serif; letter-spacing: 3px; }
.work-doc-title { color: #171717; font: 700 24px/1.55 'Microsoft YaHei', '黑体', 'SimHei', sans-serif; letter-spacing: 2px; }
.work-doc-meta { margin: 10px 0 0; padding-bottom: 16px; border-bottom: 1px solid #dcdcdc; color: #7b7b7b; font: 12px 'Microsoft YaHei', 'PingFang SC', sans-serif; }
.work-section-heading { margin-bottom: 18px; padding-bottom: 0; border-bottom: 0; }
.work-page .reader-chapter-title { color: #171717; font: 700 17px/1.7 'Microsoft YaHei', '黑体', 'SimHei', sans-serif; }
.work-page .reader-paragraph { margin-bottom: .6em; line-height: 1.8; text-align: justify; }
.work-page ::selection { color: #fff; background: #2b579a; }
.work-page .reader-block-end { margin-top: 34px; color: #9a9a9a; font: 12px 'Microsoft YaHei', sans-serif; }
.work-page .reader-block-end .reader-button { min-height: 32px; padding: 4px 14px; border-color: #d5d5d5; background: #f4f4f4; color: #555; font: 12px 'Microsoft YaHei', sans-serif; }
@media (max-width: 760px) { .reader-scroll.work-canvas { padding: 14px 8px 40px; } .reader-paper.work-page { min-height: 0; padding: 44px 28px 60px; } .work-doc-title { font-size: 20px; } }
@media (max-width: 600px) { .reader-paper:not(.work-page) { padding-top: calc(var(--reader-top-extent) + 30px); padding-inline: 22px; } }
</style>
