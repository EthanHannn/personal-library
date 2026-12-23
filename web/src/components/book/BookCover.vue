<script setup lang="ts">
import { shallowRef, watch } from 'vue'
const props = defineProps<{ title: string; src?: string; eager?: boolean }>()
const failed = shallowRef(false)
watch(() => props.src, () => { failed.value = false })
</script>

<template>
  <div class="book-cover" aria-hidden="true"><img v-if="src && !failed" :src="src" alt="" :loading="eager ? 'eager' : 'lazy'" decoding="async" @error="failed = true"><span v-else>{{ title.slice(0, 12) }}</span></div>
</template>

<style scoped>
.book-cover img { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; }
.book-cover { position: relative; width: 100%; aspect-ratio: 5 / 7; container-type: inline-size; border-left: 4px solid var(--accent-hover); border-radius: 2px 6px 6px 2px; background: var(--green); color: var(--paper); font-family: var(--serif); overflow: hidden; }
.book-cover span { position: absolute; top: 6%; bottom: 6%; left: 50%; transform: translateX(-50%); width: 1.6em; writing-mode: vertical-rl; letter-spacing: .06em; font-size: clamp(10px, 23cqw, 18px); line-height: 1.6; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; text-align: center; }
</style>
