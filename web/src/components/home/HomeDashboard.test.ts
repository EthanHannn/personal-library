import { mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import { expect, it, vi } from 'vitest'
import type { Book, HomeData } from '../../api'
import { response } from '../../test/fixtures'
import HomeDashboard from './HomeDashboard.vue'

const book: Book = { id: 42, title: '第一本', author: '作者', tag1: '小说', tag2: '都市', wordCount: 120000, chapterCount: 9, score: 8.5, popularity: 320, hasContent: true }
const recBook: Book = { id: 55, title: '推荐好书', author: '作者', tag1: '小说', tag2: '都市', wordCount: 80000, chapterCount: 12, score: 8.9, popularity: 150, hasContent: true }
const catBook: Book = { id: 66, title: '科幻佳作', author: '科幻作家', tag1: '科幻', tag2: '星际', wordCount: 200000, chapterCount: 20, score: 9.1, popularity: 210, hasContent: true }
const home: HomeData = {
  stats: { books: 120, readable: 60, authors: 80, categories: 6 },
  featured: [{ ...book, xiancaoCount: 12 }, { ...book, id: 45, title: '另一本', xiancaoCount: 40 }, { ...book, id: 43, title: '第二本', xiancaoCount: 80 }],
  highRated: [book],
  latest: [book],
  reading: [
    { book, inShelf: false, addedAt: null, progress: { chapterIdx: 7, percent: .4, updatedAt: Date.now() - 3600_000 } },
    { book: { ...book, id: 44, title: '第三本' }, inShelf: true, addedAt: 100, progress: { chapterIdx: 2, percent: .5, updatedAt: Date.now() - 7200_000 } },
  ],
  recommended: [{ ...recBook, reason: '常读作者 · 作者' }],
  categoryPicks: [
    { name: '小说', count: 50, books: [book] },
    { name: '科幻', count: 30, books: [catBook] },
  ],
}

it('renders the 5-section home flow with banner dots, reading progress, recommendations, and category tabs', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => response(home)))
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: HomeDashboard }, { path: '/:pathMatch(.*)*', component: { template: '<p>其他页面</p>' } }] })
  await router.push('/'); await router.isReady()
  const wrapper = mount(HomeDashboard, { global: { plugins: [router] } })
  try {
    await vi.waitFor(() => expect(wrapper.text()).toContain('阅读记录'))
    expect(wrapper.findAll('.resume')).toHaveLength(1)
    expect(wrapper.get('.history').attributes('href')).toBe('/bookshelf?view=reading')
    expect(wrapper.text()).not.toContain('第三本')
    expect(wrapper.get('.featured-main').element.firstElementChild?.classList.contains('featured-cover')).toBe(true)
    expect(wrapper.get('.resume').attributes('href')).toBe('/read/42')
    expect(wrapper.find('.reading + .featured').exists()).toBe(true)
    expect(wrapper.find('.featured a[href="/read/42"]').exists()).toBe(false)
    expect(wrapper.find('#high-rated-title').exists()).toBe(false)
    expect(wrapper.text()).toContain('第 7 章 · 已读 71%')

    // Banner interactions: step next and click dot indicator
    expect(wrapper.get('.featured').text()).toContain('320 人评')
    await wrapper.get('button[aria-label="下一本精选"]').trigger('click')
    expect(wrapper.get('h1').text()).toBe('第二本')
    expect(wrapper.get('.featured-actions a').attributes('href')).toBe('/read/43')
    await wrapper.findAll('.featured-dot')[0]!.trigger('click')
    expect(wrapper.get('h1').text()).toBe('另一本')

    // Personalized recommendations
    expect(wrapper.text()).toContain('为你推荐')
    expect(wrapper.text()).toContain('推荐好书')
    expect(wrapper.text()).toContain('常读作者 · 作者')

    // Category showcase switching
    expect(wrapper.text()).toContain('分类精选')
    const catTabs = wrapper.findAll('[aria-label="热门分类"] button[role="tab"]')
    expect(catTabs).toHaveLength(2)
    await catTabs[0]!.trigger("keydown", { key: "End" })
    expect(catTabs[1]!.attributes("tabindex")).toBe("0")
    await catTabs[1]!.trigger("keydown", { key: "Home" })
    expect(catTabs[0]!.attributes("tabindex")).toBe("0")
    await catTabs[1]!.trigger('click')
    expect(wrapper.text()).toContain('科幻佳作')
  } finally { wrapper.unmount() }
})

it('keeps navigation and cold-start hints useful when no book is eligible', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => response({ ...home, featured: [], highRated: [], latest: [], reading: [], recommended: [], categoryPicks: [] })))
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: HomeDashboard }, { path: '/:pathMatch(.*)*', component: { template: '<p>其他页面</p>' } }] })
  await router.push('/'); await router.isReady()
  const wrapper = mount(HomeDashboard, { global: { plugins: [router] } })
  try {
    await vi.waitFor(() => expect(wrapper.text()).toContain('还没有阅读记录'))
    expect(wrapper.get('h1').text()).toBe('还没有阅读记录')
    expect(wrapper.get('a[href="/library"]').text()).toBe('浏览书库')
    expect(wrapper.find('.featured').exists()).toBe(false)
    expect(wrapper.find('a[href="/library"]').exists()).toBe(true)
    expect(wrapper.find('a[href^="/read/"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('第一本')
  } finally { wrapper.unmount() }
})

it('silently refreshes home reading progress on foreground-refresh event without clearing content', async () => {
  const updatedHome: HomeData = {
    ...home,
    reading: [
      { book, inShelf: true, addedAt: 200, progress: { chapterIdx: 9, percent: .85, updatedAt: Date.now() } },
    ],
  }
  const fetch = vi.fn()
    .mockResolvedValueOnce(response(home))
    .mockResolvedValueOnce(response(updatedHome))
  vi.stubGlobal('fetch', fetch)
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: HomeDashboard }, { path: '/:pathMatch(.*)*', component: { template: '<p>其他页面</p>' } }] })
  await router.push('/'); await router.isReady()
  const wrapper = mount(HomeDashboard, { global: { plugins: [router] } })
  try {
    await vi.waitFor(() => expect(wrapper.text()).toContain('第 7 章 · 已读 71%'))
    window.dispatchEvent(new Event('library:foreground-refresh'))
    await vi.waitFor(() => expect(wrapper.text()).toContain('第 9 章 · 已读 98%'))
    expect(fetch).toHaveBeenCalledTimes(2)
  } finally { wrapper.unmount() }
})
