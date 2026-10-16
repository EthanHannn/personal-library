import { mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import { expect, it } from 'vitest'
import SiteNavigation from './SiteNavigation.vue'

it('keeps one active destination across books, categories, search and account management', async () => {
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:pathMatch(.*)*', component: { template: '<p>页面</p>' } }] })
  await router.push('/'); await router.isReady()
  const wrapper = mount(SiteNavigation, { global: { plugins: [router] } })
  try {
    expect(wrapper.findAll('a')).toHaveLength(5)
    for (const [path, label] of [['/', '首页'], ['/book/42', '书库'], ['/category/仙侠', '书库'], ['/author/作者', '书库'], ['/bookshelf?view=reading', '书架'], ['/search', '找书'], ['/manage?tab=sources', '我的']]) {
      await router.push(path!)
      expect(wrapper.findAll('[aria-current=page]')).toHaveLength(1)
      expect(wrapper.get('[aria-current=page]').text()).toBe(label)
    }
    await wrapper.get('[aria-label=在线找书]').trigger('click')
    await router.isReady()
    await new Promise(resolve => setTimeout(resolve, 0))
    expect(router.currentRoute.value.path).toBe('/search')
  } finally { wrapper.unmount() }
})
