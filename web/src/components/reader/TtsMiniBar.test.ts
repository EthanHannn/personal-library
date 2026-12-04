import { mount } from '@vue/test-utils'
import { expect, it } from 'vitest'
import TtsMiniBar from './TtsMiniBar.vue'
import WorkModeHeader from './WorkModeHeader.vue'

const props = {
  status: 'playing', voice: 'Aoede', range: { start: 2, end: 6 }, rate: 1.25, error: '', google: true,
  chromeHidden: false, canPrevious: true, canNext: false,
} as const

it('displays the active voice and paragraph range with compact playback controls', async () => {
  const wrapper = mount(TtsMiniBar, { props })
  try {
    expect(wrapper.text()).toContain('Aoede')
    expect(wrapper.text()).toContain('第 3–7 段')
    expect(wrapper.get('button[aria-label="下一批"]').attributes('disabled')).toBeDefined()
    await wrapper.get('button[aria-label="上一批"]').trigger('click')
    await wrapper.get('button[aria-label="暂停"]').trigger('click')
    await wrapper.get('button[aria-label="语速 1.25×，切换倍速"]').trigger('click')
    expect(wrapper.emitted('previous')).toHaveLength(1)
    expect(wrapper.emitted('toggle')).toHaveLength(1)
    expect(wrapper.emitted('rate')).toHaveLength(1)
    await wrapper.setProps({ chromeHidden: true })
    expect(wrapper.classes()).toContain('chrome-hidden')
  } finally {
    wrapper.unmount()
  }
})

it('keeps playback failures visible with retry, settings and dismissal', async () => {
  const wrapper = mount(TtsMiniBar, { props: { ...props, status: 'idle', error: '云端朗读繁忙，请稍后重试' } })
  try {
    expect(wrapper.get('[role="alert"]').text()).toContain('朗读繁忙')
    await wrapper.findAll('button').find(button => button.text() === '重试')!.trigger('click')
    await wrapper.findAll('button').find(button => button.text() === '打开朗读设置')!.trigger('click')
    await wrapper.get('button[aria-label="关闭朗读错误"]').trigger('click')
    expect(wrapper.emitted('retry')).toHaveLength(1)
    expect(wrapper.emitted('settings')).toHaveLength(1)
    expect(wrapper.emitted('stop')).toHaveLength(1)
  } finally {
    wrapper.unmount()
  }
})

it('exposes pause and stop in the work mode ribbon while speech is active', async () => {
  const wrapper = mount(WorkModeHeader, { props: {
    fileName: '工作总结.docx', chapter: 2, chapterCount: 4, previous: 1, next: 3, blocked: false, ttsStatus: 'playing',
  } })
  try {
    const controls = wrapper.get('.wm-speech-group')
    await controls.findAll('button').find(button => button.text() === '暂停')!.trigger('click')
    expect(wrapper.emitted('toggle-speech')).toHaveLength(1)
    await wrapper.setProps({ ttsStatus: 'paused' })
    expect(controls.text()).toContain('继续')
    await controls.findAll('button').find(button => button.text() === '停止')!.trigger('click')
    expect(wrapper.emitted('stop-speech')).toHaveLength(1)
    await wrapper.setProps({ ttsStatus: 'idle' })
    expect(wrapper.find('.wm-speech-group').exists()).toBe(false)
    expect(wrapper.text()).not.toMatch(/已保存|进度|同步/)
  } finally {
    wrapper.unmount()
  }
})
