<script setup lang="ts">
import { onBeforeUnmount, onMounted, shallowRef } from 'vue'
import { useTheme, type ThemeId } from '../composables/useTheme'
import AppIcon from './ui/AppIcon.vue'

const { themeId, currentTheme, themes, setTheme } = useTheme()
const open = shallowRef(false)
const rootEl = shallowRef<HTMLElement | null>(null)
const triggerEl = shallowRef<HTMLButtonElement | null>(null)

function toggle() {
  open.value = !open.value
}

function choose(id: ThemeId) {
  setTheme(id)
  open.value = false
  triggerEl.value?.focus()
}

function handlePointerDown(event: PointerEvent) {
  if (!open.value || !rootEl.value) return
  if (event.target instanceof Node && !rootEl.value.contains(event.target)) {
    open.value = false
  }
}

function handleKeyDown(event: KeyboardEvent) {
  if (open.value && event.key === 'Escape') {
    event.preventDefault()
    open.value = false
    triggerEl.value?.focus()
  }
}

onMounted(() => {
  document.addEventListener('pointerdown', handlePointerDown)
  document.addEventListener('keydown', handleKeyDown)
})

onBeforeUnmount(() => {
  document.removeEventListener('pointerdown', handlePointerDown)
  document.removeEventListener('keydown', handleKeyDown)
})
</script>

<template>
  <div ref="rootEl" class="theme-switcher">
    <button
      ref="triggerEl"
      type="button"
      class="theme-trigger"
      aria-haspopup="menu"
      :aria-expanded="open"
      aria-label="切换配色主题"
      :title="`当前主题：${currentTheme.name}`"
      @click="toggle"
    >
      <AppIcon name="palette" />
      <span class="theme-trigger-label">界面配色</span>
    </button>
    <div v-if="open" class="theme-menu" role="menu" aria-label="配色主题">
      <div class="theme-menu-head">界面配色</div>
      <button
        v-for="item in themes"
        :key="item.id"
        type="button"
        role="menuitemradio"
        class="theme-option"
        :aria-checked="item.id === themeId"
        @click="choose(item.id)"
      >
        <span class="theme-swatch" :data-swatch="item.id" aria-hidden="true" />
        <span>{{ item.name }}</span>
        <AppIcon v-if="item.id === themeId" name="check" class="theme-check" />
      </button>
    </div>
  </div>
</template>

<style scoped>
.theme-switcher { position: relative; }
.theme-trigger,.theme-option {
  display: flex; align-items: center; width: 100%; min-height: 42px; gap: 12px;
  border: none; background: none; color: var(--ink); font-size: 14px;
  padding: 8px 12px; border-radius: var(--radius-sm);
}
.theme-trigger:hover,.theme-option:hover { background: var(--subtle-hover); }
.theme-option[aria-checked=true] { color: var(--accent); background: var(--accent-soft); }
.theme-menu {
  position: absolute; bottom: 100%; left: 0; z-index: 40; width: 184px;
  max-height: calc(100dvh - 120px); overflow-y: auto;
  padding: 8px; border: 1px solid var(--line); border-radius: 10px;
  background: var(--surface); box-shadow: 0 8px 26px #22112012;
}
.theme-menu-head { font-weight: 600; padding: 8px 12px; }
.theme-check { margin-left: auto; }
.theme-swatch { width: 14px; height: 14px; border-radius: 50%; }
[data-swatch=mulberry] { background: #803b5a; }
[data-swatch=graphite] { background: #18181b; }
[data-swatch=pine] { background: #28604f; }
[data-swatch=cobalt] { background: #2b59c3; }
[data-swatch=editorial-ink] { background: #1c1b18; }
[data-swatch=nordic-slate] { background: #355c7d; }
[data-swatch=terracotta] { background: #a85532; }
[data-swatch=iris] { background: #5b4bc4; }
@media (max-width: 880px) {
  .theme-menu { top: 100%; bottom: auto; left: auto; right: -56px; }
  .theme-trigger-label { display: none; }
  .theme-trigger { min-width: 44px; justify-content: center; }
}
</style>
