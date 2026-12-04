<script setup lang="ts">
import type { TtsStatus } from '../../composables/useGoogleTts'
import AppIcon from '../ui/AppIcon.vue'

defineProps<{ fileName: string; chapter: number; chapterCount: number; previous: number | null; next: number | null; blocked: boolean; ttsStatus: TtsStatus }>()
const emit = defineEmits<{ navigate: [chapter: number]; panel: [name: 'directory' | 'settings', event: MouseEvent]; exit: []; 'toggle-speech': []; 'stop-speech': [] }>()

const tabs = ['文件', '开始', '插入', '绘图', '设计', '布局', '引用', '邮件', '审阅', '视图', '帮助']
const styles = ['正文', '标题 1', '标题 2', '标题 3', '标题']
</script>

<template>
  <header class="work-chrome" aria-label="Word 文档视图">
    <div class="wm-titlebar">
      <div class="wm-qat" aria-hidden="true">
        <span class="wm-logo"><svg viewBox="0 0 32 32"><rect x="1" y="1" width="30" height="30" rx="5" fill="#ffffff"/><rect x="5" y="5" width="22" height="22" rx="3" fill="#185abd"/><path d="M8.5 9.5h3.2l2.2 7.6 2.4-7.6h2.8l2.4 7.6 2.2-7.6h3.2l-3.8 13h-3l-2.3-7.1-2.3 7.1h-3z" fill="#ffffff"/></svg></span>
        <span class="wm-qat-btn">▣</span>
        <span class="wm-qat-btn">↶</span>
        <span class="wm-qat-btn">↷</span>
      </div>
      <div class="wm-doctitle"><span class="wm-filename">{{ fileName }}</span></div>
      <div class="wm-titlebar-right">
        <span class="wm-search" aria-hidden="true"><svg viewBox="0 0 20 20"><circle cx="8.5" cy="8.5" r="5.4" fill="none" stroke="currentColor" stroke-width="1.4"/><path d="m12.6 12.6 3.4 3.4" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"/></svg><span>搜索（Alt+Q）</span></span>
        <span class="wm-account" aria-hidden="true">W</span>
        <span class="wm-window-buttons">
          <button type="button" class="wm-window" tabindex="-1" aria-hidden="true">–</button>
          <button type="button" class="wm-window" tabindex="-1" aria-hidden="true">□</button>
          <button type="button" class="wm-window wm-close" aria-label="关闭并退出搬砖模式" title="退出搬砖模式（Esc）" @click="emit('exit')">×</button>
        </span>
      </div>
    </div>

    <nav class="wm-tabs" aria-label="Word 菜单">
      <span class="wm-file-tab" aria-hidden="true">文件</span>
      <span v-for="(tab, index) in tabs.slice(1)" :key="tab" class="wm-tab" :class="{ active: index === 0 }" aria-hidden="true">{{ tab }}</span>
      <div class="wm-tabs-right" aria-hidden="true"><span>批注</span><span class="wm-share">共享 ▾</span></div>
    </nav>

    <div class="wm-ribbon">
      <div v-if="ttsStatus !== 'idle'" class="wm-group wm-speech-group">
        <div class="wm-row">
          <button type="button" class="wm-nav-btn" :disabled="blocked" @click="emit('toggle-speech')">{{ ttsStatus === 'playing' || ttsStatus === 'loading' ? '暂停' : '继续' }}</button>
          <button type="button" class="wm-nav-btn" @click="emit('stop-speech')">停止</button>
        </div>
        <div class="wm-group-name">朗读</div>
      </div>
      <div class="wm-group">
        <div class="wm-row">
          <span class="wm-btn-lg"><svg viewBox="0 0 24 24"><rect x="6" y="4" width="12" height="17" rx="2" fill="none" stroke="currentColor" stroke-width="1.4"/><path d="M9 3h6v3H9z" fill="currentColor"/><path d="M9 10h6M9 13h6M9 16h4" stroke="currentColor" stroke-width="1.3" stroke-linecap="round"/></svg><span>粘贴 ▾</span></span>
          <span class="wm-minicol"><span class="wm-mini">✂ 剪切</span><span class="wm-mini">▣ 复制</span><span class="wm-mini">✎ 格式刷</span></span>
        </div>
        <div class="wm-group-name">剪贴板</div>
      </div>

      <div class="wm-group">
        <div class="wm-col">
          <div class="wm-row wm-fontrow"><span class="wm-fontbox">宋体 <small>▾</small></span><span class="wm-sizebox">五号 <small>▾</small></span><span class="wm-mini">A⁺</span><span class="wm-mini">A⁻</span></div>
          <div class="wm-row">
            <span class="wm-ic"><b>B</b></span><span class="wm-ic"><i>I</i></span><span class="wm-ic"><u>U</u></span><span class="wm-ic"><s>S</s></span><span class="wm-ic">x²</span><span class="wm-ic wm-color">A<i /></span><span class="wm-ic wm-highlight">▮<i /></span>
          </div>
        </div>
        <div class="wm-group-name">字体</div>
      </div>

      <div class="wm-group">
        <div class="wm-col">
          <div class="wm-row"><span class="wm-ic">≡</span><span class="wm-ic">1≡</span><span class="wm-ic">⇤</span><span class="wm-ic">⇥</span></div>
          <div class="wm-row"><span class="wm-ic wm-on">☰</span><span class="wm-ic">☰<small>中</small></span><span class="wm-ic">☰<small>右</small></span><span class="wm-ic">☰<small>两</small></span></div>
        </div>
        <div class="wm-group-name">段落</div>
      </div>

      <div class="wm-group wm-group-styles">
        <div class="wm-styles"><span v-for="(style, index) in styles" :key="style" class="wm-style" :class="{ 'is-active': index === 0 }">{{ style }}</span></div>
        <div class="wm-group-name">样式</div>
      </div>

      <div class="wm-group wm-nav-group">
        <div class="wm-col wm-nav-col">
          <div class="wm-row">
            <button type="button" class="wm-nav-btn" :disabled="previous === null || blocked" @click="previous !== null && emit('navigate', previous)"><AppIcon name="chevron-left" />上一节</button>
            <button type="button" class="wm-nav-btn" :disabled="blocked" @click="emit('panel', 'directory', $event)"><AppIcon name="list" />目录</button>
            <button type="button" class="wm-nav-btn" :disabled="next === null || blocked" @click="next !== null && emit('navigate', next)">下一节<AppIcon name="chevron-right" /></button>
          </div>
          <div class="wm-row wm-nav-meta"><span>{{ chapter }} / {{ chapterCount || '—' }}</span><button type="button" class="wm-nav-btn" :disabled="blocked" @click="emit('panel', 'settings', $event)"><AppIcon name="settings" />阅读设置</button></div>
        </div>
        <div class="wm-group-name">导航</div>
      </div>

      <div class="wm-group">
        <div class="wm-col">
          <div class="wm-row"><span class="wm-mini">🔍 查找</span><span class="wm-mini">替换</span></div>
          <div class="wm-row"><span class="wm-mini">选择 ▾</span></div>
        </div>
        <div class="wm-group-name">编辑</div>
      </div>
    </div>

    <div class="wm-ruler" aria-hidden="true"><div /></div>
  </header>
</template>

<style scoped>
.work-chrome { flex: none; color: #252525; font-family: 'Segoe UI', 'Microsoft YaHei', 'PingFang SC', sans-serif; font-size: 12px; user-select: none; }
.work-chrome button { font: inherit; border: 0; background: none; color: inherit; cursor: default; padding: 0; }

.wm-titlebar { position: relative; display: flex; align-items: center; height: 42px; padding: 0 0 0 10px; background: #2b579a; color: #fff; overflow: hidden; }
.wm-qat { display: flex; align-items: center; gap: 10px; flex: none; }
.wm-logo { display: grid; place-items: center; width: 24px; height: 24px; }
.wm-logo svg { width: 22px; height: 22px; border-radius: 3px; box-shadow: 0 1px 2px #0004; }
.wm-qat-btn { display: grid; place-items: center; width: 26px; height: 26px; border-radius: 4px; color: #ffffffdd; font-size: 15px; }
.wm-qat-btn:hover { background: #ffffff24; }
.wm-doctitle { position: absolute; left: 50%; top: 50%; transform: translate(-50%, -50%); display: flex; flex-direction: column; align-items: center; line-height: 1.15; max-width: 36vw; }
.wm-filename { max-width: 36vw; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 13px; }
.wm-titlebar-right { display: flex; align-items: center; gap: 12px; margin-left: auto; height: 100%; }
.wm-search { display: flex; align-items: center; gap: 7px; width: 220px; height: 26px; padding: 0 10px; border-radius: 4px; background: #ffffff24; color: #ffffffd9; font-size: 12px; white-space: nowrap; overflow: hidden; }
.wm-search svg { width: 14px; height: 14px; flex: none; }
.wm-account { display: grid; place-items: center; width: 24px; height: 24px; border-radius: 50%; background: #ffffff3d; font-size: 11px; font-weight: 600; }
.wm-window-buttons { display: flex; align-items: stretch; height: 100%; }
.wm-window { display: grid; place-items: center; width: 46px; height: 100%; color: #ffffffdd; font-size: 14px; }
.wm-window:hover { background: #ffffff26; }
.wm-close:hover { background: #e81123; color: #fff; }

.wm-tabs { display: flex; align-items: flex-end; height: 30px; padding: 0 6px; background: #2b579a; overflow: hidden; }
.wm-file-tab { flex: 0 0 auto; align-self: stretch; display: flex; align-items: center; padding: 0 15px; margin-right: 4px; background: #ffffff24; color: #fff; font-weight: 600; border-radius: 4px 4px 0 0; white-space: nowrap; }
.wm-tab { flex: 0 0 auto; display: flex; align-items: center; padding: 5px 11px 6px; color: #ffffffeb; border-radius: 4px 4px 0 0; white-space: nowrap; }
.wm-tab:hover { background: #ffffff24; }
.wm-tab.active { background: #f3f2f1; color: #242424; font-weight: 600; }
.wm-tabs-right { display: flex; align-items: center; gap: 4px; margin-left: auto; padding: 0 4px 3px 0; color: #fff; font-size: 11.5px; }
.wm-tabs-right > span { padding: 4px 8px; border-radius: 4px; }
.wm-tabs-right .wm-share { background: #fff; color: #242424; font-weight: 600; }

.wm-ribbon { display: flex; align-items: stretch; height: 92px; padding: 5px 4px; background: #f3f2f1; border-bottom: 1px solid #d2d0ce; overflow-x: auto; overflow-y: hidden; }
.wm-group { display: flex; flex-direction: column; justify-content: space-between; flex: none; padding: 2px 9px; border-right: 1px solid #e1dfdd; }
.wm-row { display: flex; align-items: center; gap: 3px; }
.wm-col { display: flex; flex-direction: column; justify-content: center; gap: 5px; }
.wm-btn-lg { display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 3px; min-width: 52px; height: 62px; border-radius: 4px; color: #3b3a39; font-size: 11px; }
.wm-btn-lg svg { width: 24px; height: 24px; }
.wm-btn-lg:hover, .wm-mini:hover, .wm-ic:hover, .wm-nav-btn:hover:not(:disabled) { background: #e5e5e5; }
.wm-minicol { display: flex; flex-direction: column; justify-content: center; gap: 2px; }
.wm-mini { display: inline-flex; align-items: center; gap: 4px; height: 20px; padding: 0 5px; border-radius: 3px; white-space: nowrap; font-size: 11px; color: #3b3a39; }
.wm-fontrow { gap: 4px; }
.wm-fontbox, .wm-sizebox { display: flex; align-items: center; justify-content: space-between; height: 23px; padding: 0 6px; border: 1px solid #c8c6c4; border-radius: 3px; background: #fff; font-size: 11.5px; color: #323130; }
.wm-fontbox { width: 84px; }.wm-sizebox { width: 54px; }.wm-fontbox small, .wm-sizebox small { color: #8a8886; font-size: 9px; }
.wm-ic { position: relative; display: grid; place-items: center; width: 25px; height: 24px; border-radius: 3px; color: #323130; font-size: 13px; }
.wm-ic small { font-size: 7px; position: absolute; right: 3px; bottom: 2px; color: #8a8886; }
.wm-ic.wm-on { background: #dedede; }
.wm-ic.wm-color i, .wm-ic.wm-highlight i { position: absolute; left: 5px; right: 5px; bottom: 2px; height: 3px; border-radius: 1px; }
.wm-ic.wm-color i { background: #c00000; }.wm-ic.wm-highlight i { background: #ffd400; }
.wm-group-styles { min-width: 0; }
.wm-styles { display: flex; align-items: stretch; height: 62px; border: 1px solid #dedddc; border-radius: 3px; overflow: hidden; background: #fff; }
.wm-style { display: flex; align-items: center; justify-content: center; min-width: 52px; padding: 0 8px; border-right: 1px solid #f0eeed; font-size: 11px; white-space: nowrap; }
.wm-style:last-child { border-right: 0; }.wm-style.is-active { box-shadow: inset 0 0 0 2px #2b579a; }
.wm-nav-group { min-width: 286px; }
.wm-nav-col { gap: 3px; }
.wm-nav-btn { display: inline-flex; align-items: center; justify-content: center; gap: 3px; height: 25px; padding: 0 8px; border: 1px solid #d6d4d2; border-radius: 3px; background: #fff; color: #323130; font-size: 11px; cursor: pointer; white-space: nowrap; }
.wm-nav-btn:disabled { opacity: .42; cursor: default; }
.wm-nav-btn .app-icon { width: 13px; height: 13px; }
.wm-nav-meta { justify-content: space-between; color: #767472; font-size: 10.5px; }
.wm-speech-group { justify-content: center; gap: 8px; }
.wm-group-name { padding-top: 3px; color: #797775; font-size: 10px; text-align: center; white-space: nowrap; }
.wm-ruler { height: 19px; padding: 2px 24px; background: #e9e9e9; border-bottom: 1px solid #d2d0ce; }
.wm-ruler div { width: min(816px, 100%); height: 15px; margin: 0 auto; border-radius: 2px; background: repeating-linear-gradient(90deg, #9b9b9b 0 1px, transparent 1px 32px) 8px 55% / calc(100% - 16px) 7px no-repeat, repeating-linear-gradient(90deg, #bcbcbc 0 1px, transparent 1px 8px) 8px 55% / calc(100% - 16px) 4px no-repeat, linear-gradient(#f8f8f8, #f8f8f8) 92px 0 / calc(100% - 184px) 100% no-repeat, #dddddd; }
@media (max-width: 1180px) {
  .wm-search { display: none; }
  .wm-group-styles { display: none; }
}
@media (max-width: 860px) {
  .wm-doctitle { max-width: 44vw; }.wm-filename { max-width: 44vw; }
  .wm-qat-btn { display: none; }
  .wm-ribbon { height: 48px; padding: 4px 6px; }
  .wm-group { display: none; }
  .wm-group.wm-nav-group { display: flex; flex: 1 0 auto; min-width: 175px; padding: 0; border: 0; }
  .wm-group.wm-speech-group { display: flex; justify-content: center; }
  .wm-nav-col { flex-direction: row; align-items: center; justify-content: center; width: 100%; }
  .wm-nav-meta { display: none; }
  .wm-group-name { display: none; }
  .wm-tabs { height: 27px; }
  .wm-file-tab, .wm-tab { padding: 4px 9px 5px; font-size: 11px; }
  .wm-ruler { display: none; }
}
@media (max-width: 560px) {
  .wm-window { width: 38px; }
  .wm-account { display: none; }
  .wm-doctitle { position: static; transform: none; align-items: flex-start; margin-left: 8px; }
  .wm-filename { font-size: 12px; max-width: 42vw; }
  .wm-tabs { overflow-x: auto; scrollbar-width: none; }.wm-tabs::-webkit-scrollbar { display: none; }
  .wm-tab:nth-child(n+5) { display: none; }
  .wm-tabs-right { display: none; }
}
</style>
