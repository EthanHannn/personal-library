import { mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import { content } from '../../test/fixtures'
import { paragraphs } from '../../reader/text'
import ReaderViewport from './ReaderViewport.vue'

const title = '回廊夜话'
const base = { title, fontSize: 20, colorize: true, hasMore: true, loading: false }

it('highlights only the actual paragraph represented by the heading and uses inclusive range boundaries', async () => {
  const list = paragraphs(content(1, `${title}\n第一段\n第二段`))
  const wrapper = mount(ReaderViewport, { props: { ...base, paragraphs: list, highlightRange: { start: 0, end: 1 } } })
  try {
    expect(wrapper.get('h1').classes()).toContain('speaking')
    expect(wrapper.findAll('.reader-paragraph.speaking').map(paragraph => paragraph.text())).toEqual(['第一段'])
    await wrapper.setProps({ title: '只作展示的章节标题', highlightRange: { start: 0, end: 0 } })
    expect(wrapper.get('h1').classes()).not.toContain('speaking')
    expect(wrapper.findAll('.reader-paragraph.speaking').map(paragraph => paragraph.text())).toEqual([title])
  } finally {
    wrapper.unmount()
  }
})

it('keeps the progress anchor fixed as overlays hide and only follows outside their unobstructed area', () => {
  const parent = document.createElement('div')
  parent.className = 'reader-session'
  const upper = document.createElement('header')
  const lower = document.createElement('aside')
  upper.dataset.readerCover = 'top'
  lower.dataset.readerCover = 'bottom'
  parent.append(upper, lower)
  document.body.append(parent)
  for (const overlay of [upper, lower]) {
    vi.spyOn(overlay, 'getClientRects').mockReturnValue({ length: 1 } as DOMRectList)
  }
  vi.spyOn(upper, 'getBoundingClientRect').mockReturnValue(new DOMRect(0, 0, 800, 60))
  vi.spyOn(lower, 'getBoundingClientRect').mockReturnValue(new DOMRect(0, 428, 800, 72))
  const wrapper = mount(ReaderViewport, { attachTo: parent, props: {
    ...base, paragraphs: paragraphs(content(1, '第一段\n第二段')), highlightRange: null,
  } })
  try {
    const scroller = wrapper.get<HTMLDivElement>('.reader-scroll').element
    const [first, last] = wrapper.findAll('.reader-paragraph')
    const scroll = vi.spyOn(scroller, 'scrollTo')
    vi.spyOn(scroller, 'getBoundingClientRect').mockReturnValue(new DOMRect(0, 0, 800, 500))
    vi.spyOn(first.element, 'getBoundingClientRect').mockReturnValue(new DOMRect(0, 120, 800, 60))
    vi.spyOn(last.element, 'getBoundingClientRect').mockReturnValue(new DOMRect(0, 385, 800, 60))
    const position = wrapper.vm.capture()
    wrapper.vm.follow(0)
    expect(scroll).not.toHaveBeenCalled()
    wrapper.vm.follow(1)
    expect(scroll).toHaveBeenCalledExactlyOnceWith({ top: 301, behavior: 'smooth' })
    upper.setAttribute('inert', '')
    lower.setAttribute('inert', '')
    expect(wrapper.vm.capture()).toEqual(position)
    expect(wrapper.emitted('position')).toBeUndefined()
    wrapper.vm.follow(1)
    expect(scroll).toHaveBeenCalledTimes(1)
  } finally {
    wrapper.unmount()
    parent.remove()
  }
})

it('toggles chrome only on ordinary paper clicks and ignores drags and controls', async () => {
  const list = paragraphs(content(1, '第一段'))
  const wrapper = mount(ReaderViewport, { props: { ...base, paragraphs: list, highlightRange: null } })
  try {
    const paragraph = wrapper.get('.reader-paragraph')
    await paragraph.trigger('pointerdown', { clientX: 10, clientY: 10, isPrimary: true, button: 0 })
    await paragraph.trigger('pointerup', { clientX: 30, clientY: 10, isPrimary: true, button: 0 })
    await paragraph.trigger('click')
    await wrapper.get('button').trigger('click')
    expect(wrapper.emitted('toggle-chrome')).toBeUndefined()
    await paragraph.trigger('pointerdown', { clientX: 10, clientY: 10, isPrimary: true, button: 0 })
    await paragraph.trigger('pointerup', { clientX: 10, clientY: 10, isPrimary: true, button: 0 })
    await paragraph.trigger('click')
    expect(wrapper.emitted('toggle-chrome')).toHaveLength(1)
  } finally {
    wrapper.unmount()
  }
})
