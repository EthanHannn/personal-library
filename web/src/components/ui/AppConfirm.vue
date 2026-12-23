<script setup lang="ts">
import { onBeforeUnmount, onMounted, useId, useTemplateRef } from 'vue'

defineProps<{ title: string; detail: string; action: string; danger?: boolean }>()
const emit = defineEmits<{ accept: []; cancel: [] }>()
const dialog = useTemplateRef<HTMLDialogElement>('dialog')
const id = useId()
onMounted(() => dialog.value?.showModal())
onBeforeUnmount(() => dialog.value?.close())
</script>

<template>
  <dialog ref="dialog" class="interaction-confirm" :aria-labelledby="id" :aria-describedby="id + '-detail'" @cancel.prevent="emit('cancel')">
    <h2 :id="id">{{ title }}</h2>
    <p :id="id + '-detail'">{{ detail }}</p>
    <div class="interaction-actions">
      <button type="button" class="secondary-button" autofocus @click="emit('cancel')">取消</button>
      <button type="button" :class="danger ? 'secondary-button danger-button' : 'primary-button'" @click="emit('accept')">{{ action }}</button>
    </div>
  </dialog>
</template>
