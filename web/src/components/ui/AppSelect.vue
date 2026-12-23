<script setup lang="ts">
import AppIcon from './AppIcon.vue'

defineOptions({ inheritAttrs: false })
defineProps<{ variant?: 'field' | 'toolbar' }>()
const value = defineModel<string>({ required: true })
</script>

<template>
  <span class="app-select" :class="{ toolbar: variant === 'toolbar' }">
    <select v-bind="$attrs" v-model="value"><slot /></select>
    <AppIcon name="chevron-down" />
  </span>
</template>

<style scoped>
.app-select { position: relative; display: inline-grid; min-width: 0; }
select {
  appearance: none; width: 100%; min-width: 0; min-height: 42px;
  padding: 8px 38px 8px 12px; border: 1px solid var(--line); border-radius: var(--radius-sm);
  background: var(--surface); color: var(--ink); font: 14px/1.5 var(--sans);
  text-overflow: ellipsis; cursor: pointer;
}
.app-icon { position: absolute; inset-inline-end: 12px; top: 50%; transform: translateY(-50%); width: 16px; height: 16px; color: var(--muted); pointer-events: none; }
.toolbar select { min-height: 38px; padding-block: 6px; border-color: transparent; background: transparent; }
.toolbar select:hover { background: var(--subtle); }
select:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }
.toolbar select:focus-visible { outline: none; box-shadow: inset 0 -2px var(--accent); }
select:disabled { opacity: .6; cursor: default; }
@media (max-width: 760px) {
  select { font-size: 16px; min-height: 44px; }
  .toolbar select { min-height: 44px; }
}
@media (forced-colors: active) {
  select { appearance: auto; padding-inline-end: 8px; }
  .app-icon { display: none; }
  .toolbar select:focus-visible { outline: 2px solid Highlight; }
}
</style>
