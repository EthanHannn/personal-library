<script setup lang="ts">
import { shallowRef } from 'vue'

const props = defineProps<{ label: string; accept: string; disabled: boolean }>()
const emit = defineEmits<{ select: [file: File] }>()
const dragging = shallowRef(false)

function choose(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (file && !props.disabled) emit('select', file)
}

function drop(event: DragEvent) {
  dragging.value = false
  const file = event.dataTransfer?.files[0]
  if (file && !props.disabled) emit('select', file)
}
</script>

<template>
  <div class="dropzone" :data-dragging="dragging && !disabled"
    @dragover.prevent="dragging = !disabled" @dragleave="dragging = false" @drop.prevent="drop">
    <input type="file" :accept="accept" :disabled="disabled" :aria-label="label" @change="choose">
    <slot />
  </div>
</template>
