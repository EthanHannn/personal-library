import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import { deferred, response } from '../../test/fixtures'
import ImportForm from './ImportForm.vue'

async function dropTxt(wrapper: VueWrapper, file: File) {
  const dataTransfer = new DataTransfer()
  dataTransfer.items.add(file)
  await wrapper.get('.dropzone').trigger('drop', { dataTransfer })
}

function encodingSelect(wrapper: VueWrapper) {
  return wrapper.findAll('select').find(select => select.find('option[value="gb18030"]').exists())!
}

it('submits a dropped TXT without opening the file picker', async () => {
  const job = { id: 'import-job' }
  const fetch = vi.fn(async (_path: string, _options: RequestInit) => response(job))
  vi.stubGlobal('fetch', fetch)
  const wrapper = mount(ImportForm)
  try {
    await dropTxt(wrapper, new File(['这是正文。'], '测试小说.txt', { type: 'text/plain' }))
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

it('detects GBK after a 70 KiB ASCII prefix', async () => {
  const wrapper = mount(ImportForm)
  try {
    const gbk = Uint8Array.of(0xd6, 0xd0, 0xce, 0xc4)
    await dropTxt(wrapper, new File(['a'.repeat(70 * 1024), gbk], 'book.txt'))
    await flushPromises()
    expect(encodingSelect(wrapper).element.value).toBe('gb18030')
    expect(wrapper.text()).toContain('已自动识别为 GB18030 / GBK')
  } finally {
    wrapper.unmount()
  }
})

it('reports ambiguous encoding for an ASCII-only file', async () => {
  const wrapper = mount(ImportForm)
  try {
    await dropTxt(wrapper, new File(['a'.repeat(70 * 1024)], 'book.txt'))
    await flushPromises()
    expect(wrapper.text()).toContain('暂无法区分 UTF-8 / GBK')
    expect(wrapper.text()).not.toContain('已自动识别')
  } finally {
    wrapper.unmount()
  }
})

it('keeps a manually selected encoding when detection finishes later', async () => {
  const wrapper = mount(ImportForm)
  try {
    const file = new File(['中文'], 'book.txt')
    const sample = file.slice()
    const read = deferred<ArrayBuffer>()
    vi.spyOn(file, 'slice').mockReturnValue(sample)
    const arrayBuffer = vi.spyOn(sample, 'arrayBuffer').mockReturnValue(read.promise)
    await dropTxt(wrapper, file)
    expect(arrayBuffer).toHaveBeenCalledOnce()
    const select = encodingSelect(wrapper)
    await select.setValue('gb18030')
    read.resolve(new TextEncoder().encode('中文').buffer)
    await flushPromises()
    expect(select.element.value).toBe('gb18030')
    expect(wrapper.text()).not.toContain('已自动识别')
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

it('拖入错误文件后可以重新选择，封面保持独立', async () => {
  const wrapper = mount(ImportForm)
  try {
    await dropTxt(wrapper, new File(['x'], 'wrong.png'))
    expect(wrapper.get('[role="alert"]').text()).toContain('TXT')
    await dropTxt(wrapper, new File(['正文'], 'test.txt'))
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    const dataTransfer = new DataTransfer()
    dataTransfer.items.add(new File(['x'], 'wrong.txt'))
    await wrapper.get('.cover-dropzone').trigger('drop', { dataTransfer })
    expect(wrapper.get('[role="alert"]').text()).toContain('JPG')
    expect(wrapper.get('.dropzone-title').text()).toBe('test.txt')
  } finally { wrapper.unmount() }
})

async function dropCover(wrapper: VueWrapper, file: File) {
  const dataTransfer = new DataTransfer()
  dataTransfer.items.add(file)
  await wrapper.get('.cover-dropzone').trigger('drop', { dataTransfer })
}

it('仅用图片数据预览封面，替换时更新格式和内容', async () => {
  const wrapper = mount(ImportForm)
  try {
    await dropCover(wrapper, new File(['a'], 'first.JPG'))
    await vi.waitFor(() => expect(wrapper.get('.cover-preview').attributes('src')).toBe('data:image/jpeg;base64,YQ=='))
    await dropCover(wrapper, new File(['b'], 'second.png', { type: 'text/plain' }))
    await vi.waitFor(() => expect(wrapper.get('.cover-preview').attributes('src')).toBe('data:image/png;base64,Yg=='))
    await wrapper.get('.cover-preview').trigger('error')
    expect(wrapper.find('.cover-preview').exists()).toBe(false)
  } finally {
    wrapper.unmount()
  }
})

it('替换和离开表单时停止未完成的封面读取', async () => {
  const abort = vi.fn()
  // 模拟持续读取，避免小图片在替换前就读完。
  vi.stubGlobal('FileReader', class {
    static LOADING = 1
    readyState = 1
    abort = abort
    readAsDataURL() {}
  })
  const wrapper = mount(ImportForm)
  try {
    await dropCover(wrapper, new File(['a'], 'first.png'))
    await dropCover(wrapper, new File(['b'], 'second.png'))
    expect(abort).toHaveBeenCalledTimes(1)
    wrapper.unmount()
    expect(abort).toHaveBeenCalledTimes(2)
  } finally {
    vi.unstubAllGlobals()
  }
})
