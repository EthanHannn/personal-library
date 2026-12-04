<script setup lang="ts">
import { nextTick, onMounted, onBeforeUnmount, useId, useTemplateRef } from 'vue'
import AppIcon from '../ui/AppIcon.vue'

const props = defineProps<{ title: string; variant?: 'sheet' | 'drawer-left'; returnFocus?: HTMLElement | null }>()
const emit = defineEmits<{ close: [] }>()
const dialog = useTemplateRef<HTMLDialogElement>('dialog')
const titleId = useId()
const trigger = props.returnFocus ?? document.activeElement
let backdropDown = false

function outside(event: MouseEvent) {
  if (!dialog.value || event.target !== dialog.value) return false
  const { left, right, top, bottom } = dialog.value.getBoundingClientRect()
  return event.clientX < left || event.clientX >= right || event.clientY < top || event.clientY >= bottom
}

function pointerDown(event: PointerEvent) {
  backdropDown = event.button === 0 && outside(event)
}

function backdropClick(event: MouseEvent) {
  const shouldClose = backdropDown && outside(event)
  backdropDown = false
  if (shouldClose) emit('close')
}

onMounted(() => dialog.value?.showModal())
onBeforeUnmount(() => {
  dialog.value?.close()
  void nextTick(() => {
    if (trigger instanceof HTMLElement && trigger.isConnected) trigger.focus({ preventScroll: true })
  })
})
</script>

<template>
  <dialog ref="dialog" class="reader-dialog" :class="{ 'drawer-left': variant === 'drawer-left' }" :aria-labelledby="titleId"
    @cancel.prevent="emit('close')" @pointerdown="pointerDown" @pointercancel="backdropDown = false" @click="backdropClick">
    <header class="reader-dialog-heading">
      <h2 :id="titleId">{{ title }}</h2>
      <button type="button" class="icon-button" aria-label="关闭" autofocus @click="emit('close')"><AppIcon name="close" /></button>
    </header>
    <div class="reader-dialog-content"><slot /></div>
  </dialog>
</template>

<style scoped>
.reader-dialog {
  --drawer-offset: 20px;
  inset: 0 0 0 auto;
  margin: 0;
  width: min(380px, 100vw);
  max-width: none;
  height: 100dvh;
  max-height: none;
  border: 0;
  padding: 0;
  background: var(--reader-paper);
  color: var(--reader-text);
  box-shadow: 0 8px 32px #0f172026;
}
.reader-dialog[open] { display: flex; flex-direction: column; animation: drawer-in 200ms ease-out; }
.reader-dialog.drawer-left { --drawer-offset: -20px; inset: 0 auto 0 0; width: min(400px, 100vw); }
.reader-dialog::backdrop { background: rgba(15, 23, 32, .18); }
.reader-dialog-heading { display: flex; justify-content: space-between; align-items: center; gap: 16px; flex-shrink: 0; padding: max(12px, env(safe-area-inset-top)) 14px 8px 22px; border-bottom: 1px solid var(--reader-border); }
.reader-dialog-heading h2 { margin: 0; font: 650 21px var(--serif); }
.reader-dialog .icon-button:hover { background: var(--reader-soft); }
.reader-dialog-content { min-height: 0; overflow-y: auto; overscroll-behavior: contain; padding: 16px 20px max(24px, env(safe-area-inset-bottom)); }
.drawer-left .reader-dialog-content { flex: 1; overflow: hidden; }
@keyframes drawer-in { from { opacity: 0; transform: translateX(var(--drawer-offset)); } }
@keyframes sheet-in { from { opacity: 0; transform: translateY(18px); } }
@media (max-width: 600px), (max-width: 1024px) and (max-height: 500px) {
  .reader-dialog, .reader-dialog.drawer-left { inset: auto 0 0; width: 100%; height: auto; max-height: 76dvh; border-radius: 20px 20px 0 0; }
  .reader-dialog.drawer-left { height: 76dvh; }
  .reader-dialog[open] { animation-name: sheet-in; }
  .reader-dialog-heading { padding: 8px 12px 4px 16px; }
  .reader-dialog-content { padding-inline: 16px; }
}
@media (prefers-reduced-motion: reduce) { .reader-dialog[open] { animation: none; } }
</style>
