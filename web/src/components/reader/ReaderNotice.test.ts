import { mount } from '@vue/test-utils'
import { expect, it } from 'vitest'
import { position } from '../../test/fixtures'
import ReaderNotice from './ReaderNotice.vue'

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
