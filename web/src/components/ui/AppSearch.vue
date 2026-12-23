<script setup lang="ts">
import { useTemplateRef } from 'vue'
import AppIcon from './AppIcon.vue'

withDefaults(defineProps<{
  id: string
  label: string
  placeholder: string
  maxLength?: number
  visibleLabel?: boolean
}>(), { maxLength: 100 })
const value = defineModel<string>({ required: true })
const field = useTemplateRef<HTMLInputElement>('field')

defineExpose({
  focus: () => field.value?.focus(),
  blur: () => field.value?.blur(),
  isFocused: () => document.activeElement === field.value,
})
</script>

<template>
  <div>
    <label :class="{ 'sr-only': !visibleLabel }" :for="id">{{ label }}</label>
    <div class="control-search">
      <AppIcon name="search" />
      <input :id="id" ref="field" v-model="value" type="search" :maxlength="maxLength"
        :placeholder="placeholder" autocomplete="off" spellcheck="false" />
      <slot />
    </div>
  </div>
</template>
