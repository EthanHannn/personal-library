<script setup lang="ts" generic="T extends string">
import { useId, useTemplateRef } from 'vue'

const props = defineProps<{
  label: string
  options: { value: T; label: string; count?: number }[]
  active: string
  panel: string
}>()
const emit = defineEmits<{ select: [value: T] }>()
const list = useTemplateRef<HTMLElement>('list')
const id = useId()
function navigate(event: KeyboardEvent, index: number) {
  if (event.ctrlKey || event.metaKey || event.altKey) return
  const n = props.options.length
  const next = { ArrowLeft: (index + n - 1) % n, ArrowRight: (index + 1) % n, Home: 0, End: n - 1 }[event.key]
  if (next === undefined) return
  event.preventDefault()
  list.value?.querySelectorAll('button')[next]?.focus()
  emit('select', props.options[next].value)
}
</script>

<template>
  <div ref="list" class="segmented" role="tablist" :aria-label="label">
    <button v-for="(item, index) in options" :id="id + '-' + index" :key="item.value" type="button"
      class="segmented-item" role="tab" :aria-selected="active === item.value" :aria-controls="panel"
      :tabindex="active === item.value ? 0 : -1" @click="emit('select', item.value)" @keydown="navigate($event, index)">
      <span>{{ item.label }}</span>
      <span v-if="item.count != null" class="tab-count tabular">{{ item.count.toLocaleString() }}</span>
    </button>
  </div>
</template>

<style scoped>
.segmented { flex-wrap: nowrap; }
.tab-count { font-size: 11.5px; color: var(--muted); font-weight: 400; }
.segmented-item[aria-selected=true] .tab-count { color: var(--accent); font-weight: 600; }
</style>
