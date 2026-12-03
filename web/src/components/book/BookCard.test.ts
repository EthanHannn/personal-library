import { mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import { expect, it } from 'vitest'
import type { Book } from '../../api'
import BookCard from './BookCard.vue'

const sampleBook: Book = {
  id: 42,
  title: '测试书名',
  author: '作者甲',
  tag1: '仙侠',
  tag2: '奇幻',
  wordCount: 150000,
  chapterCount: 50,
  hasContent: true,
  score: 8.6,
  popularity: 120,
}

it('navigates to book detail when clicking the card body while keeping nested links intact', async () => {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', component: { template: '<div />' } },
      { path: '/book/:id', component: { template: '<div />' } },
      { path: '/author/:name', component: { template: '<div />' } },
      { path: '/category/:name', component: { template: '<div />' } },
    ],
  })
  await router.push('/')
  await router.isReady()

  const wrapper = mount(BookCard, {
    props: { book: sampleBook },
    global: { plugins: [router] },
  })
  try {
    await wrapper.get('article.book-card').trigger('click')
    await new Promise(resolve => setTimeout(resolve, 0))
    expect(router.currentRoute.value.fullPath).toBe('/book/42')

    await router.push('/')
    await wrapper.get('.author a').trigger('click')
    await new Promise(resolve => setTimeout(resolve, 0))
    expect(router.currentRoute.value.fullPath).toBe('/author/%E4%BD%9C%E8%80%85%E7%94%B2')
  } finally {
    wrapper.unmount()
  }
})
