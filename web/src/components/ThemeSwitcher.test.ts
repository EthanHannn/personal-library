import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, expect, it } from 'vitest'
import ThemeSwitcher from './ThemeSwitcher.vue'
import { initTheme } from '../composables/useTheme'

beforeEach(() => {
  localStorage.clear()
  document.cookie = 'suite_theme=; Path=/; Max-Age=0'
  delete document.documentElement.dataset.theme
  if (!document.querySelector('meta[name="theme-color"]')) {
    const meta = document.createElement('meta')
    meta.name = 'theme-color'
    meta.content = '#f6f7f9'
    document.head.appendChild(meta)
  }
})

afterEach(() => {
  localStorage.clear()
  document.cookie = 'suite_theme=; Path=/; Max-Age=0'
})

it('initializes with mulberry default, switches themes with persistence, and closes on Escape', async () => {
  initTheme()
  expect(document.documentElement.dataset.theme).toBe('mulberry')

  const wrapper = mount(ThemeSwitcher, { attachTo: document.body })
  try {
    const trigger = wrapper.get('button[aria-label="切换配色主题"]')
    expect(trigger.attributes('aria-expanded')).toBe('false')

    await trigger.trigger('click')
    expect(trigger.attributes('aria-expanded')).toBe('true')
    const options = wrapper.findAll('button[role="menuitemradio"]')
    expect(options).toHaveLength(8)

    // Switch to editorial-ink
    await options[4]!.trigger('click')
    expect(document.documentElement.dataset.theme).toBe('editorial-ink')
    expect(localStorage.getItem('suite_theme')).toBe('editorial-ink')
    expect(document.querySelector<HTMLMetaElement>('meta[name="theme-color"]')?.content).toBe('#ffffff')
    expect(trigger.attributes('aria-expanded')).toBe('false')

    // Reopen and switch to pine
    await trigger.trigger('click')
    await wrapper.findAll('button[role="menuitemradio"]')[2]!.trigger('click')
    expect(document.documentElement.dataset.theme).toBe('pine')
    expect(localStorage.getItem('suite_theme')).toBe('pine')
    expect(document.querySelector<HTMLMetaElement>('meta[name="theme-color"]')?.content).toBe('#ffffff')

    // Reopen and close with Escape
    await trigger.trigger('click')
    expect(wrapper.find('[role="menu"]').exists()).toBe(true)
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await wrapper.vm.$nextTick()
    expect(wrapper.find('[role="menu"]').exists()).toBe(false)
  } finally {
    wrapper.unmount()
  }
})
