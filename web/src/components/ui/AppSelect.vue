<script setup lang="ts" generic="T extends string | number | boolean">
defineOptions({ inheritAttrs: false })
defineProps<{ variant?: 'field' | 'toolbar' }>()
const value = defineModel<T>({ required: true })
</script>

<template>
  <span class="app-select" :class="{ toolbar: variant === 'toolbar' }">
    <select v-bind="$attrs" v-model="value"><slot /></select>
  </span>
</template>
