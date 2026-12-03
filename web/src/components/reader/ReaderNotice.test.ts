import { mount } from '@vue/test-utils'
import { expect, it } from 'vitest'
import { position } from '../../test/fixtures'
import ReaderNotice from './ReaderNotice.vue'

it('stays quiet during normal reading and shows a non-blocking storage warning when needed', async () => {
  const wrapper = mount(ReaderNotice, {
    props: { bookId: 42, expired: false, taken: false, storageUnavailable: false, recovery: false, error: '', conflict: null },
  })
  try {
    expect(wrapper.find('aside').exists()).toBe(false)
    await wrapper.setProps({ storageUnavailable: true })
    expect(wrapper.get('[role="status"]').text()).toBe('浏览器存储不可用，阅读进度暂时无法保存到本机。')
    expect(wrapper.find('button').exists()).toBe(false)

    await wrapper.setProps({ error: '章节加载失败' })
    expect(wrapper.get('[role="alert"]').text()).toContain('章节加载失败')
    expect(wrapper.find('[role="status"]').exists()).toBe(false)
  } finally {
    wrapper.unmount()
  }
})

it('shows an unknown local time and recommends the server only when its time is known', async () => {
  const local = position(8)
  const remote = { ...position(4), revision: 2, updatedAt: Date.now() - 300000 }
  const wrapper = mount(ReaderNotice, {
    props: { bookId: 42, expired: false, taken: false, storageUnavailable: false, recovery: false, error: '', conflict: { local, remote } },
  })
  try {
    const [localChoice, remoteChoice] = wrapper.findAll('button')
    expect(localChoice!.text()).toContain('时间未知')
    expect(wrapper.text()).not.toContain('刚刚')
    expect(localChoice!.classes()).not.toContain('primary')
    expect(remoteChoice!.classes()).toContain('primary')

    await wrapper.setProps({ conflict: { local, remote: { ...remote, updatedAt: 0 } } })
    expect(wrapper.find('.primary').exists()).toBe(false)
  } finally { wrapper.unmount() }
})
