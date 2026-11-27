<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import type { VoteSummary, VoteType } from '../../api'
import { useVoteAction } from '../../composables/useVoteAction'

const props = defineProps<{ summary: VoteSummary }>()
const emit = defineEmits<{ change: [summary: VoteSummary] }>()
const choices: { type: VoteType; label: string; points: number; color: string }[] = [
  { type: 'XIANCAO', label: '仙草', points: 10, color: '#1f6e5c' },
  { type: 'LIANGCAO', label: '粮草', points: 7, color: '#4c9581' },
  { type: 'GANCAO', label: '干草', points: 5, color: '#a89f91' },
  { type: 'KUCAO', label: '枯草', points: 3, color: '#d08b46' },
  { type: 'DUCAO', label: '毒草', points: 1, color: '#b8402c' },
]
const { pending, desired, error, set, clear } = useVoteAction(() => props.summary.bookId)
const notice = shallowRef('')
const selectedLabel = computed(() => choices.find(choice => choice.type === props.summary.myVote)?.label)
const retryLabel = computed(() => {
  if (desired.value === 'CLEAR') return '取消评价'
  return choices.find(choice => choice.type === desired.value)?.label ?? ''
})
const distribution = computed(() => choices.map(choice => ({
  ...choice,
  count: props.summary.current.counts[choice.type],
  percent: props.summary.current.popularity ? props.summary.current.counts[choice.type] / props.summary.current.popularity * 100 : 0,
})))

async function choose(type: VoteType) {
  notice.value = ''
  const result = await set(type)
  if (result) {
    emit('change', result)
    notice.value = `已保存为${choices.find(choice => choice.type === result.myVote)?.label}。`
  }
}

async function clearVote() {
  notice.value = ''
  const result = await clear()
  if (result) {
    emit('change', result)
    notice.value = '已取消评价。'
  }
}

function retry() {
  if (desired.value === 'CLEAR') void clearVote()
  else if (desired.value) void choose(desired.value)
}

function login() { window.location.reload() }
</script>

<template>
  <section class="book-vote" aria-labelledby="my-vote-title">
    <div class="vote-heading">
      <div>
        <h2 id="my-vote-title">我的评价</h2>
        <p class="vote-hint muted">给这本书留一个个人评价，随时可以修改或取消。</p>
      </div>
      <div class="vote-status-actions">
        <span class="badge" :class="selectedLabel ? 'badge-accent' : 'badge-muted'">{{ selectedLabel ? `已选${selectedLabel}` : '尚未评价' }}</span>
        <button v-if="summary.myVote" type="button" class="text-button vote-clear" :disabled="pending" @click="clearVote">取消评价</button>
      </div>
    </div>
    <div class="vote-choices" role="group" aria-label="五档评价" :aria-busy="pending">
      <button v-for="choice in choices" :key="choice.type" type="button" class="vote-choice" :aria-pressed="summary.myVote === choice.type" :disabled="pending" @click="choose(choice.type)">
        <strong>{{ choice.label }}</strong><span class="tabular">{{ choice.points }} 分</span>
      </button>
    </div>
    <p class="vote-notice muted" role="status">{{ pending ? '正在更新评价…' : notice }}</p>
    <div v-if="error" class="form-feedback" role="alert">
      <p>{{ error.message }}</p>
      <button v-if="error.status === 401 || error.status === 403" class="text-button" @click="login">重新登录</button>
      <button v-else class="text-button" :disabled="pending" @click="retry">重试{{ desired === 'CLEAR' ? '取消评价' : `保存${retryLabel}` }}</button>
    </div>
    <details class="vote-distribution">
      <summary class="tabular">票数分布 · {{ summary.current.popularity.toLocaleString() }} 票</summary>
      <p class="vote-hint muted">包含历史票数及你的个人评价调整。来源评分保持独立。</p>
      <dl class="vote-counts">
        <div v-for="item in distribution" :key="item.type" class="vote-count-row">
          <dt>{{ item.label }}</dt>
          <dd>
            <span class="vote-track" aria-hidden="true"><span :style="{ width: `${item.percent}%`, backgroundColor: item.color }" /></span>
            <span class="tabular">{{ item.count.toLocaleString() }} 票 ({{ Math.round(item.percent) }}%)</span>
          </dd>
        </div>
      </dl>
    </details>
  </section>
</template>

<style scoped>
.book-vote {
  margin-top: var(--space-section); padding: 22px 24px;
  border: 1px solid var(--line); border-radius: var(--radius); background: var(--surface);
  box-shadow: var(--shadow-card);
}
.vote-heading { display: flex; align-items: flex-start; justify-content: space-between; flex-wrap: wrap; gap: 10px 16px; }
.vote-heading h2 { margin: 0; color: var(--ink); font: 600 18px/1.45 var(--display); }
.vote-status-actions { display: flex; align-items: center; gap: 10px; }
.vote-clear { min-height: 36px; font-size: 13px; color: var(--muted); }
.vote-clear:hover:not(:disabled) { color: var(--danger-ink); }
.vote-hint { margin: 6px 0 16px; font-size: 13px; }
.vote-choices { display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); gap: 8px; }
.vote-choice {
  display: flex; flex-direction: column; gap: 4px; align-items: center; justify-content: center; min-height: 64px;
  border: 1px solid var(--line); border-radius: var(--radius-sm); color: var(--ink); background: var(--surface);
  transition: border-color .15s, background-color .15s, color .15s;
}
.vote-choice strong { font-size: 14px; font-weight: 600; }
.vote-choice span { font-size: 12px; color: var(--muted); }
.vote-choice[aria-pressed="true"] { color: #ffffff; background: var(--accent); border-color: var(--accent); }
.vote-choice[aria-pressed="true"] span { color: rgba(255, 255, 255, .86); }
.vote-choice:hover:not(:disabled):not([aria-pressed="true"]) { border-color: var(--accent); background: var(--accent-soft); color: var(--accent); }
.vote-choice:disabled { opacity: .6; cursor: wait; }
.vote-notice { margin: 10px 0 0; font-size: 13px; }
.vote-notice:empty { margin: 0; }
.form-feedback p { margin: 0 0 4px; }
.vote-distribution { margin-top: 18px; border-top: 1px solid var(--line); padding-top: 10px; }
.vote-distribution summary { min-height: 44px; padding-block: 10px; cursor: pointer; font-size: 14px; font-weight: 500; color: var(--accent); }
.vote-counts { margin: 0; }
.vote-count-row { display: flex; align-items: center; gap: 14px; margin: 12px 0; font-size: 13px; }
.vote-count-row dt { flex: 0 0 2.4em; color: var(--ink); font-weight: 500; }
.vote-count-row dd { flex: 1; min-width: 0; display: flex; align-items: center; gap: 12px; margin: 0; }
.vote-count-row dd > span:last-child { min-width: 7.5em; text-align: right; color: var(--muted); overflow-wrap: anywhere; }
.vote-track { height: 7px; flex: 1; background: var(--subtle); border-radius: 999px; overflow: hidden; }
.vote-track > span { display: block; height: 100%; border-radius: inherit; }
@media (max-width: 480px) {
  .book-vote { padding: 18px 16px; }
  .vote-choices { gap: 5px; }
  .vote-choice { padding-inline: 0; }
  .vote-count-row { gap: 10px; }
}
</style>
