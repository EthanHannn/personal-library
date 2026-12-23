<script setup lang="ts">
withDefaults(defineProps<{ pending: boolean; disabled?: boolean; pendingLabel?: string }>(), {
  pendingLabel: '正在创建…',
})
</script>

<template>
  <button type="submit" class="button" :disabled="pending || disabled" :aria-busy="pending">
    <template v-if="pending">{{ pendingLabel }}</template>
    <slot v-else />
  </button>
</template>
