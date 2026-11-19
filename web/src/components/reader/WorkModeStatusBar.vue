<script setup lang="ts">
defineProps<{ page: number; pages: number; words: number }>()
</script>

<template>
  <footer class="work-status" aria-label="Word 状态栏">
    <span>第 {{ page }} 页，共 {{ pages }} 页</span>
    <span>字数：{{ words }}</span>
    <span class="work-lang">中文(中国)</span>
    <span class="work-status-spacer" />
    <span class="work-zoom">－　100%　＋</span>
    <span class="work-proof" title="退出搬砖模式（Esc）" aria-hidden="true">✓</span>
  </footer>
</template>

<style scoped>
.work-status { flex: none; display: flex; align-items: center; gap: 18px; height: 24px; padding: 0 14px; background: #2b579a; color: #ffffffe6; font: 11.5px 'Segoe UI', 'Microsoft YaHei', sans-serif; white-space: nowrap; overflow: hidden; user-select: none; }
.work-status-spacer { margin-left: auto; }
.work-zoom { letter-spacing: 1px; opacity: .92; }
.work-proof { display: grid; place-items: center; width: 18px; height: 18px; border-radius: 50%; background: #ffffff26; font-size: 10px; }
@media (max-width: 560px) { .work-lang, .work-zoom { display: none; } .work-status { gap: 12px; } }
</style>
