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
      <span class="theme-trigger-dot" :data-swatch="themeId" aria-hidden="true" />
      <span class="theme-trigger-label">主题</span>
    </button>
    <div v-if="open" class="theme-menu" role="menu" aria-label="配色主题">
      <div class="theme-menu-head">界面配色（双站同步）</div>
      <button
        v-for="item in themes"
        :key="item.id"
        type="button"
        role="menuitemradio"
        class="theme-option"
        :aria-checked="item.id === themeId"
        @click="choose(item.id)"
      >
        <span class="theme-swatches" aria-hidden="true">
          <span class="theme-swatch" :data-swatch="item.id" />
          <span class="theme-banner-swatch" :data-banner-swatch="item.id" />
        </span>
        <span class="theme-option-copy">
          <span class="theme-option-name">{{ item.name }}</span>
          <span class="theme-option-tag">{{ item.tagline }}</span>
        </span>
        <AppIcon v-if="item.id === themeId" name="check" class="theme-check" />
      </button>
    </div>
  </div>
</template>

<style scoped>
.theme-switcher {
  position: relative;
  display: inline-flex;
  align-items: center;
}
.theme-trigger {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 44px;
  padding: 6px 11px;
  border: 1px solid transparent;
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--muted);
  font-size: 13px;
  font-weight: 500;
  transition: color .15s, background-color .15s, border-color .15s;
}
.theme-trigger:hover,
.theme-trigger[aria-expanded=true] {
  color: var(--accent);
  background: var(--accent-soft);
}
.theme-trigger .app-icon {
  width: 17px;
  height: 17px;
}
.theme-trigger-dot {
  width: 9px;
  height: 9px;
  border-radius: 999px;
  border: 1px solid rgba(0, 0, 0, .14);
  flex-shrink: 0;
}
.theme-menu {
  position: absolute;
  top: calc(100% + 8px);
  right: 0;
  z-index: 40;
  width: 248px;
  padding: 6px;
  border-radius: 14px;
  background: var(--surface);
  border: 1px solid var(--line);
  box-shadow: 0 12px 32px -8px rgba(21, 25, 34, .18), 0 2px 6px rgba(21, 25, 34, .06);
}
.theme-menu-head {
  padding: 6px 10px 6px;
  font-size: 11px;
  font-weight: 600;
  color: var(--muted);
}
.theme-option {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 10px;
  border: 0;
  border-radius: 10px;
  background: transparent;
  color: var(--ink);
  text-align: left;
  transition: background-color .12s;
}
.theme-option:hover {
  background: var(--subtle);
}
.theme-option[aria-checked=true] {
  background: var(--accent-soft);
}
.theme-swatches {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  flex-shrink: 0;
}
.theme-swatch,
.theme-banner-swatch {
  width: 13px;
  height: 13px;
  border-radius: 999px;
  border: 1px solid rgba(0, 0, 0, .12);
}
.theme-banner-swatch {
  border-radius: 4px;
}
.theme-option-copy {
  min-width: 0;
  flex: 1;
  display: flex;
  flex-direction: column;
}
.theme-option-name {
  font-size: 13px;
  font-weight: 600;
  color: var(--ink);
  line-height: 1.3;
}
.theme-option-tag {
  font-size: 11px;
  color: var(--muted);
  line-height: 1.3;
}
.theme-check {
  width: 16px;
  height: 16px;
  color: var(--accent);
  flex-shrink: 0;
}

[data-swatch=cobalt] { background: #2b59c3; }
[data-swatch=editorial-ink] { background: #1c1b18; }
[data-swatch=nordic-slate] { background: #355c7d; }
[data-swatch=terracotta] { background: #a85532; }
[data-swatch=iris] { background: #5b4bc4; }
[data-swatch=pine] { background: #1f6e5c; }

[data-banner-swatch=cobalt] { background: #edf2fc; }
[data-banner-swatch=editorial-ink] { background: #f4efe6; }
[data-banner-swatch=nordic-slate] { background: #eaf1f7; }
[data-banner-swatch=terracotta] { background: #f6ece1; }
[data-banner-swatch=iris] { background: #efedfb; }
[data-banner-swatch=pine] { background: #1f6e5c; }

@media (max-width: 760px) {
  .theme-trigger {
    padding: 6px 9px;
  }
  .theme-trigger-label {
    display: none;
  }
  .theme-menu {
    right: -8px;
  }
}
</style>
