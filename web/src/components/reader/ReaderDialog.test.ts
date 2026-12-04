import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, h, shallowRef } from 'vue'
import { expect, it, vi } from 'vitest'
import ReaderDialog from './ReaderDialog.vue'

it('requires pointer down and click both outside the panel before dismissing', async () => {
  const wrapper = mount(ReaderDialog, { props: { title: '阅读设置', variant: 'sheet' } })
  try {
    const panel = wrapper.get('dialog')
    vi.spyOn(panel.element, 'getBoundingClientRect').mockReturnValue(new DOMRect(250, 0, 380, 600))
    await panel.trigger('pointerdown', { clientX: 340, clientY: 100, button: 0 })
    await panel.trigger('click', { clientX: 150, clientY: 100 })
    expect(wrapper.emitted('close')).toBeUndefined()
    await panel.trigger('pointerdown', { clientX: 150, clientY: 100, button: 0 })
    await panel.trigger('click', { clientX: 350, clientY: 100 })
    expect(wrapper.emitted('close')).toBeUndefined()
    await panel.trigger('pointerdown', { clientX: 150, clientY: 100, button: 0 })
    await panel.trigger('click', { clientX: 150, clientY: 100 })
    expect(wrapper.emitted('close')).toHaveLength(1)
  } finally {
    wrapper.unmount()
  }
})

it('returns focus without scrolling after Escape closes a titled dialog', async () => {
  const on = shallowRef(true)
  const trigger = document.createElement('button')
  document.body.append(trigger)
  const focus = vi.spyOn(trigger, 'focus')
  const wrapper = mount(defineComponent({
    setup() {
      return () => on.value ? h(ReaderDialog, { title: '章节目录', variant: 'drawer-left', returnFocus: trigger,
        onClose: () => { on.value = false } }) : null
    },
  }), { attachTo: document.body })
  try {
    const panel = wrapper.get('dialog')
    expect(panel.attributes('aria-labelledby')).toBe(panel.get('h2').attributes('id'))
    await panel.trigger('cancel')
    await flushPromises()
    expect(wrapper.find('dialog').exists()).toBe(false)
    expect(focus).toHaveBeenLastCalledWith({ preventScroll: true })
    expect(document.activeElement).toBe(trigger)
  } finally {
    wrapper.unmount()
    trigger.remove()
  }
})
