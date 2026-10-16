import { computed, shallowRef, toValue, watch } from 'vue'
import type { MaybeRefOrGetter } from 'vue'
import type { ContentBlock } from '../api'
import { useRequest } from './useRequest'

export const directoryPageSize = 100
interface DirectoryPage { chapters: ContentBlock['chapter'][]; nextAfter: number | null }

export function useChapterDirectory(bookId: MaybeRefOrGetter<number>, current: MaybeRefOrGetter<number>, total: MaybeRefOrGetter<number>) {
  const currentOffset = () => Math.floor((Math.max(1, toValue(current)) - 1) / directoryPageSize) * directoryPageSize
  const after = shallowRef(currentOffset())
  const query = shallowRef('')
  const input = shallowRef('')
  const history = shallowRef<number[]>([])
  const request = useRequest<DirectoryPage>(() => `/api/v1/books/${toValue(bookId)}/directory?after=${after.value}&q=${encodeURIComponent(query.value)}`)
  const page = computed(() => query.value ? history.value.length + 1 : Math.floor(after.value / directoryPageSize) + 1)
  const pages = computed(() => query.value ? null : Math.max(1, Math.ceil(toValue(total) / directoryPageSize)))
  const hasPrevious = computed(() => query.value ? history.value.length > 0 : after.value > 0)
  const hasNext = computed(() => request.data.value?.nextAfter != null)

  function search() { after.value = 0; history.value = []; query.value = input.value.trim(); request.reload() }
  function next() {
    if (request.pending.value || request.data.value?.nextAfter == null) return
    history.value = [...history.value, after.value]
    after.value = request.data.value.nextAfter
  }
  function previous() {
    if (request.pending.value || !hasPrevious.value) return
    after.value = history.value.at(-1) ?? Math.max(0, after.value - directoryPageSize)
    history.value = history.value.slice(0, -1)
  }
  function locate() { input.value = ''; query.value = ''; history.value = []; after.value = currentOffset(); request.reload() }
  watch([() => toValue(bookId), () => toValue(current)], locate)

  return { ...request, input, query, page, pages, hasPrevious, hasNext, search, next, previous, locate }
}
