import { mount } from '@vue/test-utils'
import { expect, it } from 'vitest'
import AppSearch from './AppSearch.vue'
import AppSubmit from './AppSubmit.vue'

it('搜索框关联标签，保留长度限制、输入和焦点控制', async () => {
  const wrapper = mount(AppSearch, {
    attachTo: document.body,
    props: { id: 'chapters', modelValue: '', maxLength: 80, label: '章节标题', placeholder: '搜索章节' },
    slots: { default: '<button type="submit">搜索</button>' },
  })
  try {
    const input = wrapper.get('input')
    expect(wrapper.get('label').attributes('for')).toBe(input.attributes('id'))
    expect(input.attributes('maxlength')).toBe('80')
    expect(wrapper.get('button').text()).toBe('搜索')
    wrapper.vm.focus()
    expect(wrapper.vm.isFocused()).toBe(true)
    await input.setValue('序章')
    expect(wrapper.emitted('update:modelValue')).toEqual([['序章']])
    wrapper.vm.blur()
    expect(wrapper.vm.isFocused()).toBe(false)
  } finally {
    wrapper.unmount()
  }
})

it('提交结束后仍遵守业务禁用条件', async () => {
  const wrapper = mount(AppSubmit, {
    props: { pending: false, pendingLabel: '保存中…' },
    slots: { default: '保存书目' },
  })
  const button = wrapper.get('button')
  expect(button.attributes('type')).toBe('submit')
  await wrapper.setProps({ pending: true })
  expect(button.text()).toBe('保存中…')
  expect(button.attributes('aria-busy')).toBe('true')
  expect(button.element.disabled).toBe(true)
  await wrapper.setProps({ pending: false, disabled: true })
  expect(button.text()).toBe('保存书目')
  expect(button.element.disabled).toBe(true)
  await wrapper.setProps({ disabled: false })
  expect(button.element.disabled).toBe(false)
})
