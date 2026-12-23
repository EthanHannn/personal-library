<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
const props = defineProps<{ title: string; src?: string; eager?: boolean }>()
const variant = computed(() => Array.from(props.title).reduce((sum, char) => sum + char.codePointAt(0)!, 0) % 3)
const failed = shallowRef(false)
watch(() => props.src, () => { failed.value = false })
</script>

<template>
  <div class="book-cover" aria-hidden="true"><img v-if="src && !failed" :src="src" alt="" :loading="eager ? 'eager' : 'lazy'" decoding="async" @error="failed = true"><span v-else :data-paper="variant">{{ Array.from(title).slice(0, 12).join('') }}</span></div>
</template>

<style scoped>
.book-cover img { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; }
.book-cover { position: relative; width: 100%; aspect-ratio: 5 / 7; container-type: inline-size; border-radius: 2px 5px 5px 2px; overflow: hidden; }
.book-cover span {
  position: absolute; inset: 0; display: grid; place-content: center;
  padding: 8% 10% 8% 14%; writing-mode: vertical-rl;
  font: 600 clamp(12px, 19cqw, 29px)/1.45 var(--serif);
  letter-spacing: .06em; overflow-wrap: anywhere; text-wrap: balance;
  background: color-mix(in srgb, var(--accent) 13%, var(--paper)); color: var(--accent);
}
.book-cover span::before { content: ''; position: absolute; inset: 0 auto 0 6%; width: 1px; background: currentColor; opacity: .2; }
.book-cover span[data-paper="1"] { background: color-mix(in srgb, var(--ink) 7%, var(--paper)); color: var(--ink); }
.book-cover span[data-paper="2"] { background: color-mix(in srgb, var(--ink) 35%, var(--accent)); color: white; }
</style>
