<script setup lang="ts">
import { onMounted, onBeforeUnmount, useId, useTemplateRef } from 'vue'
import AppIcon from '../ui/AppIcon.vue'
defineProps<{ title: string; directory?: boolean }>()
const emit = defineEmits<{ close: [] }>()
const dialog = useTemplateRef<HTMLDialogElement>('dialog')
const titleId = useId()
onMounted(() => dialog.value?.showModal())
onBeforeUnmount(() => dialog.value?.close())
</script>

<template>
  <dialog ref="dialog" class="reader-dialog" :class="{ 'is-directory': directory }" :aria-labelledby="titleId" @close="emit('close')" @cancel.prevent="emit('close')">
    <header class="reader-dialog-heading"><h2 :id="titleId">{{ title }}</h2><button class="icon-button" aria-label="关闭" autofocus @click="emit('close')"><AppIcon name="close" /></button></header>
    <div class="reader-dialog-content"><slot /></div>
  </dialog>
</template>

<style scoped>
.reader-dialog { width: min(560px, calc(100vw - 32px)); max-height: calc(100dvh - 32px); border: 1px solid var(--reader-border); border-radius: var(--radius); padding: 0; background: var(--reader-paper); color: var(--reader-text); box-shadow: 0 20px 60px rgba(16, 24, 32, .25); }
.reader-dialog[open] { display: flex; flex-direction: column; }
.reader-dialog.is-directory { height: min(760px, calc(100dvh - 32px)); }
.reader-dialog::backdrop { background: #10182088; }
.reader-dialog-heading { display: flex; justify-content: space-between; align-items: center; gap: 16px; flex-shrink: 0; padding: 12px 16px 8px 24px; }
.reader-dialog-heading h2 { margin: 0; font: 650 21px var(--sans); }
.reader-dialog .icon-button:hover { background: var(--reader-soft); }
.reader-dialog-content { min-height: 0; overflow-y: auto; padding: 8px 24px 24px; }
.is-directory .reader-dialog-content { flex: 1; overflow: hidden; }
@media (max-width: 600px), (max-width: 1024px) and (max-height: 500px) {
  .reader-dialog { width: calc(100vw - 24px); }
  .reader-dialog.is-directory { inset: 0; margin: 0; width: 100%; max-width: none; height: 100dvh; max-height: none; border: 0; border-radius: 0; }
  .reader-dialog-heading { padding: max(8px, env(safe-area-inset-top)) 8px 4px 16px; }
  .reader-dialog-content { padding: 8px 16px max(16px, env(safe-area-inset-bottom)); }
}
</style>
