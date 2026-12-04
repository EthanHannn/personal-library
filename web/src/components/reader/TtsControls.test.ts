import { mount } from '@vue/test-utils'
import { expect, it } from 'vitest'
import { loadPreferences } from '../../composables/useReaderPreferences'
import { defaultPreferences, lineHeights, pageWidths, validPreferences } from '../../reader/themes'
import { cloudTtsConfig } from '../../test/fixtures'
import TtsControls from './TtsControls.vue'

const props = {
  supported: true,
  voices: [],
  googleConfig: cloudTtsConfig,
  preferences: defaultPreferences,
  status: 'idle',
  index: 1,
  total: 3,
  error: '',
} as const

it.each([true, false])('offers cloud controls when browser support is %s and there are no local voices', async supported => {
  const wrapper = mount(TtsControls, { props: { ...props, supported, voices: [] } })
  try {
    expect(wrapper.get('#tts-engine').text()).toContain('Google 情感语音')
    await wrapper.get('#tts-engine button').trigger('click')
    expect(wrapper.emitted('update')?.at(-1)).toEqual([{ ttsEngine: 'google' }])
    await wrapper.setProps({
      preferences: { ...defaultPreferences, ttsEngine: 'google' },
      googleConfig: { ...cloudTtsConfig, expired: true },
      status: 'awaiting-gesture',
    })
    expect(wrapper.text()).toContain('朗读正文会发往 Google 语音服务并缓存在书屋服务器')
    expect(wrapper.get('details').attributes('open')).toBeUndefined()
    expect(wrapper.text()).toContain('120 / 200000 字')
    expect(wrapper.text()).toContain('600 / 3000000 字')
    expect(wrapper.get('[role="status"]').text()).toContain('云端朗读已到期')
    const voice = cloudTtsConfig.voices[1].id
    await wrapper.get('#tts-google-voice').setValue(voice)
    expect(wrapper.emitted('update')?.at(-1)).toEqual([{ googleVoice: voice }])
    const primary = wrapper.get('button.primary')
    expect(primary.text()).toBe('点按继续播放')
    expect(primary.attributes('disabled')).toBeUndefined()
    await primary.trigger('click')
    for (const [label, event] of [['上一批', 'previous'], ['下一批', 'next'], ['停止', 'stop']]) {
      const button = wrapper.findAll('button').find(item => item.text() === label)!
      expect(button.attributes('disabled')).toBeUndefined()
      await button.trigger('click')
      expect(wrapper.emitted(event)).toHaveLength(1)
    }
    expect(wrapper.emitted('toggle')).toHaveLength(1)
  } finally {
    wrapper.unmount()
  }
})

it('switches back to a local voice from a cloud error and hides the engine picker when disabled', async () => {
  const local = { voiceURI: 'device-zh', name: '设备中文', lang: 'zh-CN', default: true, localService: true }
  const wrapper = mount(TtsControls, {
    props: {
      ...props,
      voices: [local],
      preferences: { ...defaultPreferences, ttsEngine: 'google' },
      error: '云端朗读繁忙，请稍后重试',
    },
  })
  try {
    expect(wrapper.get('[role="alert"]').text()).toContain('云端朗读繁忙')
    await wrapper.findAll('button').find(button => button.text() === '切回浏览器语音')!.trigger('click')
    expect(wrapper.emitted('update')?.at(-1)).toEqual([{ ttsEngine: 'browser' }])
    await wrapper.setProps({ preferences: defaultPreferences, error: '', googleConfig: { enabled: false } })
    expect(wrapper.find('#tts-engine').exists()).toBe(false)
    expect(wrapper.find('#tts-google-voice').exists()).toBe(false)
    await wrapper.get('#tts-voice').setValue(local.voiceURI)
    expect(wrapper.emitted('update')?.at(-1)).toEqual([{ voice: local.voiceURI }])
  } finally {
    wrapper.unmount()
  }
})

it('restores old preferences with the established layout and validates new values', () => {
  const key = 'library.reader.preferences.v1'
  localStorage.setItem('zx_reader_tts_rate', '1.5')
  localStorage.setItem('zx_reader_tts_voice', 'device-zh')
  expect(loadPreferences()).toMatchObject({ rate: 1.5, voice: 'device-zh', ttsEngine: 'browser', googleVoice: '' })

  localStorage.setItem(key, JSON.stringify({ theme: 'dark', rate: 1.2, voice: 'device-old' }))
  expect(loadPreferences()).toMatchObject({ theme: 'dark', rate: 1.2, voice: 'device-old', ttsEngine: 'browser', googleVoice: '' })

  localStorage.setItem(key, JSON.stringify({ ttsEngine: 'google', googleVoice: cloudTtsConfig.defaultVoice }))
  expect(loadPreferences()).toMatchObject({ ttsEngine: 'google', googleVoice: cloudTtsConfig.defaultVoice })
  expect(loadPreferences()).toMatchObject({ lineHeight: 'normal', pageWidth: 'medium', fontFamily: 'serif', ttsStyle: 'story', autoNextChapter: true })
  expect(lineHeights.normal).toBe(2)
  expect(pageWidths.medium).toBe(820)
  expect(validPreferences(JSON.parse('{"ttsEngine":"unknown","googleVoice":123,"lineHeight":"wrong","pageWidth":10,"ttsStyle":"unknown","autoNextChapter":"yes"}'))).toMatchObject({
    ttsEngine: 'browser', googleVoice: '', lineHeight: 'normal', pageWidth: 'medium', ttsStyle: 'story', autoNextChapter: true,
  })
  expect(validPreferences({ rate: 1.25, fontFamily: 'sans', pageWidth: 'wide', lineHeight: 'relaxed', autoNextChapter: false }))
    .toMatchObject({ rate: 1.25, fontFamily: 'sans', pageWidth: 'wide', lineHeight: 'relaxed', autoNextChapter: false })
})

it('groups voice tiers, shows capable styles and exposes precise rate and auto-continue controls', async () => {
  const gemini = { id: 'gemini-flash:Aoede', name: 'Aoede', tier: 'gemini-flash', lang: 'cmn-CN', microUsdPerChar: 150, supportsStyle: true } as const
  const wrapper = mount(TtsControls, {
    props: { ...props, preferences: { ...defaultPreferences, ttsEngine: 'google', rate: 1.25 }, googleConfig: {
      ...cloudTtsConfig, defaultVoice: gemini.id, voices: [gemini, ...cloudTtsConfig.voices],
      styles: [{ id: 'story', name: '有声书', description: '' }, { id: 'calm', name: '舒缓睡前', description: '' }], defaultStyle: 'story',
    } },
  })
  try {
    expect(wrapper.findAll('optgroup').map(group => group.attributes('label'))).toEqual([
      'Gemini 2.5 Flash · 推荐', 'Chirp 3 HD · 清晰', 'WaveNet / Standard · 省额度',
    ])
    await wrapper.findAll('button').find(button => button.text() === '舒缓睡前')!.trigger('click')
    expect(wrapper.emitted('update')?.at(-1)).toEqual([{ ttsStyle: 'calm' }])
    expect(wrapper.get('output').text()).toBe('1.25×')
    expect(wrapper.get('#tts-rate').attributes('step')).toBe('0.05')
    await wrapper.get('[role="switch"]').setValue(false)
    expect(wrapper.emitted('update')?.at(-1)).toEqual([{ autoNextChapter: false }])
    await wrapper.setProps({ preferences: { ...defaultPreferences, ttsEngine: 'google', googleVoice: cloudTtsConfig.defaultVoice } })
    expect(wrapper.find('[aria-label="朗读风格"]').exists()).toBe(false)
  } finally {
    wrapper.unmount()
  }
})

it('offers only available voice groups and selects the default for a saved Gemini voice', () => {
  localStorage.setItem('library.reader.preferences.v1', JSON.stringify({
    ttsEngine: 'google', googleVoice: 'gemini-flash:Aoede', ttsStyle: 'calm',
  }))
  const wrapper = mount(TtsControls, { props: { ...props, preferences: loadPreferences() } })
  try {
    const select = wrapper.get<HTMLSelectElement>('#tts-google-voice')
    expect(select.findAll('optgroup').map(group => group.attributes('label'))).toEqual([
      'Chirp 3 HD · 清晰', 'WaveNet / Standard · 省额度',
    ])
    expect(select.element.value).toBe('')
    expect(select.get('option[value=""]').text()).toContain(cloudTtsConfig.voices[0].name)
    expect(wrapper.find('[aria-label="朗读风格"]').exists()).toBe(false)
  } finally {
    wrapper.unmount()
  }
})
