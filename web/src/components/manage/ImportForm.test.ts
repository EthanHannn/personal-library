import { flushPromises, mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import { response } from '../../test/fixtures'
import ImportForm from './ImportForm.vue'

it('submits a dropped TXT without opening the file picker', async () => {
  const job = { id: 'import-job' }
  const fetch = vi.fn(async (_path: string, _options: RequestInit) => response(job))
  vi.stubGlobal('fetch', fetch)
  const wrapper = mount(ImportForm)
  try {
    const dataTransfer = new DataTransfer()
    dataTransfer.items.add(new File(['这是正文。'], '测试小说.txt', { type: 'text/plain' }))
    await wrapper.get('.dropzone').trigger('drop', { dataTransfer })
    expect(wrapper.get<HTMLInputElement>('input[type="file"]').element.files?.length).toBe(0)
    wrapper.get('form').element.requestSubmit()
    await flushPromises()

    expect(fetch).toHaveBeenCalledWith('/api/v1/manage/uploads', expect.objectContaining({ method: 'POST' }))
    const body = fetch.mock.calls[0]?.[1].body as FormData
    expect(body.get('txt')).toMatchObject({ name: '测试小说.txt' })
    expect(wrapper.emitted('created')).toEqual([[job]])
  } finally {
    wrapper.unmount()
  }
})

it('shows a TXT validation message when no file is selected', async () => {
  const fetch = vi.fn()
  vi.stubGlobal('fetch', fetch)
  const wrapper = mount(ImportForm, { props: { initialTitle: '测试小说' } })
  try {
    wrapper.get('form').element.requestSubmit()
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toBe('请选择 1 字节至 512 MiB 的 TXT 文件。')
    expect(fetch).not.toHaveBeenCalled()
  } finally {
    wrapper.unmount()
  }
})
