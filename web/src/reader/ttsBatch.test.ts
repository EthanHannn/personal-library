import { expect, it } from 'vitest'
import { content } from '../test/fixtures'
import { paragraphs } from './text'
import { appendSpeechBatches, buildSpeechBatches } from './ttsBatch'

it('merges only forward from the selected paragraph and counts newlines as code points', () => {
  const first = '甲'.repeat(119)
  const second = '😀'.repeat(200)
  const list = paragraphs(content(1, `略过\n　${first} \n${second}\n尾声`))
  const batches = buildSpeechBatches(list, 1)
  expect(batches.map(({ startIndex, endIndex, text }) => ({ startIndex, endIndex, text }))).toEqual([
    { startIndex: 1, endIndex: 2, text: `${first}\n${second}` },
    { startIndex: 3, endIndex: 3, text: '尾声' },
  ])
  expect(Array.from(batches[0].text)).toHaveLength(320)
  expect(batches).toEqual(buildSpeechBatches(list, 1))
  expect(buildSpeechBatches(list, list.length)).toEqual([])
})

it('splits long paragraphs at sentence endings or a whole Unicode code point', () => {
  const sentence = '甲'.repeat(184) + '；'
  const long = '😀'.repeat(520)
  const [first, second, third, fourth] = buildSpeechBatches(paragraphs(content(1, `${sentence}${long}\n后记`)))
  expect([first.text, second.text, third.text, fourth.text]).toEqual([sentence, '😀'.repeat(260), '😀'.repeat(260), '后记'])
  expect([first, second, third].map(batch => [batch.startIndex, batch.endIndex])).toEqual([[0, 0], [0, 0], [0, 0]])
  expect(new Set([first.key, second.key, third.key]).size).toBe(3)
})

it('keeps formed batches intact on append and uses block tokens to distinguish replacement windows', () => {
  const prior = paragraphs({ ...content(1, '相同正文'), blockToken: 'old' })
  const added = paragraphs({ ...content(1, '相同正文'), blockToken: 'new' })
  const original = buildSpeechBatches(prior)
  expect(buildSpeechBatches([...prior, ...added])).toHaveLength(1)
  const appended = appendSpeechBatches(original, [...prior, ...added], prior.length)
  expect(appended[0]).toBe(original[0])
  expect(appended[1]).toMatchObject({ startIndex: 1, endIndex: 1, text: '相同正文' })
  const replacement = buildSpeechBatches(added)
  expect(replacement[0].startIndex).toBe(0)
  expect(replacement[0].key).toBe(appended[1].key)
  expect(replacement[0].key).not.toBe(original[0].key)
})

it('respects the hard batch and upstream byte limits for short paragraphs and supplementary characters', () => {
  const list = paragraphs(content(1, [
    '😀'.repeat(91), '字'.repeat(321), '😀'.repeat(339), '字'.repeat(100), '字'.repeat(100),
  ].join('\n')))
  const batches = buildSpeechBatches(list)
  expect(batches[0].text).toBe(`${list[0].text}\n${list[1].text}`)
  for (const batch of batches) {
    expect(Array.from(batch.text).length).toBeLessThanOrEqual(420)
    expect(new TextEncoder().encode(batch.text).length).toBeLessThan(2400)
  }
})
